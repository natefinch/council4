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

const lethalStingOracleID = "464749e1-9df2-47d0-8fcd-516f566022b5"

const lethalStingCostText = "Put a -1/-1 counter on a creature you control"

var LethalSting = cardset.Entry{
	OracleID: lethalStingOracleID,
	Name:     "Lethal Sting",
	Verification: "mtg/rules/lethal_sting_test.go: " +
		"TestLethalStingCostAndDestroyTarget",
	New: newLethalSting,
}

func newLethalSting() *game.CardDef {
	const oracleText = "As an additional cost to cast this spell, put a -1/-1 counter on a creature you control.\nDestroy target creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Lethal Sting",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: oracleText,
			AdditionalCosts: []cost.Additional{{
				Kind: cost.AdditionalPutCounterOnPermanent, Text: lethalStingCostText, Amount: 1,
				CounterKind: counter.MinusOneMinusOne, MatchPermanentType: true, PermanentType: types.Creature,
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: "Destroy target creature.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Destroy{Object: game.TargetPermanentReference(0)},
				}},
			}.Ability()),
		},
	}
}
