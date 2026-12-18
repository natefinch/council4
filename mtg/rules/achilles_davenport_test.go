package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Achilles Davenport Oracle ID b921a672-721e-4bd8-a10b-a6de8c13c7d8,
// printing f8ead24c-dd4a-40cd-839e-de08017a7c29: {2}{U}{B}, Legendary
// Creature — Human Assassin, 3/3. Exact text: “Freerunning {U}{B} (You may
// cast this spell for its freerunning cost if you dealt combat damage to a
// player this turn with an Assassin or commander.) Menace (This creature
// can't be blocked except by two or more creatures.) Other Assassins you
// control get +1/+1.” Current Scryfall card response retrieved 2026-12-18
// agrees with the pinned face and is retained in
// .cardwork/sources/f8ead24c-dd4a-40cd-839e-de08017a7c29-card.json.
// Scryfall rulings retrieved 2026-12-18 from
// https://api.scryfall.com/cards/f8ead24c-dd4a-40cd-839e-de08017a7c29/rulings;
// the complete response is retained in .cardwork/sources/f8ead24c-dd4a-40cd-839e-de08017a7c29-rulings.json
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
// 601.2b/f-h (Freerunning), 702.111b (Menace), 604.1/611.3b (static effects),
// and 613.1g/613.4c (continuous +1/+1 in layer 7c).
func TestAchillesDavenportFreerunningScenario(t *testing.T) {
	t.Run("AchillesDavenport", func(t *testing.T) {
		g, engine, cardID, _, damageSource := castFreerunningCardFromRegistry(
			t, "Achilles Davenport", "b921a672-721e-4bd8-a10b-a6de8c13c7d8",
			[]mana.Color{mana.U, mana.B},
		)
		friendAssassin := addCombatPermanent(g, game.Player1, freerunningAttacker(types.Assassin))
		friendNonAssassin := addCombatPermanent(g, game.Player1, freerunningAttacker(types.Human))
		opponentAssassin := addCombatPermanent(g, game.Player2, freerunningAttacker(types.Assassin))
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

		achilles := permanentForCard(g, cardID)
		if achilles == nil || !hasKeyword(g, achilles, game.Menace) {
			t.Fatalf("Achilles Davenport = %+v, want a battlefield creature with menace", achilles)
		}
		checkPowerToughness := func(label string, permanent *game.Permanent, want int) {
			t.Helper()
			power := effectivePower(g, permanent)
			toughness, hasToughness := effectiveToughness(g, permanent)
			if power != want || !hasToughness || toughness != want {
				t.Errorf("%s is %d/%d, want %d/%d", label, power, toughness, want, want)
			}
		}
		checkPowerToughness("Achilles Davenport (not boosted by its own ability)", achilles, 3)
		checkPowerToughness("Assassin controlled by Achilles's controller", friendAssassin, 3)
		checkPowerToughness("Freerunning damage source", damageSource, 3)
		checkPowerToughness("non-Assassin controlled by Achilles's controller", friendNonAssassin, 2)
		checkPowerToughness("opponent's Assassin", opponentAssassin, 2)
	})
}
