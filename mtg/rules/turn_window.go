package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
)

func turnWindowMatches(g *game.Game, w game.TurnWindow) bool {
	turn := g.Turn
	if !w.MatchesPosition(turn.Phase, turn.Step) {
		return false
	}
	switch w.Relative {
	case game.TurnBeforeAttackers:
		if turn.Phase == game.PhaseCombat && turn.CombatPhasesThisTurn > 1 ||
			turn.Phase != game.PhaseCombat && turn.CombatPhasesThisTurn > 0 {
			return false
		}
		return turnBeforeAttackersDeclared(turn)
	case game.TurnAfterBlockersInCombat:
		// CR 506.8f and 508.8: end of combat can follow attackers directly.
		// A creature entering attacking at end of combat cannot retroactively
		// create the skipped declare blockers step.
		return turn.Step != game.StepEndOfCombat || g.Combat != nil && g.Combat.DeclareBlockersStepStarted
	case game.TurnBeforeCombatDamage:
		if !w.IncludeLaterCombats &&
			(turn.Phase == game.PhaseCombat && turn.CombatPhasesThisTurn > 1 ||
				turn.Phase != game.PhaseCombat && turn.CombatPhasesThisTurn > 0) {
			return false
		}
		switch turn.Phase {
		case game.PhaseCombat:
			return turn.Step != game.StepEndOfCombat || turnHasQueuedCombatPhase(g)
		case game.PhaseBeginning:
			return turn.CombatPhasesThisTurn == 0 || turnHasQueuedCombatPhase(g)
		case game.PhasePrecombatMain:
			return true
		default:
			return turnHasUnreachedRegularCombat(turn) || turnHasQueuedCombatPhase(g)
		}
	case game.TurnAfterCombat:
		// CR 506.8d uses the first combat, not the last scheduled one.
		return turn.CombatPhasesThisTurn > 1 ||
			turn.CombatPhasesThisTurn == 1 && turn.Phase != game.PhaseCombat
	case game.TurnAfterUpkeep:
		// CR 503.2 uses the first upkeep, including when an extra beginning
		// phase sends the turn back to untap and upkeep.
		return turn.UpkeepStepsThisTurn > 1 ||
			turn.UpkeepStepsThisTurn == 1 && turn.Step != game.StepUpkeep
	default:
		return true
	}
}

// turnBeforeAttackersDeclared also backs the legacy activated timing enum.
// The typed window separately limits an unqualified "before attackers" to the
// first combat (CR 506.8d,g).
func turnBeforeAttackersDeclared(turn game.TurnState) bool {
	w := game.TurnWindow{Relative: game.TurnBeforeAttackers}
	return w.MatchesPosition(turn.Phase, turn.Step) &&
		(turn.Phase != game.PhasePostcombatMain || turnHasUnreachedRegularCombat(turn))
}

func turnHasUnreachedRegularCombat(turn game.TurnState) bool {
	return turn.MainPhaseContinuation.Exists && turn.MainPhaseContinuation.Val <= game.PhaseCombat
}

func turnHasQueuedCombatPhase(g *game.Game) bool {
	return slices.Contains(g.Turn.ExtraPhases, game.PhaseCombat)
}
