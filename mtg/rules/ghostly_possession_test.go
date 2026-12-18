package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

const ghostlyPossessionTestOracleID = "8104a51d-f07b-45d6-aaa7-c6386d6de8bf"

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Ghostly Possession Oracle ID 8104a51d-f07b-45d6-aaa7-c6386d6de8bf, printing c11eb854-4c03-4abd-aaf1-9718608a34b3,
// text "Enchant creature / Enchanted creature has flying. / Prevent all combat damage that would be dealt to and dealt by enchanted creature."
// Scryfall card endpoint https://api.scryfall.com/cards/c11eb854-4c03-4abd-aaf1-9718608a34b3 and rulings URI
// https://api.scryfall.com/cards/c11eb854-4c03-4abd-aaf1-9718608a34b3/rulings were fetched 2026-12-18; rulings were empty.
// Wizards Comprehensive Rules TXT effective November 6, 2026: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 601.2a-c/f-i, 608.2b, 608.3b-c, 303.4a-b/m, 702.5a, 613.1f, 702.9a-c, 120.2a, 510.1-2, 120.4b, 615.1/1a/4/6.
// The Aura targets and attaches to a creature, adds flying in layer 6, and prevents combat damage involving that current attachment.
func TestGhostlyPossessionGrantsFlyingAndPreventsCombatDamage(t *testing.T) {
	t.Run("GhostlyPossession", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(ghostlyPossessionTestOracleID)
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Ghostly Possession" {
			t.Fatalf("Oracle ID lookup returned %q, want Ghostly Possession", def.Name)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		host := addCombatCreaturePermanentWithPower(g, game.Player1, 4)
		attacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		auraID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setMainPhasePriority(g, game.Player1)

		cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Ghostly Possession was not castable for {2}{W} targeting the creature")
		}
		if g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 || g.Players[game.Player1].ManaPool.Amount(mana.W) != 0 {
			t.Fatal("Ghostly Possession did not pay {2}{W}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		aura, ok := findPermanentByCardID(g, auraID)
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID {
			t.Fatalf("Ghostly Possession did not resolve attached to its target: %+v", aura)
		}
		if !hasKeyword(g, host, game.Flying) {
			t.Fatal("Ghostly Possession did not grant flying to the enchanted creature")
		}

		g.Turn.ActivePlayer = game.Player2
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepCombatDamage
		g.Combat = blockedCombat(attacker, host)
		engine.resolveCombatDamage(g, &TurnLog{})
		if got := markedDamage(t, g, host); got != 0 {
			t.Fatalf("combat damage dealt to Ghostly Possession's enchanted creature = %d, want 0", got)
		}
	})
}
