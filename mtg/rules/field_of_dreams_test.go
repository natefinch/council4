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
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 6dcc62f8-2fd9-473b-9e6a-2dd7e610f855, printing revision
// 6a63e119-3b1b-4964-a4b9-b10170ff542b. Its rulings URI
// https://api.scryfall.com/cards/6a63e119-3b1b-4964-a4b9-b10170ff542b/rulings
// returned four WotC rulings (three dated 2013-04-15 and the World ruling dated
// 2008-10-01). They clarify library-top visibility/action timing and that a new
// World permanent supersedes existing World permanents. The current official
// Comprehensive Rules, effective 2026-11-06,
// https://magic.wizards.com/en/rules
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// were read at 205.4f, 401.5, 604.1-2, 611.3a-b, and 704.5k. The static effect
// reveals every player's current top card while active; the World supertype
// invokes the World-rule state-based action.
func TestFieldOfDreamsCastPaysAndRevealsEveryLibraryTop(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("6dcc62f8-2fd9-473b-9e6a-2dd7e610f855")
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Field of Dreams" {
		t.Fatalf("Oracle ID resolved to %q, want Field of Dreams", def.Name)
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
			t.Fatalf("player %d's library top was revealed before Field of Dreams resolved", player)
		}
	}

	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.U, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("Field of Dreams was not castable for {U}")
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.SourceID != cardID || spell.ManaSpentToCast != 1 ||
		spell.ManaSpentByColorToCast[color.Blue] != 1 || pool.Total() != 0 {
		t.Fatalf("Field of Dreams cast did not pay {U}: spell=%+v mana=%d", spell, pool.Total())
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	permanent := permanentByCardID(g, cardID)
	if permanent == nil || permanent.Controller != game.Player1 ||
		!permanentHasSupertype(g, permanent, types.World) {
		t.Fatal("Field of Dreams did not resolve as a World enchantment")
	}
	for _, player := range players {
		view, ok := observer.LibraryTopRevealed(player)
		if !ok || view.CardInstanceID != tops[player] {
			t.Errorf("observer did not see player %d's top library card: view=%+v revealed=%v", player, view, ok)
		}
	}
}
