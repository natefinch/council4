package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	stopColdOracleID       = "e0206af2-8034-4351-a797-a1d996f080b5"
	floodTheEngineOracleID = "e16e2199-d821-49fd-94a0-30ecebd8bd4c"

	stopColdOracleText = "Flash\nEnchant artifact or creature\n" +
		"When this Aura enters, tap enchanted permanent.\n" +
		"Enchanted permanent loses all abilities and doesn't untap during its controller's untap step."
	floodTheEngineOracleText = "Enchant creature or Vehicle\n" +
		"When this Aura enters, tap enchanted permanent.\n" +
		"Enchanted permanent loses all abilities and doesn't untap during its controller's untap step."
	abilityLockEffectText = "Enchanted permanent loses all abilities and doesn't untap during its controller's untap step."
)

var (
	StopCold = cardset.Entry{
		OracleID: stopColdOracleID,
		Name:     "Stop Cold",
		New:      newStopCold,
		Verification: "mtg/rules/aura_ability_lock_test.go: " +
			"TestAuraAbilityLockCards/StopCold",
	}

	FloodTheEngine = cardset.Entry{
		OracleID: floodTheEngineOracleID,
		Name:     "Flood the Engine",
		New:      newFloodTheEngine,
		Verification: "mtg/rules/aura_ability_lock_test.go: " +
			"TestAuraAbilityLockCards/FloodTheEngine",
	}
)

func newStopCold() *game.CardDef {
	return abilityLockAura(
		"Stop Cold",
		cost.Mana{cost.O(3), cost.U},
		stopColdOracleText,
		"artifact or creature",
		game.Selection{RequiredTypesAny: []types.Card{types.Artifact, types.Creature}},
		true,
	)
}

func newFloodTheEngine() *game.CardDef {
	return abilityLockAura(
		"Flood the Engine",
		cost.Mana{cost.O(2), cost.U},
		floodTheEngineOracleText,
		"creature or Vehicle",
		game.Selection{
			RequiredTypesAny: []types.Card{types.Creature, types.Artifact},
			AnyOf: []game.Selection{
				{RequiredTypes: []types.Card{types.Creature}},
				{SubtypesAny: []types.Sub{types.Vehicle}},
			},
		},
		false,
	)
}

func abilityLockAura(
	name string,
	manaCost cost.Mana,
	oracleText string,
	enchantConstraint string,
	enchantSelection game.Selection,
	hasFlash bool,
) *game.CardDef {
	staticAbilities := []game.StaticAbility{
		game.EnchantStaticAbility(&game.TargetSpec{
			MinTargets: 1,
			MaxTargets: 1,
			Constraint: enchantConstraint,
			Allow:      game.TargetAllowPermanent,
			Selection:  opt.Val(enchantSelection),
		}),
		{
			Text: abilityLockEffectText,
			ContinuousEffects: []game.ContinuousEffect{{
				Layer:              game.LayerAbility,
				Group:              game.AttachedObjectGroup(game.SourcePermanentReference()),
				RemoveAllAbilities: true,
			}},
			RuleEffects: []game.RuleEffect{{
				Kind:             game.RuleEffectDoesntUntap,
				AffectedAttached: true,
			}},
		},
	}
	if hasFlash {
		staticAbilities = append([]game.StaticAbility{game.FlashStaticBody}, staticAbilities...)
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:            name,
			ManaCost:        opt.Val(manaCost),
			Types:           []types.Card{types.Enchantment},
			Subtypes:        []types.Sub{types.Aura},
			Colors:          []color.Color{color.Blue},
			OracleText:      oracleText,
			StaticAbilities: staticAbilities,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: "When this Aura enters, tap enchanted permanent.",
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
