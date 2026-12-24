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

const eagleVisionOracleID = "f96f1b4c-f06a-4374-8d8f-aaa06c6108c3"

const eagleVisionOracleText = "Freerunning {1}{U} (You may cast this spell for its freerunning cost if you dealt combat damage to a player this turn with an Assassin or commander.)\n" +
	"Draw three cards."

var EagleVisionProgram = game.ProgramReference{
	ID:      eagleVisionOracleID + "/spell/0",
	Version: "1",
}

var EagleVision = cardset.Entry{
	OracleID: eagleVisionOracleID,
	Name:     "Eagle Vision",
	New:      newEagleVision,
	Programs: []cardprogram.Program{{Reference: EagleVisionProgram, Resolve: resolveEagleVision}},
	Verification: "mtg/rules/eagle_vision_test.go: " +
		"TestEagleVisionFreerunningScenario/EagleVision; printing 5197e8d6-cbfe-4469-95e1-f17eeb4715f1; " +
		"CR 2026-11-06/2026-09-25 §§ 702.173a, 118.9a-d, 601.2b/f-h, 121.1-2",
}

func newEagleVision() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Eagle Vision",
			OracleText: eagleVisionOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Sorcery},
			AlternativeCosts: []cost.Alternative{{
				Label:     "Freerunning {1}{U}",
				ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.U}),
				Condition: cost.AlternativeConditionFreerunning,
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    "Draw three cards.",
				Program: EagleVisionProgram,
			}.Ability()),
		},
	}
}

func resolveEagleVision(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.Draw{
		Amount: game.Fixed(3),
		Player: game.ControllerReference(),
	})
	return err
}
