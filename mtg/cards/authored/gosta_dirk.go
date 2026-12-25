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

const gostaDirkOracleID = "fb966147-1d60-4150-b4e7-acf301b2d067"

var GostaDirk = cardset.Entry{
	OracleID:     gostaDirkOracleID,
	Name:         "Gosta Dirk",
	New:          newGostaDirk,
	Verification: "mtg/rules/gosta_dirk_test.go: TestGostaDirkScenario/Gosta_Dirk",
}

func newGostaDirk() *game.CardDef {
	const islandwalkText = "Creatures with islandwalk can be blocked as though they didn't have islandwalk."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Blue),
		CardFace: game.CardFace{
			Name:       "Gosta Dirk",
			OracleText: "First strike\n" + islandwalkText,
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W, cost.W, cost.U, cost.U}),
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Warrior},
			Colors:     []color.Color{color.White, color.Blue},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{
				game.FirstStrikeStaticBody,
				{
					Text:           islandwalkText,
					ZoneOfFunction: zone.Battlefield,
					RuleEffects: []game.RuleEffect{{
						Kind: game.RuleEffectCanBeBlockedAsThoughNoIslandwalk,
					}},
				},
			},
		},
	}
}
