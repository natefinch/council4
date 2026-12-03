package rules

// Source review: pinned printing 5b3c5144-7e15-46c6-b819-d729ecb30bb1
// (Oracle ID e69252a6-8c27-4af9-8cbe-11eb416a6a46); {1}{G}, Instant;
// exact Oracle text: "Target player shuffles up to two target cards from their
// graveyard into their library. Flashback {1}{G} (You may cast this card from
// your graveyard for its flashback cost. Then exile it.)" Scryfall rulings
// https://api.scryfall.com/cards/5b3c5144-7e15-46c6-b819-d729ecb30bb1/rulings
// retrieved 2026-12-03 returned six WotC rulings: flashback's alternative cost
// and timing, total-cost/mana-value handling, exile whenever the spell leaves
// the stack, permission to flash back a card put in the graveyard without
// being cast, and the turn-priority window after it enters the graveyard.
// Official Comprehensive Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 115.1a and 601.2c require target declarations at casting; 400.1-3 and
// 404.1-2 establish each player's graveyard/library ownership; 601.2b,f-h
// govern flashback alternative-cost choice and payment; 608.2b rechecks target
// legality; 701.24a,d randomize the library even if zero cards move; 702.34a
// defines flashback permission and exiling the spell whenever it leaves stack.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

func TestKrosanReclamationUsesManaAndFlashbackPaths(t *testing.T) {
	catalog, err := cardprogram.NewCatalog(authored.KrosanReclamation.Programs)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("normal cost moves two chosen cards and shuffles", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, catalog)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)

		for i := 0; i < 3; i++ {
			addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Existing library card"}})
		}
		shuffleVersion := g.Players[game.Player2].Library.ReorderVersion()
		otherLibraryVersion := g.Players[game.Player3].Library.ReorderVersion()

		var chosen []game.Target
		targets := []game.Target{game.PlayerTarget(game.Player2)}
		for i := 0; i < 2; i++ {
			cardID := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Chosen card"}})
			target := currentCardTarget(t, g, cardID)
			chosen = append(chosen, target)
			targets = append(targets, target)
		}
		remaining := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Unchosen card"}})
		spellID := addCardToHand(g, game.Player1, authored.KrosanReclamation.New())

		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, targets, 0, nil)) {
			t.Fatal("could not cast Krosan Reclamation for {1}{G} targeting two cards")
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		for _, target := range chosen {
			if !g.Players[game.Player2].Library.Contains(target.CardID) || g.Players[game.Player2].Graveyard.Contains(target.CardID) {
				t.Errorf("targeted card %v did not enter the targeted player's library", target.CardID)
			}
		}
		if !g.Players[game.Player2].Graveyard.Contains(remaining) {
			t.Error("unchosen card left the targeted player's graveyard")
		}
		if got := g.Players[game.Player2].Library.ReorderVersion(); got != shuffleVersion+1 {
			t.Errorf("targeted player's shuffle version = %d, want %d", got, shuffleVersion+1)
		}
		if got := g.Players[game.Player3].Library.ReorderVersion(); got != otherLibraryVersion {
			t.Errorf("another player's library shuffle version = %d, want unchanged %d", got, otherLibraryVersion)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Error("normally cast instant did not go to its owner's graveyard")
		}
	})

	t.Run("flashback cost from graveyard", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, catalog)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Existing library card"}})
		shuffleVersion := g.Players[game.Player2].Library.ReorderVersion()

		cardID := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Chosen card"}})
		target := currentCardTarget(t, g, cardID)
		spellID := addCardToGraveyard(g, game.Player1, authored.KrosanReclamation.New())
		targets := []game.Target{game.PlayerTarget(game.Player2), target}

		if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(spellID, zone.Graveyard, targets, 0, nil)) {
			t.Fatal("could not cast Krosan Reclamation from the graveyard for its {1}{G} flashback cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		if !g.Players[game.Player2].Library.Contains(cardID) || g.Players[game.Player2].Graveyard.Contains(cardID) {
			t.Error("flashback resolution did not move the targeted card into the targeted player's library")
		}
		if got := g.Players[game.Player2].Library.ReorderVersion(); got != shuffleVersion+1 {
			t.Errorf("targeted player's shuffle version = %d, want %d", got, shuffleVersion+1)
		}
		if !g.Players[game.Player1].Exile.Contains(spellID) || g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Error("flashback spell did not exile after resolving")
		}
	})
}
