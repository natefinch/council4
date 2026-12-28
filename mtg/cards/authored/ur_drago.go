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

const urDragoOracleID = "537162d5-a2c2-4ad4-9fae-d2ec7a269dcc"
const urDragoSwampwalkText = "Creatures with swampwalk can be blocked as though they didn't have swampwalk."

var UrDrago = cardset.Entry{
	OracleID: urDragoOracleID,
	Name:     "Ur-Drago",
	New:      newUrDrago,
	Verification: "mtg/rules/ur_drago_test.go: TestUrDragoScenario/Ur-Drago; " +
		"printing 81a40f34-fc26-4d05-9c52-6ffbf1766a3b; CR 302.1-2, 302.7, " +
		"509.1a-b, 510.4, 601.2f-h, 604.1-2, 611.3a-b, 702.7a-b, 702.14a-e",
}

func newUrDrago() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Blue),
		CardFace: game.CardFace{
			Name:       "Ur-Drago",
			OracleText: "First strike\n" + urDragoSwampwalkText,
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U, cost.U, cost.B, cost.B}),
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elemental},
			Colors:     []color.Color{color.Black, color.Blue},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{
				game.FirstStrikeStaticBody,
				{
					Text:           urDragoSwampwalkText,
					ZoneOfFunction: zone.Battlefield,
					RuleEffects: []game.RuleEffect{{
						Kind: game.RuleEffectCanBeBlockedAsThoughNoSwampwalk,
					}},
				},
			},
		},
	}
}
