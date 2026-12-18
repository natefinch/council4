package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	shrewdHatchlingOracleID = "011371f0-a7f1-47a5-9883-22a14cfe4de9"
	shrewdHatchlingEnters   = "This creature enters with four -1/-1 counters on it."
	shrewdHatchlingBlocks   = "{U/R}: Target creature can't block this creature this turn."
	shrewdHatchlingBlue     = "Whenever you cast a blue spell, remove a -1/-1 counter from this creature."
	shrewdHatchlingRed      = "Whenever you cast a red spell, remove a -1/-1 counter from this creature."
)

var ShrewdHatchling = cardset.Entry{
	OracleID: shrewdHatchlingOracleID,
	Name:     "Shrewd Hatchling",
	New:      newShrewdHatchling,
	Verification: "mtg/rules/shrewd_hatchling_test.go: " +
		"TestShrewdHatchlingCountersActivationAndDoubleColorCast",
}

func newShrewdHatchling() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Red),
		CardFace: game.CardFace{
			Name:       "Shrewd Hatchling",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.HybridMana(mana.U, mana.R)}),
			Colors:     []color.Color{color.Blue, color.Red},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Elemental")},
			Power:      opt.Val(game.PT{Value: 6}),
			Toughness:  opt.Val(game.PT{Value: 6}),
			OracleText: shrewdHatchlingEnters + "\n" + shrewdHatchlingBlocks + "\n" + shrewdHatchlingBlue + "\n" + shrewdHatchlingRed,
			ReplacementAbilities: []game.ReplacementAbility{
				game.EntersWithCountersReplacement(shrewdHatchlingEnters, game.CounterPlacement{
					Kind: counter.MinusOneMinusOne, Amount: 4,
				}),
			},
			ActivatedAbilities: []game.ActivatedAbility{
				targetCantBlockThisSourceAbility(shrewdHatchlingBlocks,
					cost.Mana{cost.HybridMana(mana.U, mana.R)}),
			},
			TriggeredAbilities: []game.TriggeredAbility{
				shrewdHatchlingCastColorTrigger(shrewdHatchlingBlue, color.Blue),
				shrewdHatchlingCastColorTrigger(shrewdHatchlingRed, color.Red),
			},
		},
	}
}

func shrewdHatchlingCastColorTrigger(text string, spellColor color.Color) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: text,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhenever,
			Pattern: game.TriggerPattern{
				Event:  game.EventSpellCast,
				Player: game.TriggerPlayerYou,
				CardSelection: game.Selection{
					ColorsAny: []color.Color{spellColor},
				},
			},
		},
		Content: game.Mode{
			Text: text,
			Sequence: []game.Instruction{{Primitive: game.RemoveCounter{
				Amount: game.Fixed(1), Object: game.SourcePermanentReference(),
				CounterKind: counter.MinusOneMinusOne,
			}}},
		}.Ability(),
	}
}
