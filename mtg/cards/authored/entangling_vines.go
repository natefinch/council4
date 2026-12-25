package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const entanglingVinesOracleID = "51e7405e-a714-4c76-8913-10d626d2361e"

var EntanglingVines = cardset.Entry{
	OracleID: entanglingVinesOracleID,
	Name:     "Entangling Vines",
	New:      newEntanglingVines,
	Verification: "mtg/rules/tapped_creature_auras_test.go: " +
		"TestTappedCreatureAurasStopUntap/EntanglingVines",
}

func newEntanglingVines() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Entangling Vines",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G}),
			Colors:     []color.Color{color.Green},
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
