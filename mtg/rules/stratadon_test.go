package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle printing 324bc757-9942-4862-b691-5af42e07f682
// (Oracle ID 3b78b672-7773-44c6-9a21-f89c058966ff), from pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4. The
// current Scryfall card and rulings endpoints were retrieved 2026-12-16; their
// identity and Oracle fields match the pinned record. The rulings endpoint
// returned two WotC rulings dated 2021-06-18: Domain counts distinct basic land
// types among lands you control, and only Plains, Island, Swamp, Mountain, and
// Forest contribute. Raw responses are retained under .cardwork/source-review.
// Official Wizards CR effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local copy .cardwork/source-review/MagicCompRules-20260925.pdf;
// SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659):
// CR 305.6 defines those five basic land types, CR 113.6d makes the spell's
// cost-modifying ability function on the stack, CR 601.2f-h determines and
// locks the reduced total cost before payment, and CR 118.7a limits a generic
// reduction to the generic mana component.
// https://api.scryfall.com/cards/324bc757-9942-4862-b691-5af42e07f682 and
// https://api.scryfall.com/cards/324bc757-9942-4862-b691-5af42e07f682/rulings
func TestStratadonCostsLessForDomainAndTramples(t *testing.T) {
	def := domainCostFamilyCard(t, "3b78b672-7773-44c6-9a21-f89c058966ff", "Stratadon")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addAllDomainBasicLandTypes(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)

	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("Stratadon did not cast for five generic mana with all five basic land types")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	attacker := permanentByCardID(g, cardID)
	if attacker == nil {
		t.Fatal("Stratadon did not resolve onto the battlefield")
	}
	if !hasKeyword(g, attacker, game.Trample) {
		t.Fatal("resolved Stratadon does not have trample")
	}

	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepCombatDamage
	g.Combat = &game.CombatState{
		Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}},
		Blockers: []game.BlockDeclaration{{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID}},
	}
	engine.resolveCombatDamage(g, &TurnLog{})
	if g.Players[game.Player2].Life != 37 {
		t.Fatalf("Stratadon trample left opponent at %d life, want 37", g.Players[game.Player2].Life)
	}
}
