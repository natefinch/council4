package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var ArmsOfHadar = cardset.Entry{
	OracleID: "c15e5cb8-b94c-4157-9327-410e66606b82",
	Name:     "Arms of Hadar",
	New:      newArmsOfHadar,
	Verification: "mtg/rules/arms_of_hadar_test.go: " +
		"TestArmsOfHadarTargetedPlayerCreaturesAreReducedUntilEndOfTurn/Arms_of_Hadar; " +
		"printing db1fd431-8f6d-4ca5-bc0c-53881c500da1; CR 2026-11-06 " +
		"115.1a, 115.2, 601.2c/f/h, 608.2b, 611.2a/c, 613.4c",
}

func newArmsOfHadar() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Arms of Hadar",
			OracleText: "Creatures target player controls get -2/-2 until end of turn.",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target player",
					Allow:      game.TargetAllowPlayer,
				}},
				Sequence: []game.Instruction{{
					Primitive: game.ApplyContinuous{
						ContinuousEffects: []game.ContinuousEffect{{
							Layer: game.LayerPowerToughnessModify,
							Group: game.PlayerControlledGroup(
								game.TargetPlayerReference(0),
								game.Selection{RequiredTypes: []types.Card{types.Creature}},
							),
							PowerDelta:     -2,
							ToughnessDelta: -2,
						}},
						Duration: game.DurationUntilEndOfTurn,
					},
				}},
			}.Ability()),
		},
	}
}
