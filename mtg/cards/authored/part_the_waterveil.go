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

const (
	partTheWaterveilOracleID = "54dd35ee-6f89-460d-9370-72bc3fa6840a"
	partTheWaterveilText     = "Take an extra turn after this one. Exile Part the Waterveil.\n" +
		"Awaken 6—{6}{U}{U}{U} (If you cast this spell for {6}{U}{U}{U}, also put six +1/+1 counters on target land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"
	partTheWaterveilAwakenCost cost.AlternativeIndex = 1
)

var partTheWaterveilProgram = game.ProgramReference{
	ID:      partTheWaterveilOracleID + "/spell/0",
	Version: "1",
}

var PartTheWaterveil = cardset.Entry{
	OracleID: partTheWaterveilOracleID,
	Name:     "Part the Waterveil",
	New:      newPartTheWaterveil,
	Programs: []cardprogram.Program{{
		Reference: partTheWaterveilProgram,
		Resolve:   resolvePartTheWaterveil,
	}},
	Verification: "mtg/rules/part_the_waterveil_test.go: " +
		"TestPartTheWaterveilAwaken/Part_the_Waterveil_Awaken; " +
		"mtg/rules/part_the_waterveil_test.go: " +
		"TestPartTheWaterveilBaseCost/Part_the_Waterveil_Base_Cost",
}

func newPartTheWaterveil() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Part the Waterveil",
			OracleText: partTheWaterveilText,
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.U, cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Sorcery},
			AlternativeCosts: []cost.Alternative{{
				Label:    "Awaken",
				ManaCost: opt.Val(cost.Mana{cost.O(6), cost.U, cost.U, cost.U}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    partTheWaterveilText,
				Program: partTheWaterveilProgram,
				Targets: []game.TargetSpec{{
					MinTargets:      1,
					MaxTargets:      1,
					Constraint:      "target land you control",
					Allow:           game.TargetAllowPermanent,
					AlternativeCost: partTheWaterveilAwakenCost,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Land},
						Controller:    game.ControllerYou,
					}),
				}},
			}.Ability()),
		},
	}
}

func resolvePartTheWaterveil(ctx cardprogram.Context) error {
	awakenPaid := ctx.View().Source().AlternativeCost == partTheWaterveilAwakenCost
	if err := resolveExtraTurnSpell(ctx, true); err != nil {
		return err
	}
	if !awakenPaid {
		return nil
	}
	if _, err := ctx.Execute(game.AddCounter{
		Object:      game.TargetPermanentReference(0),
		Amount:      game.Fixed(6),
		CounterKind: counter.PlusOnePlusOne,
	}); err != nil {
		return err
	}
	_, err := ctx.Execute(game.ApplyContinuous{
		Object: opt.Val(game.TargetPermanentReference(0)),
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
