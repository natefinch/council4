package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const gelatinousGenesisOracleID = "291e4b91-17c7-4b7b-8057-f0d361424016"
const gelatinousGenesisOracleText = "Create X X/X green Ooze creature tokens."

var gelatinousGenesisProgram = game.ProgramReference{
	ID: gelatinousGenesisOracleID + "/spell/0", Version: "1",
}

var GelatinousGenesis = cardset.Entry{
	OracleID: gelatinousGenesisOracleID,
	Name:     "Gelatinous Genesis",
	New:      newGelatinousGenesis,
	Programs: []cardprogram.Program{{
		Reference: gelatinousGenesisProgram,
		Resolve:   resolveGelatinousGenesis,
	}},
	Verification: "mtg/rules/gelatinous_genesis_test.go: " +
		"TestGelatinousGenesisXCreatesMatchingOozeTokens/X_equals_2",
}

func newGelatinousGenesis() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Gelatinous Genesis",
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.X, cost.G}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			OracleText: gelatinousGenesisOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text:    gelatinousGenesisOracleText,
				Program: gelatinousGenesisProgram,
			}.Ability()),
		},
	}
}

func resolveGelatinousGenesis(ctx cardprogram.Context) error {
	source := ctx.View().Source()
	_, err := ctx.CreateTokens(gelatinousGenesisOozeToken(source.X),
		cardprogram.TokenRecipient{Player: source.Controller, Count: source.X},
	)
	return err
}

func gelatinousGenesisOozeToken(size int) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      "Ooze Token",
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Ooze},
		Colors:    []color.Color{color.Green},
		Power:     opt.Val(game.PT{Value: size}),
		Toughness: opt.Val(game.PT{Value: size}),
	}}
}
