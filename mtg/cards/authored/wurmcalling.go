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

const wurmcallingOracleID = "8dd0f86d-6f9e-47e3-97dd-3a3fc075ea93"

const wurmcallingOracleText = "Buyback {2}{G} (You may pay an additional {2}{G} as you cast this spell. If you do, put this card into your hand as it resolves.)\n" +
	"Create an X/X green Wurm creature token."

var wurmcallingProgram = game.ProgramReference{
	ID: wurmcallingOracleID + "/spell/0", Version: "1",
}

var Wurmcalling = cardset.Entry{
	OracleID: wurmcallingOracleID,
	Name:     "Wurmcalling",
	New:      newWurmcalling,
	Programs: []cardprogram.Program{{Reference: wurmcallingProgram, Resolve: resolveWurmcalling}},
	Verification: "mtg/rules/wurmcalling_test.go: " +
		"TestWurmcallingBuybackXToken/X_equals_2_buyback_paid",
}

func newWurmcalling() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Wurmcalling",
			OracleText: wurmcallingOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.G}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			StaticAbilities: []game.StaticAbility{{
				Text:           "Buyback {2}{G}",
				ZoneOfFunction: zone.Stack,
				KeywordAbilities: []game.KeywordAbility{
					game.BuybackKeyword{Cost: cost.Mana{cost.O(2), cost.G}},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    "Create an X/X green Wurm creature token.",
				Program: wurmcallingProgram,
			}.Ability()),
		},
	}
}

func resolveWurmcalling(ctx cardprogram.Context) error {
	source := ctx.View().Source()
	_, err := ctx.CreateTokens(wurmcallingToken(source.X), cardprogram.TokenRecipient{
		Player: source.Controller,
		Count:  1,
	})
	return err
}

func wurmcallingToken(size int) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      "Wurm Token",
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Wurm},
		Colors:    []color.Color{color.Green},
		Power:     opt.Val(game.PT{Value: size}),
		Toughness: opt.Val(game.PT{Value: size}),
	}}
}
