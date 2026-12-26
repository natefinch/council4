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
	laccolithTitanOracleID   = "0d9ac5e0-2b4e-4e7b-937e-9e9bfce7e96b"
	laccolithWhelpOracleID   = "b16b10ec-a6a3-4bda-a561-9b7bb8eee194"
	laccolithWarriorOracleID = "bf957e0b-3070-4a85-a63d-3dadd7364d53"
	laccolithGruntOracleID   = "f973daa7-241e-4eb7-9d98-9ea7557caa3a"

	laccolithBlockedText = "Whenever this creature becomes blocked, you may have it deal damage equal to its power to target creature. If you do, this creature assigns no combat damage this turn."
)

var (
	LaccolithTitan = cardset.Entry{
		OracleID:     laccolithTitanOracleID,
		Name:         "Laccolith Titan",
		New:          newLaccolithTitan,
		Verification: "mtg/rules/laccolith_family_test.go: TestLaccolithTitanBlockedTriggerDamage/Laccolith_Titan; printing e36bc466-0f74-46fd-add2-c1cf3b3fe46b",
	}
	LaccolithWhelp = cardset.Entry{
		OracleID:     laccolithWhelpOracleID,
		Name:         "Laccolith Whelp",
		New:          newLaccolithWhelp,
		Verification: "mtg/rules/laccolith_family_test.go: TestLaccolithWhelpBlockedTriggerDamage/Laccolith_Whelp; printing 86eb5b9e-320f-40de-8668-ee0c08f63ec1",
	}
	LaccolithWarrior = cardset.Entry{
		OracleID:     laccolithWarriorOracleID,
		Name:         "Laccolith Warrior",
		New:          newLaccolithWarrior,
		Verification: "mtg/rules/laccolith_family_test.go: TestLaccolithWarriorBlockedTriggerDamage/Laccolith_Warrior; printing a13b103f-482b-47d5-84a2-3621ba23bd20",
	}
	LaccolithGrunt = cardset.Entry{
		OracleID:     laccolithGruntOracleID,
		Name:         "Laccolith Grunt",
		New:          newLaccolithGrunt,
		Verification: "mtg/rules/laccolith_family_test.go: TestLaccolithGruntBlockedTriggerDamage/Laccolith_Grunt; printing f27fd65a-5631-491f-b158-45012832ccf1",
	}
)

func newLaccolithTitan() *game.CardDef {
	return laccolithCreature("Laccolith Titan", cost.Mana{cost.O(5), cost.R, cost.R}, []types.Sub{types.Beast}, 6, 6)
}

func newLaccolithWhelp() *game.CardDef {
	return laccolithCreature("Laccolith Whelp", cost.Mana{cost.R}, []types.Sub{types.Beast}, 1, 1)
}

func newLaccolithWarrior() *game.CardDef {
	return laccolithCreature("Laccolith Warrior", cost.Mana{cost.O(2), cost.R, cost.R}, []types.Sub{types.Beast, types.Warrior}, 3, 3)
}

func newLaccolithGrunt() *game.CardDef {
	return laccolithCreature("Laccolith Grunt", cost.Mana{cost.O(2), cost.R}, []types.Sub{types.Beast}, 2, 2)
}

func laccolithCreature(name string, manaCost cost.Mana, subtypes []types.Sub, power, toughness int) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Creature},
			Subtypes:   subtypes,
			Power:      opt.Val(game.PT{Value: power}),
			Toughness:  opt.Val(game.PT{Value: toughness}),
			OracleText: laccolithBlockedText,
			TriggeredAbilities: []game.TriggeredAbility{
				laccolithBlockedAbility(),
			},
		},
	}
}

func laccolithBlockedAbility() game.TriggeredAbility {
	return game.TriggeredAbility{
		Text:     laccolithBlockedText,
		Optional: true,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhenever,
			Pattern: game.TriggerPattern{
				Event:        game.EventAttackerBecameBlocked,
				BlockedScope: game.BlockedTriggerOnce,
				Source:       game.TriggerSourceSelf,
			},
		},
		Content: game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "creature",
				Allow:      game.TargetAllowPermanent,
				Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
			}},
			Sequence: []game.Instruction{
				{Primitive: game.Damage{
					Amount: game.Dynamic(game.DynamicAmount{
						Kind:       game.DynamicAmountObjectPower,
						Multiplier: 1,
						Object:     game.SourcePermanentReference(),
					}),
					Recipient: game.ObjectDamageRecipient(game.TargetPermanentReference(0)),
				}},
				{Primitive: game.ApplyRule{
					RuleEffects: []game.RuleEffect{{
						Kind:           game.RuleEffectAssignNoCombatDamage,
						AffectedSource: true,
					}},
					Duration: game.DurationThisTurn,
				}},
			},
		}.Ability(),
	}
}
