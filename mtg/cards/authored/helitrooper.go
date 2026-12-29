package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const helitrooperOracleID = "a2900c79-8e55-49f9-b548-5890a753932e"

var Helitrooper = cardset.Entry{
	OracleID: helitrooperOracleID,
	Name:     "Helitrooper",
	New:      newHelitrooper,
	Verification: "mtg/rules/helitrooper_test.go: " +
		"TestHelitrooperTargetGatedEquipDiscount/Helitrooper",
}

func newHelitrooper() *game.CardDef {
	const attackText = "Whenever this creature attacks, another target attacking creature gains flying until end of turn."
	const equipText = "Equip abilities you activate that target this creature cost {2} less to activate."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Helitrooper",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: "Flying\n" + attackText + "\n" + equipText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				{
					Text: equipText,
					RuleEffects: []game.RuleEffect{{
						Kind:           game.RuleEffectCostModifier,
						AffectedPlayer: game.PlayerYou,
						CostModifier: game.CostModifier{
							Kind:             game.CostModifierAbility,
							AbilityKeyword:   game.Equip,
							GenericReduction: 2,
							TargetsSource:    true,
						},
					}},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: attackText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventAttackerDeclared,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "another target attacking creature",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							CombatState:   game.CombatStateAttacking,
							ExcludeSource: true,
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.ApplyContinuous{
							Object: opt.Val(game.TargetPermanentReference(0)),
							ContinuousEffects: []game.ContinuousEffect{{
								Layer:       game.LayerAbility,
								AddKeywords: []game.Keyword{game.Flying},
							}},
							Duration: game.DurationUntilEndOfTurn,
						},
					}},
				}.Ability(),
			}},
		},
	}
}
