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
	exaltedSunbornOracleID = "43febbcd-ecbe-4edb-ad90-7fc6dc381d05"
	exaltedSunbornFlying   = "Flying, lifelink"
	exaltedSunbornTokens   = "If one or more tokens would be created under your control, twice that many of those tokens are created instead."
	exaltedSunbornWarp     = "Warp {1}{W} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)"
)

var ExaltedSunborn = cardset.Entry{
	OracleID: exaltedSunbornOracleID,
	Name:     "Exalted Sunborn",
	New:      newExaltedSunborn,
	Verification: "mtg/rules/exalted_sunborn_test.go: " +
		"TestExaltedSunbornWarpTokenReplacementAndKeywords",
}

func newExaltedSunborn() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Exalted Sunborn",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W, cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Angel, types.Wizard},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: exaltedSunbornFlying + "\n" + exaltedSunbornTokens + "\n" + exaltedSunbornWarp,
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.O(1), cost.W}),
			},
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.LifelinkStaticBody,
			},
			ReplacementAbilities: []game.ReplacementAbility{
				game.TokenCreationReplacement(exaltedSunbornTokens, 2, game.TriggerControllerYou),
			},
		},
	}
}
