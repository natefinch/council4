package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle ID fb85d8d1-6938-48bf-9a6d-d4616b05b4f6,
// printing revision 369ade1f-e909-47ae-bb01-19588269ad8f (INV #146), was
// checked against pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 and
// Scryfall card URL https://api.scryfall.com/cards/369ade1f-e909-47ae-bb01-19588269ad8f;
// its Oracle text is “Haste / This creature gets -2/-2 as long as red is the
// most common color among all permanents or is tied for most common.” Current
// rulings URL
// https://api.scryfall.com/cards/369ade1f-e909-47ae-bb01-19588269ad8f/rulings
// retrieved 2026-12-04 and returned no rulings (data []); raw responses are in
// .cardwork/sources/halam-djinn-{card,rulings}.json. Wizards Comprehensive Rules,
// effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local copy .cardwork/sources/MagicCompRules-2026-09-25.pdf):
// 105.1-3, 110.1, 202.2-202.2b, 302.6, 508.1a, 604.1-2, 611.3a-c, 613.1e,
// 613.4c, and 702.10a-b. These govern the live color-conditioned P/T effect and
// haste's exception to the same-turn attack restriction.
func TestHalamDjinnHasteAttacksWhileRedTiedForMostCommon(t *testing.T) {
	s := newScenario(t)
	g := s.game()
	addDjinnColorDominancePermanent(s, game.Player2, "Red color-count artifact", color.Red)
	addDjinnColorDominancePermanent(s, game.Player3, "Blue color-count artifact one", color.Blue)
	addDjinnColorDominancePermanent(s, game.Player4, "Blue color-count artifact two", color.Blue)

	halam := castColorDominanceDjinn(t, s, "fb85d8d1-6938-48bf-9a6d-d4616b05b4f6", "Halam Djinn", mana.R)
	checkDjinnPowerToughness(t, g, halam, "Halam Djinn", 4, 3)
	if !hasKeyword(g, halam, game.Haste) {
		t.Fatal("Halam Djinn lacks haste")
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: halam.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
		t.Fatal("newly cast Halam could not attack while red was tied for most common")
	}
	if !s.engine().applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
		t.Fatal("Engine rejected Halam's same-turn attack")
	}
	if len(g.Combat.Attackers) != 1 || g.Combat.Attackers[0].Attacker != halam.ObjectID {
		t.Fatalf("attackers = %+v, want Halam Djinn attacking Player2", g.Combat.Attackers)
	}

	g.Turn.Step = game.StepCombatDamage
	s.engine().resolveCombatDamage(g, &TurnLog{})
	if got := g.Players[game.Player2].Life; got != 36 {
		t.Fatalf("Player2 life after Halam's same-turn attack = %d, want 36 after 4 damage", got)
	}
}
