package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const ghituFireOracleID = "c15ae9d8-b423-4628-ad88-3f44515e0c77"
const ghituFireOracleText = "You may cast this spell as though it had flash if you pay {2} more to cast it. (You may cast it any time you could cast an instant.)\nGhitu Fire deals X damage to any target."

var GhituFire = cardset.Entry{
	OracleID: ghituFireOracleID,
	Name:     "Ghitu Fire",
	New:      newGhituFire,
	Verification: "mtg/rules/ghitu_fire_test.go: " +
		"TestGhituFireSurchargeAndDamage/Ghitu_Fire",
}

func newGhituFire() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:           "Ghitu Fire",
			ManaCost:       opt.Val(cost.Mana{cost.X, cost.R}),
			Colors:         []color.Color{color.Red},
			Types:          []types.Card{types.Sorcery},
			FlashSurcharge: 2,
			OracleText:     ghituFireOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: "Ghitu Fire deals X damage to any target.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "any target",
					Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Damage{
						Recipient: game.AnyTargetDamageRecipient(0),
						Amount:    game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
					},
				}},
			}.Ability()),
		},
	}
}
