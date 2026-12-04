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
	zanamDjinnOracleID   = "049fc248-4e46-43de-986d-fa023a3e8792"
	zanamDjinnDominance  = "This creature gets -2/-2 as long as blue is the most common color among all permanents or is tied for most common."
	zanamDjinnOracleText = "Flying\n" + zanamDjinnDominance
)

var ZanamDjinn = cardset.Entry{
	OracleID: zanamDjinnOracleID,
	Name:     "Zanam Djinn",
	Verification: "mtg/rules/color_dominance_test.go: " +
		"TestZanamDjinnMostCommonPermanentColor; printing 57a3c1d5-0ca8-443b-ae7a-66e0363e377b; " +
		"CR 2026-09-25 105.1-3, 110.1, 604.1-2, 611.3, 613.1e, 613.4c, 702.26b",
	New: newZanamDjinn,
}

func newZanamDjinn() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Zanam Djinn",
			OracleText: zanamDjinnOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Djinn},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 6}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				{
					Text:      zanamDjinnDominance,
					Condition: opt.Val(game.Condition{MostCommonPermanentColor: opt.Val(color.Blue)}),
					ContinuousEffects: []game.ContinuousEffect{{
						Layer: game.LayerPowerToughnessModify, AffectedSource: true, PowerDelta: -2, ToughnessDelta: -2,
					}},
				},
			},
		},
	}
}
