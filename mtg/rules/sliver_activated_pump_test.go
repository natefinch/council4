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

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Barbed Sliver Oracle ID 8fbca9ba-8b83-40ca-9f7e-5c483ba76675, printing
// revision 1415595e-d4cc-4572-800c-8fdfa1b0c2f1 (Tempest Remastered #126,
// {2}{R}, Creature — Sliver 2/2); Oracle text: "All Sliver creatures have
// \"{2}: This creature gets +1/+0 until end of turn.\""
// Scryfall rulings URI https://api.scryfall.com/cards/1415595e-d4cc-4572-800c-8fdfa1b0c2f1/rulings,
// retrieved 2026-12-04; both 2013-07-01 rulings say Sliver-granted abilities
// and P/T boosts are cumulative, and a Sliver that changes type stops getting
// its own ability but still affects other Slivers (response retained at
// .cardwork/source/barbed-rulings.json).
// Read the official Wizards Comprehensive Rules effective 2026-11-06 from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy .cardwork/source/official-cr-20261106.pdf): 109.2,
// 113.7a, 117.1b, 205.3m, 602.1-2/602.2a-b/602.5, 604.1-2,
// 611.1/611.3, 613.1f-g/613.4c, and 514.2. They require the static ability to
// grant a {2} activation to battlefield Sliver creatures, usable at priority;
// resolution modifies the P/T of the Sliver that has the activated ability
// until cleanup.
func TestBarbedSliverGrantsActivatedPump(t *testing.T) {
	runSliverActivatedPumpScenario(t, sliverActivatedPumpScenario{
		oracleID:       "8fbca9ba-8b83-40ca-9f7e-5c483ba76675",
		name:           "Barbed Sliver",
		color:          mana.R,
		powerDelta:     1,
		checkNonSliver: true,
	})
}

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Spectral Sliver Oracle ID b08d4381-1a75-4c59-9551-b3133f7495a3, printing
// revision bec97e3c-7b75-4abb-a50e-86bc8cc3bf06 (Legions #83, {2}{B},
// Creature — Sliver Spirit 2/2); Oracle text: "All Sliver creatures have
// \"{2}: This creature gets +1/+1 until end of turn.\""
// Scryfall rulings URI https://api.scryfall.com/cards/bec97e3c-7b75-4abb-a50e-86bc8cc3bf06/rulings,
// retrieved 2026-12-04; both 2013-07-01 rulings say Sliver-granted abilities
// and P/T boosts are cumulative, and a Sliver that changes type stops getting
// its own ability but still affects other Slivers (response retained at
// .cardwork/source/spectral-rulings.json).
// Read the official Wizards Comprehensive Rules effective 2026-11-06 from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy .cardwork/source/official-cr-20261106.pdf): 109.2,
// 113.7a, 117.1b, 205.3m, 602.1-2/602.2a-b/602.5, 604.1-2,
// 611.1/611.3, 613.1f-g/613.4c, and 514.2. They require the static ability to
// grant a {2} activation to battlefield Sliver creatures, usable at priority;
// resolution modifies the P/T of the Sliver that has the activated ability
// until cleanup.
func TestSpectralSliverGrantsActivatedPump(t *testing.T) {
	runSliverActivatedPumpScenario(t, sliverActivatedPumpScenario{
		oracleID:       "b08d4381-1a75-4c59-9551-b3133f7495a3",
		name:           "Spectral Sliver",
		color:          mana.B,
		powerDelta:     1,
		toughnessDelta: 1,
	})
}

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Armor Sliver Oracle ID c284b1fd-f238-478a-bcf1-c4b8f32f11f3, printing
// revision 0fc72398-e594-4849-9dea-fc0eed82f26a (Tempest Remastered #4,
// {2}{W}, Creature — Sliver 2/2); Oracle text: "All Sliver creatures have
// \"{2}: This creature gets +0/+1 until end of turn.\""
// Scryfall rulings URI https://api.scryfall.com/cards/0fc72398-e594-4849-9dea-fc0eed82f26a/rulings,
// retrieved 2026-12-04; both 2013-07-01 rulings say Sliver-granted abilities
// and P/T boosts are cumulative, and a Sliver that changes type stops getting
// its own ability but still affects other Slivers (response retained at
// .cardwork/source/armor-rulings.json).
// Read the official Wizards Comprehensive Rules effective 2026-11-06 from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy .cardwork/source/official-cr-20261106.pdf): 109.2,
// 113.7a, 117.1b, 205.3m, 602.1-2/602.2a-b/602.5, 604.1-2,
// 611.1/611.3, 613.1f-g/613.4c, and 514.2. They require the static ability to
// grant a {2} activation to battlefield Sliver creatures, usable at priority;
// resolution modifies the P/T of the Sliver that has the activated ability
// until cleanup.
func TestArmorSliverGrantsActivatedPump(t *testing.T) {
	runSliverActivatedPumpScenario(t, sliverActivatedPumpScenario{
		oracleID:       "c284b1fd-f238-478a-bcf1-c4b8f32f11f3",
		name:           "Armor Sliver",
		color:          mana.W,
		toughnessDelta: 1,
	})
}

