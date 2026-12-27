package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestIncrementalCounters(t *testing.T) {
	t.Run("Incremental Blight", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Incremental Blight printing revision 67028351-3023-4433-96fe-f5c32710bdf0.
		// Oracle text: “Put a -1/-1 counter on target creature, two -1/-1 counters on another target creature, and three -1/-1 counters on a third target creature.”
		// https://api.scryfall.com/cards/67028351-3023-4433-96fe-f5c32710bdf0/rulings retrieved 2026-12-27 returned one WotC ruling dated 2008-05-01: three different creatures are required, or the spell can’t be cast.
		// Official Wizards CR effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (linked from https://magic.wizards.com/en/rules); read 115.1a, 115.3, 307.1–2, 601.2a–i, 608.2b–c, 122.1a, and 122.6. The ruling requires three distinct creature targets at announcement; resolution places 1, 2, and 3 -1/-1 counters on the corresponding still-legal targets, and those counters reduce power and toughness.
		assertIncrementalCounterScenario(
			t, "159cd205-6afc-4d8c-a4b9-501911a9c345", "Incremental Blight",
			mana.B, counter.MinusOneMinusOne, -1,
		)
	})

	t.Run("Incremental Growth", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Incremental Growth printing revision e90aaa61-3281-4e8f-9eb3-548896d0c14d.
		// Oracle text: “Put a +1/+1 counter on target creature, two +1/+1 counters on another target creature, and three +1/+1 counters on a third target creature.”
		// https://api.scryfall.com/cards/e90aaa61-3281-4e8f-9eb3-548896d0c14d/rulings retrieved 2026-12-27 returned two WotC rulings dated 2014-09-20: three different targets are required and counter assignment is made during casting; remaining legal targets get their specified counters, but the spell does not resolve if all targets are illegal.
		// Official Wizards CR effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (linked from https://magic.wizards.com/en/rules); read 115.1a, 115.3, 307.1–2, 601.2a–i, 608.2b–c, 122.1a, and 122.6. The rulings require three distinct creature targets at announcement; resolution places 1, 2, and 3 +1/+1 counters on the corresponding still-legal targets, and those counters increase power and toughness.
		assertIncrementalCounterScenario(
			t, "802ff367-e52e-4f79-aa0f-96c45fe477a0", "Incremental Growth",
			mana.G, counter.PlusOnePlusOne, 1,
		)
	})
}

func assertIncrementalCounterScenario(t *testing.T, oracleID, name string, coloredMana mana.Color, kind counter.Kind, statDelta int) {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact %s lookup returned %q", name, def.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	targets := []*game.Permanent{
		addCombatPermanent(g, game.Player2, vanillaCreature(name+" first target", 5, 5)),
		addCombatPermanent(g, game.Player2, vanillaCreature(name+" second target", 5, 5)),
		addCombatPermanent(g, game.Player2, vanillaCreature(name+" third target", 5, 5)),
	}
	spell := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(coloredMana, 2)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{
		game.PermanentTarget(targets[0].ObjectID),
		game.PermanentTarget(targets[1].ObjectID),
		game.PermanentTarget(targets[2].ObjectID),
	}, 0, nil)) {
		t.Fatalf("%s did not cast with three distinct creature targets", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana after paying its cost", name, got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})

	for i, target := range targets {
		wantCounters := i + 1
		if got := target.Counters.Get(kind); got != wantCounters {
			t.Errorf("target %d has %d %v counters, want %d", i+1, got, kind, wantCounters)
		}
		wantStat := 5 + statDelta*wantCounters
		if got := effectivePower(g, target); got != wantStat {
			t.Errorf("target %d power = %d, want %d", i+1, got, wantStat)
		}
		if got, ok := effectiveToughness(g, target); !ok || got != wantStat {
			t.Errorf("target %d toughness = %d, valid %t; want %d", i+1, got, ok, wantStat)
		}
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatalf("resolved %s did not go to its owner's graveyard", name)
	}
}
