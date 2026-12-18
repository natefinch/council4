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
	weftbladeEnhancerOracleID   = "4d8ee903-17b3-43c9-9637-ee596955a9f4"
	weftbladeEnhancerETBText    = "When this creature enters, put a +1/+1 counter on each of up to two target creatures."
	weftbladeEnhancerOracleText = `When this creature enters, put a +1/+1 counter on each of up to two target creatures.
Warp {2}{W} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)`
)

var WeftbladeEnhancer = cardset.Entry{
	OracleID:     weftbladeEnhancerOracleID,
	Name:         "Weftblade Enhancer",
	New:          newWeftbladeEnhancer,
	Verification: "mtg/rules/etb_counter_creatures_test.go: TestWeftbladeEnhancerWarpETBAndLaterRecast",
}

func newWeftbladeEnhancer() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:             "Weftblade Enhancer",
			ManaCost:         opt.Val(cost.Mana{cost.O(5), cost.W}),
			Types:            []types.Card{types.Creature},
			Subtypes:         []types.Sub{"Drix", "Artificer"},
			Colors:           []color.Color{color.White},
			Power:            opt.Val(game.PT{Value: 3}),
			Toughness:        opt.Val(game.PT{Value: 4}),
			OracleText:       weftbladeEnhancerOracleText,
			AlternativeCosts: []cost.Alternative{cost.WarpAlternative(cost.Mana{cost.O(2), cost.W})},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: weftbladeEnhancerETBText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: weftbladeEnhancerETBText,
					Targets: []game.TargetSpec{{
						MinTargets: 0,
						MaxTargets: 2,
						Constraint: "up to two target creatures",
						Allow:      game.TargetAllowPermanent,
						Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
					}},
					Sequence: []game.Instruction{{Primitive: game.AddCounter{
						Object:      game.AllTargetPermanentsReference(0),
						Amount:      game.Fixed(1),
						CounterKind: counter.PlusOnePlusOne,
					}}},
				}.Ability(),
			}},
		},
	}
}
