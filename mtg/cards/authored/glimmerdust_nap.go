package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const glimmerdustNapOracleID = "8b476e35-77df-4332-b29d-8bf6f1bbbc3e"

var GlimmerdustNap = cardset.Entry{
	OracleID: glimmerdustNapOracleID,
	Name:     "Glimmerdust Nap",
	New:      newGlimmerdustNap,
	Verification: "mtg/rules/tapped_creature_auras_test.go: " +
		"TestTappedCreatureAurasStopUntap/GlimmerdustNap",
}

func newGlimmerdustNap() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Glimmerdust Nap",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			OracleText: "Enchant tapped creature\nEnchanted creature doesn't untap during its controller's untap step.",
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&game.TargetSpec{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "tapped creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						Tapped:        game.TriTrue,
					}),
				}),
				{
					Text: "Enchanted creature doesn't untap during its controller's untap step.",
					RuleEffects: []game.RuleEffect{{
						Kind:             game.RuleEffectDoesntUntap,
						AffectedAttached: true,
					}},
				},
			},
		},
	}
}
