package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Wheel of Fate, Oracle 15e4938d-1cd3-4670-9de5-2dc10abe4c19,
// printing c7937e12-76d9-4030-a68c-7a93a3c852cb; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Scryfall card https://api.scryfall.com/cards/c7937e12-76d9-4030-a68c-7a93a3c852cb
// and rulings URL
// https://api.scryfall.com/cards/c7937e12-76d9-4030-a68c-7a93a3c852cb/rulings
// were retrieved 2026-12-26 (both HTTP 200; rulings returned 16 entries); raw
// responses are retained under
// .cardwork/wheel-of-fate-card.json and .cardwork/wheel-of-fate-rulings.json.
// Oracle: no mana cost, red Sorcery; “Suspend 4—{1}{R} (Rather than cast this
// card from your hand, pay {1}{R} and exile it with four time counters on it.
// At the beginning of your upkeep, remove a time counter. When the last is
// removed, you may cast it without paying its mana cost.) Each player discards
// their hand, then draws seven cards.”
// The current official WotC Comprehensive Rules page
// (https://magic.wizards.com/en/rules) links the TXT effective November 6,
// 2026, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 101.4, 116.2f, 702.62a-d, 601.2b/f-h, 608.2e-f/n, 701.9a-b, and 121.1-2c:
// suspend is a no-stack special action paying {1}{R}, placing four time
// counters in exile and allowing a free cast after the last counter; on
// resolution, each player's entire hand is discarded before each player draws
// seven individual cards, with multiple players' draws in APNAP order.
func TestWheelOfFateSuspendResetsAllHands(t *testing.T) {
	t.Run("Wheel of Fate", func(t *testing.T) {
		g, engine, cardID, _ := suspendFamilyCast(
			t,
			"Wheel of Fate",
			"15e4938d-1cd3-4670-9de5-2dc10abe4c19",
			4,
			[]mana.Color{mana.C, mana.R},
			nil,
		)

		players := []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4}
		handSizes := map[game.PlayerID]int{
			game.Player1: 2,
			game.Player2: 3,
			game.Player3: 0,
			game.Player4: 1,
		}
		initialHands := make(map[game.PlayerID][]id.ID, len(players))
		libraryCards := make(map[game.PlayerID][]id.ID, len(players))
		for _, player := range players {
			for i := 0; i < handSizes[player]; i++ {
				initialHands[player] = append(initialHands[player], addCardToHand(g, player,
					&game.CardDef{CardFace: game.CardFace{Name: fmt.Sprintf("Player %d hand card %d", player, i)}}))
			}
			for i := range 7 {
				libraryCards[player] = append(libraryCards[player], addCardToLibrary(g, player,
					&game.CardDef{CardFace: game.CardFace{Name: fmt.Sprintf("Player %d draw card %d", player, i)}}))
			}
		}

		start := len(g.Events)
		engine.resolveTopOfStack(g, &TurnLog{})

		discardCounts := make(map[game.PlayerID]int, len(players))
		drawCounts := make(map[game.PlayerID]int, len(players))
		lastDiscard, firstDraw := -1, len(g.Events)
		for index, event := range g.Events[start:] {
			eventIndex := start + index
			switch event.Kind {
			case game.EventCardDiscarded:
				discardCounts[event.Player]++
				lastDiscard = eventIndex
			case game.EventCardDrawn:
				drawCounts[event.Player]++
				if firstDraw == len(g.Events) {
					firstDraw = eventIndex
				}
			}
		}

		for _, player := range players {
			if discardCounts[player] != handSizes[player] || drawCounts[player] != 7 ||
				g.Players[player].Hand.Size() != 7 {
				t.Fatalf("player %d: discarded %d (want %d), drew %d, hand size %d; want seven cards",
					player, discardCounts[player], handSizes[player], drawCounts[player], g.Players[player].Hand.Size())
			}
			for _, discarded := range initialHands[player] {
				if !g.Players[player].Graveyard.Contains(discarded) {
					t.Fatalf("player %d's original hand card %d was not discarded", player, discarded)
				}
			}
			for _, drawn := range libraryCards[player] {
				if !g.Players[player].Hand.Contains(drawn) {
					t.Fatalf("player %d did not draw all seven cards", player)
				}
				if g.Players[player].Graveyard.Contains(drawn) {
					t.Fatalf("player %d discarded a newly drawn card", player)
				}
			}
		}
		if lastDiscard < 0 || firstDraw <= lastDiscard {
			t.Fatalf("draws began at event %d before the final discard at event %d", firstDraw, lastDiscard)
		}
		if !g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("resolved Wheel of Fate did not go to its owner's graveyard")
		}
	})
}
