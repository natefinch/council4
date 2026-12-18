package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const sandskinOracleID = "13628636-7fc1-426e-abac-07fc35caf81b"

var Sandskin = cardset.Entry{
	OracleID: sandskinOracleID,
	Name:     "Sandskin",
	New:      newSandskin,
	Verification: "mtg/rules/sandskin_test.go: " +
		"TestSandskinPreventsItsCombatDamage/Sandskin",
}

func newSandskin() *game.CardDef {
	const preventionText = "Prevent all combat damage that would be dealt to and dealt by enchanted creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Sandskin",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.White},
			OracleText: "Enchant creature\n" + preventionText,
			StaticAbilities: []game.StaticAbility{{
				Text: "Enchant creature",
				KeywordAbilities: []game.KeywordAbility{game.EnchantKeyword{
					Target: game.TargetSpec{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
					},
				}},
			}},
			ReplacementAbilities: []game.ReplacementAbility{
				game.CombatDamagePreventionToOrByAttachedReplacement(preventionText),
			},
		},
	}
}
