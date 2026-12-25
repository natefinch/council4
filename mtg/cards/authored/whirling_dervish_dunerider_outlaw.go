package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	whirlingDervishOracleID = "43f89524-4b22-4707-9aba-6eb4c01d75dc"
	whirlingDervishPrinting = "9f1772bc-3330-4a10-9524-5bdcbd50c871"
	whirlingDervishText     = "Protection from black\nAt the beginning of each end step, if this creature dealt damage to an opponent this turn, put a +1/+1 counter on it."

	duneriderOutlawOracleID  = "934808a1-31d9-4b82-9626-5f1286a52f1d"
	duneriderOutlawPrinting  = "42f6f584-9ed3-4e93-ac1a-31878a6b7118"
	duneriderOutlawText      = "Protection from green\nAt the beginning of each end step, if this creature dealt damage to an opponent this turn, put a +1/+1 counter on it."
	endStepDamageCounterText = "At the beginning of each end step, if this creature dealt damage to an opponent this turn, put a +1/+1 counter on it."
)

var WhirlingDervish = cardset.Entry{
	OracleID: whirlingDervishOracleID,
	Name:     "Whirling Dervish",
	Verification: "mtg/rules/whirling_dervish_dunerider_outlaw_test.go: " +
		"TestDamageGrowthEndStepScenario/Whirling_Dervish; printing " + whirlingDervishPrinting +
		"; three WotC rulings dated 2021-03-19; CR 2026-11-06 §§ 102.2-3, 120.1, 120.4b, 122.1a, 513.1-2, 603.2b, 603.3a, 603.4, 702.16a-f",
	New: newWhirlingDervish,
}

var DuneriderOutlaw = cardset.Entry{
	OracleID: duneriderOutlawOracleID,
	Name:     "Dunerider Outlaw",
	Verification: "mtg/rules/whirling_dervish_dunerider_outlaw_test.go: " +
		"TestDamageGrowthEndStepScenario/Dunerider_Outlaw; printing " + duneriderOutlawPrinting +
		"; three WotC rulings dated 2021-03-19; CR 2026-11-06 §§ 102.2-3, 120.1, 120.4b, 122.1a, 513.1-2, 603.2b, 603.3a, 603.4, 702.16a-f",
	New: newDuneriderOutlaw,
}

func newWhirlingDervish() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Whirling Dervish",
			ManaCost:   opt.Val(cost.Mana{cost.G, cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Monk},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: whirlingDervishText,
			StaticAbilities: []game.StaticAbility{
				game.ProtectionFromColorsStaticAbility(color.Black),
			},
			TriggeredAbilities: []game.TriggeredAbility{
				endStepDamageCounterAbility(),
			},
		},
	}
}

func newDuneriderOutlaw() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Dunerider Outlaw",
			ManaCost:   opt.Val(cost.Mana{cost.B, cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Rebel, types.Rogue},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: duneriderOutlawText,
			StaticAbilities: []game.StaticAbility{
				game.ProtectionFromColorsStaticAbility(color.Green),
			},
			TriggeredAbilities: []game.TriggeredAbility{
				endStepDamageCounterAbility(),
			},
		},
	}
}

func endStepDamageCounterAbility() game.TriggeredAbility {
	source := game.SourcePermanentReference()
	return game.TriggeredAbility{
		Text: endStepDamageCounterText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerAt,
			Pattern: game.TriggerPattern{
				Event: game.EventBeginningOfStep,
				Step:  game.StepEnd,
			},
			InterveningCondition: opt.Val(game.Condition{
				EventHistory: opt.Val(game.EventHistoryCondition{
					Pattern: game.TriggerPattern{
						Event:           game.EventDamageDealt,
						Source:          game.TriggerSourceSelf,
						Subject:         game.TriggerSubjectDamageSource,
						Player:          game.TriggerPlayerOpponent,
						DamageRecipient: game.DamageRecipientPlayer,
					},
					Window: game.EventHistoryCurrentTurn,
				}),
			}),
		},
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.AddCounter{
				Object:      source,
				Amount:      game.Fixed(1),
				CounterKind: counter.PlusOnePlusOne,
			},
		}}}.Ability(),
	}
}
