package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const aliFromCairoText = "Damage that would reduce your life total to less than 1 reduces it to 1 instead."

var AliFromCairo = cardset.Entry{
	OracleID: "6517edb3-30e2-40ba-b6e4-4554b4bbb342",
	Name:     "Ali from Cairo",
	New:      newAliFromCairo,
	Verification: "mtg/rules/ali_from_cairo_test.go: TestAliFromCairoKeepsItsControllerAtOneFromDamage; " +
		"printing 2719516a-7a47-413e-b1a3-15543d229e08; CR 2026-11-06 " +
		"119.2-4/6, 120.3a/f, 120.4b-d, 614.1, 615.12",
}

func newAliFromCairo() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Ali from Cairo",
			OracleText: aliFromCairoText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R, cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 0}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			ReplacementAbilities: []game.ReplacementAbility{
				game.DamageLifeFloorReplacement(aliFromCairoText),
			},
		},
	}
}
