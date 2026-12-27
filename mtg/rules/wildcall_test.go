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

// Source review: Fate Reforged #146, printing 065fc4d8-c097-4d0e-81cf-22a0b694be9a
// (Oracle d96ac790-428b-4a64-8dbd-6baa73eb6210); pinned corpus text verified.
// https://api.scryfall.com/cards/065fc4d8-c097-4d0e-81cf-22a0b694be9a/rulings
// returned WotC rulings dated 2014-11-24, including that X=0 still manifests.
// Official Magic Comprehensive Rules, edition 2026-11-06
// (https://magic.wizards.com/en/rules; TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// read 401.2 (library order/top card), 701.40a-b (manifest makes that card a
// face-down 2/2 permanent), 107.3a/601.2b (announce X while casting and retain
// its value on the spell), and 122.1a/122.6 (counters modify the creature on
// the battlefield). Resolve the manifest before applying X counters to its link.
const wildcallTestOracleID = "d96ac790-428b-4a64-8dbd-6baa73eb6210"

func TestWildcallScenario(t *testing.T) {
	def := authoredParagraphCard(t, wildcallTestOracleID, "Wildcall")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	manifestedCard := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Wildcall top creature",
		ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.G}),
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	spell := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 3, nil)) {
		t.Fatal("Wildcall did not cast for X=3 and {3}{G}{G}")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Wildcall did not pay {3}{G}{G}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	if g.Players[game.Player1].Library.Contains(manifestedCard) {
		t.Fatal("Wildcall left the top card in its controller's library")
	}
	permanent := permanentForCard(g, manifestedCard)
	if permanent == nil || !permanent.FaceDown || permanent.FaceDownKind != game.FaceDownManifest {
		t.Fatalf("Wildcall manifested permanent = %+v, want its top card face down", permanent)
	}
	if got := permanent.Counters.Get(counter.PlusOnePlusOne); got != 3 {
		t.Fatalf("Wildcall put %d +1/+1 counters on the manifested permanent, want X=3", got)
	}
	if got := effectivePower(g, permanent); got != 5 {
		t.Fatalf("face-down manifested creature power = %d, want 5 after X counters", got)
	}
	if got, ok := effectiveToughness(g, permanent); !ok || got != 5 {
		t.Fatalf("face-down manifested creature toughness = %d, %v; want 5 after X counters", got, ok)
	}
}
