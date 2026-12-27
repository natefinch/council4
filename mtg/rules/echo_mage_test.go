package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID fb98f6b7-5986-4c5d-98fc-e5c4106f48bf, Commander 2013 #43 printing
// revision 8b76ba96-9630-44fb-849e-3c3848c03876. The printing's Scryfall
// rulings endpoint returned 13 WotC rulings, all dated 2010-06-15. The rulings
// consulted require level to follow the actual level-counter count; either copy
// ability can target any instant or sorcery spell (including one without
// targets); spell copies are put onto the stack and aren't cast; and each of
// two copies can independently receive new targets.
// Official CR effective November 6, 2026:
// https://magic.wizards.com/en/rules ->
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 601.2c, 602.2b, 602.5d, 115.1c, 307.5, 608.2b, 613.1g, 613.4b,
// 613.7a, 707.10, 707.10c, 711.2, 711.2a-b, 711.4, and 711.5. They require
// choosing the targeted spell as the ability is activated; applying sorcery
// timing only to level up; retaining printed P/T below the first band; setting
// base P/T in layer 7b while level-counter bands grant the corresponding
// abilities; retaining level up at all levels; and putting independently
// targetable, uncast spell copies above the original.
const echoMageOracleID = "fb98f6b7-5986-4c5d-98fc-e5c4106f48bf"

func TestEchoMageLevelsAndCopiesSpells(t *testing.T) {
	t.Run("Echo Mage", testEchoMageLevelsAndCopiesSpells)
}

