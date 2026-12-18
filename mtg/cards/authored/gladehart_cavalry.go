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
	gladehartCavalryOracleID   = "4d937ea3-bfd4-4cdf-b722-08f2b99ea2a5"
	gladehartCavalryETBText    = "When this creature enters, support 6. (Put a +1/+1 counter on each of up to six other target creatures.)"
	gladehartCavalryDeathText  = "Whenever a creature you control with a +1/+1 counter on it dies, you gain 2 life."
	gladehartCavalryOracleText = `When this creature enters, support 6. (Put a +1/+1 counter on each of up to six other target creatures.)
Whenever a creature you control with a +1/+1 counter on it dies, you gain 2 life.`
)

var GladehartCavalry = cardset.Entry{
	OracleID:     gladehartCavalryOracleID,
	Name:         "Gladehart Cavalry",
	New:          newGladehartCavalry,
	Verification: "mtg/rules/etb_counter_creatures_test.go: TestGladehartCavalrySupportAndCounterQualifiedDeaths",
}

func newGladehartCavalry() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Gladehart Cavalry",
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.G, cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Elf", "Knight"},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 6}),
			Toughness:  opt.Val(game.PT{Value: 6}),
			OracleText: gladehartCavalryOracleText,
			TriggeredAbilities: []game.TriggeredAbility{
				{
					Text: gladehartCavalryETBText,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhen,
						Pattern: game.TriggerPattern{
							Event:  game.EventPermanentEnteredBattlefield,
							Source: game.TriggerSourceSelf,
						},
					},
					Content: game.Mode{
						Text: gladehartCavalryETBText,
						Targets: []game.TargetSpec{{
							MinTargets: 0,
							MaxTargets: 6,
							Constraint: "up to six other target creatures",
							Allow:      game.TargetAllowPermanent,
							Selection: opt.Val(game.Selection{
								RequiredTypes: []types.Card{types.Creature},
								ExcludeSource: true,
							}),
						}},
						Sequence: []game.Instruction{{Primitive: game.AddCounter{
							Object:      game.AllTargetPermanentsReference(0),
							Amount:      game.Fixed(1),
							CounterKind: counter.PlusOnePlusOne,
						}}},
					}.Ability(),
				},
				{
					Text: gladehartCavalryDeathText,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhenever,
						Pattern: game.TriggerPattern{
							Event:      game.EventPermanentDied,
							Controller: game.TriggerControllerYou,
							SubjectSelection: game.Selection{
								RequiredTypes:   []types.Card{types.Creature},
								MatchCounter:    true,
								RequiredCounter: counter.PlusOnePlusOne,
							},
						},
					},
					Content: game.Mode{
						Text: gladehartCavalryDeathText,
						Sequence: []game.Instruction{{Primitive: game.GainLife{
							Player: game.ControllerReference(),
							Amount: game.Fixed(2),
						}}},
					}.Ability(),
				},
			},
		},
	}
}
