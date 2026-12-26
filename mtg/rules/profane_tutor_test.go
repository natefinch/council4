package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Profane Tutor Oracle ID 27a1f42c-0b86-4609-9609-1fa9cab7e7c9, MH2 #97
// printing 2afc6f7d-ab59-4d64-bd11-6bd0fd4bfcd2. The current Scryfall card
// record retrieved 2026-12-26 matched the pinned identity and exact Oracle:
// "Suspend 2—{1}{B} (Rather than cast this card from your hand, pay {1}{B}
// and exile it with two time counters on it. At the beginning of your upkeep,
// remove a time counter. When the last is removed, you may cast it without
// paying its mana cost.)\nSearch your library for a card, put that card into
// your hand, then shuffle." Its rulings URI
// https://api.scryfall.com/cards/2afc6f7d-ab59-4d64-bd11-6bd0fd4bfcd2/rulings
// returned 16 WotC rulings (has_more=false; published 2021-06-18 and
// 2024-02-02); the 2021 ruling confirms the found card is not revealed.
// The official WotC rules page https://magic.wizards.com/en/rules linked
// MagicCompRules 20261106.txt, effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 601.2b/f-h and 702.62a-d for paying the suspend cost, adding two time
// counters, removing one at each upkeep, and optionally casting without paying
// when the last is removed; 701.23a,d,e requires the available unrestricted
// find without revealing it; 701.24a-b requires the closing shuffle.
func TestProfaneTutorSuspendsAndFindsWithoutRevealing(t *testing.T) {
	t.Run("Profane Tutor", func(t *testing.T) {
		const foundName = "Profane Tutor library choice"
		var found game.ObjectID
		g, engine, tutorID, suspendedSpell := suspendFamilyCastWithSetup(
			t,
			"Profane Tutor",
			"27a1f42c-0b86-4609-9609-1fa9cab7e7c9",
			2,
			[]mana.Color{mana.C, mana.B},
			nil,
			func(g *game.Game) {
				found = addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: foundName}})
			},
		)
		if suspendedSpell == nil || suspendedSpell.SourceID != tutorID || !suspendedSpell.Suspend ||
			suspendedSpell.ManaSpentToCast != 0 {
			t.Fatalf("suspended spell = %+v, want Profane Tutor cast from exile without mana", suspendedSpell)
		}

		searcher := &suspendFamilySearchAgent{}
		shuffleVersion := g.Players[game.Player1].Library.ReorderVersion()
		engine.resolveTopOfStackWithChoices(g, suspendAgents(searcher), &TurnLog{})

		if len(searcher.requests) != 1 {
			t.Fatalf("search requests = %d, want one mandatory library choice", len(searcher.requests))
		}
		request := searcher.requests[0]
		if request.Kind != game.ChoiceSearch || request.MinChoices != 1 || request.MaxChoices != 1 ||
			len(request.Options) != 1 || request.Options[0].Label != foundName {
			t.Fatalf("Profane Tutor search request = %+v, want its one available card", request)
		}
		if !g.Players[game.Player1].Hand.Contains(found) || g.Players[game.Player1].Library.Contains(found) {
			t.Fatal("Profane Tutor did not put its chosen card into its controller's hand")
		}
		if !g.Players[game.Player1].Graveyard.Contains(tutorID) {
			t.Fatal("resolved Profane Tutor did not go to its owner's graveyard")
		}
		if g.Players[game.Player1].Library.ReorderVersion() != shuffleVersion+1 {
			t.Fatal("Profane Tutor did not shuffle its library once after searching")
		}
		for _, event := range g.Events {
			if event.Kind == game.EventCardRevealed && event.CardID == found {
				t.Fatal("Profane Tutor revealed the card it found")
			}
			if event.Kind == game.EventZoneChanged && event.CardID == found &&
				event.FromZone == zone.Library && event.ToZone != zone.Hand {
				t.Fatalf("found card moved from library to %v, want hand", event.ToZone)
			}
		}
	})
}
