package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sadistic Slash Oracle ID 0e471b6d-4ba4-46aa-a802-81e401cbfa56, printing
// revision c4bb1185-2ba1-42e8-908d-a249b70dcef9. Current exact Scryfall card
// data fetched 2026-12-03 from
// https://api.scryfall.com/cards/c4bb1185-2ba1-42e8-908d-a249b70dcef9 confirms
// Instant {3}{B}: "Target creature gets -5/-5 until end of turn. Mayhem {1}{B}
// (You may cast this card from your graveyard for {1}{B} if you discarded it
// this turn.)". Its exact-printing rulings response at
// https://api.scryfall.com/cards/c4bb1185-2ba1-42e8-908d-a249b70dcef9/rulings
// returned HTTP 200 with an empty data list on 2026-12-03. Official
// Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified digest 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 400.7, 701.9a, 702.187a-c, 118.9/118.9a-d, 601.2b/c/f-h, 608.2b,
// 611.2a and 613.4c: Mayhem permits casting this discarded graveyard object
// this turn for its alternative cost; normal casting announces a creature
// target and pays the selected cost, and resolution gives that creature -5/-5
// until end of turn in layer 7c.
func TestSadisticSlashMayhemCastFromGraveyard(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, authored.SadisticSlash.New())
	if !discardCardFromHand(g, game.Player1, cardID) {
		t.Fatal("could not discard Sadistic Slash to establish Mayhem eligibility")
	}
	target := addCreatureWithPowerToughness(g, game.Player2, 7, 7)
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.B, 1)
	player.ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)

	cast := action.CastSpellFromZone(cardID, zone.Graveyard,
		[]game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Sadistic Slash was not offered for its {1}{B} Mayhem cost after being discarded this turn")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Sadistic Slash from the graveyard for Mayhem")
	}
	spell, ok := g.Stack.Peek()
	if !ok {
		t.Fatal("Sadistic Slash was not put on the stack")
	}
	if player.ManaPool.Total() != 0 || spell.SourceZone != zone.Graveyard ||
		spell.AlternativeCost != 1 || spellCastEvents(g, spell.ID) != 1 {
		t.Fatalf("wrong Mayhem payment, source, or cast event: spell=%+v remaining mana=%d", spell, player.ManaPool.Total())
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if got := effectivePower(g, target); got != 2 {
		t.Fatalf("target creature power = %d, want 2 after Sadistic Slash", got)
	}
	if got, ok := effectiveToughness(g, target); !ok || got != 2 {
		t.Fatalf("target creature toughness = %d (defined=%t), want 2 after Sadistic Slash", got, ok)
	}
	if !player.Graveyard.Contains(cardID) || player.Exile.Contains(cardID) {
		t.Fatal("Sadistic Slash did not return to the graveyard on resolution")
	}
	expireCleanupDurations(g)
	if got := effectivePower(g, target); got != 7 {
		t.Fatalf("target creature power = %d, want 7 after Sadistic Slash expires", got)
	}
	if got, ok := effectiveToughness(g, target); !ok || got != 7 {
		t.Fatalf("target creature toughness = %d (defined=%t), want 7 after Sadistic Slash expires", got, ok)
	}
}
