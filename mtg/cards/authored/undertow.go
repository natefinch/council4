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

const undertowOracleID = "1dc51112-ee5d-492a-9c79-80ebcad60bc8"
const undertowText = "Creatures with islandwalk can be blocked as though they didn't have islandwalk."

var Undertow = cardset.Entry{
	OracleID: undertowOracleID,
	Name:     "Undertow",
	New:      newUndertow,
	Verification: "mtg/rules/undertow_test.go: TestUndertowMakesIslandwalkersBlockable/Undertow; " +
		"printing cf05e5c9-b7e4-4bd8-ab73-b54565710527; CR 2026-11-06 " +
		"509.1a-b, 604.1-2, 609.4, 611.1, 611.3a-b, 613.1f, 702.14a-e",
}

func newUndertow() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Undertow",
			OracleText: undertowText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Enchantment},
			Colors:     []color.Color{color.Blue},
			StaticAbilities: []game.StaticAbility{{
				Text:           undertowText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind: game.RuleEffectCanBeBlockedAsThoughNoIslandwalk,
				}},
			}},
		},
	}
}
