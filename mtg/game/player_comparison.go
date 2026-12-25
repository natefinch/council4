package game

import "errors"

// PlayerMeasure is a public quantity that can be ranked across players.
type PlayerMeasure uint8

const (
	PlayerLife PlayerMeasure = iota + 1
	PlayerHandSize
	PlayerLandCount
	PlayerCreatureCount
)

type PlayerComparisonScope uint8

const (
	CompareAllPlayers PlayerComparisonScope = iota
	CompareOpponents
)

type PlayerExtremum uint8

const (
	PlayerMaximum PlayerExtremum = iota
	PlayerMinimum
)

// PlayerComparison ranks the indicated living players. A leader is anyone
// attaining the extremum, including ties; each use specifies how to handle a
// tied result. Opponents are relative to the ability or effect's controller.
type PlayerComparison struct {
	Measure  PlayerMeasure
	Scope    PlayerComparisonScope
	Extremum PlayerExtremum
}

func (c PlayerComparison) Validate() error {
	if c.Measure < PlayerLife || c.Measure > PlayerCreatureCount {
		return errors.New("unknown player comparison measure")
	}
	if c.Scope > CompareOpponents {
		return errors.New("unknown player comparison scope")
	}
	if c.Extremum > PlayerMinimum {
		return errors.New("unknown player comparison extremum")
	}
	return nil
}

type PlayerComparisonRelation uint8

const (
	// UniquePlayerLeader asks whether exactly one participant leads.
	UniquePlayerLeader PlayerComparisonRelation = iota + 1
	// ControllerAmongLeaders includes ties.
	ControllerAmongLeaders
	// OpponentOutranksController compares strictly against the opponents'
	// extremum: an opponent has more with PlayerMaximum, or less with
	// PlayerMinimum ("you have more than an opponent").
	OpponentOutranksController
)

// PlayerComparisonCondition is evaluated in the context of the ability's
// controller, at the same times as the containing Condition.
type PlayerComparisonCondition struct {
	Comparison PlayerComparison
	Relation   PlayerComparisonRelation
}

func (c PlayerComparisonCondition) Validate() error {
	if err := c.Comparison.Validate(); err != nil {
		return err
	}
	switch c.Relation {
	case UniquePlayerLeader:
	case ControllerAmongLeaders:
		if c.Comparison.Scope != CompareAllPlayers {
			return errors.New("controller membership requires comparing all players")
		}
	case OpponentOutranksController:
		if c.Comparison.Scope != CompareOpponents {
			return errors.New("opponent comparison requires comparing opponents")
		}
	default:
		return errors.New("unknown player comparison relation")
	}
	return nil
}

type AttackComparisonSubject uint8

const (
	// AttackedPlayerComparison requires an attack on the player directly, not
	// on a planeswalker or battle.
	AttackedPlayerComparison AttackComparisonSubject = iota + 1
	AttackAbilityControllerComparison
)

// AttackPlayerComparison requires the indicated player to be among the leaders
// when the attacker is declared. It is not an intervening-if condition.
type AttackPlayerComparison struct {
	Comparison PlayerComparison
	Subject    AttackComparisonSubject
}

func (c AttackPlayerComparison) valid() bool {
	return c.Comparison.Validate() == nil &&
		(c.Subject == AttackedPlayerComparison || c.Subject == AttackAbilityControllerComparison && c.Comparison.Scope == CompareAllPlayers)
}

// UniqueLeaderReference reads the comparison at use time and resolves to no
// player if the result is tied or empty. It never prompts or targets.
func UniqueLeaderReference(comparison PlayerComparison) PlayerReference {
	return PlayerReference{kind: PlayerReferenceUniqueLeader, comparison: comparison}
}

func (r PlayerReference) LeaderComparison() (PlayerComparison, bool) {
	return r.comparison, r.kind == PlayerReferenceUniqueLeader
}

// LifeExtremumAmount reads the highest or lowest life total among living
// players. Ties do not affect the numerical result.
func LifeExtremumAmount(extremum PlayerExtremum) Quantity {
	return Dynamic(DynamicAmount{Kind: DynamicAmountLifeExtremum, LifeExtremum: extremum})
}

// SetAllLifeTotals sets each living player's life total in one simultaneous
// event batch, subject to life-change restrictions and replacement effects
// (CR 119.5).
type SetAllLifeTotals struct {
	Total Quantity
}

func (SetAllLifeTotals) Kind() PrimitiveKind              { return PrimitiveSetAllLifeTotals }
func (SetAllLifeTotals) isPrimitive()                     {}
func (p SetAllLifeTotals) instructionRefs() primitiveRefs { return quantityRefs(p.Total) }

func (p SetAllLifeTotals) validatePrimitive(targets []TargetSpec, checkTargets bool) error {
	return validateQuantity(p.Total, targets, checkTargets)
}

func (p SetAllLifeTotals) validateCapturedTargetControllerReferences(targets []TargetSpec, checkTargets bool) error {
	return validateCapturedTargetControllerQuantity(p.Total, targets, checkTargets)
}
