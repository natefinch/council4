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
	freshStartOracleID           = "77f1734d-ea0b-4344-8a9e-9d1a34eb6164"
	duskmournsDominationOracleID = "ebdace8f-8e8e-411b-b1d5-5b27cca7d9fb"
	mysticSubdualOracleID        = "fdd423d5-f19b-4bb2-98ca-75cc3c058d32"

	freshStartText           = "Flash\nEnchant creature\nEnchanted creature gets -5/-0 and loses all abilities."
	duskmournsDominationText = "Enchant creature\nYou control enchanted creature.\nEnchanted creature gets -3/-0 and loses all abilities."
	mysticSubdualEffectText  = "Enchanted creature gets -2/-0 and loses all abilities. (Mutating onto the creature won't give it new abilities. It can gain abilities in other ways.)"
	mysticSubdualText        = "Flash\nEnchant creature\n" + mysticSubdualEffectText
)

var (
	FreshStart = cardset.Entry{
		OracleID: freshStartOracleID,
		Name:     "Fresh Start",
		New:      newFreshStart,
		Verification: "mtg/rules/aura_creature_reset_test.go: " +
			"TestFreshStartFlashesAndResetsEnchantedCreature",
	}

	DuskmournsDomination = cardset.Entry{
		OracleID: duskmournsDominationOracleID,
		Name:     "Duskmourn's Domination",
		New:      newDuskmournsDomination,
		Verification: "mtg/rules/aura_creature_reset_test.go: " +
			"TestDuskmournsDominationControlsAndResetsEnchantedCreature",
	}

	MysticSubdual = cardset.Entry{
		OracleID: mysticSubdualOracleID,
		Name:     "Mystic Subdual",
		New:      newMysticSubdual,
		Verification: "mtg/rules/aura_creature_reset_test.go: " +
			"TestMysticSubdualRemovesMutateAbilitiesButAllowsLaterGrantedAbilities",
	}
)

func newFreshStart() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Fresh Start",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Blue},
			OracleText: freshStartText,
			StaticAbilities: []game.StaticAbility{
				game.FlashStaticBody,
				enchantCreatureAbility(),
				creatureResetAbility(-5, "Enchanted creature gets -5/-0 and loses all abilities."),
			},
		},
	}
}

func newDuskmournsDomination() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Duskmourn's Domination",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.U, cost.U}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Blue},
			OracleText: duskmournsDominationText,
			StaticAbilities: []game.StaticAbility{
				enchantCreatureAbility(),
				{
					Text: "You control enchanted creature.",
					ContinuousEffects: []game.ContinuousEffect{{
						Duration:      game.DurationPermanent,
						Layer:         game.LayerControl,
						Group:         game.AttachedObjectGroup(game.SourcePermanentReference()),
						NewController: opt.Val(game.Player1),
					}},
				},
				creatureResetAbility(-3, "Enchanted creature gets -3/-0 and loses all abilities."),
			},
		},
	}
}

func newMysticSubdual() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Mystic Subdual",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Blue},
			OracleText: mysticSubdualText,
			StaticAbilities: []game.StaticAbility{
				game.FlashStaticBody,
				enchantCreatureAbility(),
				creatureResetAbility(-2, mysticSubdualEffectText),
			},
		},
	}
}

func enchantCreatureAbility() game.StaticAbility {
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

func creatureResetAbility(powerDelta int, text string) game.StaticAbility {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return game.StaticAbility{
		Text: text,
		ContinuousEffects: []game.ContinuousEffect{
			{
				Layer:      game.LayerPowerToughnessModify,
				Group:      attached,
				PowerDelta: powerDelta,
			},
			{
				Layer:              game.LayerAbility,
				Group:              attached,
				RemoveAllAbilities: true,
			},
		},
	}
}
