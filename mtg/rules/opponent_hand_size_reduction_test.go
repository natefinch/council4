package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Locust Miser, Saviors of Kamigawa printing
// 55bf4dda-0ce8-4e35-88d9-18a22400e6cb, Oracle
// 75a53a88-51a5-4c76-9f67-ee94c3065b98; the pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// read 2026-12-25, records {2}{B}{B}, Creature — Rat Shaman, 2/2,
// “Each opponent's maximum hand size is reduced by two.” The rulings response:
// https://api.scryfall.com/cards/55bf4dda-0ce8-4e35-88d9-18a22400e6cb/rulings
// was retrieved 2026-12-25 and contains one WotC ruling (2009-10-01):
// hand-size modifiers apply in timestamp order; a reduction after Cursed Rack
// sets four gives two, while the reverse order leaves four. Read Wizards
// Comprehensive Rules, effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 102.2-3, 806.1, and the glossary definition “Opponent” (a Free-for-All
// player's opponents are the other players), 302.1-2 and 601.2 (cast and
// resolve this creature),
// 402.2 and 514.1 (discard to maximum during cleanup), 604.1-2 and 611.3a-b
// (static ability is continuously active), 608.3a (permanent spell resolution),
// and 613.7-8, 613.11 (game-rule modifiers apply in timestamp order). Those
// rules require the reduction to apply to each other Free-for-All player, only
// while the battlefield creature has the ability, and to determine the active
// player's cleanup discard using the current maximum.
func TestLocustMiserReducesEachOpponentsMaximumHandSize(t *testing.T) {
	runMiserMaximumHandSizeScenario(t, "Locust Miser", 2, 2, 5)
}

// Source review: Gnat Miser, Saviors of Kamigawa printing
// f1c51ee1-d6f6-42d7-9be6-fe3f982984ba, Oracle
// cfb5da72-9f00-4ae2-8d59-f997faab451b; the pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// read 2026-12-25, records {B}, Creature — Rat Shaman, 1/1,
// “Each opponent's maximum hand size is reduced by one.” The rulings response:
// https://api.scryfall.com/cards/f1c51ee1-d6f6-42d7-9be6-fe3f982984ba/rulings
// was retrieved 2026-12-25 and contains one WotC ruling (2009-10-01):
// hand-size modifiers apply in timestamp order; a reduction after Cursed Rack
// sets four gives three, while the reverse order leaves four. Read Wizards
// Comprehensive Rules, effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 102.2-3, 806.1, and the glossary definition “Opponent” (a Free-for-All
// player's opponents are the other players), 302.1-2 and 601.2 (cast and
// resolve this creature),
// 402.2 and 514.1 (discard to maximum during cleanup), 604.1-2 and 611.3a-b
// (static ability is continuously active), 608.3a (permanent spell resolution),
// and 613.7-8, 613.11 (game-rule modifiers apply in timestamp order). Those
// rules require the reduction to apply to each other Free-for-All player, only
// while the battlefield creature has the ability, and to determine the active
// player's cleanup discard using the current maximum.
func TestGnatMiserReducesEachOpponentsMaximumHandSize(t *testing.T) {
	runMiserMaximumHandSizeScenario(t, "Gnat Miser", 0, 1, 6)
}

func runMiserMaximumHandSizeScenario(t *testing.T, name string, genericMana, blackMana, opponentHandLimit int) {
	t.Helper()
	def := cards.NewDefaultRegistry().Lookup(name)
	if def == nil {
		t.Fatalf("%s is missing from the default card registry", name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	fillHands(g, 9)
	cardID := addCardToHand(g, game.Player1, def)
	if genericMana > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.C, genericMana)
	}
	g.Players[game.Player1].ManaPool.Add(mana.B, blackMana)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("casting %s did not spend its exact mana pool", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, cardID) == nil {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}

	for _, playerID := range []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4} {
		beforeHands := make(map[game.PlayerID]int, game.NumPlayers-1)
		for otherID, player := range g.Players {
			if game.PlayerID(otherID) != playerID {
				beforeHands[game.PlayerID(otherID)] = player.Hand.Size()
			}
		}
		beforeDiscards := len(cleanupDiscardEvents(g))
		beforeHandSize := g.Players[playerID].Hand.Size()
		wantHandSize := 7
		if playerID != game.Player1 {
			wantHandSize = opponentHandLimit
		}

		g.Turn.ActivePlayer = playerID
		engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, nil)

		if got := g.Players[playerID].Hand.Size(); got != wantHandSize {
			t.Fatalf("player %d hand after cleanup = %d, want %d", playerID, got, wantHandSize)
		}
		discards := cleanupDiscardEvents(g)[beforeDiscards:]
		if got, want := len(discards), beforeHandSize-wantHandSize; got != want {
			t.Fatalf("player %d discarded %d cards during cleanup, want %d", playerID, got, want)
		}
		for _, event := range discards {
			if event.Player != playerID {
				t.Fatalf("cleanup discard event player = %d, want %d", event.Player, playerID)
			}
		}
		for otherID, handSize := range beforeHands {
			if got := g.Players[otherID].Hand.Size(); got != handSize {
				t.Fatalf("cleanup for player %d changed player %d hand from %d to %d", playerID, otherID, handSize, got)
			}
		}
	}
}
