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

var NaturesRevolt = cardset.Entry{
	OracleID: "0df0503b-25e7-499b-a703-a867f2da790c", Name: "Nature's Revolt", New: newNaturesRevolt,
	Verification: "mtg/rules/natures_revolt_living_plane_test.go: TestLandAnimationEnchantments/Nature's_Revolt",
}

var LivingPlane = cardset.Entry{
	OracleID: "30e99293-3212-4e3f-b543-b1c7c416575d", Name: "Living Plane", New: newLivingPlane,
	Verification: "mtg/rules/natures_revolt_living_plane_test.go: TestLandAnimationEnchantments/Living_Plane",
}

func newNaturesRevolt() *game.CardDef {
	const text = "All lands are 2/2 creatures that are still lands."
	lands := game.BattlefieldGroup(game.Selection{RequiredTypes: []types.Card{types.Land}})
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name: "Nature's Revolt", ManaCost: opt.Val(cost.Mana{cost.O(3), cost.G, cost.G}),
			Types: []types.Card{types.Enchantment}, Colors: []color.Color{color.Green}, OracleText: text,
			StaticAbilities: []game.StaticAbility{{
				Text: text, ZoneOfFunction: zone.Battlefield,
				ContinuousEffects: []game.ContinuousEffect{
					{Layer: game.LayerType, Group: lands, AddTypes: []types.Card{types.Creature}},
					{Layer: game.LayerPowerToughnessSet, Group: lands,
						SetPower: opt.Val(game.PT{Value: 2}), SetToughness: opt.Val(game.PT{Value: 2})},
				},
			}},
		},
	}
}

func newLivingPlane() *game.CardDef {
	const text = "All lands are 1/1 creatures that are still lands."
	lands := game.BattlefieldGroup(game.Selection{RequiredTypes: []types.Card{types.Land}})
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name: "Living Plane", ManaCost: opt.Val(cost.Mana{cost.O(2), cost.G, cost.G}),
			Supertypes: []types.Super{types.World}, Types: []types.Card{types.Enchantment},
			Colors: []color.Color{color.Green}, OracleText: text,
			StaticAbilities: []game.StaticAbility{{
				Text: text, ZoneOfFunction: zone.Battlefield,
				ContinuousEffects: []game.ContinuousEffect{
					{Layer: game.LayerType, Group: lands, AddTypes: []types.Card{types.Creature}},
					{Layer: game.LayerPowerToughnessSet, Group: lands,
						SetPower: opt.Val(game.PT{Value: 1}), SetToughness: opt.Val(game.PT{Value: 1})},
				},
			}},
		},
	}
}
