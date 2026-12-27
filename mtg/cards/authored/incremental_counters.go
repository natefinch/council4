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

var IncrementalBlight = cardset.Entry{
	OracleID: "159cd205-6afc-4d8c-a4b9-501911a9c345",
	Name:     "Incremental Blight",
	New:      newIncrementalBlight,
	Verification: "mtg/rules/incremental_counters_test.go: " +
		"TestIncrementalCounters/Incremental_Blight",
}

var IncrementalGrowth = cardset.Entry{
	OracleID: "802ff367-e52e-4f79-aa0f-96c45fe477a0",
	Name:     "Incremental Growth",
	New:      newIncrementalGrowth,
	Verification: "mtg/rules/incremental_counters_test.go: " +
		"TestIncrementalCounters/Incremental_Growth",
}

func incrementalCounterSpell(name, text string, cardColor color.Color, manaCost cost.Mana, kind counter.Kind) *game.CardDef {
	secondTarget := creatureTarget()
	secondTarget.DistinctFromPriorTargets = true
	thirdTarget := creatureTarget()
	thirdTarget.DistinctFromPriorTargets = true

	targets := []game.TargetSpec{creatureTarget(), secondTarget, thirdTarget}
	amounts := [...]int{1, 2, 3}
	instructions := make([]game.Instruction, 0, len(amounts))
	for index, amount := range amounts {
		instructions = append(instructions, game.Instruction{
			Primitive: game.AddCounter{
				Amount:      game.Fixed(amount),
				Object:      game.TargetPermanentReference(index),
				CounterKind: kind,
			},
		})
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: text,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{cardColor},
			SpellAbility: opt.Val(game.Mode{
				Text:     text,
				Targets:  targets,
				Sequence: instructions,
			}.Ability()),
		},
	}
}

func newIncrementalBlight() *game.CardDef {
	const text = "Put a -1/-1 counter on target creature, two -1/-1 counters on another target creature, and three -1/-1 counters on a third target creature."
	return incrementalCounterSpell(
		"Incremental Blight", text, color.Black,
		cost.Mana{cost.O(3), cost.B, cost.B}, counter.MinusOneMinusOne,
	)
}

func newIncrementalGrowth() *game.CardDef {
	const text = "Put a +1/+1 counter on target creature, two +1/+1 counters on another target creature, and three +1/+1 counters on a third target creature."
	return incrementalCounterSpell(
		"Incremental Growth", text, color.Green,
		cost.Mana{cost.O(3), cost.G, cost.G}, counter.PlusOnePlusOne,
	)
}
