package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/zone"
)

// TestSeaGateRestorationDrawsHandSizePlusOne resolves the Sea Gate Restoration
// draw clause: a Draw whose amount is the controller's hand size plus one. The
// controller starts with three cards in hand, so resolution must draw four.
func TestSeaGateRestorationDrawsHandSizePlusOne(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	for i := range 3 {
		addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: string(rune('A' + i))}})
	}
	for i := range 10 {
		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: string(rune('a' + i))}})
	}
	player := game.ControllerReference()
	addEffectSpellToStack(g, game.Player1, game.Draw{
		Amount: game.Dynamic(game.DynamicAmount{
			Kind:       game.DynamicAmountCountCardsInZone,
			Multiplier: 1,
			Addend:     1,
			Player:     &player,
			CardZone:   zone.Hand,
			Selection:  &game.Selection{},
		}),
		Player: game.ControllerReference(),
	}, nil)

	engine.resolveTopOfStack(g, &TurnLog{})

	if got := g.Players[game.Player1].Hand.Size(); got != 7 {
		t.Fatalf("hand size = %d, want 7 (drew hand size 3 plus one = 4)", got)
	}
}

// Source review: Sea Gate Restoration // Sea Gate, Reborn, Oracle
// 4a8d41fe-e04d-484b-a7d1-19be311e6ca7, printing 193071fe-180b-4d35-ba78-9c16675c29fc.
// Its front face removes maximum hand size for the rest of the game; none of
// its Scryfall rulings change that clause. CR 611.2a and 514.1.
func TestSeaGateRestorationRemovesMaximumHandSize(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Turn.ActivePlayer = game.Player1
	engine := NewEngine(nil)
	def := cards.NewDefaultRegistry().Lookup("Sea Gate Restoration")
	if def == nil {
		t.Fatal("production Sea Gate Restoration is missing")
	}
	for range 4 {
		addCardToHand(g, game.Player1, discardableCard("Starting card"))
	}
	for range 5 {
		addCardToLibrary(g, game.Player1, discardableCard("Drawn card"))
	}
	addImplementationSpellToStack(g, game.Player1, def, nil)

	engine.resolveTopOfStack(g, nil)
	if got := g.Players[game.Player1].Hand.Size(); got != 9 {
		t.Fatalf("hand size after Sea Gate Restoration resolves = %d, want 9", got)
	}

	engine.runEndingPhase(g, [game.NumPlayers]PlayerAgent{})
	assertCleanupHandSize(t, g, 9, 9)

	addCardToHand(g, game.Player1, discardableCard("Later card"))
	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, nil)
	assertCleanupHandSize(t, g, 10, 10)
}
