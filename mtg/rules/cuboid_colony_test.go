package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned printing 6384d135-7780-4d75-9e95-71bce506948e,
// Oracle ID 20f3388f-0931-4a09-bcda-96deb01e1787: {G}{U}, Creature — Insect,
// 1/1; “Flash / Flying, trample / Increment (Whenever you cast a spell, if
// the amount of mana you spent is greater than this creature's power or
// toughness, put a +1/+1 counter on this creature.)” Retrieved five WotC
// rulings dated 2026-03-20 from
// https://api.scryfall.com/cards/6384d135-7780-4d75-9e95-71bce506948e/rulings:
// compare actual mana spent to either current stat at cast and again on
// resolution; a changed lower stat may switch from power to toughness; only a
// creature triggers/resolves Increment; and Increment resolves before its
// triggering spell, even if that spell leaves the stack. Read the official
// Wizards Comprehensive Rules effective 2026-09-25 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx,
// sections 601.2f-i, 603.2-603.4, 702.8a, 702.9a-b, 702.19a-b, 702.191a-b,
// 107.1b, 208.1/208.3, 122.1/122.1a, and 613.4c. They require payment to be
// recorded before cast triggers, the intervening-if condition at trigger and
// resolution, a creature source and strict greater-than against power OR
// toughness, +1/+1 counters modifying both stats, Flash timing, flying's
// blocking restriction, and trample excess damage assignment.
func TestCuboidColonyIncrementDynamicThresholdAtTrigger(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := cards.NewDefaultRegistry().Lookup("Cuboid Colony")
	if def == nil {
		t.Fatal("default registry has no Cuboid Colony")
	}

	colonyID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	manaBefore := g.Players[game.Player1].ManaPool.Total()
	g.Turn.ActivePlayer = game.Player2
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone
	g.Turn.PriorityPlayer = game.Player1
	if !engine.applyAction(g, game.Player1, action.CastSpell(colonyID, nil, 0, nil)) {
		t.Fatal("could not cast Cuboid Colony with Flash during an opponent's main phase")
	}
	if spent := manaBefore - g.Players[game.Player1].ManaPool.Total(); spent != 2 {
		t.Fatalf("Cuboid Colony spent %d mana, want its {G}{U} cost of 2", spent)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	colony := permanentForCard(g, colonyID)
	if colony == nil {
		t.Fatal("Cuboid Colony did not resolve onto the battlefield")
	}
	for _, keyword := range []game.Keyword{game.Flash, game.Flying, game.Trample} {
		if !hasKeyword(g, colony, keyword) {
			t.Errorf("Cuboid Colony lacks its printed %v ability", keyword)
		}
	}

	spell := &game.CardDef{CardFace: game.CardFace{
		Name:     "Two-mana instant",
		ManaCost: opt.Val(cost.Mana{cost.O(1), cost.U}),
		Types:    []types.Card{types.Instant},
	}}
	spellID := addCardToHand(g, game.Player1, spell)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	manaBefore = g.Players[game.Player1].ManaPool.Total()
	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
		t.Fatal("could not cast the two-mana instant that should trigger Increment")
	}
	if spent := manaBefore - g.Players[game.Player1].ManaPool.Total(); spent != 2 {
		t.Fatalf("triggering spell spent %d mana, want 2", spent)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("spending two mana while Cuboid Colony is 1/1 did not trigger Increment")
	}
	top, ok := g.Stack.Peek()
	if !ok || top.Kind != game.StackTriggeredAbility || top.SourceID != colony.ObjectID {
		t.Fatal("Increment was not placed above its triggering spell")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := colony.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("Cuboid Colony received %d +1/+1 counters, want 1", got)
	}
	if top, ok := g.Stack.Peek(); !ok || top.Kind != game.StackSpell {
		t.Fatal("the triggering spell did not remain below the resolved Increment ability")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if _, ok := g.Stack.Peek(); ok {
		t.Fatal("the triggering instant remained on the stack after resolution")
	}
}
