package authored

import (
	"fmt"

	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	sangrophageOracleID = "5d03e6a7-81ea-47d3-add7-8dfdbbfec6d3"
	carnophageOracleID  = "9ac77cfd-7d78-4c8a-bffc-17649a852114"

	sangrophageText = "At the beginning of your upkeep, tap this creature unless you pay 2 life."
	carnophageText  = "At the beginning of your upkeep, tap this creature unless you pay 1 life."
)

var Sangrophage = cardset.Entry{
	OracleID:     sangrophageOracleID,
	Name:         "Sangrophage",
	New:          newSangrophage,
	Verification: "mtg/rules/upkeep_life_or_tap_test.go: TestUpkeepLifeOrTap/Sangrophage",
}

var Carnophage = cardset.Entry{
	OracleID:     carnophageOracleID,
	Name:         "Carnophage",
	New:          newCarnophage,
	Verification: "mtg/rules/upkeep_life_or_tap_test.go: TestUpkeepLifeOrTap/Carnophage",
}

func newSangrophage() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:               "Sangrophage",
			ManaCost:           opt.Val(cost.Mana{cost.B, cost.B}),
			Colors:             []color.Color{color.Black},
			Types:              []types.Card{types.Creature},
			Subtypes:           []types.Sub{types.Zombie},
			Power:              opt.Val(game.PT{Value: 3}),
			Toughness:          opt.Val(game.PT{Value: 3}),
			OracleText:         sangrophageText,
			TriggeredAbilities: []game.TriggeredAbility{upkeepLifeOrTap(sangrophageText, 2)},
		},
	}
}

func newCarnophage() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:               "Carnophage",
			ManaCost:           opt.Val(cost.Mana{cost.B}),
			Colors:             []color.Color{color.Black},
			Types:              []types.Card{types.Creature},
			Subtypes:           []types.Sub{types.Zombie},
			Power:              opt.Val(game.PT{Value: 2}),
			Toughness:          opt.Val(game.PT{Value: 2}),
			OracleText:         carnophageText,
			TriggeredAbilities: []game.TriggeredAbility{upkeepLifeOrTap(carnophageText, 1)},
		},
	}
}

func upkeepLifeOrTap(text string, life int) game.TriggeredAbility {
	const paidResult = game.ResultKey("upkeep-life-or-tap-paid")
	return game.TriggeredAbility{
		Text: text,
		Trigger: game.TriggerCondition{
			Type: game.TriggerAt,
			Pattern: game.TriggerPattern{
				Event:  game.EventBeginningOfStep,
				Step:   game.StepUpkeep,
				Player: game.TriggerPlayerYou,
			},
		},
		Content: game.Mode{
			Text: text,
			Sequence: []game.Instruction{
				{
					Primitive: game.Pay{Payment: game.ResolutionPayment{
						Prompt:          fmt.Sprintf("Pay %d life?", life),
						AdditionalCosts: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: life}},
					}},
					PublishResult: paidResult,
				},
				{
					Primitive:  game.Tap{Object: game.SourcePermanentReference()},
					ResultGate: opt.Val(game.InstructionResultGate{Key: paidResult, Succeeded: game.TriFalse}),
				},
			},
		}.Ability(),
	}
}
