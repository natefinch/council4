package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Distract the Guards Oracle ID 5b3687e5-546f-4a70-aa5c-b7db3300a3f4,
// printing 5554433e-0dee-4960-a58c-c4a24e01a989: {1}{W}{W}, Sorcery. Exact
// text: “Freerunning {1}{W} (You may cast this spell for its freerunning cost
// if you dealt combat damage to a player this turn with an Assassin or
// commander.) Create three 1/1 white Human Rogue creature tokens.” Current
// Scryfall card response retrieved 2026-12-18 agrees with the pinned face and
// is retained in .cardwork/sources/5554433e-0dee-4960-a58c-c4a24e01a989-card.json.
// Scryfall rulings retrieved 2026-12-18 from
// https://api.scryfall.com/cards/5554433e-0dee-4960-a58c-c4a24e01a989/rulings;
// the complete response is retained in .cardwork/sources/5554433e-0dee-4960-a58c-c4a24e01a989-rulings.json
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
// plus 111.3-4 (token characteristics and the default Human Rogue Token name).
func TestDistractTheGuardsFreerunningScenario(t *testing.T) {
	t.Run("DistractTheGuards", func(t *testing.T) {
		g, engine, _, _, _ := castFreerunningCardFromRegistry(
			t, "Distract the Guards", "5b3687e5-546f-4a70-aa5c-b7db3300a3f4",
			[]mana.Color{mana.C, mana.W},
		)
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

		var tokens []*game.Permanent
		for _, permanent := range g.Battlefield {
			if permanent.Token && permanent.TokenDef != nil &&
				permanent.TokenDef.Name == "Human Rogue Token" {
				tokens = append(tokens, permanent)
			}
		}
		if len(tokens) != 3 {
			t.Fatalf("created %d Human Rogue tokens, want three", len(tokens))
		}
		for _, token := range tokens {
			power := effectivePower(g, token)
			toughness, hasToughness := effectiveToughness(g, token)
			if token.Controller != game.Player1 ||
				!token.TokenDef.HasType(types.Creature) ||
				!token.TokenDef.HasSubtype(types.Human) ||
				!token.TokenDef.HasSubtype(types.Rogue) ||
				len(token.TokenDef.Colors) != 1 || token.TokenDef.Colors[0] != color.White ||
				power != 1 || !hasToughness || toughness != 1 {
				t.Fatalf("created token = %+v, stats=%d/%d; want controlled white 1/1 Human Rogue",
					token, power, toughness)
			}
		}
	})
}
