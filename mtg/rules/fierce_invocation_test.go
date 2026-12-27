package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Fate Reforged #98, printing 0137de04-9fd7-41b0-b497-163e6e93432b
// (Oracle 4e75fc29-68e3-41a9-9f59-adb4460663b2); pinned corpus text verified.
// https://api.scryfall.com/cards/0137de04-9fd7-41b0-b497-163e6e93432b/rulings
// returned WotC rulings dated 2014-11-24. Official Magic Comprehensive Rules,
// edition 2026-11-06 (https://magic.wizards.com/en/rules; TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// read 401.2 (library order/top card), 701.40a-b (manifest makes that card a
// face-down 2/2 permanent), and 122.1a/122.6 (+1/+1 counters modify a creature
// and can be put on its battlefield permanent). Resolve the manifest first,
// then put two counters on the linked permanent.
const fierceInvocationTestOracleID = "4e75fc29-68e3-41a9-9f59-adb4460663b2"

func TestFierceInvocationScenario(t *testing.T) {
	def := authoredParagraphCard(t, fierceInvocationTestOracleID, "Fierce Invocation")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	manifestedCard := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Fierce Invocation top creature",
		ManaCost:  opt.Val(cost.Mana{cost.G}),
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 3}),
		Toughness: opt.Val(game.PT{Value: 3}),
	}})
	spell := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 4)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 0, nil)) {
		t.Fatal("Fierce Invocation did not cast for {4}{R}")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Fierce Invocation did not pay {4}{R}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	if g.Players[game.Player1].Library.Contains(manifestedCard) {
		t.Fatal("Fierce Invocation left the top card in its controller's library")
	}
	permanent := permanentForCard(g, manifestedCard)
	if permanent == nil || !permanent.FaceDown || permanent.FaceDownKind != game.FaceDownManifest {
		t.Fatalf("Fierce Invocation manifested permanent = %+v, want its top card face down", permanent)
	}
	if got := permanent.Counters.Get(counter.PlusOnePlusOne); got != 2 {
		t.Fatalf("Fierce Invocation put %d +1/+1 counters on the manifested permanent, want 2", got)
	}
	if got := effectivePower(g, permanent); got != 4 {
		t.Fatalf("face-down manifested creature power = %d, want 4 after two counters", got)
	}
	if got, ok := effectiveToughness(g, permanent); !ok || got != 4 {
		t.Fatalf("face-down manifested creature toughness = %d, %v; want 4 after two counters", got, ok)
	}
}
