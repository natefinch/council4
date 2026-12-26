package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	deepcavernImpOracleID     = "1f295f2f-969a-4b82-98d1-7fe307ec83a7"
	rakdosHeadlinerOracleID   = "a8828c17-190b-4e64-a0f2-8d14c013d692"
	echoDiscardAbilityText    = "Echo—Discard a card."
	deepcavernImpOracleText   = "Flying, haste\nEcho—Discard a card. (At the beginning of your upkeep, if this came under your control since the beginning of your last upkeep, sacrifice it unless you pay its echo cost.)"
	rakdosHeadlinerOracleText = "Haste\nEcho—Discard a card. (At the beginning of your upkeep, if this came under your control since the beginning of your last upkeep, sacrifice it unless you pay its echo cost.)"
)

var DeepcavernImp = cardset.Entry{
	OracleID: deepcavernImpOracleID,
	Name:     "Deepcavern Imp",
	New:      newDeepcavernImp,
	Verification: "mtg/rules/echo_discard_creatures_test.go: " +
		"TestDeepcavernImpEchoDiscard/Deepcavern_Imp",
}

var RakdosHeadliner = cardset.Entry{
	OracleID: rakdosHeadlinerOracleID,
	Name:     "Rakdos Headliner",
	New:      newRakdosHeadliner,
	Verification: "mtg/rules/echo_discard_creatures_test.go: " +
		"TestRakdosHeadlinerEchoDiscard/Rakdos_Headliner",
}

func newDeepcavernImp() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Deepcavern Imp",
			OracleText: deepcavernImpOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Imp, types.Rebel},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{{
				Text:             "Flying, haste",
				KeywordAbilities: game.SimpleKeywords(game.Flying, game.Haste),
			}},
			TriggeredAbilities: []game.TriggeredAbility{echoDiscardTriggeredAbility()},
		},
	}
}

func newRakdosHeadliner() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Red),
		CardFace: game.CardFace{
			Name:       "Rakdos Headliner",
			OracleText: rakdosHeadlinerOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.B, cost.R}),
			Colors:     []color.Color{color.Black, color.Red},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Devil},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{{
				Text:             "Haste",
				KeywordAbilities: game.SimpleKeywords(game.Haste),
			}},
			TriggeredAbilities: []game.TriggeredAbility{echoDiscardTriggeredAbility()},
		},
	}
}

func echoDiscardTriggeredAbility() game.TriggeredAbility {
	const paidResult = game.ResultKey("echo-discard-paid")
	return game.TriggeredAbility{
		Text:             echoDiscardAbilityText,
		KeywordAbilities: game.SimpleKeywords(game.Echo),
		Trigger: game.TriggerCondition{
			Pattern: game.TriggerPattern{
				Event:      game.EventBeginningOfStep,
				Controller: game.TriggerControllerYou,
				Step:       game.StepUpkeep,
			},
			InterveningCondition: opt.Val(game.Condition{
				Text:                                  "this came under your control since the beginning of your last upkeep",
				SourceCameUnderControlSinceLastUpkeep: true,
			}),
		},
		Content: game.Mode{
			Text: echoDiscardAbilityText,
			Sequence: []game.Instruction{
				{
					Primitive: game.Pay{Payment: game.ResolutionPayment{
						Prompt: "Discard a card for Echo?",
						AdditionalCosts: []cost.Additional{{
							Kind:   cost.AdditionalDiscard,
							Text:   "Discard a card",
							Source: zone.Hand,
							Amount: 1,
						}},
					}},
					PublishResult: paidResult,
				},
				{
					Primitive: game.Sacrifice{Object: game.SourcePermanentReference()},
					ResultGate: opt.Val(game.InstructionResultGate{
						Key:       paidResult,
						Succeeded: game.TriFalse,
					}),
				},
			},
		}.Ability(),
	}
}
