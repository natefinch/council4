package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const dwarvenMaulerOracleID = "70538676-2ffb-4cad-827e-b55e81088678"

var DwarvenMauler = cardset.Entry{
	OracleID: dwarvenMaulerOracleID,
	Name:     "Dwarven Mauler",
	New:      newDwarvenMauler,
	Verification: "mtg/rules/dwarven_mauler_test.go: " +
		"TestDwarvenMaulerTargetGatedEquipCostReduction/Dwarven_Mauler",
}

func newDwarvenMauler() *game.CardDef {
	const text = "Equip abilities you activate that target this creature cost {2} less to activate."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Dwarven Mauler",
			ManaCost:   opt.Val(cost.Mana{cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Dwarf, types.Warrior},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: text,
			StaticAbilities: []game.StaticAbility{{
				Text: text,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCostModifier,
					AffectedPlayer: game.PlayerYou,
					CostModifier: game.CostModifier{
						Kind:             game.CostModifierAbility,
						AbilityKeyword:   game.Equip,
						GenericReduction: 2,
						TargetsSource:    true,
					},
				}},
			}},
		},
	}
}