func testEchoMageLevelsAndCopiesSpells(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	echoMageDef, err := registry.LookupOracleID(echoMageOracleID)
	if err != nil {
		t.Fatalf("exact Echo Mage registry lookup failed: %v", err)
	}
	if echoMageDef.Name != "Echo Mage" {
		t.Fatalf("exact Echo Mage lookup returned %q", echoMageDef.Name)
	}
	boltDef := registry.Lookup("Lightning Bolt")
	if boltDef == nil {
		t.Fatal("production Lightning Bolt is missing")
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	mageCardID := addCardToHand(g, game.Player1, echoMageDef)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 2)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(mageCardID, nil, 0, nil)) {
		t.Fatal("Echo Mage cast for {1}{U}{U} failed")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	mage := permanentByCardID(g, mageCardID)
	if mage == nil {
		t.Fatal("Echo Mage did not resolve onto the battlefield")
	}
	if power, toughness := effectivePower(g, mage), effectiveToughnessMust(t, g, mage); power != 2 || toughness != 3 {
		t.Fatalf("Echo Mage below level 2 is %d/%d, want 2/3", power, toughness)
	}

	// The scenario continues in a later main phase, after Echo Mage can pay a
	// tap cost; each later turn receives only the mana needed for its actions.
	mage.SummoningSick = false
	g.Turn.TurnNumber++
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 6)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	lifeBeforeCopies := g.Players[game.Player2].Life

	activateLevelUp := func() {
		t.Helper()
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.ActivateAbility(mage.ObjectID, 0, nil, 0)) {
			t.Fatal("Echo Mage level-up activation for {1}{U} failed")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
	}
	castBolt := func() *game.StackObject {
		t.Helper()
		boltCardID := addCardToHand(g, game.Player1, boltDef)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(
			boltCardID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
		)) {
			t.Fatal("Lightning Bolt cast targeting the opponent failed")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell {
			t.Fatal("Lightning Bolt was not put on the stack")
		}
		setMainPhasePriority(g, game.Player1)
		return spell
	}

	activateLevelUp()
	activateLevelUp()
	if got := mage.Counters.Get(counter.Level); got != 2 {
		t.Fatalf("level counters = %d, want 2", got)
	}
	if power, toughness := effectivePower(g, mage), effectiveToughnessMust(t, g, mage); power != 2 || toughness != 4 {
		t.Fatalf("Echo Mage at level 2 is %d/%d, want 2/4", power, toughness)
	}
	if got := g.Players[game.Player2].Life; got != lifeBeforeCopies {
		t.Fatalf("opponent life before the copied spell = %d, want %d", got, lifeBeforeCopies)
	}

	firstSpell := castBolt()
	if engine.applyAction(g, game.Player1, action.ActivateAbility(mage.ObjectID, 0, nil, 0)) {
		t.Fatal("level-up ability activated while Lightning Bolt was on the stack")
	}
	firstCopyAction := action.ActivateAbility(
		mage.ObjectID, 1, []game.Target{game.StackObjectTarget(firstSpell.ID)}, 0,
	)
	doubleCopyAtLevelTwo := action.ActivateAbility(
		mage.ObjectID, 2, []game.Target{game.StackObjectTarget(firstSpell.ID)}, 0,
	)
	if engine.applyAction(g, game.Player1, doubleCopyAtLevelTwo) {
		t.Fatal("LEVEL 4+ copy-twice ability activated below level 4")
	}
	if !engine.applyAction(g, game.Player1, firstCopyAction) {
		t.Fatal("Echo Mage's level 2 copy activation for {U}{U}, {T} failed")
	}
	if !mage.Tapped {
		t.Fatal("level 2 copy activation did not pay its tap cost")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if got := g.Stack.Size(); got != 2 {
		t.Fatalf("stack after level 2 ability = %d objects, want one copy above the original", got)
	}
	copy, ok := g.Stack.Peek()
	if !ok || !copy.Copy || copy.Kind != game.StackSpell {
		t.Fatal("level 2 ability did not put a spell copy on top of the original")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	engine.resolveTopOfStack(g, &TurnLog{})
	lifeAfterSingleCopy := g.Players[game.Player2].Life
	if want := lifeBeforeCopies - 2*3; lifeAfterSingleCopy != want {
		t.Fatalf("opponent life after the copy and original = %d, want %d", lifeAfterSingleCopy, want)
	}

	// The next later turn supplies the untap and resources to reach level 4 and
	// activate the second level band.
	g.Turn.TurnNumber++
	mage.Tapped = false
	mage.SummoningSick = false
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 6)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	activateLevelUp()
	activateLevelUp()
	if got := mage.Counters.Get(counter.Level); got != 4 {
		t.Fatalf("level counters = %d, want 4", got)
	}
	if power, toughness := effectivePower(g, mage), effectiveToughnessMust(t, g, mage); power != 2 || toughness != 5 {
		t.Fatalf("Echo Mage at level 4 is %d/%d, want 2/5", power, toughness)
	}

	secondSpell := castBolt()
	doubleCopyAction := action.ActivateAbility(
		mage.ObjectID, 2, []game.Target{game.StackObjectTarget(secondSpell.ID)}, 0,
	)
	singleCopyAtLevelFour := action.ActivateAbility(
		mage.ObjectID, 1, []game.Target{game.StackObjectTarget(secondSpell.ID)}, 0,
	)
	if engine.applyAction(g, game.Player1, singleCopyAtLevelFour) {
		t.Fatal("LEVEL 2-3 copy-once ability activated at level 4")
	}
	if !engine.applyAction(g, game.Player1, doubleCopyAction) {
		t.Fatal("Echo Mage's level 4 copy-twice activation for {U}{U}, {T} failed")
	}
	if !mage.Tapped {
		t.Fatal("level 4 copy-twice activation did not pay its tap cost")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if got := g.Stack.Size(); got != 3 {
		t.Fatalf("stack after level 4 ability = %d objects, want two copies above the original", got)
	}
	for range 2 {
		copy, ok := g.Stack.Peek()
		if !ok || !copy.Copy || copy.Kind != game.StackSpell {
			t.Fatal("level 4 ability did not put two spell copies above the original")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
	}
	original, ok := g.Stack.Peek()
	if !ok || original.ID != secondSpell.ID || original.Copy {
		t.Fatal("level 4 copies did not leave the original Lightning Bolt on the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got, want := g.Players[game.Player2].Life, lifeAfterSingleCopy-3*3; got != want {
		t.Fatalf("opponent life after two copies and the original = %d, want %d", got, want)
	}
	if got := g.Stack.Size(); got != 0 {
		t.Fatalf("stack after Echo Mage scenario = %d, want empty", got)
	}
}
