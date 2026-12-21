package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Eagle Vision Oracle ID f96f1b4c-f06a-4374-8d8f-aaa06c6108c3, printing
// 5197e8d6-cbfe-4469-95e1-f17eeb4715f1. Exact text: “Freerunning {1}{U}
// (You may cast this spell for its freerunning cost if you dealt combat damage
// to a player this turn with an Assassin or commander.) Draw three cards.”
// Current Scryfall face retrieved 2026-12-21 agrees; raw response is retained at
// .cardwork/sources/eagle-vision-card.json. Rulings retrieved 2026-12-21 from
// https://api.scryfall.com/cards/5197e8d6-cbfe-4469-95e1-f17eeb4715f1/rulings:
// one WotC ruling (2024-07-05): “Once an Assassin creature or commander you
// control deals combat damage to a player in a turn, you can cast spells for
// their freerunning costs for the rest of that turn. It doesn’t matter what
// happens to that Assassin or commander after that.” Raw ruling response is
// retained at .cardwork/sources/eagle-vision-rulings.json. Wizards rules index https://magic.wizards.com/en/rules listed 2026-11-06 as
// current on 2026-12-21. Read that official TXT (SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829) and the
// run-pinned 2026-09-25 edition (SHA-256
// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca), pinned
// by testdata/card-authoring/commander-choice-apnap.json. Official TXT URLs are
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt; local
// copies are .cardwork/sources/MagicCompRules-2026-11-06.txt and
// .cardwork/sources/MagicCompRules-2026-09-25.txt. Read 702.173a, 118.9a-d, 601.2b/f-h and
// 121.1-2: freerunning is an optional alternative cost conditioned on combat
// damage from a then-controlled Assassin/commander; drawing three means three
// individual top-of-library cards go to the caster's hand.
func TestEagleVisionFreerunningScenario(t *testing.T) {
	t.Run("EagleVision", func(t *testing.T) {
		g, engine, _, _, _ := castFreerunningCardFromRegistry(
			t, "Eagle Vision", "f96f1b4c-f06a-4374-8d8f-aaa06c6108c3",
			[]mana.Color{mana.C, mana.U},
		)
		first := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "First draw"}})
		second := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Second draw"}})
		third := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Third draw"}})

		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

		if !g.Players[game.Player1].Hand.Contains(first) ||
			!g.Players[game.Player1].Hand.Contains(second) ||
			!g.Players[game.Player1].Hand.Contains(third) {
			t.Fatal("Eagle Vision did not draw all three cards")
		}
	})
}
