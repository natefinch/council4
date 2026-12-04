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
	hungryGraffalonOracleID   = "9494c499-6ead-491f-aeb0-6dbfac4d960c"
	hungryGraffalonIncrement  = "Increment (Whenever you cast a spell, if the amount of mana you spent is greater than this creature's power or toughness, put a +1/+1 counter on this creature.)"
	hungryGraffalonOracleText = "Reach\n" + hungryGraffalonIncrement
)

var HungryGraffalon = cardset.Entry{
	OracleID: hungryGraffalonOracleID,
	Name:     "Hungry Graffalon",
	Verification: "mtg/rules/hungry_graffalon_test.go: TestHungryGraffalonScenario; " +
		"printing 030b1272-5990-4bc9-8fc1-82cc05602060; " +
		"five WotC rulings dated 2026-03-20; CR 2026-09-25 601.2f-i, 603.2-4, " +
		"702.17a-b, 702.191a-b, 107.1b, 113.7a, 208.1/.3, 122.1/.1a, 613.4c",
	New: newHungryGraffalon,
}

func newHungryGraffalon() *game.CardDef {
	source := game.SourcePermanentReference()
	incrementComparison := func(kind game.DynamicAmountKind) game.AggregateComparison {
		return game.AggregateComparison{
			Aggregate:   game.AggregateEventSpellManaSpentToCast,
			Op:          compare.GreaterThan,
			ValueAmount: opt.Val(game.DynamicAmount{Kind: kind, Object: source}),
		}
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Hungry Graffalon",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Giraffe},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: hungryGraffalonOracleText,
			StaticAbilities: []game.StaticAbility{
				game.ReachStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: hungryGraffalonIncrement,
				Trigger: game.TriggerCondition{
					Type:    game.TriggerWhenever,
					Pattern: game.TriggerPattern{Event: game.EventSpellCast, Controller: game.TriggerControllerYou},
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
			}},
		},
	}
}
