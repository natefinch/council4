package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const trappedInTheTowerOracleID = "55746bf4-86e0-489b-b9dc-eba5f5b401dd"

var TrappedInTheTower = cardset.Entry{
	OracleID: trappedInTheTowerOracleID,
	Name:     "Trapped in the Tower",
	New:      newTrappedInTheTower,
	Verification: "mtg/rules/trapped_in_the_tower_test.go: " +
		"TestTrappedInTheTowerEnchantsAndRestrictsCreature/Trapped_in_the_Tower",
}

func newTrappedInTheTower() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Trapped in the Tower",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.White},
			OracleText: "Enchant creature without flying\nEnchanted creature can't attack or block, and its activated abilities can't be activated.",
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&game.TargetSpec{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "creature without flying",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes:   []types.Card{types.Creature},
						ExcludedKeyword: game.Flying,
					}),
				}),
				{
					Text: "Enchanted creature can't attack or block, and its activated abilities can't be activated.",
					RuleEffects: []game.RuleEffect{
						{Kind: game.RuleEffectCantAttack, AffectedAttached: true},
						{Kind: game.RuleEffectCantBlock, AffectedAttached: true},
						{Kind: game.RuleEffectCantActivateAbilitiesOfPermanent, AffectedAttached: true},
					},
				},
			},
		},
	}
}
