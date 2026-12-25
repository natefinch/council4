package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Festival Oracle ID 8e594801-4a8d-4dcd-b328-7eb3de65cf90, printing/revision
// e9357990-701a-4336-b545-ac5a24d89cad: "Cast this spell only during an
// opponent's upkeep. Creatures can't attack this turn." The current Scryfall
// card record retrieved 2026-12-25 agrees; its rulings endpoint
// https://api.scryfall.com/cards/e9357990-701a-4336-b545-ac5a24d89cad/rulings
// returned no rulings. Read WotC's Comprehensive Rules effective 2026-11-06,
// from https://magic.wizards.com/en/rules, verified local copy
// .cardwork/MagicCompRules-20261106.txt:
// 117.1a, 503.1 and 601.3 require an instant spell restriction to be obeyed
// during casting and define the upkeep window; 508.1 governs declaring
// attackers; 611.2a,c and 514.2 govern the global effect, duration and expiry.
func TestFestivalOpponentUpkeepBansAttacksForTurn(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("8e594801-4a8d-4dcd-b328-7eb3de65cf90")
	if err != nil {
		t.Fatalf("lookup Festival: %v", err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	casterCard := addCardToHand(g, game.Player1, def)
	attacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	spell := action.CastSpell(casterCard, nil, 0, nil)

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	if containsAction(engine.legalActions(g, game.Player1), spell) {
		t.Fatal("Festival was offered during its controller's upkeep")
	}

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
	if !containsAction(engine.legalActions(g, game.Player1), spell) ||
		!engine.applyAction(g, game.Player1, spell) {
		t.Fatal("Festival could not be cast during an opponent's upkeep")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Festival did not pay its {W} cost")
	}
	engine.resolveTopOfStack(g, nil)

	laterAttacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	g.Combat = &game.CombatState{}
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player2
	if canAttackWith(g, attacker, game.Player2) ||
		canAttackWith(g, laterAttacker, game.Player2) ||
		declareAttackersActionsContainTarget(
			legalDeclareAttackersActions(g, game.Player2),
			attacker.ObjectID,
			game.AttackTarget{Player: game.Player1},
		) ||
		declareAttackersActionsContainTarget(
			legalDeclareAttackersActions(g, game.Player2),
			laterAttacker.ObjectID,
			game.AttackTarget{Player: game.Player1},
		) {
		t.Fatal("a creature attacked after Festival resolved during this turn")
	}
}
