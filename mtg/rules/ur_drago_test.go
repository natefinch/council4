package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Ur-Drago Oracle ID 537162d5-a2c2-4ad4-9fae-d2ec7a269dcc, printing revision
// 81a40f34-fc26-4d05-9c52-6ffbf1766a3b (Legends #268). The exact-printing
// Scryfall response at https://api.scryfall.com/cards/81a40f34-fc26-4d05-9c52-6ffbf1766a3b,
// retrieved 2026-12-28, confirms {3}{U}{U}{B}{B}, Legendary Creature —
// Elemental, 4/4, and the Oracle text exercised below. Its rulings URI,
// https://api.scryfall.com/cards/81a40f34-fc26-4d05-9c52-6ffbf1766a3b/rulings,
// returned one WotC ruling dated 2004-10-04: the effect lets any creature
// controlled by any player block Swampwalking creatures, and is not limited
// to Ur-Drago. Raw card and rulings responses are retained under
// .cardwork/ur-drago-source/.
// The Wizards rules page https://magic.wizards.com/en/rules lists the official
// Comprehensive Rules effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 302.1-2, 302.7, 509.1a-b, 510.4, 601.2f-h, 604.1-2, 611.3a-b,
// 702.7a-b, and 702.14a-e. These require a normally paid creature spell;
// first strike assigns damage in the first combat-damage step; the swampwalk
// restriction is checked when blockers are declared; and Ur-Drago's static
// effect continuously permits blocking creatures with swampwalk without
// removing that ability or changing other evasion restrictions.
func TestUrDragoScenario(t *testing.T) {
	t.Run("Ur-Drago", func(t *testing.T) {
		const oracleID = "537162d5-a2c2-4ad4-9fae-d2ec7a269dcc"

		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil || def == nil || def.Name != "Ur-Drago" {
			t.Fatalf("checked Ur-Drago identity lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

		swampwalker := addLandwalkAttacker(g, game.Player2, &game.SwampwalkStaticBody)
		addLandPermanent(g, game.Player1, "Swamp", types.Swamp)

		card := addCardToHand(g, game.Player1, def)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)
		g.Players[game.Player1].ManaPool.Add(mana.B, 2)
		if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
			t.Fatal("Ur-Drago could not be cast for {3}{U}{U}{B}{B}")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatalf("mana after casting Ur-Drago = %v, want empty", g.Players[game.Player1].ManaPool)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		drago := permanentByCardID(g, card)
		if drago == nil {
			t.Fatal("Ur-Drago did not resolve onto the battlefield")
		}
		if !hasKeyword(g, drago, game.FirstStrike) {
			t.Fatal("Ur-Drago did not have first strike")
		}

		// The defending player controls a Swamp, so the opponent's swampwalker
		// can be blocked only because Ur-Drago's global static ability applies.
		swampwalker.SummoningSick = false
		g.Turn.ActivePlayer = game.Player2
		g.Turn.TurnNumber++
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		attack := action.DeclareAttackers([]game.AttackDeclaration{{
			Attacker: swampwalker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player1},
		}})
		if !containsAction(legalDeclareAttackersActions(g, game.Player2), attack) {
			t.Fatal("swampwalker could not legally attack Ur-Drago's controller")
		}
		if !engine.applyDeclareAttackers(g, game.Player2, mustDeclareAttackersPayload(t, attack)) {
			t.Fatal("Engine rejected the swampwalker's attack")
		}

		g.Turn.Step, g.Turn.PriorityPlayer = game.StepDeclareBlockers, game.Player1
		block := action.DeclareBlockers([]game.BlockDeclaration{{
			Blocker: drago.ObjectID, Blocking: swampwalker.ObjectID,
		}})
		if !containsAction(legalDeclareBlockersActions(g, game.Player1), block) {
			t.Fatal("Ur-Drago did not make the opponent's swampwalker blockable")
		}
		if !engine.applyAction(g, game.Player1, block) {
			t.Fatal("Engine rejected Ur-Drago blocking the swampwalker")
		}
		if !g.Combat.BlockedAttackers[swampwalker.ObjectID] {
			t.Fatal("the swampwalker was not recorded as blocked")
		}

		engine.resolveCombatDamagePass(g, firstStrikeCombatDamage, &TurnLog{})
		engine.applyStateBasedActions(g)
		if _, present := permanentByObjectID(g, swampwalker.ObjectID); present {
			t.Fatal("Ur-Drago's first-strike damage did not destroy the swampwalker before regular combat damage")
		}
		if !g.Players[game.Player2].Graveyard.Contains(swampwalker.CardInstanceID) {
			t.Fatal("the defeated swampwalker did not move to its owner's graveyard")
		}
		engine.resolveCombatDamagePass(g, normalCombatDamage, &TurnLog{})
		if g.Players[game.Player1].Life != 40 {
			t.Fatalf("Ur-Drago's controller took %d damage from the swampwalker, want none", 40-g.Players[game.Player1].Life)
		}
		if _, present := permanentByObjectID(g, drago.ObjectID); !present || drago.MarkedDamage != 0 {
			t.Fatal("Ur-Drago did not survive first-strike combat damage")
		}
	})
}
