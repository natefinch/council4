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

const ruinousPathOracleID = "7b4aa101-3c8a-44b3-9d87-91a4fe4fbae4"

const ruinousPathText = "Destroy target creature or planeswalker.\nAwaken 4—{5}{B}{B} (If you cast this spell for {5}{B}{B}, also put four +1/+1 counters on target land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"

const ruinousPathAwakenCost cost.AlternativeIndex = 1

var ruinousPathProgram = game.ProgramReference{
	ID:      ruinousPathOracleID + "/spell/0",
	Version: "1",
}

var RuinousPath = cardset.Entry{
	OracleID: ruinousPathOracleID,
	Name:     "Ruinous Path",
	New:      newRuinousPath,
	Programs: []cardprogram.Program{{
		Reference: ruinousPathProgram,
		Resolve:   resolveRuinousPath,
	}},
	Verification: "mtg/rules/ruinous_path_test.go: " +
		"TestRuinousPathScenario/awaken_destroys_target_planeswalker",
}

func newRuinousPath() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Ruinous Path",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B, cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Sorcery},
			OracleText: ruinousPathText,
			AlternativeCosts: []cost.Alternative{{
				Label:    "Awaken",
				ManaCost: opt.Val(cost.Mana{cost.O(5), cost.B, cost.B}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    ruinousPathText,
				Program: ruinousPathProgram,
				Targets: []game.TargetSpec{
					{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature or planeswalker",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker},
						}),
					},
					{
						MinTargets:      1,
						MaxTargets:      1,
						Constraint:      "target land you control",
						Allow:           game.TargetAllowPermanent,
						AlternativeCost: ruinousPathAwakenCost,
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

func resolveRuinousPath(ctx cardprogram.Context) error {
	if _, err := ctx.Execute(game.Destroy{
		Object: game.TargetPermanentReference(0),
	}); err != nil {
		return err
	}
	if ctx.View().Source().AlternativeCost != ruinousPathAwakenCost {
		return nil
	}
	if _, err := ctx.Execute(game.AddCounter{
		Object:      game.TargetPermanentReference(1),
		Amount:      game.Fixed(4),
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
