package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Oracle ID 62d1300f-2b76-42b9-8e6c-f920712cd547, printing
// 06eda847-c599-4163-b48b-aa76b153ed86, Keeper of the Light, {W}{W}
// Creature — Human Wizard 1/2, "{W}, {T}: Choose target opponent who has more
// life than you do as you activate this ability. You gain 3 life." The pinned
// identity and current Scryfall record
// https://api.scryfall.com/cards/06eda847-c599-4163-b48b-aa76b153ed86 were
// checked against one another on 2026-12-26. The current rulings response
// https://api.scryfall.com/cards/06eda847-c599-4163-b48b-aa76b153ed86/rulings
// contains two WotC rulings dated 2009-10-01: a different opponent may be
// chosen each activation; the life comparison need only be true on activation,
// and the ability still resolves normally when that comparison later fails.
// Official Wizards Comprehensive Rules effective November 6, 2026, linked from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1c and 602.2b put target choice in the activation process; 601.2f-h
// govern determining and paying costs; 302.6 governs the creature's tap-cost
// restriction; 608.2b rechecks ordinary target legality, not this ruled
// activation-only comparison; 119.3 adjusts life totals.
func TestKeeperOfTheLightPaysAndGainsLifeFromHigherLifeOpponent(t *testing.T) {
	const oracleID = "62d1300f-2b76-42b9-8e6c-f920712cd547"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact Keeper of the Light default-registry lookup failed: %v", err)
	}
	if def.Name != "Keeper of the Light" {
		t.Fatalf("Keeper Oracle lookup returned %q", def.Name)
	}

	g := lifeComparisonGame([game.NumPlayers]int{30, 20, 40, 0})
	keeper := addCombatPermanent(g, game.Player1, def)
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)

	if engine.applyAction(g, game.Player1, action.ActivateAbility(
		keeper.ObjectID, 0, []game.Target{game.PlayerTarget(game.Player2)}, 0,
	)) {
		t.Fatal("Keeper activated targeting an opponent with less life than its controller")
	}
	if keeper.Tapped || g.Players[game.Player1].ManaPool.Amount(mana.W) != 1 || g.Stack.Size() != 0 {
		t.Fatal("rejected target announcement spent {W}, tapped Keeper, or put an ability on the stack")
	}

	target := game.PlayerTarget(game.Player3)
	if !engine.applyAction(g, game.Player1, action.ActivateAbility(keeper.ObjectID, 0, []game.Target{target}, 0)) {
		t.Fatal("Keeper activation targeting the opponent at 40 life was rejected while its controller had 30")
	}
	if !keeper.Tapped || g.Players[game.Player1].ManaPool.Amount(mana.W) != 0 {
		t.Fatal("successful activation did not pay {W} and tap Keeper")
	}
	top, ok := g.Stack.Peek()
	if !ok || len(top.Targets) != 1 || top.Targets[0] != target {
		t.Fatalf("stack ability = %+v, want target Player3", top)
	}

	if lost := loseLife(g, game.Player3, 15); lost != 15 {
		t.Fatalf("target life loss before resolution = %d, want 15", lost)
	}
	if g.Players[game.Player3].Life != 25 {
		t.Fatalf("target life after loss = %d, want 25", g.Players[game.Player3].Life)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := g.Players[game.Player1].Life; got != 33 {
		t.Fatalf("controller life after Keeper resolves = %d, want 33", got)
	}
	if g.Stack.Size() != 0 {
		t.Fatalf("stack size after resolving Keeper = %d, want 0", g.Stack.Size())
	}
}
