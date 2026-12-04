package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	topiaryLecturerOracleID = "5f5fe039-4be4-42ae-9fa4-4392328aa665"
	topiaryLecturerText     = "Increment (Whenever you cast a spell, if the amount of mana you spent is greater than this creature's power or toughness, put a +1/+1 counter on this creature.)"
	topiaryLecturerManaText = "{T}: Add an amount of {G} equal to this creature's power."
)

var TopiaryLecturer = cardset.Entry{
	OracleID: topiaryLecturerOracleID,
	Name:     "Topiary Lecturer",
	Verification: "mtg/rules/topiary_lecturer_test.go: TestTopiaryLecturerScenario; " +
		"printing 4f16a1c2-0a80-45e4-b025-3aa0c0b03812; five Scryfall rulings dated 2026-03-20; " +
		"CR 2026-09-25 601.2f-i, 603.2-4, 605.1a, 605.3a-c, 702.191a-b, 107.1b, 208.1, 122.1",
	New: newTopiaryLecturer,
}

func newTopiaryLecturer() *game.CardDef {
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
			Name:       "Topiary Lecturer",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elf, types.Druid},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: topiaryLecturerText + "\n" + topiaryLecturerManaText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: topiaryLecturerText,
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
			ManaAbilities: []game.ManaAbility{{
				Text:            topiaryLecturerManaText,
				AdditionalCosts: []cost.Additional{{Kind: cost.AdditionalTap}},
				ZoneOfFunction:  zone.Battlefield,
				Content: game.AbilityContent{
					Modes: []game.Mode{{
						Sequence: []game.Instruction{{
							Primitive: game.AddMana{
								Amount:    game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountObjectPower, Object: source}),
								ManaColor: mana.G,
							},
						}},
					}},
					MinModes: 1,
					MaxModes: 1,
				},
			}},
		},
	}
}
