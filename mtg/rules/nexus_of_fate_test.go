package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Nexus of Fate (Oracle ID 6c1d22d4-f28e-4041-a9b6-1575e8929b61, printing
// f0aacf61-be23-400e-8e3c-5584b44df449, PLST M19-306) reads
// "{5}{U}{U}, Instant: Take an extra turn after this one. If Nexus of Fate
// would be put into a graveyard from anywhere, reveal Nexus of Fate and shuffle
// it into its owner's library instead." The exact pinned identity and current
// Scryfall printing record/rulings URI were checked 2026-12-26 at
// https://api.scryfall.com/cards/f0aacf61-be23-400e-8e3c-5584b44df449 and
// https://api.scryfall.com/cards/f0aacf61-be23-400e-8e3c-5584b44df449/rulings.
// The WotC ruling published 2018-07-13 says the replacement applies to any
// graveyard move, including while Nexus is resolving. Official Comprehensive
// Rules effective 2026-11-06, linked from https://magic.wizards.com/en/rules
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// sections 500.7, 608.2c/n, 614.1/1a/6, 701.20a/b/d, and 701.24a require the
// extra turn after this one; apply the spell's instructions in order and move
// it to its owner's graveyard as its final resolution step unless replaced;
// treat “instead” as a replacement that prevents the original event; reveal
// the card without moving it and cease revealing it when reordered; then
// randomize the library.
const nexusOfFateScenarioOracleID = "6c1d22d4-f28e-4041-a9b6-1575e8929b61"

func TestNexusOfFateScenario(t *testing.T) {
	t.Run("Nexus of Fate", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(nexusOfFateScenarioOracleID)
		if err != nil {
			t.Fatalf("exact Nexus of Fate registry lookup failed: %v", err)
		}
		if def.Name != "Nexus of Fate" {
			t.Fatalf("exact registry lookup returned %q, want Nexus of Fate", def.Name)
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Library card one"}})
		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Library card two"}})
		reorderVersionBeforeCast := g.Players[game.Player1].Library.ReorderVersion()
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)

		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Nexus of Fate could not be cast for {5}{U}{U}")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after casting Nexus of Fate = %d, want 0", got)
		}
		resolveStackWithTriggers(engine, g, [game.NumPlayers]PlayerAgent{})

		if !g.Players[game.Player1].Library.Contains(cardID) {
			t.Fatal("resolving Nexus of Fate was not shuffled into its owner's library")
		}
		if g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("Nexus of Fate went to its owner's graveyard instead of its library")
		}
		if got := g.Players[game.Player1].Library.ReorderVersion(); got != reorderVersionBeforeCast+1 {
			t.Fatalf("owner's library reorder version = %d, want exactly one shuffle after %d",
				got, reorderVersionBeforeCast)
		}
		assertEvent(t, g.Events, game.EventCardRevealed, func(event game.Event) bool {
			return event.CardID == cardID && event.Player == game.Player1
		})
		assertEvent(t, g.Events, game.EventZoneChanged, func(event game.Event) bool {
			return event.CardID == cardID &&
				event.FromZone == zone.Stack &&
				event.ToZone == zone.Library
		})
		assertExtraTurnSpellResult(t, engine, g, "Nexus of Fate")
	})
}
