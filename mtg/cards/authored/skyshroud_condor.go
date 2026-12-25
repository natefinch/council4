package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const skyshroudCondorCastRestriction = "Cast this spell only if you've cast another spell this turn."

var SkyshroudCondor = cardset.Entry{
	OracleID: "c7c4c67e-c4db-416b-b2e8-f0e59aa80bba",
	Name:     "Skyshroud Condor",
	New:      newSkyshroudCondor,
	Verification: "mtg/rules/skyshroud_condor_test.go: " +
		"TestSkyshroudCondorAfterPriorSpell",
}

func newSkyshroudCondor() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Skyshroud Condor",
			OracleText: skyshroudCondorCastRestriction + "\nFlying",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Bird},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{
				{
					Text: skyshroudCondorCastRestriction,
					CastRestriction: opt.Val(game.Condition{EventHistory: opt.Val(game.EventHistoryCondition{
						Pattern: game.TriggerPattern{Event: game.EventSpellCast, Controller: game.TriggerControllerYou},
					})}),
				},
				game.FlyingStaticBody,
			},
		},
	}
}
