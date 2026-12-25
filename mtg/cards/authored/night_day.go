package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// NightDay represents the split card Night // Day. The registry key is its
// front-face name, Night, as for the existing split-card definitions.
var NightDay = cardset.Entry{
	OracleID: "cb32ab3e-ef76-4afb-959f-f8cc2d18416e",
	Name:     "Night",
	New:      newNightDay,
	Verification: "mtg/rules/night_day_test.go: " +
		"TestNightDayCastsAndResolvesOnlyChosenHalf/Night; " +
		"mtg/rules/night_day_test.go: " +
		"TestNightDayCastsAndResolvesOnlyChosenHalf/Day; " +
		"printing eccff9be-a18d-4fad-b23a-7f66ae9dbfed; CR 2026-11-06 " +
		"115.1a/115.2, 601.2c/f/h, 608.2b, 611.2a/c, 613.4c, 709.3a-b, 709.4b-c",
}

func newNightDay() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.White),
		CardFace: game.CardFace{
			Name:       "Night",
			ManaCost:   opt.Val(cost.Mana{cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			OracleText: "Target creature gets -1/-1 until end of turn.",
			SpellAbility: opt.Val(game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.ModifyPT{
						Object:         game.TargetPermanentReference(0),
						PowerDelta:     game.Fixed(-1),
						ToughnessDelta: game.Fixed(-1),
						Duration:       game.DurationUntilEndOfTurn,
					},
				}},
			}.Ability()),
		},
		Layout: game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Day",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			OracleText: "Creatures target player controls get +1/+1 until end of turn.",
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
							PowerDelta:     1,
							ToughnessDelta: 1,
						}},
						Duration: game.DurationUntilEndOfTurn,
					},
				}},
			}.Ability()),
		}),
	}
}
