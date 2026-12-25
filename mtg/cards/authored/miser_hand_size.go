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
	locustMiserText = "Each opponent's maximum hand size is reduced by two."
	gnatMiserText   = "Each opponent's maximum hand size is reduced by one."
)

var LocustMiser = cardset.Entry{
	OracleID: "75a53a88-51a5-4c76-9f67-ee94c3065b98",
	Name:     "Locust Miser",
	New:      newLocustMiser,
	Verification: "mtg/rules/opponent_hand_size_reduction_test.go: TestLocustMiserReducesEachOpponentsMaximumHandSize; " +
		"printing 55bf4dda-0ce8-4e35-88d9-18a22400e6cb; " +
		"CR 2026-11-06 102.2-3, 302.1-2, 402.2, 514.1, 601.2, 604.1-2, 608.3a, 611.3a-b, 613.7-8, 613.11, 806.1, Glossary (Opponent)",
}

var GnatMiser = cardset.Entry{
	OracleID: "cfb5da72-9f00-4ae2-8d59-f997faab451b",
	Name:     "Gnat Miser",
	New:      newGnatMiser,
	Verification: "mtg/rules/opponent_hand_size_reduction_test.go: TestGnatMiserReducesEachOpponentsMaximumHandSize; " +
		"printing f1c51ee1-d6f6-42d7-9be6-fe3f982984ba; " +
		"CR 2026-11-06 102.2-3, 302.1-2, 402.2, 514.1, 601.2, 604.1-2, 608.3a, 611.3a-b, 613.7-8, 613.11, 806.1, Glossary (Opponent)",
}

func newLocustMiser() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Locust Miser",
			OracleText: locustMiserText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B, cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Rat", "Shaman"},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{{
				Text: locustMiserText,
				RuleEffects: []game.RuleEffect{{
					Kind:                  game.RuleEffectReduceMaximumHandSize,
					AffectedPlayer:        game.PlayerOpponent,
					MaximumHandSizeAmount: 2,
				}},
			}},
		},
	}
}

func newGnatMiser() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Gnat Miser",
			OracleText: gnatMiserText,
			ManaCost:   opt.Val(cost.Mana{cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Rat", "Shaman"},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{{
				Text: gnatMiserText,
				RuleEffects: []game.RuleEffect{{
					Kind:                  game.RuleEffectReduceMaximumHandSize,
					AffectedPlayer:        game.PlayerOpponent,
					MaximumHandSizeAmount: 1,
				}},
			}},
		},
	}
}
