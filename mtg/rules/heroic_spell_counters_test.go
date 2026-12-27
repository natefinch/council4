package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestHeroicSpellTargetCounters(t *testing.T) {
	t.Run("Lagonna-Band Trailblazer", func(t *testing.T) {
		// Source review: Lagonna-Band Trailblazer, pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Oracle ID 09cc0faa-71d7-428b-9fc4-5ba09e244e89, printing
		// 38a6f533-6acb-4c24-ae9d-fe4977230156: "Heroic — Whenever you cast a spell
		// that targets this creature, put a +1/+1 counter on it." Current Scryfall
		// rulings URL https://api.scryfall.com/cards/38a6f533-6acb-4c24-ae9d-fe4977230156/rulings
		// retrieved 2026-12-26 returned three WotC rulings dated 2014-04-26: heroic
		// resolves before the spell, triggers once per spell even with multiple
		// targets, and does not trigger for a copy or changed targets. Official
		// Wizards Comprehensive Rules effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 601.2c/i, 603.2/c/3, 117.5, 122.1/a. A cast spell's announced target
		// makes one heroic trigger; the trigger is put on the stack before priority
		// and its +1/+1 counter modifies the creature's power and toughness.
		g, _, hero := castHeroicTargetSpell(t,
			"09cc0faa-71d7-428b-9fc4-5ba09e244e89",
			"Lagonna-Band Trailblazer",
			1,
		)

		if got := hero.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("Lagonna-Band Trailblazer +1/+1 counters = %d, want 1", got)
		}
		power := effectivePower(g, hero)
		toughness, _ := effectiveToughness(g, hero)
		if power != 4 || toughness != 8 {
			t.Fatalf("Lagonna-Band Trailblazer after Giant Growth = %d/%d, want 4/8", power, toughness)
		}
		if g.Stack.Size() != 0 {
			t.Fatalf("stack size after resolving the heroic trigger and Giant Growth = %d, want 0", g.Stack.Size())
		}
	})

	t.Run("Fabled Hero", func(t *testing.T) {
		// Source review: Fabled Hero, pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Oracle ID f9fd9b1c-4c00-4db7-bbfe-7fd5d8bb9258, printing
		// 642d9a5c-5697-4747-adce-5a71bcf1c086: "Double strike / Heroic — Whenever you
		// cast a spell that targets this creature, put a +1/+1 counter on it." Current
		// Scryfall rulings URL https://api.scryfall.com/cards/642d9a5c-5697-4747-adce-5a71bcf1c086/rulings
		// retrieved 2026-12-26 returned three WotC rulings dated 2013-09-15: heroic
		// resolves before the spell, triggers once per spell even with multiple
		// targets, and does not trigger for a copy or changed targets. Official
		// Wizards Comprehensive Rules effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 113.2c, 601.2c/i, 603.2/c/3, 117.5, 122.1/a, 702.4a-b. Casting with
		// Fabled Hero as a target triggers one counter above that spell; the counter
		// modifies its power/toughness, and double strike assigns damage in both
		// combat damage steps.
		g, engine, hero := castHeroicTargetSpell(t,
			"f9fd9b1c-4c00-4db7-bbfe-7fd5d8bb9258",
			"Fabled Hero",
			2,
		)

		if got := hero.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("Fabled Hero +1/+1 counters = %d, want 1", got)
		}
		power := effectivePower(g, hero)
		toughness, _ := effectiveToughness(g, hero)
		if power != 6 || toughness != 6 {
			t.Fatalf("Fabled Hero after Giant Growth = %d/%d, want 6/6", power, toughness)
		}

		// Simulate the next turn's combat: Fabled Hero attacks unblocked and deals
		// its current power in both damage steps due to its printed double strike.
		hero.SummoningSick = false
		g.Combat = &game.CombatState{
			Attackers: []game.AttackDeclaration{{
				Attacker: hero.ObjectID,
				Target:   game.AttackTarget{Player: game.Player2},
			}},
		}
		engine.resolveCombatDamagePass(g, firstStrikeCombatDamage, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 34 {
			t.Fatalf("Fabled Hero first-strike damage left opponent at %d life, want 34", got)
		}
		engine.resolveCombatDamage(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 28 {
			t.Fatalf("Fabled Hero double-strike damage left opponent at %d life, want 28", got)
		}
		if g.Stack.Size() != 0 {
			t.Fatalf("stack size after Fabled Hero scenario = %d, want 0", g.Stack.Size())
		}
	})
}

func castHeroicTargetSpell(
	t *testing.T,
	oracleID string,
	name string,
	whiteMana int,
) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	heroDef, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s default-registry lookup failed: %v", name, err)
	}
	if heroDef.Name != name {
		t.Fatalf("exact Oracle ID lookup returned %q, want %q", heroDef.Name, name)
	}
	growthDef := registry.Lookup("Giant Growth")
	if growthDef == nil {
		t.Fatal("production Giant Growth is missing")
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	heroCard := addCardToHand(g, game.Player1, heroDef)
	growthCard := addCardToHand(g, game.Player1, growthDef)
	g.Players[game.Player1].ManaPool.Add(mana.W, whiteMana)
	if name == "Fabled Hero" {
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	}
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(heroCard, nil, 0, nil)) {
		t.Fatalf("could not pay %s's printed mana cost", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana after casting %s = %d, want 0", name, got)
	}
	if engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf("%s triggered heroic before it was on the battlefield", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf("%s unexpectedly triggered heroic from entering the battlefield", name)
	}

	var hero *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == heroCard {
			hero = permanent
			break
		}
	}
	if hero == nil {
		t.Fatalf("%s did not enter the battlefield", name)
	}

	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		growthCard,
		[]game.Target{game.PermanentTarget(hero.ObjectID)},
		0,
		nil,
	)) {
		t.Fatalf("could not cast Giant Growth targeting %s", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana after casting Giant Growth = %d, want 0", got)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf("Giant Growth targeting %s did not trigger heroic", name)
	}
	if got := g.Stack.Size(); got != 2 {
		t.Fatalf("stack size after heroic trigger = %d, want Giant Growth and its trigger", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := hero.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("%s heroic counters before Giant Growth resolves = %d, want 1", name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	return g, engine, hero
}
