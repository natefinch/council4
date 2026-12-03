package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const wallOfGlareBlockText = "This creature can block any number of creatures."

var WallOfGlare = cardset.Entry{
	OracleID: "a59897cb-7ead-494a-a1d0-c9baf79bf18b",
	Name:     "Wall of Glare",
	New:      newWallOfGlare,
	Verification: "mtg/rules/wall_of_glare_test.go: " +
		"TestWallOfGlarePaysManaCannotAttackAndBlocksAnyNumber; " +
		"printing 5f159193-fcf8-437c-b14a-06718a446a5c; CR " +
		"2026-09-25/2026-11-06, 506.1, 508.1a, 509.1a-c, 509.1g-h, 702.3a-b",
}

func newWallOfGlare() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Wall of Glare",
			OracleText: "Defender (This creature can't attack.)\n" + wallOfGlareBlockText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Wall},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 0}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				game.DefenderStaticBody,
				{
					Text: wallOfGlareBlockText,
					RuleEffects: []game.RuleEffect{{
						Kind:           game.RuleEffectCanBlockAnyNumber,
						AffectedSource: true,
					}},
				},
			},
		},
	}
}
