package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle ID 16ad3b64-a87f-47e8-8e7b-b97bf084a3d2,
// printing revision a46c7718-1ecc-418c-b213-13be9de5cb7f (INV #35), was
// checked against pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 and
// Scryfall card URL https://api.scryfall.com/cards/a46c7718-1ecc-418c-b213-13be9de5cb7f;
// its Oracle text is “First strike / This creature gets -2/-2 as long as white
// is the most common color among all permanents or is tied for most common.”
// Current rulings URL
// https://api.scryfall.com/cards/a46c7718-1ecc-418c-b213-13be9de5cb7f/rulings
// retrieved 2026-12-04 and returned no rulings (data []); raw responses are in
// .cardwork/sources/ruham-djinn-{card,rulings}.json. Wizards Comprehensive Rules,
// effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local copy .cardwork/sources/MagicCompRules-2026-09-25.pdf):
// 105.1-3, 110.1, 202.2-202.2b, 302.6, 508.1a, 604.1-2, 611.3a-c, 613.1e,
// 613.4c, 510.1/510.4, and 702.7a-b. These govern color counts, the live
// conditional P/T effect, and first-strike combat damage.
func TestRuhamDjinnFirstStrikeWhenWhiteTiedForMostCommon(t *testing.T) {
	s := newScenario(t)
	g := s.game()
	addDjinnColorDominancePermanent(s, game.Player2, "White color-count artifact", color.White)
	addDjinnColorDominancePermanent(s, game.Player3, "Red color-count artifact one", color.Red)
	addDjinnColorDominancePermanent(s, game.Player4, "Red color-count artifact two", color.Red)

	ruham := castColorDominanceDjinn(t, s, "16ad3b64-a87f-47e8-8e7b-b97bf084a3d2", "Ruham Djinn", mana.W)
	checkDjinnPowerToughness(t, g, ruham, "Ruham Djinn", 3, 3)

	// This combat represents a later turn, so Ruham may attack; summoning
	// sickness is not the ability under test here.
	ruham.SummoningSick = false
	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 3)
	engine := s.engine()
	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: ruham.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
		t.Fatal("Ruham could not legally attack on a turn after it entered")
	}
	if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
		t.Fatal("Engine rejected Ruham's attack")
	}

	g.Turn.Step, g.Turn.PriorityPlayer = game.StepDeclareBlockers, game.Player2
	block := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: blocker.ObjectID, Blocking: ruham.ObjectID,
	}})
	if !containsAction(legalDeclareBlockersActions(g, game.Player2), block) {
		t.Fatal("3/3 blocker could not legally block Ruham")
	}
	if !engine.applyAction(g, game.Player2, block) {
		t.Fatal("Engine rejected the 3/3 block")
	}

	g.Turn.Step = game.StepFirstStrikeDamage
	engine.resolveCombatDamagePass(g, firstStrikeCombatDamage, &TurnLog{})
	s.applyStateBasedActions()
	if _, ok := permanentByObjectID(g, blocker.ObjectID); ok {
		t.Fatal("Ruham's first-strike damage did not destroy the 3/3 blocker before it could deal combat damage")
	}

	g.Turn.Step = game.StepCombatDamage
	engine.resolveCombatDamagePass(g, normalCombatDamage, &TurnLog{})
	s.applyStateBasedActions()
	if ruham.MarkedDamage != 0 {
		t.Fatalf("Ruham marked damage = %d, want 0 after its first-strike damage removed the blocker", ruham.MarkedDamage)
	}
}
