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
// Wake the Dead Oracle ID 69bf79c3-87d1-4244-8d58-989307c91a12, printing
// revision e1780be8-26f6-4f33-9bc6-ecafc3751c8e. Its Oracle text is "{X}{B}{B};
// Cast this spell only during combat on an opponent's turn. Return X target
// creature cards from your graveyard to the battlefield. Sacrifice those
// creatures at the beginning of the next end step." Scryfall rulings URI
// https://api.scryfall.com/cards/e1780be8-26f6-4f33-9bc6-ecafc3751c8e/rulings
// returned one WotC ruling (2014-11-07), confirming the delayed ability triggers
// only once and does not retry later if one or more creatures cannot be
// sacrificed. Official Wizards Comprehensive Rules effective November 6, 2026,
// linked from https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// CR 102.1, 107.3a/e, 117.1a, 304.1, 506.1, 601.2b/c/f/h, 601.3, 608.2b/c/f/h,
// 603.7a-d, 513.1-2, 400.7, and 701.21a. X sets both the cast cost and exact
// target count; the selected cards return together, and one delayed trigger
// controlled by the spell's controller captures those battlefield objects for
// sacrifice at the next end step.
func TestWakeTheDeadOpponentCombatReturnAndNextEndStepSacrifice(t *testing.T) {
	t.Run("Wake the Dead", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("69bf79c3-87d1-4244-8d58-989307c91a12")
		if err != nil || def.Name != "Wake the Dead" {
			t.Fatalf("lookup registered Wake the Dead: def=%v err=%v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		firstCard := addCardToGraveyard(g, game.Player1, creatureWithPT("First returned creature", 2, 2))
		secondCard := addCardToGraveyard(g, game.Player1, creatureWithPT("Second returned creature", 3, 3))
		unselectedCard := addCardToGraveyard(g, game.Player1, creatureWithPT("Unselected creature", 4, 4))
		otherControllerCard := addCardToGraveyard(g, game.Player2, creatureWithPT("Opponent creature", 2, 2))
		untouched := addCombatCreaturePermanentWithPower(g, game.Player1, 5)
		spell := addCardToHand(g, game.Player1, def)
		targets := []game.Target{
			currentCardTarget(t, g, firstCard),
			currentCardTarget(t, g, secondCard),
		}
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.B, 2)
		g.Turn.ActivePlayer = game.Player2
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Turn.PriorityPlayer = game.Player1
		g.Combat = &game.CombatState{}
		cast := action.CastSpell(spell, targets, 2, nil)

		ownTurn := g.Clone()
		ownTurn.Turn.ActivePlayer = game.Player1
		if containsAction(engine.legalActions(ownTurn, game.Player1), cast) {
			t.Fatal("Wake the Dead was offered during its controller's turn")
		}
		outsideCombat := g.Clone()
		outsideCombat.Turn.Phase = game.PhasePrecombatMain
		outsideCombat.Turn.Step = game.StepNone
		if containsAction(engine.legalActions(outsideCombat, game.Player1), cast) {
			t.Fatal("Wake the Dead was offered outside combat")
		}
		wrongGraveyard := action.CastSpell(spell, []game.Target{currentCardTarget(t, g, otherControllerCard)}, 1, nil)
		if containsAction(engine.legalActions(g, game.Player1), wrongGraveyard) {
			t.Fatal("Wake the Dead could target a creature card in an opponent's graveyard")
		}
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Wake the Dead was not offered during an opponent's combat")
		}
		if !engine.applyAction(g, game.Player1, cast) || !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("could not cast Wake the Dead with X=2 and pay {2}{B}{B}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		first := permanentByCardID(g, firstCard)
		second := permanentByCardID(g, secondCard)
		if first == nil || second == nil || first.Controller != game.Player1 ||
			second.Controller != game.Player1 ||
			!g.Players[game.Player1].Graveyard.Contains(unselectedCard) ||
			permanentByCardID(g, untouched.CardInstanceID) == nil {
			t.Fatal("Wake the Dead did not return exactly the two targeted creature cards")
		}

		g.Combat = nil
		g.Turn.Phase = game.PhaseEnding
		g.Turn.Step = game.StepEnd
		engine.runEndingPhase(g, allPassAgents())
		if permanentByCardID(g, firstCard) != nil || permanentByCardID(g, secondCard) != nil ||
			!g.Players[game.Player1].Graveyard.Contains(firstCard) ||
			!g.Players[game.Player1].Graveyard.Contains(secondCard) ||
			permanentByCardID(g, untouched.CardInstanceID) == nil {
			t.Fatal("the next end step did not sacrifice only the returned creatures")
		}
	})
}
