package game

import "github.com/natefinch/council4/opt"

// TurnWindow narrows a condition to a phase, step, relative window, or their
// intersection. It never grants priority or permission to act.
type TurnWindow struct {
	Phase    opt.V[Phase]
	Step     opt.V[Step]
	Relative TurnWindowRelative
	// IncludeLaterCombats preserves the existing before-combat-damage
	// restriction on Berserk and Blood Frenzy, which can reopen for an
	// upcoming extra combat. Without it a bare "before" uses the first combat.
	IncludeLaterCombats bool
}

type TurnWindowRelative uint8

const (
	TurnWindowExact TurnWindowRelative = iota
	TurnBeforeAttackers
	TurnBeforeBlockersInCombat
	TurnAfterBlockersInCombat
	TurnBeforeCombatDamage
	TurnAfterCombat
	TurnAfterUpkeep
)

// MatchesPosition is the positional half of the predicate. The Engine also
// checks turn history and pending phases where a position alone is ambiguous.
func (w TurnWindow) MatchesPosition(phase Phase, step Step) bool {
	if w.Phase.Exists && w.Phase.Val != phase || w.Step.Exists && w.Step.Val != step {
		return false
	}
	switch w.Relative {
	case TurnWindowExact:
		return w.Phase.Exists || w.Step.Exists
	case TurnBeforeAttackers:
		return phase == PhaseBeginning || phase == PhasePrecombatMain || phase == PhasePostcombatMain ||
			phase == PhaseCombat && step == StepBeginningOfCombat
	case TurnBeforeBlockersInCombat:
		return phase == PhaseCombat && (step == StepBeginningOfCombat || step == StepDeclareAttackers)
	case TurnAfterBlockersInCombat:
		return phase == PhaseCombat && step >= StepDeclareBlockers && step <= StepEndOfCombat
	case TurnBeforeCombatDamage:
		return phase == PhaseBeginning || phase == PhasePrecombatMain || phase == PhasePostcombatMain ||
			phase == PhaseCombat && (step >= StepBeginningOfCombat && step <= StepDeclareBlockers ||
				step == StepEndOfCombat && w.IncludeLaterCombats)
	case TurnAfterCombat, TurnAfterUpkeep:
		// An earlier combat or upkeep can already be over even at the same
		// position in a later combat or added beginning phase.
		return true
	default:
		return false
	}
}

// Valid rejects unknown steps, synthetic main phase marks, and intersections
// that cannot match a turn position. Main phases are selected by Phase.
func (w TurnWindow) Valid() bool {
	if w.IncludeLaterCombats && w.Relative != TurnBeforeCombatDamage ||
		w.Step.Exists && (w.Step.Val < StepUntap || w.Step.Val > StepCleanup) {
		return false
	}
	for _, p := range [...]struct {
		phase       Phase
		first, last Step
	}{
		{PhaseBeginning, StepUntap, StepDraw},
		{PhasePrecombatMain, StepNone, StepNone},
		{PhaseCombat, StepBeginningOfCombat, StepEndOfCombat},
		{PhasePostcombatMain, StepNone, StepNone},
		{PhaseEnding, StepEnd, StepCleanup},
	} {
		for step := p.first; step <= p.last; step++ {
			if w.MatchesPosition(p.phase, step) {
				return true
			}
		}
	}
	return false
}
