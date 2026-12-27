package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Growth Curve SOS 193, printing 1675a445-86ae-413b-b95a-a1c254a7f252,
// Oracle ID 1efd6082-15a8-4322-892d-02d01e381e2a, costs {G}{U} and is a
// sorcery. Oracle text: “Put a +1/+1 counter on target creature you control,
// then double the number of +1/+1 counters on that creature.” Its Scryfall
// rulings endpoint (https://api.scryfall.com/cards/1675a445-86ae-413b-b95a-a1c254a7f252/rulings)
// was retrieved 2026-12-27 and returned one WotC ruling (2026-03-20): “To double
// the number of +1/+1 counters on a creature, put a number of +1/+1 counters on
// it equal to the number it already has. Other effects that interact with
// putting counters on it will interact with this effect accordingly.”
// The official Wizards rules page (https://magic.wizards.com/en/rules) linked
// the Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 115.1a, 601.2c, 608.2b-c, 122.1, and 122.1a: the target is announced
// while casting and rechecked at resolution, instructions are followed in
// order, counters are markers on objects, and +1/+1 counters modify power and
// toughness.
func TestGrowthCurveScenario(t *testing.T) {
	runTargetedCounterDoublingSpell(t, "1efd6082-15a8-4322-892d-02d01e381e2a", "Growth Curve", 0, 1, 1)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Invigorating Surge M21 190, printing
// 531e1fc0-a3aa-4b57-87b2-79a31af5c922, Oracle ID
// 5daac63a-1534-4194-8cb7-506508e364f4, costs {2}{G} and is an instant.
// Oracle text: “Put a +1/+1 counter on target creature you control, then
// double the number of +1/+1 counters on that creature.” Its Scryfall rulings
// endpoint (https://api.scryfall.com/cards/531e1fc0-a3aa-4b57-87b2-79a31af5c922/rulings)
// was retrieved 2026-12-27 and returned one WotC ruling (2020-06-23): “To
// double the number of +1/+1 counters on a creature, put a number of +1/+1
// counters on it equal to the number it already has. Other cards that interact
// with putting counters on it will interact with this effect accordingly.”
// The official Wizards rules page (https://magic.wizards.com/en/rules) linked
// the Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 115.1a, 601.2c, 608.2b-c, 122.1, and 122.1a: the target is announced
// while casting and rechecked at resolution, instructions are followed in
// order, counters are markers on objects, and +1/+1 counters modify power and
// toughness.
func TestInvigoratingSurgeScenario(t *testing.T) {
	runTargetedCounterDoublingSpell(t, "5daac63a-1534-4194-8cb7-506508e364f4", "Invigorating Surge", 2, 1, 0)
}

func runTargetedCounterDoublingSpell(t *testing.T, oracleID, name string, generic, green, blue int) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact lookup for %s returned %q", name, def.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	target := addCombatPermanent(g, game.Player1, vanillaCreature(name+" target", 2, 2))
	target.Counters.Add(counter.PlusOnePlusOne, 2)
	bystander := addCombatPermanent(g, game.Player2, vanillaCreature(name+" bystander", 2, 2))
	bystander.Counters.Add(counter.PlusOnePlusOne, 4)
	spell := addCardToHand(g, game.Player1, def)
	if generic > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	}
	if green > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.G, green)
	}
	if blue > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.U, blue)
	}
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{
		game.PermanentTarget(target.ObjectID),
	}, 0, nil)) {
		t.Fatalf("%s did not cast targeting its controller's creature", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana, want its printed cost paid", name, got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})

	if got := target.Counters.Get(counter.PlusOnePlusOne); got != 6 {
		t.Fatalf("%s target has %d +1/+1 counters, want 6 after 2 -> 3 -> 6", name, got)
	}
	if got := bystander.Counters.Get(counter.PlusOnePlusOne); got != 4 {
		t.Fatalf("%s changed the untargeted creature to %d +1/+1 counters, want 4", name, got)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatalf("resolved %s did not go to its owner's graveyard", name)
	}
}
