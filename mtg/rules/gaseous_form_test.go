package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

const gaseousFormTestOracleID = "896af9a9-12a2-4dd6-957c-e52150b5f3a2"

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Gaseous Form Oracle ID 896af9a9-12a2-4dd6-957c-e52150b5f3a2, printing c5464250-a6a9-4399-a67f-2488073794e9,
// text "Enchant creature / Prevent all combat damage that would be dealt to and dealt by enchanted creature."
// Scryfall card endpoint https://api.scryfall.com/cards/c5464250-a6a9-4399-a67f-2488073794e9 and rulings URI
// https://api.scryfall.com/cards/c5464250-a6a9-4399-a67f-2488073794e9/rulings were fetched 2026-12-18; ruling (2016-06-08): "The enchanted creature can still attack and block."
// Wizards Comprehensive Rules TXT effective November 6, 2026: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 601.2a-c/f-i, 608.2b, 608.3b-c, 303.4a-b/m, 702.5a, 120.2a, 510.1-2, 120.4b, 615.1/1a/4/6.
// The Aura resolves attached to the targeted creature; while attached it can block normally but prevents combat damage to and from it.
func TestGaseousFormPreventsCombatDamageToAndByItsCreature(t *testing.T) {
	t.Run("GaseousForm", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(gaseousFormTestOracleID)
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Gaseous Form" {
			t.Fatalf("Oracle ID lookup returned %q, want Gaseous Form", def.Name)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		host := addCombatCreaturePermanentWithPower(g, game.Player1, 4)
		attacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		auraID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		setMainPhasePriority(g, game.Player1)

		cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Gaseous Form was not castable for {2}{U} targeting the creature")
		}
		if g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 || g.Players[game.Player1].ManaPool.Amount(mana.U) != 0 {
			t.Fatal("Gaseous Form did not pay {2}{U}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		aura, ok := findPermanentByCardID(g, auraID)
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID {
			t.Fatalf("Gaseous Form did not resolve attached to its target: %+v", aura)
		}

		g.Turn.ActivePlayer = game.Player2
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepCombatDamage
		g.Combat = blockedCombat(attacker, host)
		engine.resolveCombatDamage(g, &TurnLog{})
		if got := markedDamage(t, g, host); got != 0 {
			t.Fatalf("combat damage dealt to Gaseous Form's enchanted creature = %d, want 0", got)
		}
		if got := markedDamage(t, g, attacker); got != 0 {
			t.Fatalf("combat damage dealt by Gaseous Form's enchanted creature = %d, want 0", got)
		}
	})
}
