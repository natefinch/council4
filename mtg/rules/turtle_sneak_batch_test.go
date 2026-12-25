package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Donatello's Technique Oracle ID 194284f7-cf92-4d9f-a8ce-e4dc3505ab7a,
// printing e570082f-8129-44d2-b471-ec7f46a98dbd, {2}{U} Sorcery. Exact
// Oracle: "Sneak {U} (You may cast this spell for {U} if you also return an
// unblocked attacker you control to hand during the declare blockers step.)\nDraw
// two cards." The live Scryfall card record retrieved 2026-12-25 matched the
// pinned identity/text; the rulings URI
// https://api.scryfall.com/cards/e570082f-8129-44d2-b471-ec7f46a98dbd/rulings
// returned three WotC rulings dated 2026-01-27: cast only in your declare
// blockers step after blockers are decided; a sneaked permanent attacks the
// same defender as the returned creature; it was not declared as an attacker.
// Read the official WotC Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rules 117.1a, 118.9a,c, 601.2b,f-h, 509.1h-509.2, and 702.190a require
// priority after blockers, payment of one alternative Sneak cost plus return
// of an unblocked creature; 121.2 treats drawing two as two individual draws.
func TestDonatellosTechniqueSneakDrawsTwoCards(t *testing.T) {
	f := newSneakFixture(t)
	g := f.game
	spellID := addCardToHand(g, game.Player1, authored.DonatellosTechnique.New())
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	cast := action.CastSpell(spellID, nil, 0, nil)
	if !actionsContain(f.engine.legalActions(g, game.Player1), cast) {
		t.Fatal("legal actions omit Donatello's Technique's Sneak cast after blockers")
	}

	agent := &sneakAgent{cost: "Sneak"}
	f.cast(t, agent, cast)
	f.assertAttackerReturned(t)
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana left after paying {U} Sneak cost = %d, want 0", got)
	}
	obj, ok := g.Stack.Peek()
	if !ok || obj.SourceID != spellID || !obj.Sneaked {
		t.Fatalf("stack object = %+v, want sneaked Donatello's Technique", obj)
	}

	handBeforeResolve := g.Players[game.Player1].Hand.Size()
	f.resolve(agent)
	if got := g.Players[game.Player1].Hand.Size() - handBeforeResolve; got != 2 {
		t.Fatalf("cards drawn = %d, want 2", got)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatal("resolved Donatello's Technique is not in its owner's graveyard")
	}
}

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Foot
// Ninjas Oracle ID 306652a8-9a9c-4b33-96d7-b59234d148e9, printing
// abb1ab9c-b067-4b75-8e5b-a893b7948df1, {4}{W/B}{W/B} Creature — Human
// Ninja, 5/5. Exact Oracle: "Sneak {3}{W/B} (You may cast this spell for
// {3}{W/B} if you also return an unblocked attacker you control to hand during
// the declare blockers step. It enters tapped and attacking.)\nWhen this
// creature enters, you gain 3 life." The live Scryfall card record retrieved
// 2026-12-25 matched the pinned identity/text; its rulings URI
// https://api.scryfall.com/cards/abb1ab9c-b067-4b75-8e5b-a893b7948df1/rulings
// returned three WotC rulings dated 2026-01-27: Sneak timing is after blockers
// on your turn; a sneaked permanent attacks the same defender as the returned
// creature; it was not declared as an attacker. Read the official WotC
// Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rules 117.1a, 118.9a,c, 601.2b,f-h, 509.1h-509.2, 702.190a-b, 506.3d,
// 508.4/4d, and 603.6a require the chosen unblocked attacker as payment,
// tapped entry attacking its same defender (unblocked during this step), and
// the printed enters trigger to gain 3 life.
func TestFootNinjasSneakAndEntryTrigger(t *testing.T) {
	f := newSneakFixture(t)
	g := f.game
	cardID := addCardToHand(g, game.Player1, authored.FootNinjas.New())
	g.Players[game.Player1].ManaPool.Add(mana.B, 4)
	cast := action.CastSpell(cardID, nil, 0, nil)
	if !actionsContain(f.engine.legalActions(g, game.Player1), cast) {
		t.Fatal("legal actions omit Foot Ninjas' Sneak cast after blockers")
	}

	agent := &sneakAgent{cost: "Sneak"}
	f.cast(t, agent, cast)
	f.assertAttackerReturned(t)
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana left after paying {3}{B} Sneak cost = %d, want 0", got)
	}
	lifeBefore := g.Players[game.Player1].Life
	f.resolve(agent)

	ninjas := permanentForCard(g, cardID)
	if ninjas == nil || !ninjas.Tapped || !attackingPlayer(g, ninjas, game.Player2) {
		t.Fatalf("Foot Ninjas = %+v, want tapped and attacking Player2", ninjas)
	}
	if event, ok := enterEventFor(g, ninjas); !ok || !event.EnterSneaked {
		t.Fatalf("entry event = %+v, want a Sneak entry", event)
	}
	if got := g.Players[game.Player1].Life - lifeBefore; got != 3 {
		t.Fatalf("life gained from Foot Ninjas' entry trigger = %d, want 3", got)
	}
}

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Splinter's Technique Oracle ID 532ee9c3-391c-44db-8ed5-a1d28fd7f876,
// printing fd3a5465-074a-4688-b79b-68e232076581, {3}{B} Sorcery. Exact
// Oracle: "Sneak {1}{B} (You may cast this spell for {1}{B} if you also
// return an unblocked attacker you control to hand during the declare blockers
// step.)\nSearch your library for a card, put that card into your hand, then
// shuffle." The live Scryfall card record retrieved 2026-12-25 matched the
// pinned identity/text; its rulings URI
// https://api.scryfall.com/cards/fd3a5465-074a-4688-b79b-68e232076581/rulings
// returned three WotC rulings dated 2026-01-27: Sneak timing is after blockers
// on your turn; a sneaked permanent attacks the same defender as the returned
// creature; it was not declared as an attacker. Read the official WotC
// Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rules 117.1a, 118.9a,c, 601.2b,f-h, 509.1h-509.2, 702.190a, 701.23a,d,e,
// and 701.24a require the Sneak payment and a mandatory find when available;
// because the text doesn't say to reveal the found card it remains hidden,
// then the library is shuffled.
func TestSplintersTechniqueSneakFindsAndShuffles(t *testing.T) {
	f := newSneakFixture(t)
	f.engine = removalTokenEngine(t, authored.SplintersTechnique)
	g := f.game
	spellID := addCardToHand(g, game.Player1, authored.SplintersTechnique.New())
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	cast := action.CastSpell(spellID, nil, 0, nil)
	if !actionsContain(f.engine.legalActions(g, game.Player1), cast) {
		t.Fatal("legal actions omit Splinter's Technique's Sneak cast after blockers")
	}

	agent := &sneakAgent{cost: "Sneak"}
	f.cast(t, agent, cast)
	f.assertAttackerReturned(t)
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana left after paying {1}{B} Sneak cost = %d, want 0", got)
	}
	handBeforeSearch := g.Players[game.Player1].Hand.Size()
	libraryBeforeSearch := g.Players[game.Player1].Library.Size()
	shuffleVersion := g.Players[game.Player1].Library.ReorderVersion()
	f.resolve(agent)

	if got := g.Players[game.Player1].Hand.Size() - handBeforeSearch; got != 1 {
		t.Fatalf("cards put into hand by the search = %d, want 1", got)
	}
	if got := g.Players[game.Player1].Library.Size(); got != libraryBeforeSearch-1 {
		t.Fatalf("library size after search = %d, want %d", got, libraryBeforeSearch-1)
	}
	if got := g.Players[game.Player1].Library.ReorderVersion(); got != shuffleVersion+1 {
		t.Fatalf("library shuffle version = %d, want %d", got, shuffleVersion+1)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatal("resolved Splinter's Technique is not in its owner's graveyard")
	}
}

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Raphael,
// the Nightwatcher Oracle ID 8c1e5b25-ee5a-4ea9-a715-08dd1a4f51c4, printing
// 6af50b50-3776-4383-b493-7c5dd732c965, {2}{R}{R} Legendary Creature —
// Mutant Ninja Turtle, 2/3. Exact Oracle: "Sneak {1}{R}{R} (You may cast
// this spell for {1}{R}{R} if you also return an unblocked attacker you
// control to hand during the declare blockers step. He enters tapped and
// attacking.)\nAttacking creatures you control have double strike." The live
// Scryfall card record retrieved 2026-12-25 matched the pinned identity/text;
// its rulings URI
// https://api.scryfall.com/cards/6af50b50-3776-4383-b493-7c5dd732c965/rulings
// returned three WotC rulings dated 2026-01-27: Sneak timing is after blockers
// on your turn; a sneaked permanent attacks the same defender as the returned
// creature; it was not declared as an attacker. Read the official WotC
// Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rules 117.1a, 118.9a,c, 601.2b,f-h, 509.1h-509.2, 702.190a-b, 604.1-.2,
// 611.3a-b, and 702.4a-b require Sneak timing and tapped entry onto the same
// defender, plus a continuous double-strike grant to all of its controller's
// attacking creatures for both combat-damage steps.
func TestRaphaelTheNightwatcherSneakGrantsDoubleStrike(t *testing.T) {
	f := newSneakFixture(t)
	g := f.game
	ally := addCombatCreaturePermanentWithPower(g, game.Player1, 1)
	g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
		Attacker: ally.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	})
	cardID := addCardToHand(g, game.Player1, authored.RaphaelTheNightwatcher.New())
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 2)
	cast := action.CastSpell(cardID, nil, 0, nil)
	if !actionsContain(f.engine.legalActions(g, game.Player1), cast) {
		t.Fatal("legal actions omit Raphael's Sneak cast after blockers")
	}

	agent := &sneakAgent{cost: "Sneak"}
	f.cast(t, agent, cast)
	f.assertAttackerReturned(t)
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana left after paying {1}{R}{R} Sneak cost = %d, want 0", got)
	}
	f.resolve(agent)

	raphael := permanentForCard(g, cardID)
	if raphael == nil || !raphael.Tapped || !attackingPlayer(g, raphael, game.Player2) {
		t.Fatalf("Raphael = %+v, want tapped and attacking Player2", raphael)
	}
	if !hasKeyword(g, raphael, game.DoubleStrike) || !hasKeyword(g, ally, game.DoubleStrike) {
		t.Fatal("Raphael did not grant double strike to himself and the other attacking creature")
	}
	opponentLife := g.Players[game.Player2].Life
	g.Turn.Step = game.StepFirstStrikeDamage
	f.engine.resolveCombatDamagePass(g, firstStrikeCombatDamage, &TurnLog{})
	g.Turn.Step = game.StepCombatDamage
	f.engine.resolveCombatDamage(g, &TurnLog{})
	if got := opponentLife - g.Players[game.Player2].Life; got != 6 {
		t.Fatalf("combat damage to Player2 = %d, want 6 from double-striking Raphael and ally", got)
	}
}
