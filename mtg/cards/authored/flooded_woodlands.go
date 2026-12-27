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

const floodedWoodlandsOracleText = "Green creatures can't attack unless their controller sacrifices a land of their choice for each green creature they control that's attacking. (This cost is paid as attackers are declared.)"

var FloodedWoodlands = cardset.Entry{
	OracleID: "413172aa-b508-4e67-b68e-6a749d2e8130",
	Name:     "Flooded Woodlands",
	New:      newFloodedWoodlands,
	Verification: "mtg/rules/flooded_woodlands_test.go: " +
		"TestFloodedWoodlandsSacrificesLandPerAttackingGreenCreature/Flooded_Woodlands; " +
		"printing de89e9e1-485b-42e5-9728-5d6f948999e1; CR 2026-11-06 105.2, 118.3, 118.11, " +
		"400.7, 508.1a-m, 613.1e, 701.21a, 702.20b",
}

func newFloodedWoodlands() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Blue),
		CardFace: game.CardFace{
			Name:       "Flooded Woodlands",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U, cost.B}),
			Types:      []types.Card{types.Enchantment},
			Colors:     []color.Color{color.Black, color.Blue},
			OracleText: floodedWoodlandsOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text:           floodedWoodlandsOracleText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:                   game.RuleEffectAttackTaxPerCreature,
					AffectedPlayer:         game.PlayerAny,
					AffectedSelection:      game.Selection{ColorsAny: []color.Color{color.Green}},
					AttackTaxSacrificeType: types.Land,
				}},
			}},
		},
	}
}
