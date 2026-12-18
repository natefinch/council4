package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Merciless Harlequin Oracle ID 10e0ccdf-9a31-402a-9fbf-f501ce63fa52,
// printing 1bb19a35-7224-4fe2-a0c0-17b93d2837ad: {2}{B}, Creature — Human
// Assassin, 2/1. Exact text: “Freerunning {1}{B} (You may cast this spell
// for its freerunning cost if you dealt combat damage to a player this turn
// with an Assassin or commander.) When this creature enters, you draw a card
// and you lose 1 life.” Current Scryfall card response retrieved 2026-12-18
// agrees with the pinned face and is retained in
// .cardwork/sources/1bb19a35-7224-4fe2-a0c0-17b93d2837ad-card.json.
// Scryfall rulings retrieved 2026-12-18 from
// https://api.scryfall.com/cards/1bb19a35-7224-4fe2-a0c0-17b93d2837ad/rulings;
// the complete response is retained in .cardwork/sources/1bb19a35-7224-4fe2-a0c0-17b93d2837ad-rulings.json
// and contains one 2024-07-05 ruling: “Once an Assassin creature or commander
// you control deals combat damage to a player in a turn, you can cast spells
// for their freerunning costs for the rest of that turn. It doesn’t matter
// what happens to that Assassin or commander after that.”
// The official rules page https://magic.wizards.com/en/rules listed 2026-11-06
// as current; the run's pinned edition is 2026-09-25. Read the downloaded
// official TXT editions at .cardwork/sources/MagicCompRules-20260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// and .cardwork/sources/MagicCompRules-20261106.txt (SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829);
// URLs are https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// and https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 702.173a, 118.9a-d and
// 601.2b/f-h (qualifying damage and alternative-cost announcement/payment),
// 603.2/603.6a (ETB trigger), 121.2 (draw one card), and 119.4 (lose one life).
func TestMercilessHarlequinFreerunningScenario(t *testing.T) {
	t.Run("MercilessHarlequin", func(t *testing.T) {
		g, engine, cardID, _, _ := castFreerunningCardFromRegistry(
			t, "Merciless Harlequin", "10e0ccdf-9a31-402a-9fbf-f501ce63fa52",
			[]mana.Color{mana.C, mana.B},
		)
		drawn := addCardToLibrary(g, game.Player1, &game.CardDef{
			CardFace: game.CardFace{Name: "Merciless Harlequin draw"},
		})

		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if permanentForCard(g, cardID) == nil {
			t.Fatal("Merciless Harlequin did not enter after resolving")
		}
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Merciless Harlequin's ETB ability did not trigger")
		}
		if g.Stack.Size() != 1 {
			t.Fatalf("Merciless Harlequin ETB trigger stack size = %d, want one", g.Stack.Size())
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if !g.Players[game.Player1].Hand.Contains(drawn) || g.Players[game.Player1].Life != 39 {
			t.Fatalf("ETB result: drew=%t life=%d; want one card drawn and life 39",
				g.Players[game.Player1].Hand.Contains(drawn), g.Players[game.Player1].Life)
		}
	})
}
