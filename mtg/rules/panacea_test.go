package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Panacea, Oracle ID 08ee7879-3c9d-43c6-a44e-f81180f938fd,
// printing 89414770-2a19-4baf-9b18-76104b7b0b9a (revision in pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4). The
// exact English printing was fetched from Scryfall on 2026-12-18 and matches
// the pinned name, type, cost, and text; its rulings endpoint returned an
// empty list. Wizards Comprehensive Rules effective 2026-11-06, official TXT
// at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (linked from https://magic.wizards.com/en/rules; retained copy
// .cardwork/source/MagicCompRules-20261106.txt): 107.3a/i and 602.2b/601.2b
// require choosing one X for the activation, used for both X cost symbols
// and the effect; 115.1c/115.4 require choosing an any-target target during
// activation (creature, player, planeswalker, or battle); 601.2f-h require
// paying the combined cost; 608.2b-c require rechecking the target and
// following the ability on resolution; 615.1-7 and 120.4b require a resolving
// shield to prevent and consume up to X damage from later damage events.
func TestPanaceaPreventsXDamageToTargetPlayer(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	panacea := addCombatPermanent(g, game.Player1, authored.Panacea.New())
	g.Players[game.Player1].ManaPool.Add(mana.C, 4)

	target := game.PlayerTarget(game.Player2)
	activation := action.ActivateAbility(panacea.ObjectID, 0, []game.Target{target}, 2)
	if !containsAction(engine.legalActions(g, game.Player1), activation) ||
		!engine.applyAction(g, game.Player1, activation) {
		t.Fatal("Panacea activation with X=2 and its chosen player target was not legal")
	}
	stackObject, ok := g.Stack.Peek()
	if !ok || stackObject.XValue != 2 || !panacea.Tapped || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("activation state = stack %#v, tapped %v, mana %d; want X=2, tapped, and four mana paid",
			stackObject, panacea.Tapped, g.Players[game.Player1].ManaPool.Total())
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	damageSource := addColoredSourceCard(g, game.Player3, color.Red)
	if dealt := dealPlayerDamage(g, damageSource, 0, game.Player3, game.Player2, 5, false); dealt != 3 {
		t.Fatalf("damage dealt = %d, want 3 after Panacea prevents 2", dealt)
	}
	if g.Players[game.Player2].Life != 37 {
		t.Fatalf("target player life = %d, want 37", g.Players[game.Player2].Life)
	}
	assertEvent(t, g.Events, game.EventDamagePrevented, func(event game.Event) bool {
		return event.Player == game.Player2 && event.Amount == 2
	})
	if len(g.PreventionShields) != 0 {
		t.Fatalf("prevention shields = %+v, want the X=2 shield consumed", g.PreventionShields)
	}
}
