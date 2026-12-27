package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle 22113051-c971-4108-953b-95356d21323a, printing
// 00c46d18-064e-403a-bf39-ec655d78390a. The exact face was checked against
// https://api.scryfall.com/cards/00c46d18-064e-403a-bf39-ec655d78390a on
// 2026-12-26; its mana cost, 4/2 Creature — Ox, and full Oracle text agree with
// the pin: “When this creature enters, discard your hand, then draw three cards.
// Escape—{R}{R}, Exile eight other cards from your graveyard. (You may cast this
// card from your graveyard for its escape cost.) This creature escapes with a
// +1/+1 counter on it.” The full response is retained as
// .cardwork/ox-of-agonas-current-scryfall.json. Rulings URL
// https://api.scryfall.com/cards/00c46d18-064e-403a-bf39-ec655d78390a/rulings
// returned has_more=false and all eight WotC rulings (2020-01-24) on
// 2026-12-26, retained as .cardwork/ox-of-agonas-rulings.json. They include
// that it draws three even when no cards were discarded, Escape doesn't change
// graveyard-casting timing, and Escape's additional costs must still be paid.
// Official Wizards Comprehensive Rules, effective 2026-11-06, verified from
// https://magic.wizards.com/en/rules and retrieved from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (raw verified text retained as .cardwork/MagicCompRules-20261106.txt).
// Read 400.7/400.7d, 601.2b/f-h, 603.2-3/603.6a, 608.2c, 614.1c/614.12,
// 701.9a-b, 702.138a-c, and 121.2/121.2a. These require an Escape cast to pay
// its chosen alternative and additional costs, preserve the spell's Escape
// provenance for the entry-counter replacement, trigger on battlefield entry,
// discard the whole hand before drawing, and make the three draws individually.
func TestOxOfAgonasOwnText(t *testing.T) {
	t.Run("Ox of Agonas", func(t *testing.T) {
		def := registeredEscapeCreature(t, "22113051-c971-4108-953b-95356d21323a", "Ox of Agonas")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		ox := addCardToGraveyard(g, game.Player1, def)
		fuel := escapeCounterFuel(g, 8)
		discarded := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Ox's discarded card"}})
		drawn := make([]id.ID, 0, 3)
		for i := range 3 {
			drawn = append(drawn, addCardToLibrary(g, game.Player1,
				&game.CardDef{CardFace: game.CardFace{Name: fmt.Sprintf("Ox draw %d", i+1)}}))
		}

		player := g.Players[game.Player1]
		player.ManaPool.Add(mana.R, 2)
		setMainPhasePriority(g, game.Player1)
		spell := castFromGraveyardOrFail(t, g, engine,
			action.CastSpellFromZone(ox, zone.Graveyard, nil, 0, nil))
		if !spell.Escaped || player.ManaPool.Total() != 0 {
			t.Fatalf("Escape cast = escaped %v, remaining mana %d; want Escape for exactly {R}{R}", spell.Escaped, player.ManaPool.Total())
		}
		for _, card := range fuel {
			if !player.Exile.Contains(card) {
				t.Fatalf("Escape cost did not exile one of its eight other cards: %d", card)
			}
		}
		if player.Graveyard.Contains(ox) || player.Exile.Contains(ox) {
			t.Fatal("Ox did not move from its graveyard to the stack as it was cast")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		permanent := permanentByCardID(g, ox)
		requireEscapeEntry(t, g, permanent, 1)
		if effectivePower(g, permanent) != 5 || effectiveToughnessMust(t, g, permanent) != 3 {
			t.Fatal("escaped Ox of Agonas did not enter as a 5/3")
		}
		if !player.Hand.Contains(discarded) || player.Hand.Size() != 1 {
			t.Fatal("Ox's enters trigger altered its controller's hand before resolving")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Ox of Agonas did not trigger its enters ability")
		}
		trigger, ok := g.Stack.Peek()
		if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != permanent.ObjectID ||
			trigger.Controller != game.Player1 {
			t.Fatalf("Ox enters trigger = %+v, want its own controller's trigger", trigger)
		}

		start := len(g.Events)
		engine.resolveTopOfStack(g, &TurnLog{})
		discardCount, drawCount := 0, 0
		lastDiscard, firstDraw := -1, -1
		for i, event := range g.Events[start:] {
			switch event.Kind {
			case game.EventCardDiscarded:
				discardCount++
				lastDiscard = i
			case game.EventCardDrawn:
				drawCount++
				if firstDraw < 0 {
					firstDraw = i
				}
			}
		}
		if discardCount != 1 || drawCount != 3 || lastDiscard < 0 || firstDraw <= lastDiscard {
			t.Fatalf("Ox trigger events: %d discards, %d draws, last discard=%d, first draw=%d; want one full-hand discard before three draws",
				discardCount, drawCount, lastDiscard, firstDraw)
		}
		if !player.Graveyard.Contains(discarded) || player.Hand.Size() != 3 || player.Library.Size() != 0 {
			t.Fatalf("Ox trigger left hand/graveyard/library sizes %d/%d/%d; want 3/1/0",
				player.Hand.Size(), player.Graveyard.Size(), player.Library.Size())
		}
		for _, card := range drawn {
			if !player.Hand.Contains(card) {
				t.Fatalf("Ox trigger did not draw library card %d", card)
			}
		}
	})
}
