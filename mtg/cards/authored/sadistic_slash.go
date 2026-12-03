package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var SadisticSlash = cardset.Entry{
	OracleID: "0e471b6d-4ba4-46aa-a802-81e401cbfa56",
	Name:     "Sadistic Slash",
	New:      newSadisticSlash,
	Verification: "mtg/rules/sadistic_slash_test.go: TestSadisticSlashMayhemCastFromGraveyard; " +
		"printing c4bb1185-2ba1-42e8-908d-a249b70dcef9; CR 2026-11-06 400.7, 701.9a, " +
		"702.187a-c, 118.9-118.9d, 601.2b/c/f-h, 608.2b, 611.2a, 613.4c",
}

func newSadisticSlash() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Sadistic Slash",
			OracleText: "Target creature gets -5/-5 until end of turn.\nMayhem {1}{B} (You may cast this card from your graveyard for {1}{B} if you discarded it this turn.)",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			AlternativeCosts: []cost.Alternative{
				cost.MayhemAlternative(cost.Mana{cost.O(1), cost.B}),
			},
			SpellAbility: opt.Val(game.Mode{
				Text: "Target creature gets -5/-5 until end of turn.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{{Primitive: game.ApplyContinuous{
					Object: opt.Val(game.TargetPermanentReference(0)),
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:          game.LayerPowerToughnessModify,
						PowerDelta:     -5,
						ToughnessDelta: -5,
					}},
					Duration: game.DurationUntilEndOfTurn,
				}}},
			}.Ability()),
		},
	}
}
