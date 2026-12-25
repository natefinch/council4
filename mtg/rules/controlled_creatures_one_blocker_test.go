package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review:
// Pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// confirms Yuan Shao, the Indecisive, Oracle ID
// 2fc5fffa-2eb1-4a3c-af47-3ff8c7df608d, printing revision
// 5e9b3794-d0f0-4d28-85cb-22492e195ae1: {4}{R}, Legendary Creature — Human
// Soldier, 2/3; “Horsemanship (This creature can't be blocked except by
// creatures with horsemanship.) Each creature you control can't be blocked by
// more than one creature.”
// Scryfall printing https://api.scryfall.com/cards/5e9b3794-d0f0-4d28-85cb-22492e195ae1
// and rulings response
// https://api.scryfall.com/cards/5e9b3794-d0f0-4d28-85cb-22492e195ae1/rulings
// retrieved 2026-12-25; one WotC ruling dated 2009-10-01: “Despite the
// similarities between horsemanship and flying, horsemanship doesn’t interact
// with flying or reach.”
// Official Wizards rules page https://magic.wizards.com/en/rules checked
// 2026-12-25 linked the Comprehensive Rules effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/MagicCompRules-20261106.txt,
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 109.5, 509.1a-b/h, 601.2a-i, 604.1-2, 608.3a, 611.3a-b, and
// 702.31a-c: “you” on a static ability means its current controller;
// horsemanship bars blockers without horsemanship, but does not affect what a
// horsemanship creature may block; all applicable blocking restrictions apply
// when blockers are declared, and static effects apply continuously while
// their source remains on the battlefield.

// Source review:
// Pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// confirms Familiar Ground, Oracle ID 3b92c4dc-2605-42f4-a374-c3be4de3279e,
// printing revision a26e990d-726c-4b3b-84b4-9c15a5c4be8c: {2}{G}, Enchantment;
// “Each creature you control can't be blocked by more than one creature.”
// Scryfall printing https://api.scryfall.com/cards/a26e990d-726c-4b3b-84b4-9c15a5c4be8c
// and rulings response
// https://api.scryfall.com/cards/a26e990d-726c-4b3b-84b4-9c15a5c4be8c/rulings
// retrieved 2026-12-25; one WotC ruling dated 2004-10-04: “When combined
// with an effect that reads ‘Each creature you control can’t be blocked except
// by two or more creatures,’ none of your creatures can be blocked.”
// The same official Wizards Comprehensive Rules effective 2026-11-06 (verified
// local copy and SHA-256 above) were read at 109.5, 509.1a-b/h, 601.2a-i,
// 604.1-2, 608.3a, 611.3a-b, and 702.111a-b: this static ability continually
// restricts creatures its controller controls; a menace creature requires at
// least two blockers, so under Familiar Ground neither one nor two blockers
// can legally block it.
func TestControlledCreaturesMaximumOneBlocker(t *testing.T) {
	t.Run("Yuan Shao, the Indecisive", testYuanShaoTheIndecisiveMaximumOneBlocker)
	t.Run("Familiar Ground", testFamiliarGroundMaximumOneBlocker)
}

func testYuanShaoTheIndecisiveMaximumOneBlocker(t *testing.T) {
	const oracleID = "2fc5fffa-2eb1-4a3c-af47-3ff8c7df608d"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Yuan Shao, the Indecisive" {
		t.Fatalf("checked Yuan Shao identity lookup = %v, %v", def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	yuanCard := addCardToHand(g, game.Player1, def)
	multiBlockAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	ordinaryAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	flyingReachBlocker := addCombatCreaturePermanentWithPower(
		g, game.Player2, 2, game.Flying, game.Reach,
	)
	firstHorsemanshipBlocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2, game.Horsemanship)
	secondHorsemanshipBlocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2, game.Horsemanship)

	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: multiBlockAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: ordinaryAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	}}
	baseline := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: firstHorsemanshipBlocker.ObjectID, Blocking: multiBlockAttacker.ObjectID},
		{Blocker: secondHorsemanshipBlocker.ObjectID, Blocking: multiBlockAttacker.ObjectID},
		{Blocker: flyingReachBlocker.ObjectID, Blocking: ordinaryAttacker.ObjectID},
	})
	if !engine.applyAction(g, game.Player2, baseline) {
		t.Fatal("the same multi-block declaration and ordinary flying/reach block were not legal before Yuan Shao entered")
	}

	g.Combat = nil
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 4)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(yuanCard, nil, 0, nil)) {
		t.Fatal("Yuan Shao could not be cast for {4}{R}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Yuan Shao = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var yuan *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == yuanCard {
			yuan = permanent
			break
		}
	}
	if yuan == nil {
		t.Fatal("Yuan Shao did not resolve onto the battlefield")
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: multiBlockAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: ordinaryAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: yuan.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	}}
	twoBlockersOnOtherCreature := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: firstHorsemanshipBlocker.ObjectID, Blocking: multiBlockAttacker.ObjectID},
		{Blocker: secondHorsemanshipBlocker.ObjectID, Blocking: multiBlockAttacker.ObjectID},
	})
	if engine.applyAction(g, game.Player2, twoBlockersOnOtherCreature) {
		t.Fatal("Yuan Shao did not limit blockers on another creature its controller controls")
	}
	twoBlockersOnYuan := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: firstHorsemanshipBlocker.ObjectID, Blocking: yuan.ObjectID},
		{Blocker: secondHorsemanshipBlocker.ObjectID, Blocking: yuan.ObjectID},
	})
	if engine.applyAction(g, game.Player2, twoBlockersOnYuan) {
		t.Fatal("Yuan Shao was blocked by more than one creature")
	}
	nonHorsemanshipBlocker := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: flyingReachBlocker.ObjectID, Blocking: yuan.ObjectID,
	}})
	if engine.applyAction(g, game.Player2, nonHorsemanshipBlocker) {
		t.Fatal("a flying and reach blocker without horsemanship blocked Yuan Shao")
	}

	legalOneEach := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: flyingReachBlocker.ObjectID, Blocking: ordinaryAttacker.ObjectID},
		{Blocker: firstHorsemanshipBlocker.ObjectID, Blocking: yuan.ObjectID},
	})
	if !engine.applyAction(g, game.Player2, legalOneEach) {
		t.Fatal("one ordinary blocker and one horsemanship blocker were not legal")
	}
	if !g.Combat.BlockedAttackers[ordinaryAttacker.ObjectID] || !g.Combat.BlockedAttackers[yuan.ObjectID] {
		t.Fatal("the legal declaration did not block both its assigned attackers")
	}
}

