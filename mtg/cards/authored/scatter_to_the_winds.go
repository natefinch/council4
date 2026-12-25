package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const scatterToTheWindsOracleID = "13d600e6-86b4-4813-8f34-75f23717f433"

const scatterToTheWindsText = "Counter target spell.\nAwaken 3—{4}{U}{U} (If you cast this spell for {4}{U}{U}, also put three +1/+1 counters on target land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"

const scatterToTheWindsAwakenCost cost.AlternativeIndex = 1

var scatterToTheWindsProgram = game.ProgramReference{
	ID:      scatterToTheWindsOracleID + "/spell/0",
	Version: "1",
}

var ScatterToTheWinds = cardset.Entry{
	OracleID: scatterToTheWindsOracleID,
	Name:     "Scatter to the Winds",
	New:      newScatterToTheWinds,
	Programs: []cardprogram.Program{{
		Reference: scatterToTheWindsProgram,
		Resolve:   resolveScatterToTheWinds,
	}},
	Verification: "mtg/rules/scatter_to_the_winds_test.go: " +
		"TestScatterToTheWindsScenario/awaken_counters_target_spell_and_animated_land",
}

func newScatterToTheWinds() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Scatter to the Winds",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U, cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Instant},
			OracleText: scatterToTheWindsText,
			AlternativeCosts: []cost.Alternative{{
				Label:    "Awaken",
				ManaCost: opt.Val(cost.Mana{cost.O(4), cost.U, cost.U}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    scatterToTheWindsText,
				Program: scatterToTheWindsProgram,
				Targets: []game.TargetSpec{
					{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target spell",
						Allow:      game.TargetAllowStackObject,
						Predicate: game.TargetPredicate{
							StackObjectKinds: []game.StackObjectKind{game.StackSpell},
						},
					},
					{
						MinTargets:      1,
						MaxTargets:      1,
						Constraint:      "target land you control",
						Allow:           game.TargetAllowPermanent,
						AlternativeCost: scatterToTheWindsAwakenCost,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Land},
							Controller:    game.ControllerYou,
						}),
					},
				},
			}.Ability()),
		},
	}
}

func resolveScatterToTheWinds(ctx cardprogram.Context) error {
	if _, err := ctx.Execute(game.CounterObject{
		Object: game.TargetStackObjectReference(0),
	}); err != nil {
		return err
	}
	if ctx.View().Source().AlternativeCost != scatterToTheWindsAwakenCost {
		return nil
	}
	if _, err := ctx.Execute(game.AddCounter{
		Object:      game.TargetPermanentReference(1),
		Amount:      game.Fixed(3),
		CounterKind: counter.PlusOnePlusOne,
	}); err != nil {
		return err
	}
	_, err := ctx.Execute(game.ApplyContinuous{
		Object: opt.Val(game.TargetPermanentReference(1)),
		ContinuousEffects: []game.ContinuousEffect{
			{
				Layer:          game.LayerType,
				AddTypes:       []types.Card{types.Creature},
				RemoveSubtypes: types.SubtypesForType(types.Creature),
				AddSubtypes:    []types.Sub{types.Elemental},
			},
			{Layer: game.LayerAbility, AddKeywords: []game.Keyword{game.Haste}},
			{
				Layer:        game.LayerPowerToughnessSet,
				SetPower:     opt.Val(game.PT{Value: 0}),
				SetToughness: opt.Val(game.PT{Value: 0}),
			},
		},
		Duration: game.DurationPermanent,
	})
	return err
}
