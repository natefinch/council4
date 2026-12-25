package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/opt"
)

type timingPriorityProbe func(PlayerObservation)

func (probe timingPriorityProbe) ChooseAction(obs PlayerObservation, _ []action.Action) action.Action {
	probe(obs)
	return action.Pass()
}

// Source review: Chaotic Strike (Oracle ID 1f0b3549-2d24-49e8-85bc-55e3a5e5f6b8),
// printing 061df8e4 and its 2013-09-20 ruling; CR 506.8b,c,f and 508.8 in the
// 2026-11-06 rules pin. Entering attacking after the time when blockers would
// have been declared cannot undo skipping the step.
func TestChaoticStrikeEndOfCombatStepHistory(t *testing.T) {
	for _, test := range []struct {
		name  string
		early bool
	}{
		{"step occurred even though all attackers left", true},
		{"step skipped despite late attacker", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
			attackPosition.set(g)
			g.Combat = &game.CombatState{}
			e := NewEngine(nil)
			ce := combatEngine{e}
			declare := action.DeclareAttackersAction{}
			if test.early {
				attacker := addCreaturePermanent(g, game.Player1)
				declare.Attackers = []game.AttackDeclaration{{
					Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2},
				}}
			}
			if !ce.applyAttackers(g, game.Player1, declare) {
				t.Fatal("could not establish the attack declaration")
			}
			if test.early {
				removePermanentFromCombat(g, declare.Attackers[0].Attacker)
			}
			def := timingInstant("Chaotic Strike", game.Condition{
				TurnWindow: opt.Val(game.TurnWindow{Relative: game.TurnAfterBlockersInCombat}),
			}, cost.Mana{cost.O(1), cost.R})
			card := addCardToHand(g, game.Player1, def)
			seen := false
			agents := allPassAgents()
			agents[game.Player1] = timingPriorityProbe(func(obs PlayerObservation) {
				if seen || obs.Turn.Step != game.StepEndOfCombat {
					return
				}
				seen = true
				if !test.early {
					late := addCreaturePermanent(g, game.Player1)
					declareTokenAttackingDefender(g, game.Player1, late, game.Player2)
				}
				if !g.Combat.AttackersDeclared || (len(g.Combat.Attackers) == 0) != test.early {
					t.Fatal("test did not distinguish current attackers from past step history")
				}
				branch := g.Clone()
				branch.Players[game.Player1].ManaPool.Add(mana.C, 1)
				branch.Players[game.Player1].ManaPool.Add(mana.R, 1)
				act := action.CastSpell(card, nil, 0, nil)
				if got := e.applyAction(branch, game.Player1, act); got != test.early {
					t.Fatalf("end-of-combat cast = %v, want %v", got, test.early)
				}
			})
			ce.resolveCombatAfterAttackers(g, agents, &TurnLog{})
			if !seen {
				t.Fatal("test never reached end-of-combat priority")
			}
		})
	}
}
