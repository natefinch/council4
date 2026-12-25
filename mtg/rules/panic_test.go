package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Panic Oracle ID e98429a7-a83f-4b69-afad-9eb68b09e38e, printing
// c3e48eae-7cae-44f0-b009-71f37e698756: {R} Instant, “Cast this spell only
// during combat before blockers are declared. Target creature can't block this
// turn. Draw a card at the beginning of the next turn's upkeep.”
// Scryfall rulings at
// https://api.scryfall.com/cards/c3e48eae-7cae-44f0-b009-71f37e698756/rulings
// were retrieved 2026-12-25 and returned one WotC ruling (2013-09-20): the
// spell can be cast in any combat before that combat's Declare Blockers Step
// begins. Raw response: .cardwork/panic-rulings.json.
// The official Wizards Comprehensive Rules effective 2026-11-06 were verified
// from https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 117.1a/117.3a, 506.1 and 509.1-2 govern priority and the blockers window;
// 115.1a and 601.2c/f-h, 601.3 require the creature target on announcement,
// printed timing permission, and payment; 503.1 and 603.7a-d make the later
// upkeep draw a one-shot delayed trigger controlled by this spell's controller;
// 608.2b rechecks the target; 611.2a and 514.2 end the blocking restriction
// after this turn.
func TestPanicCombatCastAndDelayedDraw(t *testing.T) {
	t.Run("Panic", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID("e98429a7-a83f-4b69-afad-9eb68b09e38e")
		if err != nil {
			t.Fatalf("lookup Panic by Oracle ID: %v", err)
		}
		if def.Name != "Panic" {
			t.Fatalf("Oracle identity resolved to %q, want Panic", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Turn.Phase, g.Turn.Step, g.Turn.CombatPhasesThisTurn =
			game.PhaseCombat, game.StepDeclareAttackers, 1
		engine := NewEngine(nil)
		attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		target := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		if !canBlockWith(g, target, game.Player2) || !canBlockAttacker(g, target, attacker) {
			t.Fatal("target could not otherwise block the attacking creature")
		}

		drawn := addCardToLibrary(g, game.Player1, &game.CardDef{
			CardFace: game.CardFace{Name: "Panic's delayed draw"},
		})
		card := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		cast := action.CastSpell(card, []game.Target{
			game.PermanentTarget(target.ObjectID),
		}, 0, nil)
		outsideCombat := g.Clone()
		outsideCombat.Turn.Phase, outsideCombat.Turn.Step,
			outsideCombat.Turn.CombatPhasesThisTurn = game.PhasePrecombatMain, game.StepNone, 0
		outsideCombat.Combat = nil
		if containsAction(engine.legalActions(outsideCombat, game.Player1), cast) {
			t.Fatal("Panic was castable outside combat")
		}
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Panic was not castable for {R} before blockers during combat")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("casting Panic failed")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Panic did not pay its {R} cost")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if canBlockWith(g, target, game.Player2) {
			t.Fatal("Panic's target could still block this turn")
		}
		if len(g.DelayedTriggers) != 1 || !g.Players[game.Player1].Library.Contains(drawn) {
			t.Fatal("resolution should schedule one draw for next turn, not draw now")
		}

		engine.runEndingPhase(g, allPassAgents())
		if !canBlockWith(g, target, game.Player2) {
			t.Fatal("the can't-block effect did not expire at this turn's end")
		}
		engine.advanceToNextTurn(g)
		if g.Turn.ActivePlayer != game.Player2 {
			t.Fatalf("next active player = %v, want Player2", g.Turn.ActivePlayer)
		}
		engine.runUpkeepStep(g, allPassAgents(), &TurnLog{})
		if !g.Players[game.Player1].Hand.Contains(drawn) {
			t.Fatal("Panic's delayed trigger did not draw for its controller at the next turn's upkeep")
		}
	})
}
