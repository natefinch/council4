package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Aerial Modification Oracle ID 290cd0b1-55d6-4b30-962d-075a6f75d562,
// printing revision b89cab47-25fb-49ea-bb43-90a0089b6b20: {4}{W}; “Enchant
// creature or Vehicle / As long as enchanted permanent is a Vehicle, it's a
// creature in addition to its other types. / Enchanted creature gets +2/+2 and
// has flying.” Rulings URL
// https://api.scryfall.com/cards/b89cab47-25fb-49ea-bb43-90a0089b6b20/rulings
// returned one ruling (published 2017-02-09) on 2026-12-24: if the Aura becomes
// unattached from an attacking or blocking Vehicle, it leaves combat unless
// another effect makes the Vehicle a creature. Official Comprehensive Rules effective 2026-09-25
// (testdata/card-preservation/corpus.json rules_edition), retrieved 2026-12-24,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Read 205.3g, 208.3 and 208.3a, 301.7a-b, 303.4a-c, 601.2c/f-h, 608.3b-c,
// 611.3a-b, 613.1d/f/g, 613.4c, 613.5, and 702.5a-b: a Vehicle is a legal target by
// subtype, becomes a creature in layer 4, and then receives its printed
// power/toughness plus the Aura's +2/+2 and flying while the static effects
// apply.
func TestAerialModificationMakesEnchantedVehicleAFlyingCreature(t *testing.T) {
	runVehicleModificationScenario(
		t,
		"290cd0b1-55d6-4b30-962d-075a6f75d562",
		"Aerial Modification",
		mana.W,
		5,
		2,
		2,
		game.Flying,
	)
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Siege Modification Oracle ID ac6cf9a7-732d-4ff0-9e88-aae97a2ff169,
// printing revision e1a4e33f-53f0-4919-98a1-c832dcd32efb: {1}{R}{R}; “Enchant
// creature or Vehicle / As long as enchanted permanent is a Vehicle, it's a
// creature in addition to its other types. / Enchanted creature gets +3/+0 and
// has first strike.” Rulings URL
// https://api.scryfall.com/cards/e1a4e33f-53f0-4919-98a1-c832dcd32efb/rulings
// returned one ruling (published 2017-02-09) on 2026-12-24: if the Aura becomes
// unattached from an attacking or blocking Vehicle, it leaves combat unless
// another effect makes the Vehicle a creature. Official Comprehensive Rules effective 2026-09-25
// (testdata/card-preservation/corpus.json rules_edition), retrieved 2026-12-24,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Read 205.3g, 208.3 and 208.3a, 301.7a-b, 303.4a-c, 601.2c/f-h, 608.3b-c,
// 611.3a-b, 613.1d/f/g, 613.4c, 613.5, and 702.5a-b: a Vehicle is a legal target by
// subtype, becomes a creature in layer 4, and then receives its printed
// power/toughness plus the Aura's +3/+0 and first strike while the static
// effects apply.
func TestSiegeModificationMakesEnchantedVehicleAFirstStrikeCreature(t *testing.T) {
	runVehicleModificationScenario(
		t,
		"ac6cf9a7-732d-4ff0-9e88-aae97a2ff169",
		"Siege Modification",
		mana.R,
		3,
		3,
		0,
		game.FirstStrike,
	)
}

func runVehicleModificationScenario(
	t *testing.T,
	oracleID, name string,
	manaColor mana.Color,
	manaCost, powerBonus, toughnessBonus int,
	keyword game.Keyword,
) {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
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
		Power:     opt.Val(game.PT{Value: 4}),
		Toughness: opt.Val(game.PT{Value: 4}),
	}})
	auraID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(manaColor, manaCost)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(vehicle.ObjectID)}, 0, nil,
	)) {
		t.Fatalf("%s could not be cast targeting a Vehicle", name)
	}
	if got := g.Players[game.Player1].ManaPool.Spent(); got != manaCost {
		t.Fatalf("%s spent %d mana, want %d", name, got, manaCost)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana after casting", name, got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != vehicle.ObjectID {
		t.Fatalf("%s did not resolve attached to its Vehicle: %+v", name, aura)
	}
	for _, cardType := range []types.Card{types.Artifact, types.Creature} {
		if !permanentHasType(g, vehicle, cardType) {
			t.Fatalf("%s should leave the Vehicle an artifact and add creature type", name)
		}
	}
	if !permanentHasSubtype(g, vehicle, types.Vehicle) {
		t.Fatalf("%s removed the Vehicle subtype", name)
	}
	if got, want := effectivePower(g, vehicle), 4+powerBonus; got != want {
		t.Fatalf("%s gives the Vehicle power %d, want %d", name, got, want)
	}
	if got, ok := effectiveToughness(g, vehicle); !ok || got != 4+toughnessBonus {
		t.Fatalf("%s gives the Vehicle toughness %d (exists %v), want %d", name, got, ok, 4+toughnessBonus)
	}
	if !hasKeyword(g, vehicle, keyword) {
		t.Fatalf("%s did not grant %v", name, keyword)
	}
}
