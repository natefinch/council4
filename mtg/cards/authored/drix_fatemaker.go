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
	drixFatemakerOracleID    = "583102f8-7232-4fbb-a715-087448536bb2"
	drixFatemakerETBText     = "When this creature enters, put a +1/+1 counter on target creature."
	drixFatemakerTrampleText = "Each creature you control with a +1/+1 counter on it has trample."
	drixFatemakerWarpText    = "Warp {1}{G} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)"
	drixFatemakerOracleText  = drixFatemakerETBText + "\n" + drixFatemakerTrampleText + "\n" + drixFatemakerWarpText
)

var DrixFatemaker = cardset.Entry{
	OracleID:     drixFatemakerOracleID,
	Name:         "Drix Fatemaker",
	New:          newDrixFatemaker,
	Verification: "mtg/rules/drix_fatemaker_test.go: TestDrixFatemakerWarpAndCounterTrample",
}

func newDrixFatemaker() *game.CardDef {
	counterBearingCreatures := game.ObjectControlledGroup(game.SourcePermanentReference(), game.Selection{
		RequiredTypes:   []types.Card{types.Creature},
		MatchCounter:    true,
		RequiredCounter: counter.PlusOnePlusOne,
	})

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Drix Fatemaker",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Drix", "Wizard"},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: drixFatemakerOracleText,
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.O(1), cost.G}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: drixFatemakerETBText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: drixFatemakerETBText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
					}},
					Sequence: []game.Instruction{{Primitive: game.AddCounter{
						Object:      game.TargetPermanentReference(0),
						Amount:      game.Fixed(1),
						CounterKind: counter.PlusOnePlusOne,
					}}},
				}.Ability(),
			}},
			StaticAbilities: []game.StaticAbility{{
				Text: drixFatemakerTrampleText,
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:       game.LayerAbility,
					Group:       counterBearingCreatures,
					AddKeywords: []game.Keyword{game.Trample},
				}},
			}},
		},
	}
}
