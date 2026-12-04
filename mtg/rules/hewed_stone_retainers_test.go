package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Hewed Stone Retainers, Oracle ID a27938d2-9a15-4a87-9e77-dea37347cf62,
// Fate Reforged #161, pinned printing revision 250bc19c-b882-42ae-b516-fe876d0d047d;
// pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// The pinned Oracle entry gives a {3} 4/4 Artifact Creature — Golem with the text
// “Cast this spell only if you've cast another spell this turn.” Scryfall's
// printing and rulings endpoints
// (https://api.scryfall.com/cards/250bc19c-b882-42ae-b516-fe876d0d047d and
// https://api.scryfall.com/cards/250bc19c-b882-42ae-b516-fe876d0d047d/rulings),
// retrieved 2026-12-04, return one WotC ruling dated 2014-11-24: the previous
// spell need not resolve; it may have been countered or still be on the stack.
// Verified official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 109.5 identifies the would-be controller while casting; 117.1a keeps normal
// noninstant timing; 601.2/601.2e require a legal cast, 601.2i records when a
// spell becomes cast, and 601.3 bars starting a prohibited cast. The restriction
// therefore needs that player's earlier spell cast this turn and grants no flash.
func TestHewedStoneRetainersAfterPriorSpell(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	retainersDef, err := registry.LookupOracleID("a27938d2-9a15-4a87-9e77-dea37347cf62")
	if err != nil {
		t.Fatalf("exact Hewed Stone Retainers lookup failed: %v", err)
	}
	if retainersDef.Name != "Hewed Stone Retainers" {
		t.Fatalf("exact Hewed Stone Retainers lookup returned %q", retainersDef.Name)
	}
	boltDef := registry.Lookup("Lightning Bolt")
	if boltDef == nil {
		t.Fatal("production Lightning Bolt is missing")
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	retainersID := addCardToHand(g, game.Player1, retainersDef)
	castRetainers := action.CastSpell(retainersID, nil, 0, nil)
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 3)
	pool.Add(mana.R, 1)

	if containsAction(engine.legalActions(g, game.Player1), castRetainers) {
		t.Fatal("Hewed Stone Retainers was offered as the first spell of the turn")
	}
	if engine.applyAction(g, game.Player1, castRetainers) ||
		!g.Players[game.Player1].Hand.Contains(retainersID) ||
		g.Stack.Size() != 0 || pool.Total() != 4 {
		t.Fatal("the illegal first-spell attempt changed the game")
	}

	boltID := addCardToHand(g, game.Player1, boltDef)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		boltID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
	)) {
		t.Fatal("Lightning Bolt setup spell was not cast")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if g.Stack.Size() != 0 {
		t.Fatal("Lightning Bolt setup spell did not resolve")
	}

	if !containsAction(engine.legalActions(g, game.Player1), castRetainers) ||
		!engine.applyAction(g, game.Player1, castRetainers) {
		t.Fatal("Hewed Stone Retainers was not castable after its controller cast another spell")
	}
	top, ok := g.Stack.Peek()
	if !ok || top.SourceID != retainersID || top.ManaSpentToCast != 3 || pool.Total() != 0 {
		t.Fatal("Hewed Stone Retainers did not pay {3} and go onto the stack")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == retainersID && permanent.Controller == game.Player1 &&
			effectivePower(g, permanent) == 4 && effectiveToughnessMust(t, g, permanent) == 4 {
			return
		}
	}
	t.Fatal("Hewed Stone Retainers did not resolve as a 4/4 under its caster's control")
}
