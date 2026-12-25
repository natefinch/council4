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
	serrasBoonOracleID    = "1521f26b-9972-4e95-9e14-3ccbb078a1c8"
	phyrexianBoonOracleID = "a18e6468-b8a2-4681-b8fa-223ab5f3061a"

	serrasBoonOracleText    = "Enchant creature\nEnchanted creature gets +1/+2 as long as it's white. Otherwise, it gets -2/-1."
	phyrexianBoonOracleText = "Enchant creature\nEnchanted creature gets +2/+1 as long as it's black. Otherwise, it gets -1/-2."
)

var (
	SerrasBoon = cardset.Entry{
		OracleID: serrasBoonOracleID,
		Name:     "Serra's Boon",
		New:      newSerrasBoon,
		Verification: "mtg/rules/color_conditional_auras_test.go: " +
			"TestColorConditionalAuraBranches/Serra's_Boon",
	}
	PhyrexianBoon = cardset.Entry{
		OracleID: phyrexianBoonOracleID,
		Name:     "Phyrexian Boon",
		New:      newPhyrexianBoon,
		Verification: "mtg/rules/color_conditional_auras_test.go: " +
			"TestColorConditionalAuraBranches/Phyrexian_Boon",
	}
)

func newSerrasBoon() *game.CardDef {
	return newColorConditionalAura(
		"Serra's Boon",
		serrasBoonOracleText,
		cost.Mana{cost.O(2), cost.W},
		color.White,
		"white",
		"Enchanted creature gets +1/+2 as long as it's white.",
		"Otherwise, it gets -2/-1.",
		1, 2, -2, -1,
	)
}

func newPhyrexianBoon() *game.CardDef {
	return newColorConditionalAura(
		"Phyrexian Boon",
		phyrexianBoonOracleText,
		cost.Mana{cost.O(2), cost.B},
		color.Black,
		"black",
		"Enchanted creature gets +2/+1 as long as it's black.",
		"Otherwise, it gets -1/-2.",
		2, 1, -1, -2,
	)
}

func newColorConditionalAura(
	name, oracleText string,
	manaCost cost.Mana,
	cardColor color.Color,
	conditionColorName string,
	positiveText, otherwiseText string,
	positivePower, positiveToughness, negativePower, negativeToughness int,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Colors:     []color.Color{cardColor},
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{
				colorConditionalAuraEnchantAbility(),
				colorConditionalAuraPTBranch(
					positiveText, conditionColorName, cardColor,
					positivePower, positiveToughness, false,
				),
				colorConditionalAuraPTBranch(
					otherwiseText, conditionColorName, cardColor,
					negativePower, negativeToughness, true,
				),
			},
		},
	}
}

func colorConditionalAuraEnchantAbility() game.StaticAbility {
	return game.StaticAbility{
		Text: "Enchant creature",
		KeywordAbilities: []game.KeywordAbility{game.EnchantKeyword{
			Target: game.TargetSpec{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target creature",
				Allow:      game.TargetAllowPermanent,
				Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
			},
		}},
	}
}

func colorConditionalAuraPTBranch(
	text, conditionColorName string,
	conditionColor color.Color,
	powerDelta, toughnessDelta int,
	negate bool,
) game.StaticAbility {
	return game.StaticAbility{
		Text: text,
		Condition: opt.Val(game.Condition{
			Text:   "Enchanted creature is " + conditionColorName,
			Negate: negate,
			Object: opt.Val(game.SourceAttachedPermanentReference()),
			ObjectMatches: opt.Val(game.Selection{
				ColorsAny: []color.Color{conditionColor},
			}),
		}),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer:          game.LayerPowerToughnessModify,
			Group:          game.AttachedObjectGroup(game.SourcePermanentReference()),
			PowerDelta:     powerDelta,
			ToughnessDelta: toughnessDelta,
		}},
	}
}
