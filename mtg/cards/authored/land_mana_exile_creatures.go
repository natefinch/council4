package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	maskedBanditsOracleID   = "84ac3096-098a-477a-8907-fc30ac15f00f"
	shatteredSeraphOracleID = "92eae6af-b915-4eb8-93c4-527f732bb712"

	maskedBanditsAbilityText = `{2}, Exile this card from your hand: Target land gains "{T}: Add {B}, {R}, or {G}" until this card is cast from exile. You may cast this card for as long as it remains exiled.`
	maskedBanditsOracleText  = "Vigilance\nMenace (This creature can't be blocked except by two or more creatures.)\n" + maskedBanditsAbilityText

	shatteredSeraphEntersText  = "When this creature enters, you gain 3 life."
	shatteredSeraphAbilityText = `{2}, Exile this card from your hand: Target land gains "{T}: Add {W}, {U}, or {B}" until this card is cast from exile. You may cast this card for as long as it remains exiled.`
	shatteredSeraphOracleText  = "Flying\n" + shatteredSeraphEntersText + "\n" + shatteredSeraphAbilityText
)

var (
	MaskedBandits = cardset.Entry{
		OracleID: maskedBanditsOracleID,
		Name:     "Masked Bandits",
		New:      newMaskedBandits,
		Verification: "mtg/rules/land_mana_exile_creatures_test.go: " +
			"TestMaskedBanditsLandManaCastFromExile/Masked_Bandits; printing 03757415-6b58-42d3-9452-a862e90647ee; " +
			"pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4",
	}
	ShatteredSeraph = cardset.Entry{
		OracleID: shatteredSeraphOracleID,
		Name:     "Shattered Seraph",
		New:      newShatteredSeraph,
		Verification: "mtg/rules/land_mana_exile_creatures_test.go: " +
			"TestShatteredSeraphLandManaCastFromExileAndLifeGain/Shattered_Seraph; printing cc75ba0d-230e-4ca4-bb40-bd05af2a4457; " +
			"pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4",
	}
)

func newMaskedBandits() *game.CardDef {
	landMana := game.TapManaChoiceAbility(mana.B, mana.R, mana.G)
	landMana.Text = "{T}: Add {B}, {R}, or {G}"

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Red, color.Green),
		CardFace: game.CardFace{
			Name:       "Masked Bandits",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B, cost.R, cost.G}),
			Colors:     []color.Color{color.Black, color.Red, color.Green},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Raccoon, types.Rogue},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: maskedBanditsOracleText,
			StaticAbilities: []game.StaticAbility{
				game.VigilanceStaticBody,
				game.MenaceStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{landManaFromHandAbility(
				maskedBanditsAbilityText,
				&landMana,
			)},
		},
	}
}

func newShatteredSeraph() *game.CardDef {
	landMana := game.TapManaChoiceAbility(mana.W, mana.U, mana.B)
	landMana.Text = "{T}: Add {W}, {U}, or {B}"

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Blue, color.Black),
		CardFace: game.CardFace{
			Name:       "Shattered Seraph",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.W, cost.U, cost.B}),
			Colors:     []color.Color{color.White, color.Blue, color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Angel, types.Rogue},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: shatteredSeraphOracleText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: shatteredSeraphEntersText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: shatteredSeraphEntersText,
					Sequence: []game.Instruction{{Primitive: game.GainLife{
						Player: game.ControllerReference(),
						Amount: game.Fixed(3),
					}}},
				}.Ability(),
			}},
			ActivatedAbilities: []game.ActivatedAbility{landManaFromHandAbility(
				shatteredSeraphAbilityText,
				&landMana,
			)},
		},
	}
}

func landManaFromHandAbility(text string, manaAbility *game.ManaAbility) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:           text,
		ManaCost:       opt.Val(cost.Mana{cost.O(2)}),
		ZoneOfFunction: zone.Hand,
		AdditionalCosts: []cost.Additional{{
			Kind:   cost.AdditionalExileSource,
			Text:   "Exile this card from your hand",
			Source: zone.Hand,
			Amount: 1,
		}},
		Content: game.AbilityContent{
			Modes: []game.Mode{{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target land",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Land},
					}),
				}},
				Sequence: []game.Instruction{
					{Primitive: game.ApplyContinuous{
						Object: opt.Val(game.TargetPermanentReference(0)),
						ContinuousEffects: []game.ContinuousEffect{{
							Layer:        game.LayerAbility,
							AddAbilities: []game.Ability{manaAbility},
						}},
						Duration: game.DurationUntilSourceCastFromExile,
					}},
					{Primitive: game.GrantCastPermission{
						Card:     game.CardReference{Kind: game.CardReferenceSource},
						FromZone: zone.Exile,
						Face:     game.FaceFront,
						Duration: game.DurationPermanent,
					}},
				},
			}},
			MinModes: 1,
			MaxModes: 1,
		},
	}
}
