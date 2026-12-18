package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

const sandskinTestOracleID = "13628636-7fc1-426e-abac-07fc35caf81b"

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sandskin Oracle ID 13628636-7fc1-426e-abac-07fc35caf81b, printing 80b59844-c9d4-4bc1-86e6-4cc596d9165d,
// text "Enchant creature / Prevent all combat damage that would be dealt to and dealt by enchanted creature."
// Scryfall card endpoint https://api.scryfall.com/cards/80b59844-c9d4-4bc1-86e6-4cc596d9165d and rulings URI
// https://api.scryfall.com/cards/80b59844-c9d4-4bc1-86e6-4cc596d9165d/rulings were fetched 2026-12-18; rulings were empty.
// Wizards Comprehensive Rules TXT effective November 6, 2026: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 601.2a-c/f-i, 608.2b, 608.3b-c, 303.4a-b/m, 702.5a, 120.2a, 510.1-2, 120.4b, 615.1/1a/4/6.
// The Aura targets a creature when cast and resolves attached to it; its current attachment's combat damage is prevented before dealing.
func TestSandskinPreventsItsCombatDamage(t *testing.T) {
	t.Run("Sandskin", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(sandskinTestOracleID)
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Sandskin" {
			t.Fatalf("Oracle ID lookup returned %q, want Sandskin", def.Name)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		host := addCombatCreaturePermanentWithPower(g, game.Player1, 4)
		auraID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setMainPhasePriority(g, game.Player1)

		cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Sandskin was not castable for {2}{W} targeting the creature")
		}
		if g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 || g.Players[game.Player1].ManaPool.Amount(mana.W) != 0 {
			t.Fatal("Sandskin did not pay {2}{W}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		aura, ok := findPermanentByCardID(g, auraID)
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID {
			t.Fatalf("Sandskin did not resolve attached to its target: %+v", aura)
		}

		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepCombatDamage
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: host.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		life := g.Players[game.Player2].Life
		engine.resolveCombatDamage(g, &TurnLog{})
		if dealt := life - g.Players[game.Player2].Life; dealt != 0 {
			t.Fatalf("combat damage dealt by Sandskin's enchanted creature = %d, want 0", dealt)
		}
	})
}
