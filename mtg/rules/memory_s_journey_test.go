package rules

// Source review: pinned Innistrad 66 printing 265aaa73-1a1e-4282-a860-f7c422f21db3
// (Oracle ID 75e9ac31-5993-4039-93b2-9380ced2499a), exact Oracle text:
// "{1}{U} — Instant. Target player shuffles up to three target cards from their
// graveyard into their library. Flashback {G} (You may cast this card from your
// graveyard for its flashback cost. Then exile it.)" Scryfall rulings endpoint
// https://api.scryfall.com/cards/265aaa73-1a1e-4282-a860-f7c422f21db3/rulings
// retrieved 2026-12-03 returned eleven WotC rulings: a player target is required
// but zero card targets are allowed; an illegal player target prevents the
// effect, illegal card targets are skipped, the player still shuffles with zero
// or all-illegal card targets, and flashback uses its alternative cost and
// exiles the spell whenever it leaves the stack. Official Comprehensive Rules,
// effective 2026-09-25, https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
// 115.1a and 601.2c require target declarations; 400.1-3 and 404.1-2 define
// player-owned graveyards/libraries; 601.2b,f-h govern flashback selection and
// payment; 608.2b rechecks targets; 701.24a,d require library randomization,
// including when no cards move; 702.34a defines flashback's cast and exit rules.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

func TestMemorySJourneyUsesManaAndFlashbackPaths(t *testing.T) {
	catalog, err := cardprogram.NewCatalog(authored.MemorySJourney.Programs)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("normal cost with three card targets", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, catalog)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)

		for i := 0; i < 3; i++ {
			addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Existing library card"}})
		}
		shuffleVersion := g.Players[game.Player2].Library.ReorderVersion()
		otherLibraryVersion := g.Players[game.Player3].Library.ReorderVersion()

		targets := []game.Target{game.PlayerTarget(game.Player2)}
		var chosen []game.Target
		for i := 0; i < 3; i++ {
			cardID := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Chosen card"}})
			target := currentCardTarget(t, g, cardID)
			chosen = append(chosen, target)
			targets = append(targets, target)
		}
		remaining := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Unchosen card"}})
		spellID := addCardToHand(g, game.Player1, authored.MemorySJourney.New())

		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, targets, 0, nil)) {
			t.Fatal("could not cast Memory's Journey for {1}{U} targeting three cards")
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		for _, target := range chosen {
			if !g.Players[game.Player2].Library.Contains(target.CardID) {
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
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Existing library card"}})
		shuffleVersion := g.Players[game.Player2].Library.ReorderVersion()

		targetID := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Chosen card"}})
		target := currentCardTarget(t, g, targetID)
		spellID := addCardToGraveyard(g, game.Player1, authored.MemorySJourney.New())
		targets := []game.Target{game.PlayerTarget(game.Player2), target}

		if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(spellID, zone.Graveyard, targets, 0, nil)) {
			t.Fatal("could not cast Memory's Journey from the graveyard for its {G} flashback cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		if !g.Players[game.Player2].Library.Contains(targetID) || g.Players[game.Player2].Graveyard.Contains(targetID) {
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
