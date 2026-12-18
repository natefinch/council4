package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	ironclawBuzzardiersOracleID = "9d546a53-5beb-40f5-b358-377810c8a75d"
	ironclawOrcsOracleID        = "c645a616-0d7d-416c-b5f3-057b3a1666a0"
	brassclawOrcsOracleID       = "c8ce324f-aa58-48f9-9f56-435e49dfff0a"

	ironclawCantBlockText         = "This creature can't block creatures with power 2 or greater."
	ironclawFlyingAbilityText     = "{R}: This creature gains flying until end of turn."
	ironclawBuzzardiersOracleText = ironclawCantBlockText + "\n" + ironclawFlyingAbilityText
)

var (
	IronclawBuzzardiers = cardset.Entry{
		OracleID: ironclawBuzzardiersOracleID,
		Name:     "Ironclaw Buzzardiers",
		New:      newIronclawBuzzardiers,
		Verification: "mtg/rules/ironclaw_power_threshold_test.go: " +
			"TestIronclawBuzzardiersPowerThresholdAndFlying; printing b07e37ea-aa8d-4443-9af6-4351994bc00c; " +
			"CR 2026-11-06 208.1, 509.1a-b, 601.2a-i, 602.2a-b, 611.2a, 613.1f-g, 702.9a, 514.2",
	}
	IronclawOrcs = cardset.Entry{
		OracleID: ironclawOrcsOracleID,
		Name:     "Ironclaw Orcs",
		New:      newIronclawOrcs,
		Verification: "mtg/rules/ironclaw_power_threshold_test.go: " +
			"TestIronclawOrcsPowerThreshold; printing abee9c59-48c2-4c2c-a3d6-ccb0d4652831; " +
			"CR 2026-11-06 208.1, 509.1a-b, 601.2a-i, 613.1g",
	}
	BrassclawOrcs = cardset.Entry{
		OracleID: brassclawOrcsOracleID,
		Name:     "Brassclaw Orcs",
		New:      newBrassclawOrcs,
		Verification: "mtg/rules/ironclaw_power_threshold_test.go: " +
			"TestBrassclawOrcsPowerThreshold; printing cd10b1f1-9851-456a-859a-e65293323cf6; " +
			"CR 2026-11-06 208.1, 509.1a-b, 601.2a-i, 613.1g",
	}
)

func newIronclawBuzzardiers() *game.CardDef {
	return ironclawCreature(
		"Ironclaw Buzzardiers",
		ironclawBuzzardiersOracleText,
		cost.Mana{cost.O(2), cost.R},
		2,
		[]types.Sub{types.Orc, types.Scout},
		[]game.ActivatedAbility{ironclawFlyingAbility()},
	)
}

func newIronclawOrcs() *game.CardDef {
	return ironclawCreature(
		"Ironclaw Orcs",
		ironclawCantBlockText,
		cost.Mana{cost.O(1), cost.R},
		2,
		[]types.Sub{types.Orc},
		nil,
	)
}

func newBrassclawOrcs() *game.CardDef {
	return ironclawCreature(
		"Brassclaw Orcs",
		ironclawCantBlockText,
		cost.Mana{cost.O(2), cost.R},
		3,
		[]types.Sub{types.Orc},
		nil,
	)
}

func ironclawCreature(
	name, oracleText string,
	manaCost cost.Mana,
	power int,
	subtypes []types.Sub,
	activatedAbilities []game.ActivatedAbility,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Creature},
			Subtypes:   subtypes,
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: power}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{{
				Text: ironclawCantBlockText,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCantBlock,
					AffectedSource: true,
					BlockedSelection: game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						Power: opt.Val(compare.Int{
							Op:    compare.GreaterOrEqual,
							Value: 2,
						}),
					},
				}},
			}},
			ActivatedAbilities: activatedAbilities,
		},
	}
}

func ironclawFlyingAbility() game.ActivatedAbility {
	const effectText = "This creature gains flying until end of turn."
	return game.ActivatedAbility{
		Text:           ironclawFlyingAbilityText,
		ManaCost:       opt.Val(cost.Mana{cost.R}),
		ZoneOfFunction: zone.Battlefield,
		Content: game.Mode{
			Text: effectText,
			Sequence: []game.Instruction{{
				Primitive: game.ApplyContinuous{
					Object: opt.Val(game.SourcePermanentReference()),
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:       game.LayerAbility,
						AddKeywords: []game.Keyword{game.Flying},
					}},
					Duration: game.DurationUntilEndOfTurn,
				},
			}},
		}.Ability(),
	}
}
