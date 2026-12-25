package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Glorious Enforcer printing de1365aa-e814-471b-8c9e-cf4c5011bcc3,
// Oracle 3dcbbbeb-4efe-4363-bfb4-b7d7f803bafa; Scryfall
// https://api.scryfall.com/cards/de1365aa-e814-471b-8c9e-cf4c5011bcc3/rulings
// returned two WotC rulings dated 2021-06-18 (retrieved 2026-12-25): the
// opponent-life condition is checked at trigger and resolution, may use
// different opponents at those checks, and granted double strike lasts to
// end of turn. Official WotC CR effective 2026-11-06,
// https://magic.wizards.com/en/rules,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 506.1 and 603.2b govern each combat's beginning; 603.4 and 608.2a require
// both condition checks; 611.2a governs the duration; 702.4a-b, 702.9a-b and
// 702.15a-b govern double strike, flying and lifelink.
func TestGloriousEnforcerLifeCheckGainsDoubleStrike(t *testing.T) {
	def := lookupAuthoredLifeCard(t, "3dcbbbeb-4efe-4363-bfb4-b7d7f803bafa", "Glorious Enforcer")
	scenario := func(lives [game.NumPlayers]int, activePlayer game.PlayerID) (*game.Game, *Engine, *game.Permanent) {
		g := lifeComparisonGame(lives)
		engine := NewEngine(nil)
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)
		enforcer := castAuthoredLifeCreature(t, g, engine, game.Player1, def)
		g.Turn.ActivePlayer = activePlayer
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepBeginningOfCombat
		g.Combat = &game.CombatState{}
		emitBeginningOfStepEvent(g, game.StepBeginningOfCombat)
		return g, engine, enforcer
	}

	t.Run("different opponent satisfies recheck", func(t *testing.T) {
		g, engine, enforcer := scenario([game.NumPlayers]int{30, 25, 35, 100}, game.Player2)
		if !hasKeyword(g, enforcer, game.Flying) || !hasKeyword(g, enforcer, game.Lifelink) {
			t.Fatal("Glorious Enforcer is missing its printed flying or lifelink ability")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) || len(g.Stack.Objects()) != 1 {
			t.Fatal("having more life than an opponent did not trigger at beginning of combat")
		}
		g.Players[game.Player2].Life = 40
		g.Players[game.Player3].Life = 20
		engine.resolveTopOfStack(g, &TurnLog{})
		if !hasKeyword(g, enforcer, game.DoubleStrike) {
			t.Fatal("double strike was not granted when a different opponent had less life at resolution")
		}
	})

	t.Run("no opponent below at trigger means no ability", func(t *testing.T) {
		g, engine, _ := scenario([game.NumPlayers]int{30, 30, 35, 100}, game.Player1)
		if engine.putTriggeredAbilitiesOnStack(g) || len(g.Stack.Objects()) != 0 {
			t.Fatal("life tie with an opponent incorrectly triggered double strike")
		}
	})

	t.Run("no opponent below at resolution means no grant", func(t *testing.T) {
		g, engine, enforcer := scenario([game.NumPlayers]int{30, 25, 35, 100}, game.Player1)
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("life advantage over an opponent did not trigger")
		}
		g.Players[game.Player2].Life = 40
		g.Players[game.Player3].Life = 35
		engine.resolveTopOfStack(g, &TurnLog{})
		if hasKeyword(g, enforcer, game.DoubleStrike) {
			t.Fatal("double strike was granted after all opponents reached at least the Enforcer's life")
		}
	})
}
