package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Knight Luminary Oracle ID 11809d9b-30f3-49d5-9119-e45b4de044c8, printing
// revision 34334971-c1b7-4506-a6dd-77f66b3ae4e7, released 2025-08-01. Scryfall
// card record retrieved 2026-12-16: {3}{W}, Creature — Human Knight 3/2,
// "When this creature enters, create a 1/1 white Human Soldier creature token.
// Warp {1}{W} (You may cast this card from your hand for its warp cost. Exile
// this creature at the beginning of the next end step, then you may cast it
// from exile on a later turn.)" Rulings URI
// https://api.scryfall.com/cards/34334971-c1b7-4506-a6dd-77f66b3ae4e7/rulings
// returned zero rulings on 2026-12-16. Official Wizards Comprehensive Rules,
// effective 2026-11-06, verified at
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 117.1a; 601.2b, 601.2f-h, 601.3; 514.1-3; 603.7a-c; 702.185a. Warp is an
// alternative cost for a hand cast. Paying it creates a delayed ability for
// the permanent the spell becomes, exiling that object at the next end step;
// its owner may cast the card after that turn ends if it remains exiled, under
// normal timing and costs.
func TestKnightLuminaryWarpAndLaterCast(t *testing.T) {
	engine, g := NewEngine(nil), game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	card := addCardToHand(g, game.Player1, authored.KnightLuminary.New())
	fuseAddMana(g, game.Player1, mana.C, mana.W)
	agents := warpAgents("Warp")

	if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), agents, &TurnLog{}) {
		t.Fatal("Knight Luminary could not be cast from hand for Warp")
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Warp cast = %+v, mana = %d; want {1}{W} paid", spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, agents)

	permanent := permanentForCard(g, card)
	soldier := newestTokenNamed(g, "Human Soldier")
	if permanent == nil || soldier == nil || soldier.TokenDef == nil {
		t.Fatal("Knight Luminary did not enter and create its Human Soldier token")
	}
	tokenDef := soldier.TokenDef
	if tokenDef.Power != opt.Val(game.PT{Value: 1}) || tokenDef.Toughness != opt.Val(game.PT{Value: 1}) ||
		!slices.Equal(tokenDef.Colors, []color.Color{color.White}) ||
		!slices.Equal(tokenDef.Types, []types.Card{types.Creature}) ||
		!slices.Equal(tokenDef.Subtypes, []types.Sub{types.Human, types.Soldier}) {
		t.Fatalf("created token definition = %+v; want a 1/1 white Human Soldier", tokenDef.CardFace)
	}

	blitzEndStep(engine, g)
	if g.Stack.Size() != 1 || permanentForCard(g, card) != permanent {
		t.Fatal("Warp's next-end-step exile did not trigger for the Knight Luminary permanent")
	}
	resolveStackWithTriggers(engine, g, agents)
	if permanentForCard(g, card) != nil || !g.Players[game.Player1].Exile.Contains(card) ||
		g.Players[game.Player1].Exile.IsFaceDown(card) {
		t.Fatal("Warp did not exile Knight Luminary face up")
	}

	g.Turn.TurnNumber++
	setSorceryTiming(g, game.Player1)
	fuseAddMana(g, game.Player1, mana.W, mana.C, mana.C, mana.C)
	recast := action.CastSpellFromZone(card, zone.Exile, nil, 0, nil)
	if !engine.applyActionWithChoices(g, game.Player1, recast, agents, &TurnLog{}) {
		t.Fatal("Knight Luminary's owner could not cast it from exile on a later turn")
	}
	spell, ok = g.Stack.Peek()
	if !ok || spell.Warped || spell.AlternativeCost != 0 || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("later cast = %+v, mana = %d; want its normal {3}{W} cost",
			spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, agents)

	soldierCount := 0
	for _, permanent := range g.Battlefield {
		if permanent.Token && permanent.TokenDef != nil && permanent.TokenDef.Name == "Human Soldier" {
			soldierCount++
		}
	}
	if permanentForCard(g, card) == nil || soldierCount != 2 {
		t.Fatalf("later normal cast did not keep Knight Luminary and create its second Soldier: battlefield=%+v", g.Battlefield)
	}
	blitzEndStep(engine, g)
	if g.Stack.Size() != 0 || permanentForCard(g, card) == nil {
		t.Fatal("the later non-Warp cast incorrectly scheduled another end-step exile")
	}
}
