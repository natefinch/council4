package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var SpiderIslanders = cardset.Entry{
	OracleID: "2d1a15dc-3123-4425-b036-a3b5a83fcdf8",
	Name:     "Spider-Islanders",
	New:      newSpiderIslanders,
	Verification: "mtg/rules/spider_islanders_test.go: " +
		"TestSpiderIslandersMayhemCastFromGraveyardEntersBattlefield; " +
		"printing c9132e45-4ddb-4565-ac45-86f1ecc6230d; Scryfall rulings " +
		"retrieved 2026-12-04 (2); CR 2026-11-06 400.7, 601.2a-b/f-i, " +
		"601.3, 118.9a-d, 302.2, 702.187a-c",
}

func newSpiderIslanders() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Spider-Islanders",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.R}),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Spider, types.Horror, types.Citizen},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: "Mayhem {1}{R} (You may cast this card from your graveyard for {1}{R} if you discarded it this turn. Timing rules still apply.)",
			AlternativeCosts: []cost.Alternative{
				cost.MayhemAlternative(cost.Mana{cost.O(1), cost.R}),
			},
		},
	}
}
