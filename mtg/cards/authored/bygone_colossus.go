package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var BygoneColossus = cardset.Entry{
	OracleID:     "1bd584d5-4e11-428c-b51e-462e4292b07f",
	Name:         "Bygone Colossus",
	New:          newBygoneColossus,
	Verification: "mtg/rules/bygone_colossus_test.go: TestBygoneColossusWarpThenLaterCast",
}

func newBygoneColossus() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name:       "Bygone Colossus",
			ManaCost:   opt.Val(cost.Mana{cost.O(9)}),
			Types:      []types.Card{types.Artifact, types.Creature},
			Subtypes:   []types.Sub{types.Robot, types.Giant},
			Power:      opt.Val(game.PT{Value: 9}),
			Toughness:  opt.Val(game.PT{Value: 9}),
			OracleText: "Warp {3} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)",
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.O(3)}),
			},
		},
	}
}
