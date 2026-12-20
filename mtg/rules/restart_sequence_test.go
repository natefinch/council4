package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Restart Sequence Oracle ID c415bfdd-3d42-4f94-9f93-7e310becbc8b, printing
// 9a2b1b20-e5fd-4ccb-8529-12dbde0e0811: {3}{B}, Sorcery. Exact text:
// “Freerunning {1}{B} (You may cast this spell for its freerunning cost if
// you dealt combat damage to a player this turn with an Assassin or
// commander.) Return target creature card from your graveyard to the
// battlefield.” Current Scryfall card response retrieved 2026-12-19 agrees
// with the pinned face and is retained in
// .cardwork/restart-sequence-scryfall.json. Its rulings URI
// https://api.scryfall.com/cards/9a2b1b20-e5fd-4ccb-8529-12dbde0e0811/rulings
// returned one WotC ruling published 2024-07-05: “Once an Assassin creature
// or commander you control deals combat damage to a player in a turn, you can
// cast spells for their freerunning costs for the rest of that turn. It
// doesn’t matter what happens to that Assassin or commander after that.” The
// full response is retained in .cardwork/restart-sequence-rulings.json.
//
// The official rules page https://magic.wizards.com/en/rules listed 2026-11-06
// as current when checked 2026-12-19. Read the Wizards of the Coast
// Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// verified local copy .cardwork/MagicCompRules-2026-11-06.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 702.173a, 118.9a-d, and 601.2b/f-h (Freerunning is an optional
// alternative cost, available after qualifying damage, that replaces rather
// than changes mana cost); 601.2c and 608.2b-c (the graveyard creature card
// is targeted on announcement and checked again on resolution); and 400.2,
// 400.6-7 (graveyards are public, movement applies replacements, and the
// returned card becomes a new object).
func TestRestartSequenceFreerunningReanimation(t *testing.T) {
	t.Run("RestartSequence", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("c415bfdd-3d42-4f94-9f93-7e310becbc8b")
		if err != nil {
			t.Fatalf("exact Restart Sequence registry lookup failed: %v", err)
		}
		if def.Name != "Restart Sequence" {
			t.Fatalf("Oracle ID lookup returned %q, want Restart Sequence", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, registry.Programs())
		assassin := addCombatPermanent(g, game.Player1, freerunningAttacker(types.Assassin))
		resolveFreerunningCombat(g, engine, assassin, game.Player2)

		targetID := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Restart Sequence target", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		g.Turn.PriorityPlayer = game.Player1

		cast := action.CastSpell(cardID, []game.Target{currentCardTarget(t, g, targetID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) ||
			!engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Restart Sequence was not castable for its Freerunning cost")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.AlternativeCost != 1 || spell.ManaSpentToCast != 2 {
			t.Fatalf("cast = %+v, want Freerunning alternative cost and {1}{B} paid", spell)
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Freerunning payment left mana unpaid")
		}

		engine.resolveTopOfStack(g, &TurnLog{})

		if g.Players[game.Player1].Graveyard.Contains(targetID) {
			t.Fatal("target creature remained in its owner's graveyard")
		}
		returned := permanentForCard(g, targetID)
		if returned == nil || returned.Controller != game.Player1 {
			t.Fatalf("returned creature = %+v, want target on Player1's battlefield", returned)
		}
		if !g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("resolved Restart Sequence did not move to its owner's graveyard")
		}
	})
}
