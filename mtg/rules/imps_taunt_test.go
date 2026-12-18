package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Imps' Taunt, TMP #138, Oracle ID 7ebec169-d941-460e-9e3c-ba54b5066b05,
// printing revision 79d6ed64-9f5c-4233-85a9-028b8e5949c3. Scryfall's card API
// at https://api.scryfall.com/cards/79d6ed64-9f5c-4233-85a9-028b8e5949c3
// confirmed on 2026-12-18: "Buyback {3} (You may pay an additional {3} as you
// cast this spell. If you do, put this card into your hand as it resolves.)
// Target creature attacks this turn if able." Its rulings URI
// https://api.scryfall.com/cards/79d6ed64-9f5c-4233-85a9-028b8e5949c3/rulings
// returned 0 records on that date. Official Wizards CR effective 2026-11-06,
// verified at https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 115.1a and 601.2c require the target at casting; 601.2b/f-h and 702.27a
// make buyback an optional additional casting cost that returns the spell to
// its owner's hand only as it resolves; 608.2b-c rechecks targets and resolves
// instructions; 611.2a gives the rule effect its stated duration; 508.1a,c-d
// require a legal attack and maximize attack requirements without violating
// restrictions or requiring optional attack costs.
func TestImpsTauntScenario(t *testing.T) {
	t.Run("ImpsTaunt", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		target := addCombatCreaturePermanent(g, game.Player1)
		registry, engine := buybackInteractionRuntime(t)
		targetRef := game.PermanentTarget(target.ObjectID)
		cardID, spell := castSupportedBuybackSpell(
			t, g, registry, engine, authored.ImpsTaunt, []game.Target{targetRef},
			[]mana.Color{mana.B, mana.C, mana.C, mana.C, mana.C},
		)
		if !spell.BuybackPaid {
			t.Fatal("Imps' Taunt did not record its buyback payment")
		}
		if len(spell.Targets) != 1 || spell.Targets[0] != targetRef {
			t.Fatal("Imps' Taunt did not retain the chosen creature target")
		}

		engine.resolveTopOfStack(g, &TurnLog{})

		assertBuybackSpellReturned(t, g, cardID)
		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Turn.PriorityPlayer = game.Player1
		g.Combat = &game.CombatState{}
		legal := legalDeclareAttackersActions(g, game.Player1)
		if len(legal) == 0 {
			t.Fatal("Imps' Taunt left no legal declare-attackers action")
		}

		var attack action.Action
		for i, candidate := range legal {
			declarations := mustDeclareAttackersPayload(t, candidate)
			if !slices.ContainsFunc(declarations.Attackers, func(declaration game.AttackDeclaration) bool {
				return declaration.Attacker == target.ObjectID
			}) {
				t.Fatalf("legal action %d did not require the targeted creature to attack: %+v", i, declarations.Attackers)
			}
			if i == 0 {
				attack = candidate
			}
		}
		if !engine.applyAction(g, game.Player1, attack) {
			t.Fatal("Engine rejected a legal declaration attacking with Imps' Taunt's target")
		}
		if !slices.ContainsFunc(g.Combat.Attackers, func(declaration game.AttackDeclaration) bool {
			return declaration.Attacker == target.ObjectID
		}) {
			t.Fatal("Imps' Taunt's target was not declared as an attacker")
		}
	})
}
