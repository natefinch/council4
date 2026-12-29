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
	destinedConfrontationOracleID   = "9703140f-36ee-4427-a390-c1dbdb9e4ee9"
	destinedConfrontationOracleText = "Each player chooses any number of creatures they control with total power 4 or less, then sacrifices all other creatures they control."
)

var destinedConfrontationProgram = game.ProgramReference{
	ID:      destinedConfrontationOracleID + "/spell/0",
	Version: "1",
}

var DestinedConfrontation = cardset.Entry{
	OracleID: destinedConfrontationOracleID,
	Name:     "Destined Confrontation",
	New:      newDestinedConfrontation,
	Verification: "mtg/rules/destined_confrontation_test.go: " +
		"TestDestinedConfrontationScenario/Destined_Confrontation",
	Programs: []cardprogram.Program{{
		Reference: destinedConfrontationProgram,
		Resolve:   resolveDestinedConfrontation,
	}},
}

func newDestinedConfrontation() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Destined Confrontation",
			OracleText: destinedConfrontationOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W, cost.W}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.Mode{
				Text:    destinedConfrontationOracleText,
				Program: destinedConfrontationProgram,
			}.Ability()),
		},
	}
}

func resolveDestinedConfrontation(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.KeepPermanents{
		PlayerGroup:       game.AllPlayersReference(),
		AffectedSelection: game.Selection{RequiredTypes: []types.Card{types.Creature}},
		MaxTotalPower:     opt.Val(4),
	})
	return err
}
