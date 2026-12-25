package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	tradeCaravanOracleID     = "8faccd56-dfc2-4cfc-880c-db40b935336a"
	tradeCaravanUpkeepText   = "At the beginning of your upkeep, put a currency counter on this creature."
	tradeCaravanActivateText = "Remove two currency counters from this creature: Untap target basic land. Activate only during an opponent's upkeep."
)

var TradeCaravan = cardset.Entry{
	OracleID: tradeCaravanOracleID,
	Name:     "Trade Caravan",
	New:      newTradeCaravan,
	Verification: "mtg/rules/trade_caravan_test.go: " +
		"TestTradeCaravanUpkeepCountersAndOpponentUpkeepActivation",
}

func newTradeCaravan() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Trade Caravan",
			OracleText: tradeCaravanUpkeepText + "\n" + tradeCaravanActivateText,
			ManaCost:   opt.Val(cost.Mana{cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Nomad},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: tradeCaravanUpkeepText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event:  game.EventBeginningOfStep,
						Step:   game.StepUpkeep,
						Player: game.TriggerPlayerYou,
					},
				},
				Content: game.Mode{
					Text: tradeCaravanUpkeepText,
					Sequence: []game.Instruction{{
						Primitive: game.AddCounter{
							Amount:      game.Fixed(1),
							Object:      game.SourcePermanentReference(),
							CounterKind: counter.Currency,
						},
					}},
				}.Ability(),
			}},
			ActivatedAbilities: []game.ActivatedAbility{{
				ZoneOfFunction: zone.Battlefield,
				Text:           tradeCaravanActivateText,
				AdditionalCosts: []cost.Additional{{
					Kind:        cost.AdditionalRemoveCounter,
					Amount:      2,
					CounterKind: counter.Currency,
				}},
				ActivationCondition: opt.Val(game.Condition{
					OpponentTurn: true,
					TurnWindow: opt.Val(game.TurnWindow{
						Step: opt.Val(game.StepUpkeep),
					}),
				}),
				Content: game.Mode{
					Text: tradeCaravanActivateText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target basic land",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Land},
							Supertypes:    []types.Super{types.Basic},
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.Untap{Object: game.TargetPermanentReference(0)},
					}},
				}.Ability(),
			}},
		},
	}
}
