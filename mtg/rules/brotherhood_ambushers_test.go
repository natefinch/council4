package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Brotherhood Ambushers Oracle ID aea65f96-3c76-4761-9a7a-2d5c10d75ca0,
// printing 91ef922e-81b4-47e6-bd37-8ec0cb29700a: {4}{B}, Creature — Human
// Assassin, 6/3. Exact text: “Freerunning {3}{B} (You may cast this spell
// for its freerunning cost if you dealt combat damage to a player this turn
// with an Assassin or commander.)” Current Scryfall card response retrieved
// 2026-12-18 agrees with the pinned face and is retained in
// .cardwork/sources/91ef922e-81b4-47e6-bd37-8ec0cb29700a-card.json.
// Scryfall rulings retrieved 2026-12-18 from
// https://api.scryfall.com/cards/91ef922e-81b4-47e6-bd37-8ec0cb29700a/rulings;
// the complete response is retained in .cardwork/sources/91ef922e-81b4-47e6-bd37-8ec0cb29700a-rulings.json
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
// 601.2b/f-h: the alternative cost is optional, replaces the mana cost, and
// requires qualifying damage by an Assassin/commander controlled at damage time.
func TestBrotherhoodAmbushersFreerunningScenario(t *testing.T) {
	t.Run("BrotherhoodAmbushers", func(t *testing.T) {
		g, engine, cardID, _, _ := castFreerunningCardFromRegistry(
			t, "Brotherhood Ambushers", "aea65f96-3c76-4761-9a7a-2d5c10d75ca0",
			[]mana.Color{mana.C, mana.C, mana.C, mana.B},
		)
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

		ambushers := permanentForCard(g, cardID)
		if ambushers == nil || ambushers.Controller != game.Player1 ||
			effectivePower(g, ambushers) != 6 {
			t.Fatalf("Brotherhood Ambushers = %+v, want the 6/3 creature under its caster's control",
				ambushers)
		}
		toughness, hasToughness := effectiveToughness(g, ambushers)
		if !hasToughness || toughness != 3 {
			t.Fatalf("Brotherhood Ambushers toughness = %d, want 3", toughness)
		}
	})
}
