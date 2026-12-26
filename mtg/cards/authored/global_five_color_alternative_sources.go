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

const fiveColorSpellAlternativeText = "You may pay {W}{U}{B}{R}{G} rather than pay the mana cost for spells you cast."

var FistOfSuns = cardset.Entry{
	OracleID: "6fd5e591-fae8-4128-a4d3-a848c8a8ffda",
	Name:     "Fist of Suns",
	New:      newFistOfSuns,
	Verification: "mtg/rules/fist_of_suns_test.go: TestFistOfSunsCastUsesFiveColorAlternative; " +
		"printing 2a499b65-8a7e-4fbc-a09b-826b8454d857; CR 2026-11-06 113.6, 604.1-2, 118.9a-d, 601.2b/f-h, 107.3b",
}

func newFistOfSuns() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Blue, color.Black, color.Red, color.Green),
		CardFace: game.CardFace{
			Name:       "Fist of Suns",
			ManaCost:   opt.Val(cost.Mana{cost.O(3)}),
			Types:      []types.Card{types.Artifact},
			OracleText: fiveColorSpellAlternativeText,
			StaticAbilities: []game.StaticAbility{{
				Text:           fiveColorSpellAlternativeText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:                       game.RuleEffectGrantSpellAlternativeManaCost,
					GrantedAlternativeManaCost: cost.Mana{cost.W, cost.U, cost.B, cost.R, cost.G},
				}},
			}},
		},
	}
}

var JodahArchmageEternal = cardset.Entry{
	OracleID: "8be4745e-36d8-430f-945e-c8a7fde9b4f6",
	Name:     "Jodah, Archmage Eternal",
	New:      newJodahArchmageEternal,
	Verification: "mtg/rules/jodah_archmage_eternal_test.go: TestJodahArchmageEternalCastAndFiveColorAlternative; " +
		"printing 73c18cb4-96b1-4af2-912e-974e22877ede; CR 2026-11-06 113.6, 604.1-2, 118.9a-d, 601.2b/f-h, 107.3b, 702.9a-c",
}

func newJodahArchmageEternal() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Blue, color.Black, color.Red, color.Green),
		CardFace: game.CardFace{
			Name:       "Jodah, Archmage Eternal",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U, cost.R, cost.W}),
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Wizard},
			Colors:     []color.Color{color.White, color.Blue, color.Red},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: "Flying\n" + fiveColorSpellAlternativeText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				{
					Text:           fiveColorSpellAlternativeText,
					ZoneOfFunction: zone.Battlefield,
					RuleEffects: []game.RuleEffect{{
						Kind:                       game.RuleEffectGrantSpellAlternativeManaCost,
						GrantedAlternativeManaCost: cost.Mana{cost.W, cost.U, cost.B, cost.R, cost.G},
					}},
				},
			},
		},
	}
}

var LeylineOfMutation = cardset.Entry{
	OracleID: "caab67eb-65e7-4755-b116-6977e97f0844",
	Name:     "Leyline of Mutation",
	New:      newLeylineOfMutation,
	Verification: "mtg/rules/leyline_of_mutation_test.go: TestLeylineOfMutationBeginsOnBattlefieldAndGrantsAlternative; " +
		"printing 2359b670-41f0-4ec7-8db9-3f87f7577bc3; CR 2026-11-06 103.6/103.6a, 113.6, 604.1-2, 118.9a-d, 601.2b/f-h, 107.3b",
}

func newLeylineOfMutation() *game.CardDef {
	const openingHandText = "If this card is in your opening hand, you may begin the game with it on the battlefield."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Blue, color.Black, color.Red, color.Green),
		CardFace: game.CardFace{
			Name:       "Leyline of Mutation",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G, cost.G}),
			Types:      []types.Card{types.Enchantment},
			Colors:     []color.Color{color.Green},
			OracleText: openingHandText + "\n" + fiveColorSpellAlternativeText,
			StaticAbilities: []game.StaticAbility{
				{
					Text:                    openingHandText,
					BeginsGameOnBattlefield: true,
				},
				{
					Text:           fiveColorSpellAlternativeText,
					ZoneOfFunction: zone.Battlefield,
					RuleEffects: []game.RuleEffect{{
						Kind:                       game.RuleEffectGrantSpellAlternativeManaCost,
						GrantedAlternativeManaCost: cost.Mana{cost.W, cost.U, cost.B, cost.R, cost.G},
					}},
				},
			},
		},
	}
}
