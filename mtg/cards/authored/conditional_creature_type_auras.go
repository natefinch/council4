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
	seaLegsOracleID           = "2e66dc2f-44f3-44f1-8ed7-7f991b3718be"
	clutchOfUndeathOracleID   = "5a68c925-db79-44f2-a5c1-5a607298f6cf"
	giftOfFangsOracleID       = "901f0a8f-7462-4970-8d21-265c8c0188e6"
	seaLegsOracleText         = "Flash\nEnchant creature\nEnchanted creature gets +0/+2 as long as it's a Pirate. Otherwise, it gets -2/-0."
	clutchOfUndeathOracleText = "Enchant creature\nEnchanted creature gets +3/+3 as long as it's a Zombie. Otherwise, it gets -3/-3."
	giftOfFangsOracleText     = "Enchant creature\nEnchanted creature gets +2/+2 as long as it's a Vampire. Otherwise, it gets -2/-2."
)

var (
	SeaLegs = cardset.Entry{
		OracleID: seaLegsOracleID,
		Name:     "Sea Legs",
		New:      newSeaLegs,
		Verification: "mtg/rules/conditional_creature_type_auras_test.go: " +
			"TestSeaLegsFlashesAndAppliesItsCreatureTypeBranch",
	}
	ClutchOfUndeath = cardset.Entry{
		OracleID: clutchOfUndeathOracleID,
		Name:     "Clutch of Undeath",
		New:      newClutchOfUndeath,
		Verification: "mtg/rules/conditional_creature_type_auras_test.go: " +
			"TestClutchOfUndeathAppliesItsCreatureTypeBranch",
	}
	GiftOfFangs = cardset.Entry{
		OracleID: giftOfFangsOracleID,
		Name:     "Gift of Fangs",
		New:      newGiftOfFangs,
		Verification: "mtg/rules/conditional_creature_type_auras_test.go: " +
			"TestGiftOfFangsAppliesItsCreatureTypeBranch",
	}
)

func newSeaLegs() *game.CardDef {
	return newCreatureTypeConditionalAura(
		"Sea Legs", seaLegsOracleText,
		"Enchanted creature gets +0/+2 as long as it's a Pirate.",
		"Otherwise, it gets -2/-0.",
		cost.Mana{cost.U}, color.Blue, types.Pirate, 0, 2, -2, 0, true,
	)
}

func newClutchOfUndeath() *game.CardDef {
	return newCreatureTypeConditionalAura(
		"Clutch of Undeath", clutchOfUndeathOracleText,
		"Enchanted creature gets +3/+3 as long as it's a Zombie.",
		"Otherwise, it gets -3/-3.",
		cost.Mana{cost.O(3), cost.B, cost.B}, color.Black, types.Zombie, 3, 3, -3, -3, false,
	)
}

func newGiftOfFangs() *game.CardDef {
	return newCreatureTypeConditionalAura(
		"Gift of Fangs", giftOfFangsOracleText,
		"Enchanted creature gets +2/+2 as long as it's a Vampire.",
		"Otherwise, it gets -2/-2.",
		cost.Mana{cost.B}, color.Black, types.Vampire, 2, 2, -2, -2, false,
	)
}

func newCreatureTypeConditionalAura(
	name, oracleText, positiveText, negativeText string,
	manaCost cost.Mana,
	cardColor color.Color,
	subtype types.Sub,
	positivePower, positiveToughness, negativePower, negativeToughness int,
	hasFlash bool,
) *game.CardDef {
	staticAbilities := make([]game.StaticAbility, 0, 4)
	if hasFlash {
		staticAbilities = append(staticAbilities, game.FlashStaticBody)
	}
	staticAbilities = append(staticAbilities,
		conditionalCreatureTypeAuraEnchantAbility(),
		creatureTypeAuraPTBranch(
			positiveText,
			subtype,
			positivePower,
			positiveToughness,
			false,
		),
		creatureTypeAuraPTBranch(
			negativeText,
			subtype,
			negativePower,
			negativeToughness,
			true,
		),
	)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:            name,
			ManaCost:        opt.Val(manaCost),
			Types:           []types.Card{types.Enchantment},
			Subtypes:        []types.Sub{types.Aura},
			Colors:          []color.Color{cardColor},
			OracleText:      oracleText,
			StaticAbilities: staticAbilities,
		},
	}
}

func conditionalCreatureTypeAuraEnchantAbility() game.StaticAbility {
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

func creatureTypeAuraPTBranch(
	text string,
	subtype types.Sub,
	powerDelta, toughnessDelta int,
	negate bool,
) game.StaticAbility {
	return game.StaticAbility{
		Text: text,
		Condition: opt.Val(game.Condition{
			Text:   "Enchanted creature is a " + string(subtype),
			Negate: negate,
			Object: opt.Val(game.SourceAttachedPermanentReference()),
			ObjectMatches: opt.Val(game.Selection{
				SubtypesAny: []types.Sub{subtype},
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
