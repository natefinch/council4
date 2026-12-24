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
	thoughtEaterReduction    = "Your maximum hand size is reduced by three."
	thoughtNibblerReduction  = "Your maximum hand size is reduced by two."
	thoughtDevourerReduction = "Your maximum hand size is reduced by four."
)

var ThoughtEater = cardset.Entry{
	OracleID: "88e18dc9-8b11-4369-9860-a687925cdcb4",
	Name:     "Thought Eater",
	New:      newThoughtEater,
	Verification: "mtg/rules/thought_eaters_test.go: TestThoughtCardsEachReduceItsControllersMaximumHandSize/ThoughtEater; " +
		"printing 4e05f63c-f93d-44b9-98e9-c5e3e3aad6b9; " +
		"CR 2026-11-06 302.1-2, 402.2, 514.1, 604.1-2, 611.3a-b, 613.11, 702.9b",
}

var ThoughtNibbler = cardset.Entry{
	OracleID: "9a640695-fc17-4ccc-ac88-ce48b6c6ad53",
	Name:     "Thought Nibbler",
	New:      newThoughtNibbler,
	Verification: "mtg/rules/thought_eaters_test.go: TestThoughtCardsEachReduceItsControllersMaximumHandSize/ThoughtNibbler; " +
		"printing 7284a7fd-cda8-43ac-b119-ad47b33c2ec4; " +
		"CR 2026-11-06 302.1-2, 402.2, 514.1, 604.1-2, 611.3a-b, 613.11, 702.9b",
}

var ThoughtDevourer = cardset.Entry{
	OracleID: "e5106a2d-caca-4519-a1a1-eabaec4005df",
	Name:     "Thought Devourer",
	New:      newThoughtDevourer,
	Verification: "mtg/rules/thought_eaters_test.go: TestThoughtCardsEachReduceItsControllersMaximumHandSize/ThoughtDevourer; " +
		"printing ba7a96ee-e2d1-4d76-a09e-d6868ddd9282; " +
		"CR 2026-11-06 302.1-2, 402.2, 514.1, 604.1-2, 611.3a-b, 613.11, 702.9b",
}

func newThoughtEater() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Thought Eater",
			OracleText: "Flying\n" + thoughtEaterReduction,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Beast"},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				{
					Text: thoughtEaterReduction,
					RuleEffects: []game.RuleEffect{{
						Kind:                  game.RuleEffectReduceMaximumHandSize,
						AffectedPlayer:        game.PlayerYou,
						MaximumHandSizeAmount: 3,
					}},
				},
			},
		},
	}
}

func newThoughtNibbler() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Thought Nibbler",
			OracleText: "Flying\n" + thoughtNibblerReduction,
			ManaCost:   opt.Val(cost.Mana{cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Beast"},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				{
					Text: thoughtNibblerReduction,
					RuleEffects: []game.RuleEffect{{
						Kind:                  game.RuleEffectReduceMaximumHandSize,
						AffectedPlayer:        game.PlayerYou,
						MaximumHandSizeAmount: 2,
					}},
				},
			},
		},
	}
}

func newThoughtDevourer() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Thought Devourer",
			OracleText: "Flying\n" + thoughtDevourerReduction,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U, cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Beast"},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				{
					Text: thoughtDevourerReduction,
					RuleEffects: []game.RuleEffect{{
						Kind:                  game.RuleEffectReduceMaximumHandSize,
						AffectedPlayer:        game.PlayerYou,
						MaximumHandSizeAmount: 4,
					}},
				},
			},
		},
	}
}
