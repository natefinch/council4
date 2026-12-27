package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

var Firestorm = cardset.Entry{
	OracleID: "157813c8-af83-41b5-9ffb-4abd167c1bfc",
	Name:     "Firestorm",
	New:      newFirestorm,
	Verification: "mtg/rules/firestorm_test.go: " +
		"TestFirestormDiscardsXAndDamagesEachOfXTargets; " +
		"printing e674aa8a-668a-4345-95ee-73a0b87bbcb1",
}

func newFirestorm() *game.CardDef {
	const text = "As an additional cost to cast this spell, discard X cards.\nFirestorm deals X damage to each of X targets."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Firestorm",
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			AdditionalCosts: []cost.Additional{{
				Kind:        cost.AdditionalDiscard,
				Text:        "discard X cards",
				AmountFromX: true,
				Source:      zone.Hand,
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Targets: []game.TargetSpec{{
					MinTargets:   0,
					MaxTargets:   1,
					CountEqualsX: true,
					Constraint:   "any target",
					Allow:        game.TargetAllowPermanent | game.TargetAllowPlayer,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
					}),
				}},
				Sequence: []game.Instruction{{Primitive: game.Damage{
					Amount:     game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
					Recipient:  game.AnyTargetDamageRecipient(0),
					EachTarget: true,
				}}},
			}.Ability()),
		},
	}
}
