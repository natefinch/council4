package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const ironfistCrusherBlocksText = "This creature can block any number of creatures."
const ironfistCrusherMorphText = "Morph {3}{W}"

var IronfistCrusher = cardset.Entry{
	OracleID: "ba4c9337-4cdf-44d8-849b-ffd808e5407d",
	Name:     "Ironfist Crusher",
	New:      newIronfistCrusher,
	Verification: "mtg/rules/ironfist_crusher_test.go: TestIronfistCrusherMorphCastTurnsFaceUpThenBlocksAnyNumber; " +
		"printing c7284e32-de54-4c83-a7de-7b249c47319a; CR 2026-11-06 " +
		"509.1a-c, 509.1g-h, 601.2a-b/f-h, 702.37a/c-e, 708.2/4-8",
}

func newIronfistCrusher() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Ironfist Crusher",
			OracleText: ironfistCrusherBlocksText + "\n" + ironfistCrusherMorphText + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{
				{
					Text: ironfistCrusherBlocksText,
					RuleEffects: []game.RuleEffect{{
						Kind:           game.RuleEffectCanBlockAnyNumber,
						AffectedSource: true,
					}},
				},
				{
					Text: ironfistCrusherMorphText,
					KeywordAbilities: []game.KeywordAbility{
						game.MorphKeyword{Cost: cost.Mana{cost.O(3), cost.W}},
					},
				},
			},
		},
	}
}
