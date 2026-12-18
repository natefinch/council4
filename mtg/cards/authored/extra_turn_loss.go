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
	lastChanceOracleID   = "360039a5-1cbd-4ee3-8f94-21b5348e106a"
	warriorsOathOracleID = "574044cf-2e2f-4b5c-b4d1-cf05ba814ab2"
	finalFortuneOracleID = "8d0adc5c-3fdd-4e22-b783-5651f8e57b65"

	extraTurnLossOracleText  = "Take an extra turn after this one. At the beginning of that turn's end step, you lose the game."
	extraTurnLossTriggerText = "At the beginning of that turn's end step, you lose the game."
)

var (
	lastChanceProgram   = game.ProgramReference{ID: lastChanceOracleID + "/spell/0", Version: "1"}
	warriorsOathProgram = game.ProgramReference{ID: warriorsOathOracleID + "/spell/0", Version: "1"}
	finalFortuneProgram = game.ProgramReference{ID: finalFortuneOracleID + "/spell/0", Version: "1"}

	LastChance = extraTurnLossEntry(lastChanceOracleID, "Last Chance", types.Sorcery, lastChanceProgram,
		"mtg/rules/extra_turn_loss_test.go: TestExtraTurnLossSpellScenario/Last_Chance")
	WarriorsOath = extraTurnLossEntry(warriorsOathOracleID, "Warrior's Oath", types.Sorcery, warriorsOathProgram,
		"mtg/rules/extra_turn_loss_test.go: TestExtraTurnLossSpellScenario/Warrior's_Oath")
	FinalFortune = extraTurnLossEntry(finalFortuneOracleID, "Final Fortune", types.Instant, finalFortuneProgram,
		"mtg/rules/extra_turn_loss_test.go: TestExtraTurnLossSpellScenario/Final_Fortune")
)

func extraTurnLossEntry(oracleID, name string, cardType types.Card, program game.ProgramReference, verification string) cardset.Entry {
	return cardset.Entry{
		OracleID:     oracleID,
		Name:         name,
		New:          func() *game.CardDef { return newExtraTurnLoss(name, cardType, program) },
		Verification: verification,
		Programs: []cardprogram.Program{{
			Reference: program,
			Resolve:   resolveExtraTurnLoss,
		}},
	}
}

func newExtraTurnLoss(name string, cardType types.Card, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: extraTurnLossOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.R, cost.R}),
			Types:      []types.Card{cardType},
			Colors:     []color.Color{color.Red},
			SpellAbility: opt.Val(game.Mode{
				Text:    extraTurnLossOracleText,
				Program: program,
			}.Ability()),
		},
	}
}

func resolveExtraTurnLoss(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.TakeExtraTurn{
		Player: game.ControllerReference(),
		EndStepTriggers: []game.DelayedTriggerDef{{
			Text: extraTurnLossTriggerText,
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.PlayerLosesGame{Player: game.ControllerReference()},
			}}}.Ability(),
		}},
	})
	return err
}
