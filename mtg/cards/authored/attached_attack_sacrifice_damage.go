package authored

import (
	"fmt"

	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	sunfireTorchOracleID = "d2da26d6-b0f7-4af0-9ce8-fb8d82fe2d85"
	spareDaggerOracleID  = "d895df97-e7e7-4f15-a79b-0ce8f1a252d3"
)

var SunfireTorch = cardset.Entry{
	OracleID: sunfireTorchOracleID,
	Name:     "Sunfire Torch",
	New:      newSunfireTorch,
	Verification: "mtg/rules/attached_attack_sacrifice_damage_test.go: " +
		"TestAttachedAttackSacrificeDamage/Sunfire_Torch",
}

var SpareDagger = cardset.Entry{
	OracleID: spareDaggerOracleID,
	Name:     "Spare Dagger",
	New:      newSpareDagger,
	Verification: "mtg/rules/attached_attack_sacrifice_damage_test.go: " +
		"TestAttachedAttackSacrificeDamage/Spare_Dagger",
}

func newSunfireTorch() *game.CardDef {
	return attachedAttackSacrificeDamageEquipment(
		"Sunfire Torch",
		cost.Mana{cost.R},
		[]color.Color{color.Red},
		color.NewIdentity(color.Red),
		2,
	)
}

func newSpareDagger() *game.CardDef {
	return attachedAttackSacrificeDamageEquipment(
		"Spare Dagger",
		cost.Mana{cost.O(1)},
		nil,
		color.NewIdentity(),
		1,
	)
}

func attachedAttackSacrificeDamageEquipment(
	name string,
	manaCost cost.Mana,
	colors []color.Color,
	identity color.Identity,
	damage int,
) *game.CardDef {
	triggerText := fmt.Sprintf(
		"Whenever this creature attacks, you may sacrifice %s. When you do, this creature deals %d damage to any target.",
		name,
		damage,
	)
	reflexiveText := fmt.Sprintf("This creature deals %d damage to any target.", damage)
	oracleText := fmt.Sprintf(
		"Equipped creature gets +1/+0 and has %q\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)",
		triggerText,
	)
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	sacrificeResult := game.ResultKey("attached-attack-sacrifice")

	return &game.CardDef{
		ColorIdentity: identity,
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(append(cost.Mana(nil), manaCost...)),
			Colors:     append([]color.Color(nil), colors...),
			Types:      []types.Card{types.Artifact},
			Subtypes:   []types.Sub{types.Equipment},
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{{
				Text: fmt.Sprintf("Equipped creature gets +1/+0 and has %q", triggerText),
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:      game.LayerPowerToughnessModify,
					Group:      attached,
					PowerDelta: 1,
				}},
			}},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: triggerText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventAttackerDeclared,
						Source: game.TriggerSourceAttachedPermanent,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{
					{
						Primitive:     game.Sacrifice{Object: game.SourcePermanentReference()},
						Optional:      true,
						PublishResult: sacrificeResult,
					},
					{
						Primitive: game.CreateReflexiveTrigger{
							Trigger: game.ReflexiveTriggerDef{Content: game.Mode{
								Text: reflexiveText,
								Targets: []game.TargetSpec{{
									MinTargets: 1,
									MaxTargets: 1,
									Constraint: "any target",
									Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
									Selection: opt.Val(game.Selection{
										RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
									}),
								}},
								Sequence: []game.Instruction{{
									Primitive: game.Damage{
										Amount:       game.Fixed(damage),
										Recipient:    game.AnyTargetDamageRecipient(0),
										DamageSource: opt.Val(game.EventPermanentReference()),
									},
								}},
							}.Ability()},
						},
						ResultGate: opt.Val(game.InstructionResultGate{
							Key:       sacrificeResult,
							Succeeded: game.TriTrue,
						}),
					},
				}}.Ability(),
			}},
			ActivatedAbilities: []game.ActivatedAbility{
				game.EquipActivatedAbility(cost.Mana{cost.O(1)}),
			},
		},
	}
}
