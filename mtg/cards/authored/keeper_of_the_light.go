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

const keeperOfTheLightOracleText = "{W}, {T}: Choose target opponent who has more life than you do as you activate this ability. You gain 3 life."

var KeeperOfTheLight = cardset.Entry{
	OracleID: "62d1300f-2b76-42b9-8e6c-f920712cd547",
	Name:     "Keeper of the Light",
	Verification: "mtg/rules/keeper_of_the_light_test.go: TestKeeperOfTheLightPaysAndGainsLifeFromHigherLifeOpponent; " +
		"printing 06eda847-c599-4163-b48b-aa76b153ed86; two WotC rulings dated 2009-10-01; " +
		"CR 2026-11-06 115.1c, 601.2f-h, 602.2b, 608.2b, 119.3, 302.6",
	New: newKeeperOfTheLight,
}

func newKeeperOfTheLight() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Keeper of the Light",
			ManaCost:   opt.Val(cost.Mana{cost.W, cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Wizard},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: keeperOfTheLightOracleText,
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            keeperOfTheLightOracleText,
				ManaCost:        opt.Val(cost.Mana{cost.W}),
				AdditionalCosts: cost.Tap,
				ZoneOfFunction:  zone.Battlefield,
				Content: game.Mode{
					Targets: []game.TargetSpec{{
						MinTargets:                           1,
						MaxTargets:                           1,
						Constraint:                           "target opponent",
						Allow:                                game.TargetAllowPlayer,
						Selection:                            opt.Val(game.Selection{Player: game.PlayerOpponent}),
						MoreLifeThanControllerAtAnnouncement: true,
					}},
					Sequence: []game.Instruction{{
						Primitive: game.GainLife{
							Amount: game.Fixed(3),
							Player: game.ControllerReference(),
						},
					}},
				}.Ability(),
			}},
		},
	}
}
