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
// Pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and the live Scryfall printing retrieved 2026-12-03 agree on Ironfist Crusher,
// Oracle ID ba4c9337-4cdf-44d8-849b-ffd808e5407d, printing revision
// c7284e32-de54-4c83-a7de-7b249c47319a (https://api.scryfall.com/cards/c7284e32-de54-4c83-a7de-7b249c47319a):
// {4}{W}, Creature — Human Soldier, 2/4, “This creature can block any number
// of creatures. Morph {3}{W} (You may cast this card face down as a 2/2 creature
// for {3}. Turn it face up any time for its morph cost.)”
// Rulings: https://api.scryfall.com/cards/c7284e32-de54-4c83-a7de-7b249c47319a/rulings
// returned an empty list (0) on 2026-12-03; full Oracle and rulings responses
// are retained under .cardwork/ironfist-crusher/.
// Official Wizards rules page https://magic.wizards.com/en/rules currently links
// the Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 509.1a-c and 509.1g-h (one blocker is limited to one attacker unless an
// effect allows more; restrictions and requirements still apply), 601.2a-b/f-h
// and 118.9 (the face-down cast is announced and pays its alternative cost),
// 702.37a/c-e and 116.1/116.2b (Morph casts as a 2/2 for {3}, then can be turned
// face up as a priority special action for its morph cost), and 708.2/4-8 (the
// face-down characteristics hide card text, and turning face up restores normal
// characteristics without retriggering entry abilities).
func TestIronfistCrusherMorphCastTurnsFaceUpThenBlocksAnyNumber(t *testing.T) {
	const oracleID = "ba4c9337-4cdf-44d8-849b-ffd808e5407d"

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Ironfist Crusher" {
		t.Fatalf("checked Ironfist Crusher identity lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player2)

	printedCostCard := addCardToHand(g, game.Player2, def)
	g.Players[game.Player2].ManaPool.Add(mana.C, 4)
	g.Players[game.Player2].ManaPool.Add(mana.W, 1)
	if !engine.applyAction(g, game.Player2, action.CastSpell(printedCostCard, nil, 0, nil)) {
		t.Fatal("Ironfist Crusher could not be cast for its printed cost of {4}{W}")
	}
	if !g.Players[game.Player2].ManaPool.IsEmpty() {
		t.Fatalf("mana after printed-cost cast = %v, want empty", g.Players[game.Player2].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	var printedCrusher *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == printedCostCard {
			printedCrusher = permanent
			break
		}
	}
	if printedCrusher == nil || printedCrusher.FaceDown || permanentEffectiveName(g, printedCrusher) != "Ironfist Crusher" {
		t.Fatalf("printed-cost Ironfist Crusher result = %+v, want a face-up battlefield permanent", printedCrusher)
	}

	crusherCard := addCardToHand(g, game.Player2, def)
	g.Players[game.Player2].ManaPool.Add(mana.C, 3)
	if !engine.applyAction(g, game.Player2, actionBuild.castFaceDown(crusherCard, game.FaceFront, game.FaceDownMorph)) {
		t.Fatal("Ironfist Crusher could not be cast face down for {3}")
	}
	if !g.Players[game.Player2].ManaPool.IsEmpty() || g.Stack.Size() != 1 {
		t.Fatalf("face-down cast left mana %v and stack size %d, want empty mana and one spell", g.Players[game.Player2].ManaPool, g.Stack.Size())
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var crusher *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == crusherCard {
			crusher = permanent
			break
		}
	}
	if crusher == nil || !crusher.FaceDown || crusher.FaceDownKind != game.FaceDownMorph {
		t.Fatalf("Ironfist Crusher permanent = %+v, want the resolved morph face down", crusher)
	}
	if !permanentHasType(g, crusher, types.Creature) || effectivePower(g, crusher) != 2 {
		t.Fatalf("face-down creature type/power = %t/%d, want creature/2", permanentHasType(g, crusher, types.Creature), effectivePower(g, crusher))
	}
	if toughness, ok := effectiveToughness(g, crusher); !ok || toughness != 2 {
		t.Fatalf("face-down toughness = %d, exists=%t, want 2", toughness, ok)
	}
	if permanentEffectiveName(g, crusher) != "" || len(permanentEffectiveAbilities(g, crusher)) != 0 {
		t.Fatalf("face-down name/abilities = %q/%d, want hidden/no text", permanentEffectiveName(g, crusher), len(permanentEffectiveAbilities(g, crusher)))
	}

	g.Players[game.Player2].ManaPool.Add(mana.C, 3)
	g.Players[game.Player2].ManaPool.Add(mana.W, 1)
	g.Turn.PriorityPlayer = game.Player2
	if !engine.applyAction(g, game.Player2, actionBuild.turnFaceUp(crusher.ObjectID)) {
		t.Fatal("Ironfist Crusher could not be turned face up for {3}{W}")
	}
	if !g.Players[game.Player2].ManaPool.IsEmpty() {
		t.Fatalf("mana after turning Ironfist Crusher face up = %v, want empty", g.Players[game.Player2].ManaPool)
	}
	if crusher.FaceDown || permanentEffectiveName(g, crusher) != "Ironfist Crusher" || effectivePower(g, crusher) != 2 {
		t.Fatalf("face-up characteristics down/name/power = %t/%q/%d", crusher.FaceDown, permanentEffectiveName(g, crusher), effectivePower(g, crusher))
	}
	if toughness, ok := effectiveToughness(g, crusher); !ok || toughness != 4 {
		t.Fatalf("face-up toughness = %d, exists=%t, want 4", toughness, ok)
	}
	if !hasEvent(g, game.EventCardRevealed) || !hasEvent(g, game.EventPermanentTurnedFaceUp) {
		t.Fatalf("events = %+v, want reveal and turned-face-up events", g.Events)
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.TurnNumber++
	g.Turn.PriorityPlayer = game.Player2
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{}
	var blocks []game.BlockDeclaration
	for range 3 {
		attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		})
		blocks = append(blocks, game.BlockDeclaration{Blocker: crusher.ObjectID, Blocking: attacker.ObjectID})
	}

	declare := action.DeclareBlockers(blocks)
	if !containsAction(legalDeclareBlockersActions(g, game.Player2), declare) {
		t.Fatal("Ironfist Crusher was not offered as blocking all three attackers")
	}
	if !engine.applyAction(g, game.Player2, declare) {
		t.Fatal("Ironfist Crusher could not block all three attackers")
	}
	if len(g.Combat.Blockers) != len(blocks) {
		t.Fatalf("Ironfist Crusher blocks = %d, want %d", len(g.Combat.Blockers), len(blocks))
	}
	for _, block := range blocks {
		if !g.Combat.BlockedAttackers[block.Blocking] {
			t.Fatalf("attacker %d was not marked blocked", block.Blocking)
		}
	}
}
