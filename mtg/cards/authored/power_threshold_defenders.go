package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const powerThresholdAttackText = "As long as you control a creature with power 4 or greater, this creature can attack as though it didn't have defender."

var (
	BristlepackSentry = cardset.Entry{
		OracleID: "05852d99-8f30-4318-913c-d0b1eaf8c222",
		Name:     "Bristlepack Sentry",
		New:      newBristlepackSentry,
		Verification: "mtg/rules/power_threshold_defenders_test.go: " +
			"TestPowerThresholdDefenders/Bristlepack_Sentry; printing 6aea6702-16a8-4073-9c83-fbea20a5fd32; " +
			"Scryfall rulings 2024-04-12 (2); CR 2026-09-25 208.1, 508.1a/c, 601.2a/f/h, 604.1, 609.4, 611.3a/b, 613.1, 702.3a/b",
	}
	DrowsingTyrannodon = cardset.Entry{
		OracleID: "ee811356-ef6a-4972-b827-32c2d329b3c3",
		Name:     "Drowsing Tyrannodon",
		New:      newDrowsingTyrannodon,
		Verification: "mtg/rules/power_threshold_defenders_test.go: " +
			"TestPowerThresholdDefenders/Drowsing_Tyrannodon; printing 288b056a-ea80-4fdc-990d-0ee1e9a7bf64; " +
			"Scryfall rulings 2020-06-23 (2); CR 2026-09-25 122.1a, 208.1, 508.1a/c, 601.2a/f/h, 604.1, 609.4, 611.3a/b, 613.1/4c, 702.3a/b",
	}
)

func newBristlepackSentry() *game.CardDef {
	return powerThresholdDefender(
		"Bristlepack Sentry",
		"Defender\n"+powerThresholdAttackText,
		[]types.Sub{types.Plant, types.Wolf},
	)
}

func newDrowsingTyrannodon() *game.CardDef {
	return powerThresholdDefender(
		"Drowsing Tyrannodon",
		"Defender (This creature can't attack.)\n"+powerThresholdAttackText,
		[]types.Sub{types.Dinosaur},
	)
}

func powerThresholdDefender(name, oracleText string, subtypes []types.Sub) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Creature},
			Subtypes:   subtypes,
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{
				game.DefenderStaticBody,
				{
					Text: powerThresholdAttackText,
					Condition: opt.Val(game.Condition{
						ControlsMatching: opt.Val(game.SelectionCount{
							MinCount: 1,
							Selection: game.Selection{
								RequiredTypes: []types.Card{types.Creature},
								Power: opt.Val(compare.Int{
									Op:    compare.GreaterOrEqual,
									Value: 4,
								}),
							},
						}),
					}),
					RuleEffects: []game.RuleEffect{{
						Kind:           game.RuleEffectCanAttackAsThoughDefender,
						AffectedSource: true,
						Duration:       game.DurationPermanent,
					}},
				},
			},
		},
	}
}
