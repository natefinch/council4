package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Ghazbán Ogre printing 1e14cf3a-3c5a-4c22-88d1-1b19660b2e2a,
// Oracle d361bdd4-afb8-493d-9091-ebe22f215834; Scryfall
// https://api.scryfall.com/cards/1e14cf3a-3c5a-4c22-88d1-1b19660b2e2a/rulings
// returned an empty list (retrieved 2026-12-25). Official WotC CR effective
// 2026-11-06, https://magic.wizards.com/en/rules,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 603.2b and 603.4 require the unique-life-leader condition at upkeep and
// resolution; 608.2a rechecks it; 608.2c resolves the current leader; 611.2a
// and 613.1b make the no-duration control change persistent in layer 2.
func TestGhazbanOgreUniqueLeaderUpkeep(t *testing.T) {
	def := lookupAuthoredLifeCard(t, "d361bdd4-afb8-493d-9091-ebe22f215834", "Ghazbán Ogre")
	scenario := func(lives [game.NumPlayers]int) (*game.Game, *Engine, *game.Permanent) {
		g := lifeComparisonGame(lives)
		engine := NewEngine(nil)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		ogre := castAuthoredLifeCreature(t, g, engine, game.Player1, def)
		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseBeginning
		g.Turn.Step = game.StepUpkeep
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		return g, engine, ogre
	}

	t.Run("unique leader at resolution gains control", func(t *testing.T) {
		g, engine, ogre := scenario([game.NumPlayers]int{20, 30, 25, 100})
		if !engine.putTriggeredAbilitiesOnStack(g) || len(g.Stack.Objects()) != 1 {
			t.Fatal("unique life leader did not trigger exactly once at the Ogre's controller's upkeep")
		}
		g.Players[game.Player3].Life = 35
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectiveController(g, ogre); got != game.Player3 || ogre.Owner != game.Player1 {
			t.Fatalf("Ogre controller/owner = %v/%v, want current unique leader Player3 and owner Player1",
				got, ogre.Owner)
		}
	})

	t.Run("tie at upkeep does not trigger", func(t *testing.T) {
		g, engine, _ := scenario([game.NumPlayers]int{20, 30, 30, 100})
		if engine.putTriggeredAbilitiesOnStack(g) || len(g.Stack.Objects()) != 0 {
			t.Fatal("a tied life maximum incorrectly triggered the unique-leader ability")
		}
	})

	t.Run("tie at resolution does not change control", func(t *testing.T) {
		g, engine, ogre := scenario([game.NumPlayers]int{20, 30, 25, 100})
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("unique leader did not trigger")
		}
		g.Players[game.Player3].Life = 30
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectiveController(g, ogre); got != game.Player1 {
			t.Fatalf("Ogre controller after tied resolution = %v, want Player1", got)
		}
	})
}
