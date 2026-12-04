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

const pegasusStampedeOracleID = "16b4a48a-fec2-433c-948d-e0b16c961172"

const pegasusStampedeOracleText = "Buyback—Sacrifice a land. (You may sacrifice a land in addition to any other costs as you cast this spell. If you do, put this card into your hand as it resolves.)\nCreate a 1/1 white Pegasus creature token with flying."

var pegasusStampedeProgram = game.ProgramReference{
	ID:      pegasusStampedeOracleID + "/spell/0",
	Version: "1",
}

var PegasusStampede = cardset.Entry{
	OracleID: pegasusStampedeOracleID,
	Name:     "Pegasus Stampede",
	New:      newPegasusStampede,
	Programs: []cardprogram.Program{{
		Reference: pegasusStampedeProgram,
		Resolve:   resolvePegasusStampede,
	}},
	Verification: "mtg/rules/pegasus_stampede_test.go: TestPegasusStampedeBuybackSacrificeScenario",
}

func newPegasusStampede() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Pegasus Stampede",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.White},
			OracleText: pegasusStampedeOracleText,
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
				Text:    "Create a 1/1 white Pegasus creature token with flying.",
				Program: pegasusStampedeProgram,
			}.Ability()),
		},
	}
}

func resolvePegasusStampede(ctx cardprogram.Context) error {
	_, err := ctx.CreateTokens(
		pegasusStampedeToken(),
		cardprogram.TokenRecipient{Player: ctx.View().Source().Controller, Count: 1},
	)
	return err
}

func pegasusStampedeToken() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      "Pegasus Token",
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Pegasus},
		Colors:    []color.Color{color.White},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
		StaticAbilities: []game.StaticAbility{{
			Text:             "Flying",
			KeywordAbilities: game.SimpleKeywords(game.Flying),
		}},
	}}
}
