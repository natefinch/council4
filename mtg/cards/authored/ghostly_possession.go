package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const ghostlyPossessionOracleID = "8104a51d-f07b-45d6-aaa7-c6386d6de8bf"

var GhostlyPossession = cardset.Entry{
	OracleID: ghostlyPossessionOracleID,
	Name:     "Ghostly Possession",
	New:      newGhostlyPossession,
	Verification: "mtg/rules/ghostly_possession_test.go: " +
		"TestGhostlyPossessionGrantsFlyingAndPreventsCombatDamage/GhostlyPossession",
}

func newGhostlyPossession() *game.CardDef {
	const preventionText = "Prevent all combat damage that would be dealt to and dealt by enchanted creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Ghostly Possession",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.White},
			OracleText: "Enchant creature\nEnchanted creature has flying.\n" + preventionText,
			StaticAbilities: []game.StaticAbility{
				{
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
				},
				{
					Text: "Enchanted creature has flying.",
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:       game.LayerAbility,
						Group:       game.AttachedObjectGroup(game.SourcePermanentReference()),
						AddKeywords: []game.Keyword{game.Flying},
					}},
				},
			},
			ReplacementAbilities: []game.ReplacementAbility{
				game.CombatDamagePreventionToOrByAttachedReplacement(preventionText),
			},
		},
	}
}
