package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Skyshroud Condor, Oracle ID c7c4c67e-c4db-416b-b2e8-f0e59aa80bba,
// Tempest #88; printing revision a7d05ef5-c046-4929-b59d-988f0313a645; pinned
// corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Scryfall's printing and rulings responses, retrieved 2026-12-04 from
// https://api.scryfall.com/cards/a7d05ef5-c046-4929-b59d-988f0313a645 and its
// /rulings endpoint, are retained under .cardwork/skyshroud-condor-sources/;
// the rulings list is empty. The printing has mana cost {1}{U}, is a 2/2 Bird
// creature, and reads “Cast this spell only if you've cast another spell this
// turn. Flying”. Official Wizards
// Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 109.5 defines “you” as the would-be controller while casting; 601.2e/i and
// 601.3 require a legal cast and identify when it becomes cast; 707.10 and
// 707.12 distinguish a spell copy (not cast) from a cast copy; 702.9a-b defines
// flying. These rules require a prior spell cast by this player in this turn
// before Condor can begin casting; it must then resolve with flying.
func TestSkyshroudCondorAfterPriorSpell(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	condorDef, err := registry.LookupOracleID("c7c4c67e-c4db-416b-b2e8-f0e59aa80bba")
	if err != nil {
		t.Fatalf("exact Skyshroud Condor lookup failed: %v", err)
	}
	if condorDef.Name != "Skyshroud Condor" {
		t.Fatalf("exact Skyshroud Condor lookup returned %q", condorDef.Name)
	}
	boltDef := registry.Lookup("Lightning Bolt")
	if boltDef == nil {
		t.Fatal("production Lightning Bolt is missing")
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	condorID := addCardToHand(g, game.Player1, condorDef)
	castCondor := action.CastSpell(condorID, nil, 0, nil)
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 1)
	pool.Add(mana.U, 1)
	pool.Add(mana.R, 1)

	if containsAction(engine.legalActions(g, game.Player1), castCondor) {
		t.Fatal("Skyshroud Condor was offered before its caster cast another spell")
	}

	boltID := addCardToHand(g, game.Player1, boltDef)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		boltID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
	)) {
		t.Fatal("Lightning Bolt setup spell was not cast")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if g.Stack.Size() != 0 {
		t.Fatal("setup spell did not leave the stack")
	}

	if !containsAction(engine.legalActions(g, game.Player1), castCondor) ||
		!engine.applyAction(g, game.Player1, castCondor) {
		t.Fatal("Skyshroud Condor was not castable after its caster cast a spell")
	}
	top, ok := g.Stack.Peek()
	if !ok || top.SourceID != condorID || top.ManaSpentToCast != 2 ||
		top.ManaSpentByColorToCast[color.Blue] != 1 || pool.Total() != 0 {
		t.Fatal("Skyshroud Condor did not pay its normal {1}{U} cost")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == condorID && permanent.Controller == game.Player1 &&
			hasKeyword(g, permanent, game.Flying) && effectivePower(g, permanent) == 2 &&
			effectiveToughnessMust(t, g, permanent) == 2 {
			return
		}
	}
	t.Fatal("Skyshroud Condor did not resolve as a flying 2/2 under its caster's control")
}
