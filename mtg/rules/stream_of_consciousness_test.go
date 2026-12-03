package rules

// Source review: pinned printing 4faef057-8734-442b-a213-c309c219cdee
// (Oracle ID 9013214f-c066-4a09-871f-e9f8396f38a4), exact Oracle text:
// "Target player shuffles up to four target cards from their graveyard into
// their library." Scryfall rulings endpoint
// https://api.scryfall.com/cards/4faef057-8734-442b-a213-c309c219cdee/rulings
// retrieved 2026-12-03: four WotC rulings say the caster chooses the cards,
// zero cards are allowed, the player still shuffles if every card target is
// illegal, and Stream itself can't be selected. Official Comprehensive Rules,
// edition 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt:
// 115.1a and 601.2c define target selection and variable target counts; 404.1-2
// define graveyards; 608.2b rechecks target legality; 701.24a,d require library
// randomization even when no cards are moved.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestStreamOfConsciousnessMovesFourTargetedGraveyardCardsAndShufflesLibrary(t *testing.T) {
	catalog, err := cardprogram.NewCatalog(authored.StreamOfConsciousness.Programs)
	if err != nil {
		t.Fatal(err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, catalog)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)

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
	spell := addCardToHand(g, game.Player1, authored.StreamOfConsciousness.New())

	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, targets, 0, nil)) {
		t.Fatal("could not cast Stream of Consciousness targeting four cards and their player")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana remaining after paying {1}{U} = %d, want 0", got)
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
		t.Error("resolved instant did not go to its owner's graveyard")
	}
}
