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
	rowdyResearchOracleID      = "1a33a5c2-5aa1-48e5-95a8-d52cdce980de"
	theMaryJanesOracleID       = "f2f4e14d-1ce8-41b3-b907-03ff561b42f7"
	witchstalkerFrenzyOracleID = "f46befcb-6a7f-4f5e-8634-393cbf4b3308"
	attackHistoryCostReduction = "This spell costs {1} less to cast for each creature that attacked this turn."
)

var RowdyResearch = cardset.Entry{
	OracleID: rowdyResearchOracleID,
	Name:     "Rowdy Research",
	New:      newRowdyResearch,
	Verification: "mtg/rules/attack_history_spell_cost_test.go: " +
		"TestRowdyResearchDiscountsAndDrawsThree/Rowdy_Research",
}

func newRowdyResearch() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Rowdy Research",
			ManaCost:   opt.Val(cost.Mana{cost.O(6), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Instant},
			OracleText: attackHistoryCostReduction + "\nDraw three cards.",
			StaticAbilities: []game.StaticAbility{
				attackHistoryCostAbility(),
			},
			SpellAbility: opt.Val(game.Mode{
				Text: "Draw three cards.",
				Sequence: []game.Instruction{{
					Primitive: game.Draw{
						Player: game.ControllerReference(),
						Amount: game.Fixed(3),
					},
				}},
			}.Ability()),
		},
	}
}

var TheMaryJanes = cardset.Entry{
	OracleID: theMaryJanesOracleID,
	Name:     "The Mary Janes",
	New:      newTheMaryJanes,
	Verification: "mtg/rules/attack_history_spell_cost_test.go: " +
		"TestTheMaryJanesDiscountAndMenace/The_Mary_Janes",
}

func newTheMaryJanes() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "The Mary Janes",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.R}),
			Colors:     []color.Color{color.Red},
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Bard, types.Performer},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: attackHistoryCostReduction + "\nMenace (This creature can't be blocked except by two or more creatures.)",
			StaticAbilities: []game.StaticAbility{
				attackHistoryCostAbility(),
				game.MenaceStaticBody,
			},
		},
	}
}

var WitchstalkerFrenzy = cardset.Entry{
	OracleID: witchstalkerFrenzyOracleID,
	Name:     "Witchstalker Frenzy",
	New:      newWitchstalkerFrenzy,
	Verification: "mtg/rules/attack_history_spell_cost_test.go: " +
		"TestWitchstalkerFrenzyDiscountAndDamagesTargetCreature/Witchstalker_Frenzy",
}

func newWitchstalkerFrenzy() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Witchstalker Frenzy",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.R}),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Instant},
			OracleText: attackHistoryCostReduction + "\nWitchstalker Frenzy deals 5 damage to target creature.",
			StaticAbilities: []game.StaticAbility{
				attackHistoryCostAbility(),
			},
			SpellAbility: opt.Val(game.Mode{
				Text: "Witchstalker Frenzy deals 5 damage to target creature.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Damage{
						Amount:    game.Fixed(5),
						Recipient: game.ObjectDamageRecipient(game.TargetPermanentReference(0)),
					},
				}},
			}.Ability()),
		},
	}
}

func attackHistoryCostAbility() game.StaticAbility {
	return game.StaticAbility{
		Text: attackHistoryCostReduction,
		RuleEffects: []game.RuleEffect{{
			Kind:           game.RuleEffectCostModifier,
			AffectedSource: true,
			CostModifier: game.CostModifier{
				Kind: game.CostModifierSpell,
				DynamicReduction: &game.DynamicAmount{
					Kind: game.DynamicAmountCreaturesAttackedThisTurn,
				},
			},
		}},
	}
}
