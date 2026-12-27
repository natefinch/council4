package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const fierceInvocationOracleID = "4e75fc29-68e3-41a9-9f59-adb4460663b2"
const fierceInvocationOracleText = "Manifest the top card of your library, then put two +1/+1 counters on it. (To manifest a card, put it onto the battlefield face down as a 2/2 creature. Turn it face up any time for its mana cost if it's a creature card.)"

var FierceInvocation = cardset.Entry{
	OracleID: fierceInvocationOracleID,
	Name:     "Fierce Invocation",
	New:      newFierceInvocation,
	Verification: "mtg/rules/fierce_invocation_test.go: " +
		"TestFierceInvocationScenario",
}

func newFierceInvocation() *game.CardDef {
	const manifestedPermanent = "fierce-invocation-manifested-permanent"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:     "Fierce Invocation",
			ManaCost: opt.Val(cost.Mana{cost.O(4), cost.R}),
			Colors:   []color.Color{color.Red},
			Types:    []types.Card{types.Sorcery},
			SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{
				{Primitive: game.Manifest{PublishLinked: game.LinkedKey(manifestedPermanent)}},
				{Primitive: game.AddCounter{
					Amount:      game.Fixed(2),
					Object:      game.LinkedObjectReference(manifestedPermanent),
					CounterKind: counter.PlusOnePlusOne,
				}},
			}}.Ability()),
			OracleText: fierceInvocationOracleText,
		},
	}
}

const wildcallOracleID = "d96ac790-428b-4a64-8dbd-6baa73eb6210"
const wildcallOracleText = "Manifest the top card of your library, then put X +1/+1 counters on it. (To manifest a card, put it onto the battlefield face down as a 2/2 creature. Turn it face up any time for its mana cost if it's a creature card.)"

var Wildcall = cardset.Entry{
	OracleID: wildcallOracleID,
	Name:     "Wildcall",
	New:      newWildcall,
	Verification: "mtg/rules/wildcall_test.go: " +
		"TestWildcallScenario",
}

func newWildcall() *game.CardDef {
	const manifestedPermanent = "wildcall-manifested-permanent"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:     "Wildcall",
			ManaCost: opt.Val(cost.Mana{cost.X, cost.G, cost.G}),
			Colors:   []color.Color{color.Green},
			Types:    []types.Card{types.Sorcery},
			SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{
				{Primitive: game.Manifest{PublishLinked: game.LinkedKey(manifestedPermanent)}},
				{Primitive: game.AddCounter{
					Amount:      game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
					Object:      game.LinkedObjectReference(manifestedPermanent),
					CounterKind: counter.PlusOnePlusOne,
				}},
			}}.Ability()),
			OracleText: wildcallOracleText,
		},
	}
}
