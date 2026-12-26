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
	purpleWormOracleText = "This spell costs {2} less to cast if a creature died this turn.\n" +
		"Ward {2} (Whenever this creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {2}.)"
	bonePickerOracleText = "This spell costs {3} less to cast if a creature died this turn.\n" +
		"Flying, deathtouch"
	dreadedBatCloudOracleText = "This spell costs {3} less to cast if a creature died this turn.\n" +
		"Flying, deathtouch"
)

var PurpleWorm = cardset.Entry{
	OracleID: "179cc807-5150-4513-88b2-73cb05009b7d",
	Name:     "Purple Worm",
	New:      newPurpleWorm,
	Verification: "mtg/rules/morbid_cost_discount_test.go: TestPurpleWormReducesCostAfterCreatureDiedThisTurn/Purple_Worm; " +
		"printing e419d58b-6241-4892-9080-f6894ac7ba89; CR 2026-11-06 " +
		"601.2f, 118.7a, 700.4, 702.21a",
}

var BonePicker = cardset.Entry{
	OracleID: "2edf106d-f504-430e-ad9c-50fc95b0ad9c",
	Name:     "Bone Picker",
	New:      newBonePicker,
	Verification: "mtg/rules/morbid_cost_discount_test.go: TestBonePickerReducesCostAfterCreatureDiedThisTurn/Bone_Picker; " +
		"printing f7de3d27-f3e0-4aea-a737-6577de1bd1c5; CR 2026-11-06 " +
		"601.2f, 118.7a, 700.4, 702.2a-b, 702.9a-b",
}

var DreadedBatCloud = cardset.Entry{
	OracleID: "3cc64ce6-45e2-4dc3-9b28-d7206a131873",
	Name:     "Dreaded Bat-Cloud",
	New:      newDreadedBatCloud,
	Verification: "mtg/rules/morbid_cost_discount_test.go: TestDreadedBatCloudReducesCostAfterCreatureDiedThisTurn/Dreaded_Bat-Cloud; " +
		"printing 67d52db5-597e-46d5-af39-c3a2de107d30; CR 2026-11-06 " +
		"601.2f, 118.7a, 700.4, 702.2a-b, 702.9a-b",
}

func newPurpleWorm() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Purple Worm",
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.G, cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Worm")},
			Power:      opt.Val(game.PT{Value: 8}),
			Toughness:  opt.Val(game.PT{Value: 7}),
			OracleText: purpleWormOracleText,
			StaticAbilities: []game.StaticAbility{
				morbidCostReduction(2),
				game.WardStaticAbility(cost.Mana{cost.O(2)}),
			},
		},
	}
}

func newBonePicker() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Bone Picker",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Bird")},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: bonePickerOracleText,
			StaticAbilities: []game.StaticAbility{
				morbidCostReduction(3),
				game.FlyingStaticBody,
				game.DeathtouchStaticBody,
			},
		},
	}
}

func newDreadedBatCloud() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Dreaded Bat-Cloud",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Bat")},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: dreadedBatCloudOracleText,
			StaticAbilities: []game.StaticAbility{
				morbidCostReduction(3),
				game.FlyingStaticBody,
				game.DeathtouchStaticBody,
			},
		},
	}
}

func morbidCostReduction(amount int) game.StaticAbility {
	return game.StaticAbility{
		RuleEffects: []game.RuleEffect{{
			Kind:           game.RuleEffectCostModifier,
			AffectedSource: true,
			CostModifier: game.CostModifier{
				Kind:             game.CostModifierSpell,
				GenericReduction: amount,
				ReductionCondition: opt.Val(game.Condition{
					EventHistory: opt.Val(game.EventHistoryCondition{
						Pattern: game.TriggerPattern{
							Event:            game.EventPermanentDied,
							SubjectSelection: game.Selection{RequiredTypes: []types.Card{types.Creature}},
						},
						Window: game.EventHistoryCurrentTurn,
					}),
				}),
			},
		}},
	}
}
