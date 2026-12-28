package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const caseOfTheUneatenFeastOracleID = "0d8730b5-f7ba-48b0-928d-d8b7685347d3"

const (
	caseOfTheUneatenFeastLifeTriggerText = "Whenever a creature you control enters, you gain 1 life."
	caseOfTheUneatenFeastToSolveText     = "To solve — You've gained 5 or more life this turn. (If unsolved, solve at the beginning of your end step.)"
	caseOfTheUneatenFeastSolvedText      = "Solved — Sacrifice this Case: Creature cards in your graveyard gain \"You may cast this card from your graveyard\" until end of turn."
	caseOfTheUneatenFeastOracleText      = caseOfTheUneatenFeastLifeTriggerText + "\n" +
		caseOfTheUneatenFeastToSolveText + "\n" +
		caseOfTheUneatenFeastSolvedText
)

var CaseOfTheUneatenFeast = cardset.Entry{
	OracleID: caseOfTheUneatenFeastOracleID,
	Name:     "Case of the Uneaten Feast",
	New:      newCaseOfTheUneatenFeast,
	Verification: "mtg/rules/case_of_the_uneaten_feast_test.go: " +
		"TestCaseOfTheUneatenFeast/solves_and_casts_creature_from_graveyard",
}

func newCaseOfTheUneatenFeast() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Case of the Uneaten Feast",
			ManaCost:   opt.Val(cost.Mana{cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Case},
			OracleText: caseOfTheUneatenFeastOracleText,
			TriggeredAbilities: []game.TriggeredAbility{
				{
					Text: caseOfTheUneatenFeastLifeTriggerText,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhenever,
						Pattern: game.TriggerPattern{
							Event:            game.EventPermanentEnteredBattlefield,
							Controller:       game.TriggerControllerYou,
							SubjectSelection: game.Selection{RequiredTypes: []types.Card{types.Creature}},
						},
					},
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.GainLife{
							Player: game.ControllerReference(),
							Amount: game.Fixed(1),
						},
					}}}.Ability(),
				},
				{
					Text: caseOfTheUneatenFeastToSolveText,
					Trigger: game.TriggerCondition{
						Type: game.TriggerAt,
						Pattern: game.TriggerPattern{
							Event:  game.EventBeginningOfStep,
							Step:   game.StepEnd,
							Player: game.TriggerPlayerYou,
						},
						InterveningCondition: opt.Val(game.Condition{
							SourceSolved: opt.Val(false),
							Aggregates: []game.AggregateComparison{{
								Aggregate: game.AggregateControllerGainedLifeThisTurn,
								Op:        compare.GreaterOrEqual,
								Value:     5,
							}},
						}),
					},
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.SolveCase{},
					}}}.Ability(),
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text: caseOfTheUneatenFeastSolvedText,
				ActivationCondition: opt.Val(game.Condition{
					SourceSolved: opt.Val(true),
				}),
				AdditionalCosts: []cost.Additional{{
					Kind:   cost.AdditionalSacrificeSource,
					Amount: 1,
					Text:   "Sacrifice this Case",
				}},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.ApplyRule{
						RuleEffects: []game.RuleEffect{{
							Kind:           game.RuleEffectCastSpellsFromZone,
							AffectedPlayer: game.PlayerYou,
							CastFromZone:   zone.Graveyard,
							SpellTypes:     []types.Card{types.Creature},
						}},
						Duration: game.DurationUntilEndOfTurn,
					},
				}}}.Ability(),
			}},
		},
	}
}
