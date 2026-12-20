package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const routOracleID = "d69aa624-23d1-406a-b7e0-9140a6f57929"
const routOracleText = "You may cast this spell as though it had flash if you pay {2} more to cast it. (You may cast it any time you could cast an instant.)\nDestroy all creatures. They can't be regenerated."

var Rout = cardset.Entry{
	OracleID: routOracleID,
	Name:     "Rout",
	New:      newRout,
	Verification: "mtg/rules/rout_test.go: " +
		"TestRoutSurchargeDestroysAllCreatures/Rout",
}

func newRout() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:           "Rout",
			ManaCost:       opt.Val(cost.Mana{cost.O(3), cost.W, cost.W}),
			Colors:         []color.Color{color.White},
			Types:          []types.Card{types.Sorcery},
			FlashSurcharge: 2,
			OracleText:     routOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: "Destroy all creatures. They can't be regenerated.",
				Sequence: []game.Instruction{{
					Primitive: game.Destroy{
						Group: game.BattlefieldGroup(game.Selection{
							RequiredTypesAny: []types.Card{types.Creature},
						}),
						PreventRegeneration: true,
					},
				}},
			}.Ability()),
		},
	}
}
