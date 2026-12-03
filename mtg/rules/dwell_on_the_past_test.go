package rules

// Source review: pinned printing 77ac905a-839b-4fb5-8c17-7fd6c2c0c492
// (Oracle ID 08f361c5-bcb5-4a9b-9610-70609cdc047f), exact Oracle text:
// "Target player shuffles up to four target cards from their graveyard into
// their library." Its Scryfall rulings endpoint
// https://api.scryfall.com/cards/77ac905a-839b-4fb5-8c17-7fd6c2c0c492/rulings
// returned an empty list on 2026-12-03. Official Comprehensive Rules, edition
// 2026-09-25, https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt:
// 115.1a and 601.2c require declaring the player and zero to four cards as
// targets; 404.1-2 define each player's graveyard; 608.2b rechecks target
// legality on resolution; 701.24a and 701.24d require shuffling the library
// even if no selected cards are moved.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestDwellOnThePastShufflesTargetedPlayersChosenGraveyardCards(t *testing.T) {
	catalog, err := cardprogram.NewCatalog(authored.DwellOnThePast.Programs)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("four selected cards", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, catalog)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)

		for i := 0; i < 3; i++ {
			addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Existing library card"}})
		}
		librarySize := g.Players[game.Player2].Library.Size()
		shuffleVersion := g.Players[game.Player2].Library.ReorderVersion()
		untouchedLibraryVersion := g.Players[game.Player3].Library.ReorderVersion()

		targets := []game.Target{game.PlayerTarget(game.Player2)}
		var chosen []game.Target
		for i := 0; i < 4; i++ {
			card := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Chosen card"}})
			target := currentCardTarget(t, g, card)
			chosen = append(chosen, target)
			targets = append(targets, target)
		}
		remaining := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Unchosen card"}})
		otherGraveyard := addCardToGraveyard(g, game.Player3, &game.CardDef{CardFace: game.CardFace{Name: "Other player's card"}})
		spell := addCardToHand(g, game.Player1, authored.DwellOnThePast.New())

		if !engine.applyAction(g, game.Player1, action.CastSpell(spell, targets, 0, nil)) {
			t.Fatal("could not cast Dwell on the Past targeting four cards and their player")
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		for _, target := range chosen {
			if !g.Players[game.Player2].Library.Contains(target.CardID) {
				t.Errorf("targeted card %v did not enter the targeted player's library", target.CardID)
			}
		}
		if got := g.Players[game.Player2].Library.Size(); got != librarySize+len(chosen) {
			t.Errorf("targeted player's library size = %d, want %d", got, librarySize+len(chosen))
		}
		if !g.Players[game.Player2].Graveyard.Contains(remaining) {
			t.Error("unchosen card left the targeted player's graveyard")
		}
		if !g.Players[game.Player3].Graveyard.Contains(otherGraveyard) {
			t.Error("card outside the targeted player's graveyard moved")
		}
		if got := g.Players[game.Player2].Library.ReorderVersion(); got != shuffleVersion+1 {
			t.Errorf("targeted player's library shuffle version = %d, want %d", got, shuffleVersion+1)
		}
		if got := g.Players[game.Player3].Library.ReorderVersion(); got != untouchedLibraryVersion {
			t.Errorf("another player's library shuffle version = %d, want unchanged %d", got, untouchedLibraryVersion)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spell) {
			t.Error("resolved sorcery did not go to its owner's graveyard")
		}
	})

	t.Run("zero selected cards still shuffles", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, catalog)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)

		for i := 0; i < 3; i++ {
			addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Existing library card"}})
		}
		librarySize := g.Players[game.Player2].Library.Size()
		shuffleVersion := g.Players[game.Player2].Library.ReorderVersion()
		unselected := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Unselected card"}})
		spell := addCardToHand(g, game.Player1, authored.DwellOnThePast.New())

		if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)) {
			t.Fatal("could not cast Dwell on the Past with zero card targets")
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		if !g.Players[game.Player2].Graveyard.Contains(unselected) {
			t.Error("zero-card choice moved an unselected card")
		}
		if got := g.Players[game.Player2].Library.Size(); got != librarySize {
			t.Errorf("targeted player's library size = %d, want %d", got, librarySize)
		}
		if got := g.Players[game.Player2].Library.ReorderVersion(); got != shuffleVersion+1 {
			t.Errorf("targeted player's library shuffle version = %d, want %d", got, shuffleVersion+1)
		}
	})
}
