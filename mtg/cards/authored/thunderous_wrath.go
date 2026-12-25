package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const thunderousWrathOracleID = "78260893-c443-44c8-ab45-ce86ef347d98"
const thunderousWrathOracleText = "Thunderous Wrath deals 5 damage to any target.\nMiracle {R} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)"

var ThunderousWrath = cardset.Entry{
	OracleID: thunderousWrathOracleID,
	Name:     "Thunderous Wrath",
	New:      newThunderousWrath,
	Verification: "mtg/rules/thunderous_wrath_test.go: " +
		"TestThunderousWrathScenario/Thunderous_Wrath",
}

func newThunderousWrath() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:        "Thunderous Wrath",
			OracleText:  thunderousWrathOracleText,
			ManaCost:    opt.Val(cost.Mana{cost.O(4), cost.R, cost.R}),
			Types:       []types.Card{types.Instant},
			Colors:      []color.Color{color.Red},
			MiracleCost: opt.Val(cost.Mana{cost.R}),
			SpellAbility: opt.Val(game.Mode{
				Text: "Thunderous Wrath deals 5 damage to any target.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "any target",
					Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
					}),
				}},
				Sequence: []game.Instruction{{Primitive: game.Damage{
					Amount:    game.Fixed(5),
					Recipient: game.AnyTargetDamageRecipient(0),
				}}},
			}.Ability()),
		},
	}
}
