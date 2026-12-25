package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const clutchOfCurrentsOracleID = "2c6658c3-8c0e-46c9-8127-bc5b77eb0dab"

const clutchOfCurrentsText = "Return target creature to its owner's hand.\nAwaken 3—{4}{U} (If you cast this spell for {4}{U}, also put three +1/+1 counters on target land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"

const clutchOfCurrentsAwakenCost cost.AlternativeIndex = 1

var clutchOfCurrentsProgram = game.ProgramReference{
	ID:      clutchOfCurrentsOracleID + "/spell/0",
	Version: "1",
}

var ClutchOfCurrents = cardset.Entry{
	OracleID: clutchOfCurrentsOracleID,
	Name:     "Clutch of Currents",
	New:      newClutchOfCurrents,
	Programs: []cardprogram.Program{{
		Reference: clutchOfCurrentsProgram,
		Resolve:   resolveClutchOfCurrents,
	}},
	Verification: "mtg/rules/clutch_of_currents_test.go: " +
		"TestClutchOfCurrentsScenario/awaken_returns_creature_to_its_owners_hand",
}

func newClutchOfCurrents() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Clutch of Currents",
			ManaCost:   opt.Val(cost.Mana{cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Sorcery},
			OracleText: clutchOfCurrentsText,
			AlternativeCosts: []cost.Alternative{{
				Label:    "Awaken",
				ManaCost: opt.Val(cost.Mana{cost.O(4), cost.U}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    clutchOfCurrentsText,
				Program: clutchOfCurrentsProgram,
				Targets: []game.TargetSpec{
					{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
						}),
					},
					{
						MinTargets:      1,
						MaxTargets:      1,
						Constraint:      "target land you control",
						Allow:           game.TargetAllowPermanent,
						AlternativeCost: clutchOfCurrentsAwakenCost,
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

func resolveClutchOfCurrents(ctx cardprogram.Context) error {
	if _, err := ctx.Execute(game.MovePermanent{
		Object:      game.TargetPermanentReference(0),
		Destination: zone.Hand,
	}); err != nil {
		return err
	}
	if ctx.View().Source().AlternativeCost != clutchOfCurrentsAwakenCost {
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
