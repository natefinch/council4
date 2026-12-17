package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const encaseInIceOracleID = "a61277d6-a27d-45d1-ba2a-7afe1b8f5ce1"

var EncaseInIce = cardset.Entry{
	OracleID: encaseInIceOracleID,
	Name:     "Encase in Ice",
	New:      newEncaseInIce,
	Verification: "mtg/rules/encase_in_ice_test.go: " +
		"TestEncaseInIceFlashesInAndTapsEnchantedCreature",
}

func newEncaseInIce() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:     "Encase in Ice",
			ManaCost: opt.Val(cost.Mana{cost.O(1), cost.U}),
			Colors:   []color.Color{color.Blue},
			Types:    []types.Card{types.Enchantment},
			Subtypes: []types.Sub{types.Aura},
			OracleText: "Flash (You may cast this spell any time you could cast an instant.)\n" +
				"Enchant red or green creature\n" +
				"When this Aura enters, tap enchanted creature.\n" +
				"Enchanted creature doesn't untap during its controller's untap step.",
			StaticAbilities: []game.StaticAbility{
				game.FlashStaticBody,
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
			TriggeredAbilities: []game.TriggeredAbility{{
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.Tap{Object: game.SourceAttachedPermanentReference()},
				}}}.Ability(),
			}},
		},
	}
}
