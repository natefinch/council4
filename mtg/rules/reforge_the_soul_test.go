package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Reforge the Soul, Oracle ece854f8-8c60-4f30-894f-2286d3dd61b9,
// printing 1c3509c6-2ae7-45be-8ac9-4d14d69db32f; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Oracle: {3}{R}{R} Sorcery; “Each player discards their hand, then draws seven
// cards. Miracle {1}{R} (You may cast this card for its miracle cost when you
// draw it if it's the first card you drew this turn.)”
// Scryfall rulings URL https://api.scryfall.com/cards/1c3509c6-2ae7-45be-8ac9-4d14d69db32f/rulings
// returned an empty data list on 2026-12-25. Official CR effective November 6,
// 2026: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// read 101.4, 118.9a/d, 121.2/2c, 601.2b/f-h, 608.2f/g, 701.9a-b, 702.94a-b.
// These require each player's whole hand to be discarded before each player
// draws seven individual cards, with multiple players' draws proceeding APNAP.
func TestAuthoredReforgeTheSoulMiracleScenario(t *testing.T) {
	t.Run("Reforge the Soul", func(t *testing.T) {
		def := authoredParagraphCard(t, "ece854f8-8c60-4f30-894f-2286d3dd61b9", "Reforge the Soul")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		log := &TurnLog{}

		initialHands := map[game.PlayerID][]id.ID{
			game.Player1: {
				addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Player 1 discarded A"}}),
				addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Player 1 discarded B"}}),
			},
			game.Player2: {
				addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player 2 discarded A"}}),
				addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player 2 discarded B"}}),
				addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player 2 discarded C"}}),
			},
			game.Player3: {},
			game.Player4: {
				addCardToHand(g, game.Player4, &game.CardDef{CardFace: game.CardFace{Name: "Player 4 discarded"}}),
			},
		}
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		card, _ := putMiracleOnStack(t, g, engine, def, log)

		libraryCards := make(map[game.PlayerID][]id.ID, game.NumPlayers)
		for _, player := range []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4} {
			for i := range 7 {
				libraryCards[player] = append(libraryCards[player], addCardToLibrary(g, player,
					&game.CardDef{CardFace: game.CardFace{Name: fmt.Sprintf("Player %d draw card %d", player, i)}}))
			}
		}
		miracleOffers := 0
		agents := [game.NumPlayers]PlayerAgent{}
		agents[game.Player1] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost") {
				miracleOffers++
				return []int{1}
			}
			return req.DefaultSelection
		})

		engine.resolveTopOfStackWithChoices(g, agents, log)
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
			spell.ManaSpentToCast != 2 || g.Players[game.Player1].ManaPool.Total() != 0 || miracleOffers != 1 {
			t.Fatalf("Reforge the Soul miracle cast = %+v; offers=%d", spell, miracleOffers)
		}
		start := len(g.Events)
		engine.resolveTopOfStackWithChoices(g, agents, log)

		discardCounts := make(map[game.PlayerID]int)
		drawCounts := make(map[game.PlayerID]int)
		lastDiscard, firstDraw := -1, len(g.Events)
		for index, event := range g.Events[start:] {
			switch event.Kind {
			case game.EventCardDiscarded:
				discardCounts[event.Player]++
				lastDiscard = start + index
			case game.EventCardDrawn:
				drawCounts[event.Player]++
				if firstDraw == len(g.Events) {
					firstDraw = start + index
				}
			}
		}
		wantDiscards := map[game.PlayerID]int{
			game.Player1: 2, game.Player2: 3, game.Player3: 0, game.Player4: 1,
		}
		for _, player := range []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4} {
			if discardCounts[player] != wantDiscards[player] || drawCounts[player] != 7 ||
				g.Players[player].Hand.Size() != 7 {
				t.Fatalf("player %d: discarded %d (want %d), drew %d, hand size %d; want 7 draws and seven cards",
					player, discardCounts[player], wantDiscards[player], drawCounts[player], g.Players[player].Hand.Size())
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
			}
		}
		if lastDiscard < 0 || firstDraw <= lastDiscard {
			t.Fatalf("draws began at event %d before the final discard at event %d", firstDraw, lastDiscard)
		}
		if !g.Players[game.Player1].Graveyard.Contains(card) || g.Players[game.Player1].Library.Size() != 0 {
			t.Fatal("Reforge the Soul did not resolve to its owner's graveyard after drawing the full library")
		}
		if g.Players[game.Player1].Graveyard.Contains(libraryCards[game.Player1][0]) ||
			g.Players[game.Player2].Graveyard.Contains(libraryCards[game.Player2][0]) {
			t.Fatal("Reforge the Soul discarded a newly drawn card")
		}
	})
}
