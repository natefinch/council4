package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const gaseousFormOracleID = "896af9a9-12a2-4dd6-957c-e52150b5f3a2"

var GaseousForm = cardset.Entry{
	OracleID: gaseousFormOracleID,
	Name:     "Gaseous Form",
	New:      newGaseousForm,
	Verification: "mtg/rules/gaseous_form_test.go: " +
		"TestGaseousFormPreventsCombatDamageToAndByItsCreature/GaseousForm",
}

func newGaseousForm() *game.CardDef {
	const preventionText = "Prevent all combat damage that would be dealt to and dealt by enchanted creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Gaseous Form",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Blue},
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
