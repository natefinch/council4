package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const fortuneThiefText = "Damage that would reduce your life total to less than 1 reduces it to 1 instead.\n" +
	"Morph {R}{R} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)"

var FortuneThief = cardset.Entry{
	OracleID: "860add4f-8fe4-4441-b394-f3a48d610b90",
	Name:     "Fortune Thief",
	New:      newFortuneThief,
	Verification: "mtg/rules/fortune_thief_test.go: " +
		"TestFortuneThiefMorphsAndKeepsItsControllerAtOneFromDamage; " +
		"printing b9700b3c-c309-4305-8761-3cf3ec902639; CR 2026-11-06 " +
		"119.2-4/6, 120.3a/f, 120.4b-d, 614.1, 615.12, 702.37a/c/e, " +
		"116.2b, 708.2/4-8",
}

func newFortuneThief() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Fortune Thief",
			OracleText: fortuneThiefText,
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Rogue},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 0}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			ReplacementAbilities: []game.ReplacementAbility{
				game.DamageLifeFloorReplacement("Damage that would reduce your life total to less than 1 reduces it to 1 instead."),
			},
			StaticAbilities: []game.StaticAbility{
				{
					Text: "Morph {R}{R}",
					KeywordAbilities: []game.KeywordAbility{
						game.MorphKeyword{Cost: cost.Mana{cost.R, cost.R}},
					},
				},
			},
		},
	}
}
