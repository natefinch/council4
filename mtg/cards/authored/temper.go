package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	temperOracleID   = "9cefff18-96b1-4090-93cc-1ca981a58fbd"
	temperOracleText = "Prevent the next X damage that would be dealt to target creature this turn. For each 1 damage prevented this way, put a +1/+1 counter on that creature."
)

var Temper = cardset.Entry{
	OracleID: temperOracleID,
	Name:     "Temper",
	New:      newTemper,
	Verification: "mtg/rules/temper_test.go: " +
		"TestTemperCardPreventsXDamageAndAddsEqualCounters/Temper",
}

func newTemper() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Temper",
			OracleText: temperOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.O(1), cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature},
					}),
				}},
				Sequence: []game.Instruction{{Primitive: game.PreventDamage{
					Amount: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
					Object: game.TargetPermanentReference(0),
					PreventedRiders: []game.PreventedDamageRider{
						game.PreventedDamageRiderRecipientGetsPlusOneCounters,
					},
				}}},
			}.Ability()),
		},
	}
}
