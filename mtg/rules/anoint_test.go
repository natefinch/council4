package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Anoint Oracle ID fcb03c54-5b9a-428d-bbf6-ef8977770c8d, printing
// 193af7bd-547b-489b-bf21-6a2873311afc. Exact text: “Buyback {3} (You may
// pay an additional {3} as you cast this spell. If you do, put this card into
// your hand as it resolves.) Prevent the next 3 damage that would be dealt to
// target creature this turn.” Current Scryfall face retrieved 2026-12-21 agrees;
// raw response is retained at .cardwork/sources/anoint-card.json. Rulings
// retrieved 2026-12-21 from
// https://api.scryfall.com/cards/193af7bd-547b-489b-bf21-6a2873311afc/rulings
// returned an empty list; raw response is retained at
// .cardwork/sources/anoint-rulings.json. Wizards rules index
// https://magic.wizards.com/en/rules listed 2026-11-06 as current on
// 2026-12-21. Read that official TXT (SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829) and the
// run-pinned 2026-09-25 edition (SHA-256
// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca), pinned
// by testdata/card-authoring/commander-choice-apnap.json. Official TXT URLs are
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt; local
// copies are .cardwork/sources/MagicCompRules-2026-11-06.txt and
// .cardwork/sources/MagicCompRules-2026-09-25.txt. Read 115.1a, 118.8a-b, 601.2b/c/f-h,
// 608.2b-c, 615.1-7 and 702.27a: choose a creature target as cast, prevent
// the next three damage to it one point at a time for the turn, and return the
// spell to its owner's hand instead of graveyard only if buyback was paid and
// it resolves.
func TestAnointBuybackPreventionScenario(t *testing.T) {
	t.Run("Anoint", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		target := addCombatCreaturePermanentWithPower(g, game.Player2, 10)
		registry, engine := buybackInteractionRuntime(t)
		targetRef := game.PermanentTarget(target.ObjectID)
		cardID, spell := castSupportedBuybackSpell(
			t, g, registry, engine, authored.Anoint, []game.Target{targetRef},
			[]mana.Color{mana.W, mana.C, mana.C, mana.C},
		)
		if len(spell.Targets) != 1 || spell.Targets[0] != targetRef {
			t.Fatal("Anoint did not retain the chosen creature target")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		assertBuybackSpellReturned(t, g, cardID)
		if len(g.PreventionShields) != 1 {
			t.Fatalf("prevention shields = %d, want one", len(g.PreventionShields))
		}
		shield := g.PreventionShields[0]
		if shield.PermanentID != target.ObjectID || shield.Amount != 3 ||
			shield.Duration != game.DurationUntilEndOfTurn {
			t.Fatalf("shield = %+v, want 3 damage to target until end of turn", shield)
		}

		attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 6)
		g.Combat = blockedCombat(attacker, target)
		engine.resolveCombatDamage(g, &TurnLog{})
		if target.MarkedDamage != 3 {
			t.Fatalf("target marked damage = %d, want 3 after preventing 3 of 6", target.MarkedDamage)
		}
	})
}
