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

const sheerDropOracleID = "7c42123d-c8e2-4571-b07d-f782e9ad1f8b"

const sheerDropText = "Destroy target tapped creature.\nAwaken 3—{5}{W} (If you cast this spell for {5}{W}, also put three +1/+1 counters on target land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"

const sheerDropAwakenCost cost.AlternativeIndex = 1

var sheerDropProgram = game.ProgramReference{
	ID:      sheerDropOracleID + "/spell/0",
	Version: "1",
}

var SheerDrop = cardset.Entry{
	OracleID: sheerDropOracleID,
	Name:     "Sheer Drop",
	New:      newSheerDrop,
	Programs: []cardprogram.Program{{
		Reference: sheerDropProgram,
		Resolve:   resolveSheerDrop,
	}},
	Verification: "mtg/rules/sheer_drop_test.go: " +
		"TestSheerDropScenario/awaken_destroys_tapped_creature_and_animates_land",
}

func newSheerDrop() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Sheer Drop",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Sorcery},
			OracleText: sheerDropText,
			AlternativeCosts: []cost.Alternative{{
				Label:    "Awaken",
				ManaCost: opt.Val(cost.Mana{cost.O(5), cost.W}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    sheerDropText,
				Program: sheerDropProgram,
				Targets: []game.TargetSpec{
					{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target tapped creature",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							Tapped:        game.TriTrue,
						}),
					},
					{
						MinTargets:      1,
						MaxTargets:      1,
						Constraint:      "target land you control",
						Allow:           game.TargetAllowPermanent,
						AlternativeCost: sheerDropAwakenCost,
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

func resolveSheerDrop(ctx cardprogram.Context) error {
	if _, err := ctx.Execute(game.Destroy{
		Object: game.TargetPermanentReference(0),
	}); err != nil {
		return err
	}
	if ctx.View().Source().AlternativeCost != sheerDropAwakenCost {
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
