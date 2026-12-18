package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var RedTigerMechan = cardset.Entry{
	OracleID:     "94c9aea7-564d-4fc8-ae14-7b22cba18b95",
	Name:         "Red Tiger Mechan",
	New:          newRedTigerMechan,
	Verification: "mtg/rules/red_tiger_mechan_test.go: TestRedTigerMechanWarpThenLaterCastAndHaste/Red_Tiger_Mechan",
}

func newRedTigerMechan() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Red Tiger Mechan",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.R}),
			Types:      []types.Card{types.Artifact, types.Creature},
			Subtypes:   []types.Sub{types.Robot, types.Cat},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: "Haste\nWarp {1}{R} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)",
			StaticAbilities: []game.StaticAbility{
				game.HasteStaticBody,
			},
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.O(1), cost.R}),
			},
		},
	}
}
