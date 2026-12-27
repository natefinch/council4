package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 2ac4aca3-d5d6-4027-9f09-8b5f20e2438b, printing revision
// bf35807a-a003-4a99-a883-03b8e097f1b2. Its rulings URI
// https://api.scryfall.com/cards/bf35807a-a003-4a99-a883-03b8e097f1b2/rulings
// returned three WotC rulings, all dated 2013-04-15: a library's top card is
// not in hand; a changed top remains unrevealed until casting/activation ends;
// and multi-card draws reveal each card before drawing it. The current official
// Comprehensive Rules, effective 2026-11-06,
// https://magic.wizards.com/en/rules
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// were read at 401.5, 604.1-2, and 611.3a-b. They require the static revelation
// to apply while the source remains active, and delay showing a changed top
// until the current cast/action completes.
func TestWizenedSnitchesCastPaysAndRevealsEveryLibraryTop(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("2ac4aca3-d5d6-4027-9f09-8b5f20e2438b")
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Wizened Snitches" {
		t.Fatalf("Oracle ID resolved to %q, want Wizened Snitches", def.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	players := [...]game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4}
	tops := make(map[game.PlayerID]id.ID, len(players))
	for i, player := range players {
		tops[player] = addCardToLibrary(g, player, &game.CardDef{CardFace: game.CardFace{
			Name: fmt.Sprintf("Library top %d", i+1),
		}})
	}

	observer := PlayerObservation{g: g, Player: game.Player2}
	for _, player := range players {
		if _, ok := observer.LibraryTopRevealed(player); ok {
			t.Fatalf("player %d's library top was revealed before Wizened Snitches resolved", player)
		}
	}

	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 3)
	pool.Add(mana.U, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("Wizened Snitches was not castable for {3}{U}")
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.SourceID != cardID || spell.ManaSpentToCast != 4 ||
		spell.ManaSpentByColorToCast[color.Blue] != 1 || pool.Total() != 0 {
		t.Fatalf("Wizened Snitches cast did not pay {3}{U}: spell=%+v mana=%d", spell, pool.Total())
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	permanent := permanentByCardID(g, cardID)
	if permanent == nil || permanent.Controller != game.Player1 || !hasKeyword(g, permanent, game.Flying) {
		t.Fatal("Wizened Snitches did not resolve as its controller's flying creature")
	}
	for _, player := range players {
		view, ok := observer.LibraryTopRevealed(player)
		if !ok || view.CardInstanceID != tops[player] {
			t.Errorf("observer did not see player %d's top library card: view=%+v revealed=%v", player, view, ok)
		}
	}
}
