package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

var MagusOfTheMoon = cardset.Entry{
	OracleID: "6800d01c-345d-4932-a2a4-8df0fb1902f2", Name: "Magus of the Moon", New: newMagusOfTheMoon,
	Verification: "mtg/rules/magus_of_the_moon_test.go: TestMagusOfTheMoonCastingAppliesMountainStaticAbility",
}

func newMagusOfTheMoon() *game.CardDef {
	const text = "Nonbasic lands are Mountains."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name: "Magus of the Moon", ManaCost: opt.Val(cost.Mana{cost.O(2), cost.R}),
			Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Human, types.Wizard},
			Colors: []color.Color{color.Red},
			Power:  opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
			OracleText: text,
			StaticAbilities: []game.StaticAbility{{
				Text: text, ZoneOfFunction: zone.Battlefield,
				ContinuousEffects: []game.ContinuousEffect{{
					Layer: game.LayerType,
					Group: game.BattlefieldGroup(game.Selection{
						RequiredTypes: []types.Card{types.Land}, ExcludedSupertype: types.Basic,
					}),
					SetBasicLandTypes: []types.Sub{types.Mountain},
				}},
			}},
		},
	}
}
