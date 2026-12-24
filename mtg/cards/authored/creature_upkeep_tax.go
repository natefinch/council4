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
	magusOfTheTabernacleOracleID = "8ab4d31e-7187-4ba1-97cb-1a0a11ab28bf"
	pendrellMistsOracleID        = "b18b8415-a0b1-459d-8c6b-896381184935"
)

var MagusOfTheTabernacle = cardset.Entry{
	OracleID:     magusOfTheTabernacleOracleID,
	Name:         "Magus of the Tabernacle",
	New:          newMagusOfTheTabernacle,
	Verification: "mtg/rules/creature_upkeep_tax_test.go: TestCreatureUpkeepTax/MagusOfTheTabernacle",
}

var PendrellMists = cardset.Entry{
	OracleID:     pendrellMistsOracleID,
	Name:         "Pendrell Mists",
	New:          newPendrellMists,
	Verification: "mtg/rules/creature_upkeep_tax_test.go: TestCreatureUpkeepTax/PendrellMists",
}

func newMagusOfTheTabernacle() *game.CardDef {
	const text = `All creatures have "At the beginning of your upkeep, sacrifice this creature unless you pay {1}."`
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Magus of the Tabernacle",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Wizard},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 6}),
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				creatureUpkeepTaxStaticAbility(text),
			},
		},
	}
}

func newPendrellMists() *game.CardDef {
	const text = `All creatures have "At the beginning of your upkeep, sacrifice this creature unless you pay {1}."`
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Pendrell Mists",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Enchantment},
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				creatureUpkeepTaxStaticAbility(text),
			},
		},
	}
}

func creatureUpkeepTaxStaticAbility(text string) game.StaticAbility {
	const paidResult = game.ResultKey("creature-upkeep-tax-paid")
	manaCost := cost.Mana{cost.O(1)}
	return game.StaticAbility{
		Text: text,
		ContinuousEffects: []game.ContinuousEffect{{
			Layer: game.LayerAbility,
			Group: game.BattlefieldGroup(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
			AddAbilities: []game.Ability{&game.TriggeredAbility{
				Text: "At the beginning of your upkeep, sacrifice this creature unless you pay {1}.",
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event:  game.EventBeginningOfStep,
						Step:   game.StepUpkeep,
						Player: game.TriggerPlayerYou,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{
					{
						Primitive: game.Pay{Payment: game.ResolutionPayment{
							Prompt:   "Pay {1}?",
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
				}}.Ability(),
			}},
		}},
	}
}
