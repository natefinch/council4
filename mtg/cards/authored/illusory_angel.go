package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const illusoryAngelCastRestriction = "Cast this spell only if you've cast another spell this turn."

var IllusoryAngel = cardset.Entry{
	OracleID: "6ee32b5e-3b29-47ff-87f8-913ec05f6b2f",
	Name:     "Illusory Angel",
	New:      newIllusoryAngel,
	Verification: "mtg/rules/illusory_angel_test.go: TestIllusoryAngelAfterCounteredSpell; " +
		"printing 0a88a855-827c-4b08-bc1c-2c8f7cf92660; CR 109.5, 601.2e, 601.2i, 601.3, 702.9a-b",
}

func newIllusoryAngel() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Illusory Angel",
			OracleText: illusoryAngelCastRestriction + "\nFlying",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Angel, types.Illusion},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{
				{Text: illusoryAngelCastRestriction, CastRestriction: opt.Val(game.Condition{EventHistory: opt.Val(game.EventHistoryCondition{
					Pattern: game.TriggerPattern{Event: game.EventSpellCast, Controller: game.TriggerControllerYou},
				})})},
				game.FlyingStaticBody,
			},
		},
	}
}
