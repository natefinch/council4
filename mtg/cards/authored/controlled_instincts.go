package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const controlledInstinctsOracleID = "7d56d2e2-e83b-4505-af8e-1fd207e161af"

var ControlledInstincts = cardset.Entry{
	OracleID: controlledInstinctsOracleID,
	Name:     "Controlled Instincts",
	New:      newControlledInstincts,
	Verification: "mtg/rules/controlled_instincts_test.go: " +
		"TestControlledInstinctsAttachesAndStopsUntap",
}

func newControlledInstincts() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Controlled Instincts",
			ManaCost:   opt.Val(cost.Mana{cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			OracleText: "Enchant red or green creature\nEnchanted creature doesn't untap during its controller's untap step.",
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&game.TargetSpec{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "red or green creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						ColorsAny:     []color.Color{color.Red, color.Green},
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
