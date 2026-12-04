package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const reapingTheRewardsOracleID = "b4177445-46d8-4427-a345-d786c820c3af"

const reapingTheRewardsOracleText = "Buyback—Sacrifice a land. (You may sacrifice a land in addition to any other costs as you cast this spell. If you do, put this card into your hand as it resolves.)\nYou gain 2 life."

var reapingTheRewardsProgram = game.ProgramReference{
	ID:      reapingTheRewardsOracleID + "/spell/0",
	Version: "1",
}

var ReapingTheRewards = cardset.Entry{
	OracleID: reapingTheRewardsOracleID,
	Name:     "Reaping the Rewards",
	New:      newReapingTheRewards,
	Programs: []cardprogram.Program{{
		Reference: reapingTheRewardsProgram,
		Resolve:   resolveReapingTheRewards,
	}},
	Verification: "mtg/rules/reaping_the_rewards_test.go: TestReapingTheRewardsBuybackSacrificeScenario",
}

func newReapingTheRewards() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Reaping the Rewards",
			OracleText: reapingTheRewardsOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			StaticAbilities: []game.StaticAbility{{
				Text:           "Buyback—Sacrifice a land.",
				ZoneOfFunction: zone.Stack,
				KeywordAbilities: []game.KeywordAbility{game.BuybackKeyword{
					AdditionalCosts: []cost.Additional{{
						Kind:               cost.AdditionalSacrifice,
						Text:               "Sacrifice a land",
						Amount:             1,
						MatchPermanentType: true,
						PermanentType:      types.Land,
					}},
				}},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    "You gain 2 life.",
				Program: reapingTheRewardsProgram,
			}.Ability()),
		},
	}
}

func resolveReapingTheRewards(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.GainLife{
		Amount: game.Fixed(2),
		Player: game.ControllerReference(),
	})
	return err
}
