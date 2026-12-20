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
	leylineOfLifeforceOracleID = "997478aa-b790-4269-a626-abf0cb30fea0"
	rootSliverOracleID         = "cb752313-dc7f-47fc-9077-9e3298e8f5fb"
	gaeasHeraldOracleID        = "f21c3d22-6149-475f-ae6e-37a25ef020e5"
)

var (
	LeylineOfLifeforce = cardset.Entry{
		OracleID: leylineOfLifeforceOracleID,
		Name:     "Leyline of Lifeforce",
		New:      newLeylineOfLifeforce,
		Verification: "mtg/rules/uncounterable_type_spells_test.go: " +
			"TestUncounterableTypeSpells/Leyline_of_Lifeforce; " +
			"printing f7caffa7-29bd-455c-9770-94a0ad7ef5e3; CR 2026-09-25 " +
			"103.5, 103.6, 103.6a, 112.1, 205.2a, 601.2, 701.6a",
	}
	RootSliver = cardset.Entry{
		OracleID: rootSliverOracleID,
		Name:     "Root Sliver",
		New:      newRootSliver,
		Verification: "mtg/rules/uncounterable_type_spells_test.go: " +
			"TestUncounterableTypeSpells/Root_Sliver; " +
			"printing fdf5a106-5fb7-40e4-82a7-db559302a923; CR 2026-09-25 " +
			"112.1, 113.6g, 205.2a, 205.3a-c, 601.2a, 701.6a",
	}
	GaeasHerald = cardset.Entry{
		OracleID: gaeasHeraldOracleID,
		Name:     "Gaea's Herald",
		New:      newGaeasHerald,
		Verification: "mtg/rules/uncounterable_type_spells_test.go: " +
			"TestUncounterableTypeSpells/Gaea's_Herald; " +
			"printing 89a60271-edfc-4bb1-83d5-4d6fa0403b19; CR 2026-09-25 " +
			"109.3, 112.1, 113.6, 205.2a, 601.2a/i, 701.6a",
	}
)

func newLeylineOfLifeforce() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Leyline of Lifeforce",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G, cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Enchantment},
			OracleText: "If this card is in your opening hand, you may begin the game with it on the battlefield.\nCreature spells can't be countered.",
			StaticAbilities: []game.StaticAbility{
				{Text: "If this card is in your opening hand, you may begin the game with it on the battlefield.", BeginsGameOnBattlefield: true},
				{
					Text:           "Creature spells can't be countered.",
					ZoneOfFunction: zone.Battlefield,
					RuleEffects: []game.RuleEffect{{
						Kind:       game.RuleEffectCantBeCountered,
						SpellTypes: []types.Card{types.Creature},
					}},
				},
			},
		},
	}
}

func newRootSliver() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Root Sliver",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sliver},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: "This spell can't be countered.\nSliver spells can't be countered.",
			StaticAbilities: []game.StaticAbility{
				game.CantBeCounteredStaticBody,
				{
					Text:           "Sliver spells can't be countered.",
					ZoneOfFunction: zone.Battlefield,
					RuleEffects: []game.RuleEffect{{
						Kind:          game.RuleEffectCantBeCountered,
						SpellSubtypes: []types.Sub{types.Sliver},
					}},
				},
			},
		},
	}
}

func newGaeasHerald() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Gaea's Herald",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elf},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: "Creature spells can't be countered.",
			StaticAbilities: []game.StaticAbility{{
				Text:           "Creature spells can't be countered.",
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:       game.RuleEffectCantBeCountered,
					SpellTypes: []types.Card{types.Creature},
				}},
			}},
		},
	}
}
