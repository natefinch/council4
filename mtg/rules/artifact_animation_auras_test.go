package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Ensoul Artifact Oracle ID 02628058-c9d8-4265-afd1-3fb697ec89f7, printing
// revision 8351efc5-a392-4ec8-877f-15d5b3dc0929: {1}{U}; Enchantment — Aura;
// “Enchant artifact / Enchanted artifact is a creature with base power and
// toughness 5/5 in addition to its other types.” Rulings URL
// https://api.scryfall.com/cards/8351efc5-a392-4ec8-877f-15d5b3dc0929/rulings
// returned four WotC rulings (2014-07-18), retrieved 2026-12-25: the artifact
// keeps its other types/subtypes/supertypes (and an Equipment made a creature
// becomes unattached); prior base P/T setters are overwritten, later setters
// can override Ensoul; P/T modifiers and switches still apply regardless of
// timestamp; and attacking eligibility depends on continuous control, not how
// long it has been a creature. Official Comprehensive Rules pinned at
// 2026-09-25 (testdata/card-preservation/corpus.json rules_edition), read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx,
// retrieved 2026-12-25 (SHA-256
// 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960).
// Read 303.4a-c, 601.2c/f-h, 608.2b, 611.1 and 611.3, 613.1d, 613.4b-c, and
// 702.5a-b: Enchant defines the Aura spell's artifact target and attachment;
// the type addition is layer 4, while the 5/5 base-setting effect is layer 7b.
func TestEnsoulArtifactEnchantsArtifactAndSetsFiveByFive(t *testing.T) {
	g, _, aura, vehicle, _ := castArtifactAnimationAura(
		t,
		"02628058-c9d8-4265-afd1-3fb697ec89f7",
		"Ensoul Artifact",
		1,
		nil,
	)

	if !aura.AttachedTo.Exists || aura.AttachedTo.Val != vehicle.ObjectID {
		t.Fatalf("Ensoul Artifact attached to %v, want artifact %d", aura.AttachedTo, vehicle.ObjectID)
	}
	assertArtifactAnimation(t, g, vehicle, 5)
	if g.Stack.Size() != 0 {
		t.Fatalf("stack after Ensoul Artifact resolved = %d, want empty", g.Stack.Size())
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Mightstone's Animation Oracle ID de68a69a-0c4e-43b9-821d-2fe2269b5e48,
// printing revision 8c540e42-22e2-4127-bbd9-2e9200023fec: {3}{U};
// Enchantment — Aura; “Enchant artifact / When this Aura enters, draw a card. /
// Enchanted artifact is a creature with base power and toughness 4/4 in
// addition to its other types.” Rulings URL
// https://api.scryfall.com/cards/8c540e42-22e2-4127-bbd9-2e9200023fec/rulings
// returned four WotC rulings (2022-10-14), retrieved 2026-12-25: the artifact
// keeps its other types/subtypes/supertypes (and an Equipment made a creature
// becomes unattached); prior base P/T setters are overwritten, later setters
// can override Mightstone's Animation; P/T modifiers and switches still apply
// regardless of timestamp; and attacking eligibility depends on continuous
// control, not how long it has been a creature. Official Comprehensive Rules
// pinned at 2026-09-25 (testdata/card-preservation/corpus.json rules_edition),
// read from https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx,
// retrieved 2026-12-25 (SHA-256
// 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960).
// Read 303.4a-c, 601.2c/f-h, 608.2b, 603.1, 603.3, 603.6, 611.1 and 611.3, 613.1d,
// 613.4b-c, 702.5a-b, and 121.2: its target and attachment follow Aura rules;
// its self-entry ability is put on the stack and resolves to draw one card;
// animation adds creature type in layer 4 and sets base P/T in layer 7b.
func TestMightstonesAnimationEnchantsArtifactDrawsAndSetsFourByFour(t *testing.T) {
	g, engine, aura, vehicle, drawnCard := castArtifactAnimationAura(
		t,
		"de68a69a-0c4e-43b9-821d-2fe2269b5e48",
		"Mightstone's Animation",
		3,
		&game.CardDef{CardFace: game.CardFace{Name: "Mightstone draw"}},
	)

	if !aura.AttachedTo.Exists || aura.AttachedTo.Val != vehicle.ObjectID {
		t.Fatalf("Mightstone's Animation attached to %v, want artifact %d", aura.AttachedTo, vehicle.ObjectID)
	}
	assertArtifactAnimation(t, g, vehicle, 4)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Mightstone's Animation's enters ability did not trigger")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Hand.Contains(drawnCard) ||
		g.Players[game.Player1].Library.Size() != 0 {
		t.Fatal("Mightstone's Animation did not draw the library's card")
	}
	if g.Stack.Size() != 0 {
		t.Fatalf("stack after Mightstone's Animation trigger resolved = %d, want empty", g.Stack.Size())
	}
}

func castArtifactAnimationAura(
	t *testing.T,
	oracleID, name string,
	genericCost int,
	libraryCard *game.CardDef,
) (*game.Game, *Engine, *game.Permanent, *game.Permanent, id.ID) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default registry lookup for %s: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID lookup returned %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	vehicle := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:      "Uncrewed Vehicle",
		Types:     []types.Card{types.Artifact},
		Subtypes:  []types.Sub{types.Vehicle},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 3}),
	}})
	var drawnCard id.ID
	if libraryCard != nil {
		drawnCard = addCardToLibrary(g, game.Player1, libraryCard)
	}
	auraCard := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, genericCost)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraCard, []game.Target{game.PermanentTarget(vehicle.ObjectID)}, 0, nil,
	)) {
		t.Fatalf("%s could not be cast targeting an artifact", name)
	}
	if spent := g.Players[game.Player1].ManaPool.Spent(); spent != genericCost+1 {
		t.Fatalf("%s spent %d mana, want %d", name, spent, genericCost+1)
	}
	if remaining := g.Players[game.Player1].ManaPool.Total(); remaining != 0 {
		t.Fatalf("%s left %d mana after casting", name, remaining)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraCard)
	if !ok {
		t.Fatalf("%s did not enter the battlefield", name)
	}
	return g, engine, aura, vehicle, drawnCard
}

func assertArtifactAnimation(t *testing.T, g *game.Game, artifact *game.Permanent, basePT int) {
	t.Helper()
	for _, cardType := range []types.Card{types.Artifact, types.Creature} {
		if !permanentHasType(g, artifact, cardType) {
			t.Fatalf("animated artifact should retain/add type %s", cardType)
		}
	}
	if !permanentHasSubtype(g, artifact, types.Vehicle) {
		t.Fatal("animated artifact lost its Vehicle subtype")
	}
	if power := effectivePower(g, artifact); power != basePT {
		t.Fatalf("animated artifact power = %d, want base power %d", power, basePT)
	}
	if toughness, ok := effectiveToughness(g, artifact); !ok || toughness != basePT {
		t.Fatalf("animated artifact toughness = %d (exists %v), want base toughness %d", toughness, ok, basePT)
	}
}
