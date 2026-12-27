package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const targetedCounterDoublingText = "Put a +1/+1 counter on target creature you control, then double the number of +1/+1 counters on that creature."

var GrowthCurve = cardset.Entry{
	OracleID: "1efd6082-15a8-4322-892d-02d01e381e2a",
	Name:     "Growth Curve",
	New:      newGrowthCurve,
	Verification: "mtg/rules/counter_doubling_spells_test.go: " +
		"TestGrowthCurveScenario",
}

var InvigoratingSurge = cardset.Entry{
	OracleID: "5daac63a-1534-4194-8cb7-506508e364f4",
	Name:     "Invigorating Surge",
	New:      newInvigoratingSurge,
	Verification: "mtg/rules/counter_doubling_spells_test.go: " +
		"TestInvigoratingSurgeScenario",
}

func newGrowthCurve() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Blue),
		CardFace: game.CardFace{
			Name:         "Growth Curve",
			OracleText:   targetedCounterDoublingText,
			ManaCost:     opt.Val(cost.Mana{cost.G, cost.U}),
			Types:        []types.Card{types.Sorcery},
			Colors:       []color.Color{color.Green, color.Blue},
			SpellAbility: opt.Val(targetedCounterDoublingMode().Ability()),
		},
	}
}

func newInvigoratingSurge() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:         "Invigorating Surge",
			OracleText:   targetedCounterDoublingText,
			ManaCost:     opt.Val(cost.Mana{cost.O(2), cost.G}),
			Types:        []types.Card{types.Instant},
			Colors:       []color.Color{color.Green},
			SpellAbility: opt.Val(targetedCounterDoublingMode().Ability()),
		},
	}
}

func targetedCounterDoublingMode() game.Mode {
	target := game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "target creature you control",
		Allow:      game.TargetAllowPermanent,
		Selection: opt.Val(game.Selection{
			RequiredTypes: []types.Card{types.Creature},
			Controller:    game.ControllerYou,
		}),
	}
	targetRef := game.TargetPermanentReference(0)
	return game.Mode{
		Text:    targetedCounterDoublingText,
		Targets: []game.TargetSpec{target},
		Sequence: []game.Instruction{
			{Primitive: game.AddCounter{
				Object: targetRef, CounterKind: counter.PlusOnePlusOne, Amount: game.Fixed(1),
			}},
			{Primitive: game.AddCounter{
				Object:      targetRef,
				CounterKind: counter.PlusOnePlusOne,
				Amount: game.Dynamic(game.DynamicAmount{
					Kind:        game.DynamicAmountObjectCounters,
					Object:      targetRef,
					CounterKind: counter.PlusOnePlusOne,
				}),
			}},
		},
	}
}
