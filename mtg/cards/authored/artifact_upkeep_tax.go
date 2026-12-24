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
	katakiWarsWageOracleID = "27ffa6e9-c161-4f53-8b41-7fae5f199f41"
	energyFluxOracleID     = "7a756cd1-29a8-4edf-bb74-fbb5b4020022"
)

var KatakiWarsWage = cardset.Entry{
	OracleID:     katakiWarsWageOracleID,
	Name:         "Kataki, War's Wage",
	New:          newKatakiWarsWage,
	Verification: "mtg/rules/artifact_upkeep_tax_test.go: TestKatakiWarsWageArtifactUpkeepTax",
}

var EnergyFlux = cardset.Entry{
	OracleID:     energyFluxOracleID,
	Name:         "Energy Flux",
	New:          newEnergyFlux,
	Verification: "mtg/rules/artifact_upkeep_tax_test.go: TestEnergyFluxArtifactUpkeepTax",
}

func newKatakiWarsWage() *game.CardDef {
	const text = "All artifacts have \"At the beginning of your upkeep, sacrifice this artifact unless you pay {1}.\""
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name: "Kataki, War's Wage", ManaCost: opt.Val(cost.Mana{cost.O(1), cost.W}),
			Colors: []color.Color{color.White}, Supertypes: []types.Super{types.Legendary},
			Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Spirit},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 1}),
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				artifactUpkeepTaxStaticAbility(text, "At the beginning of your upkeep, sacrifice this artifact unless you pay {1}.", cost.Mana{cost.O(1)}),
			},
		},
	}
}

func newEnergyFlux() *game.CardDef {
	const text = "All artifacts have \"At the beginning of your upkeep, sacrifice this artifact unless you pay {2}.\""
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name: "Energy Flux", ManaCost: opt.Val(cost.Mana{cost.O(2), cost.U}),
			Colors: []color.Color{color.Blue}, Types: []types.Card{types.Enchantment},
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				artifactUpkeepTaxStaticAbility(text, "At the beginning of your upkeep, sacrifice this artifact unless you pay {2}.", cost.Mana{cost.O(2)}),
			},
		},
	}
}

func artifactUpkeepTaxStaticAbility(text, grantedText string, manaCost cost.Mana) game.StaticAbility {
	const paidResult = game.ResultKey("artifact-upkeep-tax-paid")
	return game.StaticAbility{
		Text: text,
		ContinuousEffects: []game.ContinuousEffect{{
			Layer: game.LayerAbility,
			Group: game.BattlefieldGroup(game.Selection{RequiredTypes: []types.Card{types.Artifact}}),
			AddAbilities: []game.Ability{&game.TriggeredAbility{
				Text: grantedText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event: game.EventBeginningOfStep, Step: game.StepUpkeep,
						Player: game.TriggerPlayerYou,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{
					{
						Primitive: game.Pay{Payment: game.ResolutionPayment{
							Prompt: "Pay " + manaCost.String() + "?", ManaCost: opt.Val(manaCost),
						}},
						PublishResult: paidResult,
					},
					{
						Primitive: game.Sacrifice{Object: game.SourcePermanentReference()},
						ResultGate: opt.Val(game.InstructionResultGate{
							Key: paidResult, Succeeded: game.TriFalse,
						}),
					},
				}}.Ability(),
			}},
		}},
	}
}
