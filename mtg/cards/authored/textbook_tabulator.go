package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	textbookTabulatorOracleID   = "ebb40a50-cfbc-4ec1-9c54-26a1bc2e7a6e"
	textbookTabulatorIncrement  = "Whenever you cast a spell, if the amount of mana you spent is greater than this creature's power or toughness, put a +1/+1 counter on this creature."
	textbookTabulatorSurveil    = "When this creature enters, surveil 2. (Look at the top two cards of your library, then put any number of them into your graveyard and the rest on top of your library in any order.)"
	textbookTabulatorOracleText = "Increment (" + textbookTabulatorIncrement + ")\n" + textbookTabulatorSurveil
)

var TextbookTabulator = cardset.Entry{
	OracleID: textbookTabulatorOracleID,
	Name:     "Textbook Tabulator",
	Verification: "mtg/rules/textbook_tabulator_test.go: " +
		"TestTextbookTabulatorScenario; pinned printing 56f54fee-b48d-4582-8982-ca4c7b8ef553; " +
		"five WotC rulings 2026-03-20; CR 2026-09-25 601.2f-i, 603.2-4, " +
		"603.6a, 702.191a-b, 208.1/208.3, 122.1/122.1a, 701.25a",
	New: newTextbookTabulator,
}

func newTextbookTabulator() *game.CardDef {
	source := game.SourcePermanentReference()
	incrementComparison := func(kind game.DynamicAmountKind) game.AggregateComparison {
		return game.AggregateComparison{
			Aggregate:   game.AggregateEventSpellManaSpentToCast,
			Op:          compare.GreaterThan,
			ValueAmount: opt.Val(game.DynamicAmount{Kind: kind, Object: source}),
		}
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Textbook Tabulator",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Frog, types.Wizard},
			Power:      opt.Val(game.PT{Value: 0}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: textbookTabulatorOracleText,
			TriggeredAbilities: []game.TriggeredAbility{
				{
					Text: textbookTabulatorIncrement,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhenever,
						Pattern: game.TriggerPattern{
							Event:  game.EventSpellCast,
							Player: game.TriggerPlayerYou,
						},
						InterveningCondition: opt.Val(game.Condition{
							Object:        opt.Val(source),
							ObjectMatches: opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
							AnyAggregates: []game.AggregateComparison{
								incrementComparison(game.DynamicAmountObjectPower),
								incrementComparison(game.DynamicAmountObjectToughness),
							},
						}),
					},
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.AddCounter{
							Object:      source,
							Amount:      game.Fixed(1),
							CounterKind: counter.PlusOnePlusOne,
						},
					}}}.Ability(),
				},
				{
					Text: textbookTabulatorSurveil,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhen,
						Pattern: game.TriggerPattern{
							Event:  game.EventPermanentEnteredBattlefield,
							Source: game.TriggerSourceSelf,
						},
					},
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.Surveil{
							Amount: game.Fixed(2),
							Player: game.ControllerReference(),
						},
					}}}.Ability(),
				},
			},
		},
	}
}
