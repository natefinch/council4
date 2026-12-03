package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const palaceGuardText = "This creature can block any number of creatures."

var PalaceGuard = cardset.Entry{
	OracleID: "5c92f375-ae6a-4be5-a499-ab87d6bdc49b",
	Name:     "Palace Guard",
	New:      newPalaceGuard,
	Verification: "mtg/rules/palace_guard_test.go: TestPalaceGuardPaysManaThenBlocksAnyNumber; " +
		"printing 51e73c28-bf82-413e-bec2-adbb52fa6993; CR 2026-11-06 " +
		"506.1, 509.1a-c, 509.1g-h",
}

func newPalaceGuard() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Palace Guard",
			OracleText: palaceGuardText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{{
				Text: palaceGuardText,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCanBlockAnyNumber,
					AffectedSource: true,
				}},
			}},
		},
	}
}
