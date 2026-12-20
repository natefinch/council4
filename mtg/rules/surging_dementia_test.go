package rules

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Oracle ID dd7f46c2-98f7-46e6-92ce-51fa95d2f0c8, printing 1eb7cb72-24f7-433b-9858-26009189daaa,
// checked 2026-12-20: "Ripple 4 (When you cast this spell, you may reveal the top four cards of your library.
// You may cast spells with the same name as this spell from among those cards without paying their mana costs.
// Put the rest on the bottom of your library.) Target player discards a card." Current Scryfall card endpoint
// https://api.scryfall.com/cards/1eb7cb72-24f7-433b-9858-26009189daaa matched; rulings endpoint
// https://api.scryfall.com/cards/1eb7cb72-24f7-433b-9858-26009189daaa/rulings returned 0 records.
// Official Comprehensive Rules effective 2026-11-06, verified at https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt: 115.1a/115.2, 118.9a-d,
// 601.2a-i, 603.2-3, 608.2b/c/g, 701.9a-b, and 702.60a. These require target selection during casting, a cast-triggered
// optional Ripple reveal/free-cast sequence with uncast reveals put on the library bottom, and the affected player choosing
// the card to discard as the targeted spell resolves.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestSurgingDementiaScenario(t *testing.T) {
	t.Run("Surging Dementia", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := surgingScenarioEngine(t, authored.SurgingDementia)
		copyID := addSurgingRippleCards(g, authored.SurgingDementia.New(), 0)
		spellID := addCardToHand(g, game.Player1, authored.SurgingDementia.New())
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		setSurgingMainPhase(g)

		cast := action.CastSpell(spellID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast Surging Dementia for {1}{B} targeting Player2")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Surging Dementia did not pay its {1}{B} cost")
		}

		addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Player1 discard A"}})
		addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Player1 discard B"}})
		addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player2 discard A"}})
		addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player2 discard B"}})
		totalHandCards := g.Players[game.Player1].Hand.Size() + g.Players[game.Player2].Hand.Size()
		player2Graveyard := g.Players[game.Player2].Graveyard.Size()

		resolveSurgingStack(engine, g)

		if !g.Players[game.Player1].Graveyard.Contains(spellID) || !g.Players[game.Player1].Graveyard.Contains(copyID) {
			t.Fatal("the original and Ripple-cast Surging Dementia did not finish in their owner's graveyard")
		}
		if got := g.Players[game.Player1].Hand.Size() + g.Players[game.Player2].Hand.Size(); totalHandCards-got != 2 {
			t.Fatalf("targeted spells discarded %d cards, want two", totalHandCards-got)
		}
		if got := g.Players[game.Player2].Graveyard.Size(); got <= player2Graveyard {
			t.Fatal("Surging Dementia's announced target did not discard a card")
		}
		if got := g.Players[game.Player1].Library.Size(); got != 3 {
			t.Fatalf("library has %d cards after Ripple, want the three uncast revealed cards", got)
		}
	})
}
