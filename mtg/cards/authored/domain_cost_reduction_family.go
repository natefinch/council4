package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const domainCostText = "Domain — This spell costs {1} less to cast for each basic land type among lands you control."

const (
	stratadonOracleID         = "3b78b672-7773-44c6-9a21-f89c058966ff"
	yavimayaSojournerOracleID = "b3e9917e-1bcf-4e8e-9550-7f5897dcb433"
	leylineBindingOracleID    = "b49642f6-20bd-468d-9dac-e578f9ac3091"
)

var leylineBindingEnterProgram = game.ProgramReference{
	ID: leylineBindingOracleID + "/enter/0", Version: "1",
}

var Stratadon = cardset.Entry{
	OracleID: stratadonOracleID, Name: "Stratadon", New: newStratadon,
	Verification: "mtg/rules/stratadon_test.go: TestStratadonCostsLessForDomainAndTramples",
}

var YavimayaSojourner = cardset.Entry{
	OracleID: yavimayaSojournerOracleID, Name: "Yavimaya Sojourner", New: newYavimayaSojourner,
	Verification: "mtg/rules/yavimaya_sojourner_test.go: TestYavimayaSojournerUsesDomainReductionWithoutReducingGreen",
}

var LeylineBinding = cardset.Entry{
	OracleID: leylineBindingOracleID, Name: "Leyline Binding", New: newLeylineBinding,
	Verification: "mtg/rules/leyline_binding_test.go: TestLeylineBindingFlashesInReducesByDomainAndExilesUntilLeaves",
	Programs:     []cardprogram.Program{{Reference: leylineBindingEnterProgram, Resolve: resolveLeylineBindingEnter}},
}

func domainSpellCostReduction() game.StaticAbility {
	return game.StaticAbility{
		Text: domainCostText,
		RuleEffects: []game.RuleEffect{{
			Kind:           game.RuleEffectCostModifier,
			AffectedSource: true,
			CostModifier: game.CostModifier{
				Kind: game.CostModifierSpell,
				DynamicReduction: &game.DynamicAmount{
					Kind: game.DynamicAmountControllerBasicLandTypeCount,
				},
			},
		}},
	}
}

func newStratadon() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name: "Stratadon", ManaCost: opt.Val(cost.Mana{cost.O(10)}),
			Types: []types.Card{types.Artifact, types.Creature}, Subtypes: []types.Sub{types.Beast},
			Power: opt.Val(game.PT{Value: 5}), Toughness: opt.Val(game.PT{Value: 5}),
			OracleText: "Domain — This spell costs {1} less to cast for each basic land type among lands you control.\nTrample",
			StaticAbilities: []game.StaticAbility{
				domainSpellCostReduction(),
				game.TrampleStaticBody,
			},
		},
	}
}

func newYavimayaSojourner() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name: "Yavimaya Sojourner", ManaCost: opt.Val(cost.Mana{cost.O(7), cost.G}),
			Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Treefolk},
			Colors: []color.Color{color.Green}, Power: opt.Val(game.PT{Value: 4}), Toughness: opt.Val(game.PT{Value: 6}),
			OracleText: domainCostText,
			StaticAbilities: []game.StaticAbility{
				domainSpellCostReduction(),
			},
		},
	}
}

func newLeylineBinding() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name: "Leyline Binding", ManaCost: opt.Val(cost.Mana{cost.O(5), cost.W}),
			Types: []types.Card{types.Enchantment}, Colors: []color.Color{color.White},
			OracleText: "Flash\n" + domainCostText + "\nWhen this enchantment enters, exile target nonland permanent an opponent controls until this enchantment leaves the battlefield.",
			StaticAbilities: []game.StaticAbility{
				game.FlashStaticBody,
				domainSpellCostReduction(),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
					Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
				}},
				Content: game.Mode{
					Text: "When this enchantment enters, exile target nonland permanent an opponent controls until this enchantment leaves the battlefield.",
					Targets: []game.TargetSpec{{
						MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							ExcludedTypes: []types.Card{types.Land},
							Controller:    game.ControllerOpponent,
						}),
					}},
					Program: leylineBindingEnterProgram,
				}.Ability(),
			}},
		},
	}
}

func resolveLeylineBindingEnter(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.MovePermanent{
		Object: game.TargetPermanentReference(0), Destination: zone.Exile, UntilSourceLeaves: true,
	})
	return err
}