func testFamiliarGroundMaximumOneBlocker(t *testing.T) {
	const oracleID = "3b92c4dc-2605-42f4-a374-c3be4de3279e"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Familiar Ground" {
		t.Fatalf("checked Familiar Ground identity lookup = %v, %v", def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	familiarGroundCard := addCardToHand(g, game.Player1, def)
	ordinaryAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	menaceAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2, game.Menace)
	blockers := []*game.Permanent{
		addCombatCreaturePermanentWithPower(g, game.Player2, 2),
		addCombatCreaturePermanentWithPower(g, game.Player2, 2),
		addCombatCreaturePermanentWithPower(g, game.Player2, 2),
		addCombatCreaturePermanentWithPower(g, game.Player2, 2),
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: ordinaryAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: menaceAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	}}
	baseline := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: blockers[0].ObjectID, Blocking: ordinaryAttacker.ObjectID},
		{Blocker: blockers[1].ObjectID, Blocking: ordinaryAttacker.ObjectID},
		{Blocker: blockers[2].ObjectID, Blocking: menaceAttacker.ObjectID},
		{Blocker: blockers[3].ObjectID, Blocking: menaceAttacker.ObjectID},
	})
	if !engine.applyAction(g, game.Player2, baseline) {
		t.Fatal("two blockers could not block each attacker before Familiar Ground entered")
	}

	g.Combat = nil
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(familiarGroundCard, nil, 0, nil)) {
		t.Fatal("Familiar Ground could not be cast for {2}{G}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Familiar Ground = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var familiarGround *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == familiarGroundCard {
			familiarGround = permanent
			break
		}
	}
	if familiarGround == nil {
		t.Fatal("Familiar Ground did not resolve onto the battlefield")
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: ordinaryAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: menaceAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	}}
	twoBlockersOnOrdinaryCreature := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: blockers[0].ObjectID, Blocking: ordinaryAttacker.ObjectID},
		{Blocker: blockers[1].ObjectID, Blocking: ordinaryAttacker.ObjectID},
	})
	if engine.applyAction(g, game.Player2, twoBlockersOnOrdinaryCreature) {
		t.Fatal("Familiar Ground allowed multiple blockers on a creature its controller controls")
	}
	twoBlockersOnMenace := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: blockers[2].ObjectID, Blocking: menaceAttacker.ObjectID},
		{Blocker: blockers[3].ObjectID, Blocking: menaceAttacker.ObjectID},
	})
	if engine.applyAction(g, game.Player2, twoBlockersOnMenace) {
		t.Fatal("menace creature was blocked by two creatures despite Familiar Ground")
	}
	oneBlockerOnMenace := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: blockers[2].ObjectID, Blocking: menaceAttacker.ObjectID,
	}})
	if engine.applyAction(g, game.Player2, oneBlockerOnMenace) {
		t.Fatal("menace creature was blocked by one creature despite requiring two")
	}

	oneBlockerOnOrdinaryCreature := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: blockers[0].ObjectID, Blocking: ordinaryAttacker.ObjectID,
	}})
	if !engine.applyAction(g, game.Player2, oneBlockerOnOrdinaryCreature) {
		t.Fatal("one blocker could not block the ordinary creature")
	}
	if !g.Combat.BlockedAttackers[ordinaryAttacker.ObjectID] || g.Combat.BlockedAttackers[menaceAttacker.ObjectID] {
		t.Fatal("blocker result did not leave the menace creature unblocked")
	}
}
