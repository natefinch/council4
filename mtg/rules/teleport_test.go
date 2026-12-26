package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Teleport Oracle ID 9efcf3d1-a0be-4a34-90c6-85a46b48fb83, printing
// 39c65d23-4bc5-4f79-a0e5-0cd4b2660f96 ({U}{U}{U} Instant): "Cast this spell
// only during the declare attackers step. Target creature can't be blocked
// this turn." Scryfall rulings URI
// https://api.scryfall.com/cards/39c65d23-4bc5-4f79-a0e5-0cd4b2660f96/rulings
// retrieved 2026-12-26 and returned no rulings (empty data list).
//
// Official Wizards Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and verified at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 117.1a and 508.2 allow an instant after attackers are declared when its
// controller has priority; 601.2c/h and 601.3 require choosing a legal creature
// target, paying {U}{U}{U}, and obeying the printed step restriction; 608.2b
// applies the effect only to a still-legal target; 509.1a-b govern blocker
// choices/restrictions; and 611.2a requires the granted can't-be-blocked rule
// effect to last through the turn and then expire.
func TestTeleportAttackerCannotBeBlockedThisTurn(t *testing.T) {
	t.Run("Teleport", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID("9efcf3d1-a0be-4a34-90c6-85a46b48fb83")
		if err != nil {
			t.Fatalf("lookup Teleport by Oracle ID: %v", err)
		}
		if def.Name != "Teleport" {
			t.Fatalf("Oracle identity resolved to %q, want Teleport", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Turn.Phase, g.Turn.Step, g.Turn.CombatPhasesThisTurn =
			game.PhaseCombat, game.StepDeclareAttackers, 1
		engine := NewEngine(nil)

		target := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		otherAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
			{Attacker: target.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
			{Attacker: otherAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		}}
		if !canBlockAttacker(g, blocker, target) || !canBlockAttacker(g, blocker, otherAttacker) {
			t.Fatal("setup should allow the blocker to block either attacker")
		}

		card := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.U, 3)
		cast := action.CastSpell(card, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
		outsideStep := g.Clone()
		outsideStep.Turn.Step = game.StepDeclareBlockers
		if containsAction(engine.legalActions(outsideStep, game.Player1), cast) {
			t.Fatal("Teleport was castable outside the declare attackers step")
		}
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Teleport was not castable for {U}{U}{U} during the declare attackers step")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("casting Teleport failed")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Teleport did not pay its {U}{U}{U} cost")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if canBlockAttacker(g, blocker, target) {
			t.Fatal("Teleport's target could still be blocked this turn")
		}
		if !canBlockAttacker(g, blocker, otherAttacker) {
			t.Fatal("Teleport prevented blocking an untargeted attacker")
		}

		engine.runEndingPhase(g, allPassAgents())
		if !canBlockAttacker(g, blocker, target) {
			t.Fatal("Teleport's can't-be-blocked effect remained after this turn")
		}
	})
}
