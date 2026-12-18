package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	blackWaltzNo3OracleID = "9c84c681-40c1-4ff3-86e6-48b4ab7491e5"
	blackWaltzNo3Keywords = "Flying, deathtouch"
	blackWaltzNo3Trigger  = "Whenever you cast a noncreature spell, Black Waltz No. 3 deals 2 damage to each opponent."
	blackWaltzNo3Text     = blackWaltzNo3Keywords + "\n" + blackWaltzNo3Trigger
)

var BlackWaltzNo3 = cardset.Entry{
	OracleID: blackWaltzNo3OracleID,
	Name:     "Black Waltz No. 3",
	New:      newBlackWaltzNo3,
	Verification: "mtg/rules/black_waltz_no_3_test.go: " +
		"TestBlackWaltzNo3OwnText/BlackWaltzNo3",
}

func newBlackWaltzNo3() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Red),
		CardFace: game.CardFace{
			Name:       "Black Waltz No. 3",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B, cost.R}),
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Wizard},
			Colors:     []color.Color{color.Black, color.Red},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: blackWaltzNo3Text,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.DeathtouchStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: blackWaltzNo3Trigger,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:            game.EventSpellCast,
						Player:           game.TriggerPlayerYou,
						ExcludeCardTypes: []types.Card{types.Creature},
					},
				},
				Content: game.Mode{
					Text: blackWaltzNo3Trigger,
					Sequence: []game.Instruction{{
						Primitive: game.Damage{
							Amount:    game.Fixed(2),
							Recipient: game.PlayerGroupDamageRecipient(game.OpponentsReference()),
						},
					}},
				}.Ability(),
			}},
		},
	}
}
