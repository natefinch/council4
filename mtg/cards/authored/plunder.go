package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const plunderOracleID = "8a515f67-f868-494b-8bd7-de63fe14477b"

var Plunder = cardset.Entry{
	OracleID: plunderOracleID,
	Name:     "Plunder",
	New:      newPlunder,
	Verification: "mtg/rules/plunder_test.go: " +
		"TestPlunderDestroysTargetArtifactOrLand/Plunder; CR 2026-11-06 115.1a, 601.2c, 701.8a, 702.62a-d",
}

func newPlunder() *game.CardDef {
	const text = "Destroy target artifact or land.\n" +
		"Suspend 4—{1}{R} (Rather than cast this card from your hand, you may pay {1}{R} and exile it with four time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Plunder",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			OracleText: text,
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target artifact or land",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Artifact, types.Land},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Destroy{Object: game.TargetPermanentReference(0)},
				}},
			}.Ability()),
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{
					game.SuspendKeyword{
						Cost:         cost.Mana{cost.O(1), cost.R},
						TimeCounters: 4,
					},
				},
			}},
		},
	}
}
