package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

const recklessSpiteOracleID = "a684df3a-5441-4daa-86d1-c47a91b35e6a"

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing 2c39aec6-5186-4329-80a1-52778f1d4fea, Oracle ID
// a684df3a-5441-4daa-86d1-c47a91b35e6a, exact text: "{1}{B}{B} — Instant:
// Destroy two target nonblack creatures. You lose 5 life."
// Scryfall rulings URL https://api.scryfall.com/cards/2c39aec6-5186-4329-80a1-52778f1d4fea/rulings
// retrieved 2026-12-25; complete response: {"object":"list","has_more":false,"data":[]}.
// Read the official Comprehensive Rules effective 2026-11-06, confirmed on
// https://magic.wizards.com/en/rules, from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829;
// retrieved copy at .cardwork/source/MagicCompRules-2026-11-06.txt). Rules 105.2,
// 115.1a and 115.3 require creature targets chosen at cast to be two distinct,
// currently nonblack permanents. Rules 304.1 and 601.2c/f-h allow the instant
// to be cast with priority during another player's turn, announce targets, and
// require paying {1}{B}{B}. Rules 608.2b-c recheck targets and resolve remaining
// legal instructions in order; 701.8a-c defines destruction and regeneration;
// 119.3/6 makes this an effect that reduces the caster's life by five, with a
// player at 0 or less losing as a state-based action.
func TestRecklessSpiteDestroysTwoTargetNonblackCreaturesAndLosesFiveLife(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(recklessSpiteOracleID)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	firstDef := vanillaCreature("First green creature", 2, 2)
	firstDef.Colors = []color.Color{color.Green}
	first := addCombatPermanent(g, game.Player2, firstDef)
	secondDef := vanillaCreature("Second green creature", 3, 3)
	secondDef.Colors = []color.Color{color.Green}
	second := addCombatPermanent(g, game.Player2, secondDef)
	blackDef := vanillaCreature("Black creature", 4, 4)
	blackDef.Colors = []color.Color{color.Black}
	black := addCombatPermanent(g, game.Player2, blackDef)

	spell := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 2)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	initialLife := g.Players[game.Player1].Life
	setMainPhasePriority(g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1

	valid := action.CastSpell(spell, []game.Target{
		game.PermanentTarget(first.ObjectID),
		game.PermanentTarget(second.ObjectID),
	}, 0, nil)
	blackTarget := action.CastSpell(spell, []game.Target{
		game.PermanentTarget(first.ObjectID),
		game.PermanentTarget(black.ObjectID),
	}, 0, nil)
	legal := engine.legalActions(g, game.Player1)
	if !containsAction(legal, valid) {
		t.Fatal("Reckless Spite was not offered at instant timing with two distinct nonblack creature targets")
	}
	if containsAction(legal, blackTarget) {
		t.Fatal("Reckless Spite allowed a black creature as a target")
	}
	if !engine.applyAction(g, game.Player1, valid) {
		t.Fatal("Reckless Spite failed to cast for {1}{B}{B} during an opponent's turn")
	}
	stacked, ok := g.Stack.Peek()
	if !ok || stacked.ManaSpentToCast != 3 || stacked.ManaSpentByColorToCast[color.Black] != 2 {
		t.Fatalf("Reckless Spite cast payment = %+v; want {1}{B}{B}", stacked)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Reckless Spite did not spend its full mana cost")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player2].Graveyard.Contains(first.CardInstanceID) ||
		!g.Players[game.Player2].Graveyard.Contains(second.CardInstanceID) {
		t.Fatal("Reckless Spite did not destroy both targeted nonblack creatures")
	}
	if _, stillOnBattlefield := permanentByObjectID(g, black.ObjectID); !stillOnBattlefield {
		t.Fatal("Reckless Spite affected the black creature that was not a legal target")
	}
	if g.Players[game.Player1].Life != initialLife-5 {
		t.Fatalf("Reckless Spite caster life = %d, want %d after losing 5 life", g.Players[game.Player1].Life, initialLife-5)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved Reckless Spite did not go to its owner's graveyard")
	}
}
