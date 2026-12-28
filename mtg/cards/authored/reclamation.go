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

const reclamationOracleID = "ff942899-a70d-4fca-b125-9712aa635fff"

const reclamationOracleText = "Black creatures can't attack unless their controller sacrifices a land of their choice for each black creature they control that's attacking. (This cost is paid as attackers are declared.)"

var Reclamation = cardset.Entry{
	OracleID: reclamationOracleID,
	Name:     "Reclamation",
	New:      newReclamation,
	Verification: "mtg/rules/reclamation_test.go: " +
		"TestReclamationSacrificesLandPerAttackingBlackCreature/Reclamation; " +
		"printing ca335f4f-d345-4eb9-9bc6-74595c501078; Scryfall rulings retrieved " +
		"2026-12-28: empty; CR 2026-11-06 105.2, 118.3, 118.11, 400.7, " +
		"508.1a-m, 613.1e, 701.21a",
}

func newReclamation() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.White),
		CardFace: game.CardFace{
			Name:       "Reclamation",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G, cost.W}),
			Types:      []types.Card{types.Enchantment},
			Colors:     []color.Color{color.Green, color.White},
			OracleText: reclamationOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text:           reclamationOracleText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:                   game.RuleEffectAttackTaxPerCreature,
					AffectedPlayer:         game.PlayerAny,
					AffectedSelection:      game.Selection{ColorsAny: []color.Color{color.Black}},
					AttackTaxSacrificeType: types.Land,
				}},
			}},
		},
	}
}
