package rules

// Source review: Renewing Touch (Oracle ID 1bd5fd97-f898-4e17-9e8f-5fa93b9eef71),
// pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing 6b038fbf-d8cc-48c2-a2b6-893c4b5c5f05; {G}, Sorcery; exact Oracle
// text: "Shuffle any number of target creature cards from your graveyard into
// your library." Scryfall rulings
// https://api.scryfall.com/cards/6b038fbf-d8cc-48c2-a2b6-893c4b5c5f05/rulings
// retrieved 2026-12-27 returned an empty list.
// Official Comprehensive Rules effective November 6, 2026, linked from
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 307.1 (sorcery timing); 601.2c and 601.2f-h (announce targets and pay
// the mana cost); 115.1a, 115.2-3, and 115.6 (these cards are targets, must
// meet the card/type/zone criteria, cannot be duplicated, and zero targets are
// allowed); 608.2b-c (recheck legality and follow the resolving instructions);
// 400.2-3 and 400.7 (graveyard/library zones, ownership, and a new object after
// movement); and 701.24a,c-d (randomize the library even if selected objects
// are no longer present or the set is empty).
//
// Source review: Piper's Melody (Oracle ID 1ed80dd0-0980-4830-aad2-5b78ca373098),
// pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing 642ea1f9-49f0-4e0d-8122-c3a305c149e9; {G}, Sorcery; exact Oracle
// text: "Shuffle any number of target creature cards from your graveyard into
// your library." Scryfall rulings
// https://api.scryfall.com/cards/642ea1f9-49f0-4e0d-8122-c3a305c149e9/rulings
// retrieved 2026-12-27 returned an empty list.
// The same official November 6, 2026 Comprehensive Rules document and sections
// above apply: 307.1; 601.2c,f-h; 115.1a, 115.2-3, 115.6; 608.2b-c;
// 400.2-3, 400.7; and 701.24a,c-d.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestGraveyardCreatureShuffle(t *testing.T) {
	for _, entry := range []cardset.Entry{authored.RenewingTouch, authored.PipersMelody} {
		t.Run(entry.Name, func(t *testing.T) {
			catalog, err := cardprogram.NewCatalog(entry.Programs)
			if err != nil {
				t.Fatal(err)
			}

			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngineWithPrograms(nil, catalog)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.G, 2)

			for i := 0; i < 3; i++ {
				addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Existing library card"}})
				addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Other library card"}})
			}
			librarySize := g.Players[game.Player1].Library.Size()
			libraryShuffleVersion := g.Players[game.Player1].Library.ReorderVersion()
			otherLibraryShuffleVersion := g.Players[game.Player2].Library.ReorderVersion()

			firstCard := addCardToGraveyard(g, game.Player1, vanillaCreature("First chosen creature", 2, 2))
			secondCard := addCardToGraveyard(g, game.Player1, vanillaCreature("Second chosen creature", 2, 2))
			unselectedCreature := addCardToGraveyard(g, game.Player1, vanillaCreature("Unchosen creature", 2, 2))
			noncreature := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Noncreature card"}})
			otherPlayerCreature := addCardToGraveyard(g, game.Player2, vanillaCreature("Other player's creature", 2, 2))
			spell := addCardToHand(g, game.Player1, entry.New())

			for _, illegalTarget := range []game.Target{
				currentCardTarget(t, g, noncreature),
				currentCardTarget(t, g, otherPlayerCreature),
			} {
				if engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{illegalTarget}, 0, nil)) {
					t.Fatalf("%s allowed a noncreature or another player's graveyard card as a target", entry.Name)
				}
			}
			if got := g.Players[game.Player1].ManaPool.Amount(mana.G); got != 2 {
				t.Fatalf("%s paid mana for an illegal target: %d green mana remains", entry.Name, got)
			}

			targets := []game.Target{currentCardTarget(t, g, firstCard), currentCardTarget(t, g, secondCard)}
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, targets, 0, nil)) {
				t.Fatalf("could not cast %s for {G} targeting two creature cards from its controller's graveyard", entry.Name)
			}
			if got := g.Players[game.Player1].ManaPool.Amount(mana.G); got != 1 {
				t.Fatalf("%s spent %d green mana after casting; want 1", entry.Name, 2-got)
			}
			engine.resolveTopOfStack(g, &TurnLog{})

			for _, cardID := range []game.ObjectID{firstCard, secondCard} {
				if !g.Players[game.Player1].Library.Contains(cardID) || g.Players[game.Player1].Graveyard.Contains(cardID) {
					t.Errorf("%s did not move targeted creature card %v into its controller's library", entry.Name, cardID)
				}
			}
			for _, cardID := range []game.ObjectID{unselectedCreature, noncreature} {
				if !g.Players[game.Player1].Graveyard.Contains(cardID) {
					t.Errorf("%s moved unselected or noncreature card %v", entry.Name, cardID)
				}
			}
			if !g.Players[game.Player2].Graveyard.Contains(otherPlayerCreature) {
				t.Errorf("%s moved a card from another player's graveyard", entry.Name)
			}
			if got, want := g.Players[game.Player1].Library.Size(), librarySize+2; got != want {
				t.Errorf("%s library size = %d after two targets, want %d", entry.Name, got, want)
			}
			if got, want := g.Players[game.Player1].Library.ReorderVersion(), libraryShuffleVersion+1; got != want {
				t.Errorf("%s shuffled its library %d times, want once", entry.Name, got-libraryShuffleVersion)
			}
			if got := g.Players[game.Player2].Library.ReorderVersion(); got != otherLibraryShuffleVersion {
				t.Errorf("%s shuffled another player's library", entry.Name)
			}
			if !g.Players[game.Player1].Graveyard.Contains(spell) {
				t.Errorf("%s did not finish in its owner's graveyard", entry.Name)
			}

			// The text permits zero targets; the library still shuffles.
			secondSpell := addCardToHand(g, game.Player1, entry.New())
			if !engine.applyAction(g, game.Player1, action.CastSpell(secondSpell, nil, 0, nil)) {
				t.Fatalf("could not cast %s with zero creature-card targets", entry.Name)
			}
			if got := g.Players[game.Player1].ManaPool.Amount(mana.G); got != 0 {
				t.Errorf("%s did not pay its second {G} cost: %d green mana remains", entry.Name, got)
			}
			engine.resolveTopOfStack(g, &TurnLog{})

			if !g.Players[game.Player1].Graveyard.Contains(unselectedCreature) ||
				!g.Players[game.Player1].Graveyard.Contains(noncreature) {
				t.Errorf("%s moved a card despite choosing zero targets", entry.Name)
			}
			if got, want := g.Players[game.Player1].Library.Size(), librarySize+2; got != want {
				t.Errorf("%s library size after zero targets = %d, want %d", entry.Name, got, want)
			}
			if got, want := g.Players[game.Player1].Library.ReorderVersion(), libraryShuffleVersion+2; got != want {
				t.Errorf("%s did not shuffle after zero targets: shuffle count = %d, want 2", entry.Name, got-libraryShuffleVersion)
			}
			if got := g.Players[game.Player2].Library.ReorderVersion(); got != otherLibraryShuffleVersion {
				t.Errorf("%s shuffled another player's library after zero targets", entry.Name)
			}
			if !g.Players[game.Player1].Graveyard.Contains(secondSpell) {
				t.Errorf("%s did not finish in its owner's graveyard after the zero-target cast", entry.Name)
			}
		})
	}
}
