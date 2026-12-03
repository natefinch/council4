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
	cuboidColonyOracleID   = "20f3388f-0931-4a09-bcda-96deb01e1787"
	cuboidColonyOracleText = "Flash\nFlying, trample\nIncrement (Whenever you cast a spell, if the amount of mana you spent is greater than this creature's power or toughness, put a +1/+1 counter on this creature.)"
	cuboidColonyIncrement  = "Whenever you cast a spell, if the amount of mana you spent is greater than this creature's power or toughness, put a +1/+1 counter on this creature."
)

var CuboidColony = cardset.Entry{
	OracleID: cuboidColonyOracleID,
	Name:     "Cuboid Colony",
	Verification: "mtg/rules/cuboid_colony_test.go: " +
		"TestCuboidColonyIncrementDynamicThresholdAtTrigger",
	New: newCuboidColony,
}

func newCuboidColony() *game.CardDef {
	source := game.SourcePermanentReference()
	spentMoreThan := func(kind game.DynamicAmountKind) game.AggregateComparison {
		return game.AggregateComparison{
			Aggregate:   game.AggregateEventSpellManaSpentToCast,
			Op:          compare.GreaterThan,
			ValueAmount: opt.Val(game.DynamicAmount{Kind: kind, Object: source}),
		}
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Blue),
		CardFace: game.CardFace{
			Name:       "Cuboid Colony",
			ManaCost:   opt.Val(cost.Mana{cost.G, cost.U}),
			Colors:     []color.Color{color.Green, color.Blue},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Insect},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: cuboidColonyOracleText,
			StaticAbilities: []game.StaticAbility{
				game.FlashStaticBody,
				game.FlyingStaticBody,
				game.TrampleStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: cuboidColonyIncrement,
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
							spentMoreThan(game.DynamicAmountObjectPower),
							spentMoreThan(game.DynamicAmountObjectToughness),
						},
					}),
				},
				Content: game.Mode{
					Text: cuboidColonyIncrement,
					Sequence: []game.Instruction{{Primitive: game.AddCounter{
						Object:      source,
						Amount:      game.Fixed(1),
						CounterKind: counter.PlusOnePlusOne,
					}}},
				}.Ability(),
			}},
		},
	}
}
