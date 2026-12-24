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

const (
	conversionOracleID = "a24e05fb-dffb-4400-b4ca-22fdde45e7a7"
	glaciersOracleID   = "a4a9c2bb-e6d0-4665-8b2f-e90c78784303"
)

var Conversion = cardset.Entry{
	OracleID:     conversionOracleID,
	Name:         "Conversion",
	New:          newConversion,
	Verification: "mtg/rules/mountain_type_changing_effects_test.go: TestConversionCastsTransformsMountainsAndSacrificesWhenUnpaid",
}

var Glaciers = cardset.Entry{
	OracleID:     glaciersOracleID,
	Name:         "Glaciers",
	New:          newGlaciers,
	Verification: "mtg/rules/mountain_type_changing_effects_test.go: TestGlaciersCastsTransformsMountainsAndSacrificesWhenUnpaid",
}

func newConversion() *game.CardDef {
	return mountainTypeChangingEnchantment(
		"Conversion",
		cost.Mana{cost.O(2), cost.W, cost.W},
		[]color.Color{color.White},
		cost.Mana{cost.W, cost.W},
	)
}

func newGlaciers() *game.CardDef {
	return mountainTypeChangingEnchantment(
		"Glaciers",
		cost.Mana{cost.O(2), cost.W, cost.U},
		[]color.Color{color.White, color.Blue},
		cost.Mana{cost.W, cost.U},
	)
}

func mountainTypeChangingEnchantment(name string, manaCost cost.Mana, colors []color.Color, upkeepCost cost.Mana) *game.CardDef {
	const mountainText = "All Mountains are Plains."
	upkeepText := "At the beginning of your upkeep, sacrifice this enchantment unless you pay " + upkeepCost.String() + "."

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(colors...),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Enchantment},
			Colors:     colors,
			OracleText: upkeepText + "\n" + mountainText,
			StaticAbilities: []game.StaticAbility{{
				Text:           mountainText,
				ZoneOfFunction: zone.Battlefield,
				ContinuousEffects: []game.ContinuousEffect{{
					Layer: game.LayerType,
					Group: game.BattlefieldGroup(game.Selection{
						RequiredTypes: []types.Card{types.Land},
						SubtypesAny:   []types.Sub{types.Mountain},
					}),
					SetBasicLandTypes: []types.Sub{types.Plains},
				}},
			}},
			TriggeredAbilities: []game.TriggeredAbility{mountainTypeChangingUpkeepTrigger(upkeepText, upkeepCost)},
		},
	}
}

func mountainTypeChangingUpkeepTrigger(text string, manaCost cost.Mana) game.TriggeredAbility {
	const paidResult = game.ResultKey("mountain-type-changing-upkeep-paid")

	return game.TriggeredAbility{
		Text: text,
		Trigger: game.TriggerCondition{
			Type: game.TriggerAt,
			Pattern: game.TriggerPattern{
				Event:      game.EventBeginningOfStep,
				Controller: game.TriggerControllerYou,
				Step:       game.StepUpkeep,
			},
		},
		Content: game.AbilityContent{
			Modes: []game.Mode{{
				Sequence: []game.Instruction{
					{
						Primitive: game.Pay{Payment: game.ResolutionPayment{
							Prompt:   "Pay " + manaCost.String() + "?",
							ManaCost: opt.Val(manaCost),
						}},
						PublishResult: paidResult,
					},
					{
						Primitive: game.Sacrifice{Object: game.SourcePermanentReference()},
						ResultGate: opt.Val(game.InstructionResultGate{
							Key:       paidResult,
							Succeeded: game.TriFalse,
						}),
					},
				},
			}},
			MinModes: 1,
			MaxModes: 1,
		},
	}
}
