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

const quagmireOracleID = "0fb54ed7-4c64-4029-b52d-2bf5343e7426"
const quagmireText = "Creatures with swampwalk can be blocked as though they didn't have swampwalk."

var Quagmire = cardset.Entry{
	OracleID: quagmireOracleID,
	Name:     "Quagmire",
	New:      newQuagmire,
	Verification: "mtg/rules/quagmire_test.go: TestQuagmireCanBeBlockedAsThoughNoSwampwalk/Quagmire; " +
		"printing 94e2aa9e-af6a-41c6-99a8-ca9335730ddb; CR 2026-11-06 " +
		"509.1b-c, 604.1-2, 611.3a-b, 702.14a-d",
}

func newQuagmire() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Quagmire",
			OracleText: quagmireText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:      []types.Card{types.Enchantment},
			Colors:     []color.Color{color.Black},
			StaticAbilities: []game.StaticAbility{{
				Text:           quagmireText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind: game.RuleEffectCanBeBlockedAsThoughNoSwampwalk,
				}},
			}},
		},
	}
}
