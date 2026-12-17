package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const mindHarnessOracleID = "bba30360-c54a-4906-8b2e-84bb1209c43d"

var MindHarness = cardset.Entry{
	OracleID: mindHarnessOracleID,
	Name:     "Mind Harness",
	New:      newMindHarness,
	Verification: "mtg/rules/mind_harness_test.go: " +
		"TestMindHarnessControlsEnchantedCreatureAndPaysCumulativeUpkeep",
}

func newMindHarness() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Mind Harness",
			ManaCost:   opt.Val(cost.Mana{cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			OracleText: "Enchant red or green creature\nCumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nYou control enchanted creature.",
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
					Text: "You control enchanted creature.",
					ContinuousEffects: []game.ContinuousEffect{{
						Duration:      game.DurationPermanent,
						Group:         game.AttachedObjectGroup(game.SourcePermanentReference()),
						Layer:         game.LayerControl,
						NewController: opt.Val(game.Player1),
					}},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{
				game.CumulativeUpkeepTriggeredAbility(cost.Mana{cost.O(1)}),
			},
		},
	}
}
