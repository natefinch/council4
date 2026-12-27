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

const scarscaleRitualOracleID = "367ec7c5-8c76-4af6-b941-a3a8c2ff67ff"

const (
	scarscaleRitualCostText = "Put a -1/-1 counter on a creature you control"
	scarscaleRitualDrawText = "Draw two cards."
)

var ScarscaleRitual = cardset.Entry{
	OracleID: scarscaleRitualOracleID,
	Name:     "Scarscale Ritual",
	New:      newScarscaleRitual,
	Verification: "mtg/rules/put_counter_spell_cost_test.go: " +
		"TestScarscaleRitualCostAndDraw",
}

func newScarscaleRitual() *game.CardDef {
	const oracleText = "As an additional cost to cast this spell, put a -1/-1 counter on a creature you control.\nDraw two cards."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black),
		CardFace: game.CardFace{
			Name:       "Scarscale Ritual",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.HybridMana(mana.U, mana.B)}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue, color.Black},
			OracleText: oracleText,
			AdditionalCosts: []cost.Additional{{
				Kind: cost.AdditionalPutCounterOnPermanent, Text: scarscaleRitualCostText, Amount: 1,
				CounterKind: counter.MinusOneMinusOne, MatchPermanentType: true, PermanentType: types.Creature,
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: scarscaleRitualDrawText,
				Sequence: []game.Instruction{{
					Primitive: game.Draw{Amount: game.Fixed(2), Player: game.ControllerReference()},
				}},
			}.Ability()),
		},
	}
}
