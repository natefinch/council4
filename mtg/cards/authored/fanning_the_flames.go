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

const (
	fanningTheFlamesOracleID   = "1d5f0a1c-88e0-4603-97af-8ed47766812e"
	fanningTheFlamesOracleText = "Buyback {3} (You may pay an additional {3} as you cast this spell. If you do, put this card into your hand as it resolves.)\n" +
		"Fanning the Flames deals X damage to any target."
)

var FanningTheFlames = cardset.Entry{
	OracleID: fanningTheFlamesOracleID,
	Name:     "Fanning the Flames",
	New:      newFanningTheFlames,
	Verification: "mtg/rules/fanning_the_flames_test.go: " +
		"TestFanningTheFlamesBuybackXDamageScenario/Fanning_the_Flames",
}

func newFanningTheFlames() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Fanning the Flames",
			OracleText: fanningTheFlamesOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.R, cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			StaticAbilities: []game.StaticAbility{{
				Text:           "Buyback {3}",
				ZoneOfFunction: zone.Stack,
				KeywordAbilities: []game.KeywordAbility{
					game.BuybackKeyword{Cost: cost.Mana{cost.O(3)}},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: "Fanning the Flames deals X damage to any target.",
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
