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

const (
	slaughterTheStrongOracleID   = "7a3569a0-a55f-40c9-9588-92db35e26567"
	slaughterTheStrongOracleText = "Each player chooses any number of creatures they control with total power 4 or less, then sacrifices all other creatures they control."
)

var slaughterTheStrongProgram = game.ProgramReference{
	ID:      slaughterTheStrongOracleID + "/spell/0",
	Version: "1",
}

var SlaughterTheStrong = cardset.Entry{
	OracleID: slaughterTheStrongOracleID,
	Name:     "Slaughter the Strong",
	New:      newSlaughterTheStrong,
	Verification: "mtg/rules/slaughter_the_strong_test.go: " +
		"TestSlaughterTheStrongScenario/Slaughter_the_Strong",
	Programs: []cardprogram.Program{{
		Reference: slaughterTheStrongProgram,
		Resolve:   resolveSlaughterTheStrong,
	}},
}

func newSlaughterTheStrong() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Slaughter the Strong",
			OracleText: slaughterTheStrongOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W, cost.W}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.Mode{
				Text:    slaughterTheStrongOracleText,
				Program: slaughterTheStrongProgram,
			}.Ability()),
		},
	}
}

func resolveSlaughterTheStrong(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.KeepPermanents{
		PlayerGroup:       game.AllPlayersReference(),
		AffectedSelection: game.Selection{RequiredTypes: []types.Card{types.Creature}},
		MaxTotalPower:     opt.Val(4),
	})
	return err
}
