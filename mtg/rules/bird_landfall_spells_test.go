package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing 8d8d3903-a7f4-4cd8-8d29-b4a173e4fbb2, Oracle ID
// 07b28ed7-eab8-4560-9994-3befcba876d3, confirms Choco-Comet ({X}{R}{R},
// Sorcery): “Choco-Comet deals X damage to any target. Create a 2/2 green Bird
// creature token with ‘Whenever a land you control enters, this token gets
// +1/+0 until end of turn.’” Scryfall rulings
// https://api.scryfall.com/cards/8d8d3903-a7f4-4cd8-8d29-b4a173e4fbb2/rulings
// retrieved 2026-12-26 returned one WotC ruling (2025-06-06): “If the target
// is illegal when Choco-Comet tries to resolve, it won't resolve and none of
// its effects will happen. You won't create a Bird token.”
// Official WotC Comprehensive Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// read 107.3a; 115.1a; 120.1–2; 307.1; 514.2; 601.2b,c,f–h; 603.2, 603.3,
// 603.6a; 608.2b; 611.2a; 701.7a; and 111.3–4. These require announcing and
// paying X, choosing/rechecking an any-target recipient, dealing that much
// damage, and resolving the token creation only if the spell resolves; the
// created Bird has its stated copiable characteristics/name, its land-entry
// ability triggers from a later land entry, and its +1/+0 effect ends in cleanup.
func TestChocoCometDealsXAndCreatesLandfallBird(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(authored.ChocoComet.OracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def == nil || def.Name != "Choco-Comet" {
		t.Fatalf("exact Choco-Comet lookup = %v, want registered identity", def)
	}

	g := mainPhaseGame(game.Player1)
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g.Players[game.Player1].ManaPool.Add(mana.R, 2)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	target := addCombatPermanent(g, game.Player2, vanillaCreature("X damage target", 4, 4))
	cardID := addCardToHand(g, game.Player1, def)
	spentBefore := g.Players[game.Player1].ManaPool.Spent()

	cast := action.CastSpell(cardID, []game.Target{game.PermanentTarget(target.ObjectID)}, 2, nil)
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Choco-Comet for {2}{R}{R}, choosing X=2 and targeting the 4/4")
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || spell.XValue != 2 {
		t.Fatalf("Choco-Comet stack object = %+v, want spell with announced X=2", spell)
	}
	if got := g.Players[game.Player1].ManaPool.Spent() - spentBefore; got != 4 {
		t.Fatalf("mana spent to cast Choco-Comet = %d, want {2}{R}{R}", got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if target.MarkedDamage != 2 {
		t.Fatalf("target marked damage = %d, want 2 from X=2", target.MarkedDamage)
	}
	if !g.Players[game.Player1].Graveyard.Contains(cardID) {
		t.Fatal("resolved Choco-Comet did not go to its owner's graveyard")
	}
	birds := assertBirdLandfallTokens(t, g, game.Player1)
	if len(birds) != 1 {
		t.Fatalf("Choco-Comet created %d Bird tokens, want 1", len(birds))
	}
	resolveBirdLandfall(t, g, engine, birds...)
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing 020dee17-d85b-44c4-9faa-b1ef977956f4, Oracle ID
// eddfe7d7-6868-4b81-b46c-d0765e5210e7, confirms Gysahl Greens ({1}{G},
// Sorcery): “Create a 2/2 green Bird creature token with ‘Whenever a land you
// control enters, this token gets +1/+0 until end of turn.’ Flashback {6}{G}
// (You may cast this card from your graveyard for its flashback cost. Then
// exile it.)” Scryfall rulings
// https://api.scryfall.com/cards/020dee17-d85b-44c4-9faa-b1ef977956f4/rulings
// retrieved 2026-12-26 returned all six WotC rulings (2025-06-06): a card
// entering its owner's graveyard during their turn may be cast legally before
// another player acts; total cost starts with the flashback alternative cost
// and mana value remains based on printed mana cost; flashback permits casting
// the instant or sorcery from the graveyard for its cost and exiles it instead
// of any other destination when it leaves the stack; exiling applies whether
// it resolves, is countered, or otherwise leaves the stack; normal timing and
// permissions still apply; and a card may be cast with flashback even if it
// reached the graveyard without being cast.
// Official WotC Comprehensive Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// read 107.3a; 111.3–4; 307.1; 514.2; 601.2a,b,f–h; 603.2, 603.3, 603.6a;
// 611.2a; 701.7a; and 702.34a. These require a sorcery-timing graveyard cast
// for the {6}{G} alternative cost, exile of the flashback card on leaving the
// stack, creation of the defined Bird, and a triggered +1/+0 effect that ends
// in cleanup.
func TestGysahlGreensFlashbackCreatesLandfallBirdAndExiles(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(authored.GysahlGreens.OracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def == nil || def.Name != "Gysahl Greens" {
		t.Fatalf("exact Gysahl Greens lookup = %v, want registered identity", def)
	}

	g := mainPhaseGame(game.Player1)
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	cardID := addCardToHand(g, game.Player1, def)
	spentBefore := g.Players[game.Player1].ManaPool.Spent()

	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("could not cast Gysahl Greens from hand for {1}{G}")
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || spell.Flashback {
		t.Fatalf("normal Gysahl Greens stack object = %+v, want ordinary spell", spell)
	}
	if got := g.Players[game.Player1].ManaPool.Spent() - spentBefore; got != 2 {
		t.Fatalf("mana spent on Gysahl Greens = %d, want {1}{G}", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Graveyard.Contains(cardID) {
		t.Fatal("normally cast Gysahl Greens did not go to its owner's graveyard")
	}
	birds := assertBirdLandfallTokens(t, g, game.Player1)
	if len(birds) != 1 {
		t.Fatalf("normal Gysahl Greens created %d Bird tokens, want 1", len(birds))
	}

	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 6)
	spentBefore = g.Players[game.Player1].ManaPool.Spent()

	cast := action.CastSpellFromZone(cardID, zone.Graveyard, nil, 0, nil)
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not flash back Gysahl Greens for {6}{G} during the main phase")
	}
	spell, ok = g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || !spell.Flashback {
		t.Fatalf("Gysahl Greens stack object = %+v, want flashback spell", spell)
	}
	if got := g.Players[game.Player1].ManaPool.Spent() - spentBefore; got != 7 {
		t.Fatalf("mana spent on Gysahl Greens flashback = %d, want {6}{G}", got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Exile.Contains(cardID) ||
		g.Players[game.Player1].Graveyard.Contains(cardID) {
		t.Fatal("resolved flashback Gysahl Greens did not exile")
	}
	birds = assertBirdLandfallTokens(t, g, game.Player1)
	if len(birds) != 2 {
		t.Fatalf("normal and flashback Gysahl Greens created %d Bird tokens, want 2", len(birds))
	}
	resolveBirdLandfall(t, g, engine, birds...)

	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	for _, bird := range birds {
		if got := effectivePower(g, bird); got != 2 {
			t.Fatalf("Bird power after cleanup = %d, want its unmodified 2", got)
		}
	}
}

func assertBirdLandfallTokens(t *testing.T, g *game.Game, controller game.PlayerID) []*game.Permanent {
	t.Helper()
	var birds []*game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.Token && permanent.Controller == controller && permanent.TokenDef != nil &&
			permanent.TokenDef.Name == "Bird Token" {
			birds = append(birds, permanent)
		}
	}
	if len(birds) == 0 {
		t.Fatal("spell did not create a Bird Token")
	}
	for _, bird := range birds {
		if !permanentHasType(g, bird, types.Creature) || !permanentHasSubtype(g, bird, types.Bird) ||
			!hasEffectiveColor(g, bird, color.Green) || effectivePower(g, bird) != 2 ||
			effectiveToughnessMust(t, g, bird) != 2 {
			t.Fatal("created token is not a 2/2 green Bird creature")
		}
	}
	return birds
}

func resolveBirdLandfall(t *testing.T, g *game.Game, engine *Engine, birds ...*game.Permanent) {
	t.Helper()
	_, ok := createTokenPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:     "Forest Token",
		Types:    []types.Card{types.Land},
		Subtypes: []types.Sub{types.Forest},
	}})
	if !ok {
		t.Fatal("could not create an opponent-controlled Forest")
	}
	if engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Bird triggered for an opponent-controlled land")
	}

	forest := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:       "Forest",
		Types:      []types.Card{types.Land},
		Subtypes:   []types.Sub{types.Forest},
		Supertypes: []types.Super{types.Basic},
	}})
	if !engine.applyAction(g, game.Player1, action.PlayLand(forest)) {
		t.Fatal("could not play a Forest to trigger the Bird's land-entry ability")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Bird did not trigger when a land entered under its controller")
	}
	if got := g.Stack.Size(); got != len(birds) {
		t.Fatalf("Bird land-entry triggers on the stack = %d, want %d", got, len(birds))
	}
	sources := make(map[game.ObjectID]bool, len(birds))
	for _, bird := range birds {
		sources[bird.ObjectID] = true
	}
	for range birds {
		trigger, ok := g.Stack.Peek()
		if !ok || trigger.Kind != game.StackTriggeredAbility || !sources[trigger.SourceID] {
			t.Fatalf("land-entry trigger = %+v, want a Bird's own trigger", trigger)
		}
		delete(sources, trigger.SourceID)
		engine.resolveTopOfStack(g, &TurnLog{})
	}
	for _, bird := range birds {
		if got := effectivePower(g, bird); got != 3 {
			t.Fatalf("Bird power after its land-entry trigger = %d, want 3", got)
		}
		if got := effectiveToughnessMust(t, g, bird); got != 2 {
			t.Fatalf("Bird toughness after its land-entry trigger = %d, want 2", got)
		}
	}
}