type sliverActivatedPumpScenario struct {
	oracleID       string
	name           string
	color          mana.Color
	powerDelta     int
	toughnessDelta int
	checkNonSliver bool
}

func runSliverActivatedPumpScenario(t *testing.T, scenario sliverActivatedPumpScenario) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(scenario.oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", scenario.name, err)
	}
	if def.Name != scenario.name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", scenario.oracleID, def.Name, scenario.name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(scenario.color, 1)
	cardID := addCardToHand(g, game.Player1, def)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast for its {2} and colored mana cost", scenario.name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s did not charge its controller the printed mana cost: %d remains", scenario.name, got)
	}
	engine.resolveTopOfStack(g, nil)
	foundSource := false
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			foundSource = true
			break
		}
	}
	if !foundSource {
		t.Fatalf("%s did not resolve onto the battlefield", scenario.name)
	}

	sliver := addCombatPermanent(g, game.Player1, sliverActivatedPumpCreature("Test Sliver", true))
	if got := effectivePower(g, sliver); got != 1 {
		t.Fatalf("Test Sliver power before activation = %d, want 1", got)
	}
	if got, ok := effectiveToughness(g, sliver); !ok || got != 1 {
		t.Fatalf("Test Sliver toughness before activation = %d (valid=%v), want 1", got, ok)
	}

	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Turn.PriorityPlayer = game.Player1
	activate := action.ActivateAbility(sliver.ObjectID, 0, nil, 0)
	if !containsAction(engine.legalActions(g, game.Player1), activate) {
		t.Fatalf("%s did not grant its {2} activation to another Sliver", scenario.name)
	}
	if scenario.checkNonSliver {
		creature := addCombatPermanent(g, game.Player1, sliverActivatedPumpCreature("Test Creature", false))
		nonSliverActivation := action.ActivateAbility(creature.ObjectID, 0, nil, 0)
		if containsAction(engine.legalActions(g, game.Player1), nonSliverActivation) {
			t.Fatal("Barbed Sliver granted its pump to a creature without the Sliver subtype")
		}
	}
	if !engine.applyAction(g, game.Player1, activate) {
		t.Fatalf("Player 1 could not pay {2} to activate the ability granted by %s", scenario.name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("Player 1 did not pay the granted ability's {2} cost: %d remains", got)
	}
	if obj, ok := g.Stack.Peek(); !ok || obj.Controller != game.Player1 {
		t.Fatalf("%s granted ability stack object = %+v, want Player 1 as its controller", scenario.name, obj)
	}

	engine.resolveTopOfStack(g, nil)
	if got, want := effectivePower(g, sliver), 1+scenario.powerDelta; got != want {
		t.Fatalf("%s recipient power after resolution = %d, want %d", scenario.name, got, want)
	}
	if got, ok := effectiveToughness(g, sliver); !ok || got != 1+scenario.toughnessDelta {
		t.Fatalf("%s recipient toughness after resolution = %d (valid=%v), want %d",
			scenario.name, got, ok, 1+scenario.toughnessDelta)
	}
}

func sliverActivatedPumpCreature(name string, isSliver bool) *game.CardDef {
	subtypes := []types.Sub(nil)
	if isSliver {
		subtypes = []types.Sub{types.Sliver}
	}
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Subtypes:  subtypes,
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	}}
}
