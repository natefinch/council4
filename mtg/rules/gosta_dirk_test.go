package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review:
// Pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Oracle ID fb966147-1d60-4150-b4e7-acf301b2d067, printing revision
// 92ef316b-dd22-40d1-82e8-8890976684c0 (Legends #227). The exact-printing
// Scryfall response at https://api.scryfall.com/cards/92ef316b-dd22-40d1-82e8-8890976684c0
// was retrieved 2026-12-25; it confirms {3}{W}{W}{U}{U}, Legendary Creature —
// Human Warrior, 4/4, and Oracle text "First strike / Creatures with islandwalk
// can be blocked as though they didn't have islandwalk." Its complete rulings response
// from https://api.scryfall.com/cards/92ef316b-dd22-40d1-82e8-8890976684c0/rulings
// was retrieved 2026-12-25 and is {"object":"list","has_more":false,"data":[]}.
// Raw card/rulings responses are retained under .cardwork/gosta-dirk-source/.
// The Wizards rules page https://magic.wizards.com/en/rules lists the official
// CR effective 2026-11-06. Read the pinned 2026-09-25 text
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt,
// SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// and current 2026-11-06 text
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 302.1-2, 509.1a-b, 510.4, 601.2f-h, 604.1-2, 609.4, 611.3a-b,
// 702.7a-b, 702.14a-d, and 704.3/704.5g in both editions. They require normal
// creature casting/payment; Gosta's islandwalk exception is a live static
// effect applying only to the stated blocking condition (without removing
// islandwalk or cancelling other landwalk); and its first strike as a blocker
// assigns damage before a non-first-strike islandwalker, with lethal damage
// removing that attacker before the regular combat damage step.
func TestGostaDirkScenario(t *testing.T) {
	t.Run("Gosta Dirk", func(t *testing.T) {
		const oracleID = "fb966147-1d60-4150-b4e7-acf301b2d067"

		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil || def == nil || def.Name != "Gosta Dirk" {
			t.Fatalf("checked Gosta Dirk identity lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

		islandwalker := addLandwalkAttacker(g, game.Player2, &game.IslandwalkStaticBody)
		island := addLandPermanent(g, game.Player1, "Island", types.Island)
		probeBlocker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		if canBlockAttacker(g, probeBlocker, islandwalker) {
			t.Fatal("fixture is wrong: the defender's Island should prevent blocking the islandwalker before Gosta Dirk")
		}

		card := addCardToHand(g, game.Player1, def)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)
		if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
			t.Fatal("Gosta Dirk could not be cast for {3}{W}{W}{U}{U}")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatalf("mana after casting Gosta Dirk = %v, want empty", g.Players[game.Player1].ManaPool)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		gosta := permanentByCardID(g, card)
		if gosta == nil {
			t.Fatal("Gosta Dirk did not resolve onto the battlefield")
		}
		if !hasKeyword(g, gosta, game.FirstStrike) {
			t.Fatal("Gosta Dirk did not have first strike")
		}
		if _, present := permanentByObjectID(g, island.ObjectID); !present {
			t.Fatal("Island fixture left the battlefield")
		}

		// On the Island player's turn, the opponent's islandwalker attacks.
		// Gosta's static exception permits blocking it even though this player
		// controls an Island; first strike must kill it before it deals damage.
		islandwalker.SummoningSick = false
		g.Turn.ActivePlayer = game.Player2
		g.Turn.TurnNumber++
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		attack := action.DeclareAttackers([]game.AttackDeclaration{{
			Attacker: islandwalker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player1},
		}})
		if !containsAction(legalDeclareAttackersActions(g, game.Player2), attack) {
			t.Fatal("islandwalker could not legally attack Gosta Dirk's controller")
		}
		if !engine.applyDeclareAttackers(g, game.Player2, mustDeclareAttackersPayload(t, attack)) {
			t.Fatal("Engine rejected the islandwalker's attack")
		}

		g.Turn.Step, g.Turn.PriorityPlayer = game.StepDeclareBlockers, game.Player1
		block := action.DeclareBlockers([]game.BlockDeclaration{{
			Blocker: gosta.ObjectID, Blocking: islandwalker.ObjectID,
		}})
		if !containsAction(legalDeclareBlockersActions(g, game.Player1), block) {
			t.Fatal("Gosta Dirk did not make the opponent's islandwalker blockable")
		}
		if !engine.applyAction(g, game.Player1, block) {
			t.Fatal("Engine rejected Gosta Dirk blocking the islandwalker")
		}
		if !g.Combat.BlockedAttackers[islandwalker.ObjectID] {
			t.Fatal("the islandwalker was not recorded as blocked")
		}

		engine.resolveCombatDamagePass(g, firstStrikeCombatDamage, &TurnLog{})
		engine.applyStateBasedActions(g)
		if _, present := permanentByObjectID(g, islandwalker.ObjectID); present {
			t.Fatal("Gosta Dirk's first-strike damage did not destroy the islandwalker before regular combat damage")
		}
		if !g.Players[game.Player2].Graveyard.Contains(islandwalker.CardInstanceID) {
			t.Fatal("the defeated islandwalker did not move to its owner's graveyard")
		}
		engine.resolveCombatDamagePass(g, normalCombatDamage, &TurnLog{})
		if g.Players[game.Player1].Life != 40 {
			t.Fatalf("Gosta Dirk's controller took %d damage from the islandwalker, want none", 40-g.Players[game.Player1].Life)
		}
		if _, present := permanentByObjectID(g, gosta.ObjectID); !present || gosta.MarkedDamage != 0 {
			t.Fatal("Gosta Dirk did not survive first-strike combat damage")
		}
	})
}
