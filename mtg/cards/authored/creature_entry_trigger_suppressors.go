package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const creatureEntryTriggerSuppressionText = "Creatures entering don't cause abilities to trigger."

const hushwingGryffText = "Flash\nFlying\n" + creatureEntryTriggerSuppressionText

var HushwingGryff = cardset.Entry{
	OracleID: "a0d615b3-7ee3-43d7-ad37-5f7f1544a8db",
	Name:     "Hushwing Gryff",
	New:      newHushwingGryff,
	Verification: "mtg/rules/creature_entry_trigger_suppressors_test.go: " +
		"TestHushwingGryffCastsWithFlashAndSuppressesOpponentsCreatureEntryTrigger; " +
		"printing 604b8ad4-b606-4be2-b3de-ad9f24b01eac; CR 2026-09-25 " +
		"117.1a, 601.2, 603.2, 603.6a-d, 603.10a, 613.11, 614.12, 702.8a, 702.9a-b",
}

func newHushwingGryff() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Hushwing Gryff",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Hippogriff},
			Colors:     []color.Color{color.White},
			OracleText: hushwingGryffText,
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				game.FlashStaticBody,
				game.FlyingStaticBody,
				{
					Text:           creatureEntryTriggerSuppressionText,
					ZoneOfFunction: zone.Battlefield,
					RuleEffects: []game.RuleEffect{{
						Kind:     game.RuleEffectSuppressCreatureEnteringTriggers,
						Duration: game.DurationPermanent,
					}},
				},
			},
		},
	}
}

var TocatliHonorGuard = cardset.Entry{
	OracleID: "ac946047-4933-4b55-a4eb-85abde1839bb",
	Name:     "Tocatli Honor Guard",
	New:      newTocatliHonorGuard,
	Verification: "mtg/rules/creature_entry_trigger_suppressors_test.go: " +
		"TestTocatliHonorGuardSuppressesItsControllerCreatureEntryTrigger; " +
		"printing a3fc3501-e7bd-4589-98c5-4476258842ea; CR 2026-09-25 " +
		"601.2, 603.2, 603.6a-d, 603.10a, 613.11, 614.12",
}

func newTocatliHonorGuard() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Tocatli Honor Guard",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Colors:     []color.Color{color.White},
			OracleText: creatureEntryTriggerSuppressionText,
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{{
				Text:           creatureEntryTriggerSuppressionText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:     game.RuleEffectSuppressCreatureEnteringTriggers,
					Duration: game.DurationPermanent,
				}},
			}},
		},
	}
}
