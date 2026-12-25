package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

const wickedPactOracleID = "39e21a5a-b278-478a-854c-17695c0f6246"

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing ad6191bf-97b0-40a6-a2b0-a14e2d249ed5, Oracle ID
// 39e21a5a-b278-478a-854c-17695c0f6246, exact text: "{1}{B}{B} — Sorcery:
// Destroy two target nonblack creatures. You lose 5 life."
// Scryfall rulings URL https://api.scryfall.com/cards/ad6191bf-97b0-40a6-a2b0-a14e2d249ed5/rulings
// retrieved 2026-12-25; complete response: {"object":"list","has_more":false,"data":[]}.
// Read the official Comprehensive Rules effective 2026-11-06, confirmed on
// https://magic.wizards.com/en/rules, from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829;
// retrieved copy at .cardwork/source/MagicCompRules-2026-11-06.txt). Rules 105.2,
// 115.1a and 115.3 require creature targets chosen at cast to be two distinct,
// currently nonblack permanents. Rules 307.1, 601.2c/f-h require sorcery timing,
// announced targets, and paying {1}{B}{B}. Rules 608.2b-c recheck targets and
// resolve remaining legal instructions in order; 701.8a-c defines destruction
// and regeneration; 119.3/6 makes this an effect that reduces the caster's life
// by five, with a player at 0 or less losing as a state-based action.
func TestWickedPactDestroysTwoTargetNonblackCreaturesAndLosesFiveLife(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(wickedPactOracleID)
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
	setMainPhasePriority(g, game.Player1)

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
		t.Fatal("Wicked Pact was not offered at sorcery timing with two distinct nonblack creature targets")
	}
	if containsAction(legal, blackTarget) {
		t.Fatal("Wicked Pact allowed a black creature as a target")
	}
	if !engine.applyAction(g, game.Player1, valid) {
		t.Fatal("Wicked Pact failed to cast for {1}{B}{B}")
	}
	stacked, ok := g.Stack.Peek()
	if !ok || stacked.ManaSpentToCast != 3 || stacked.ManaSpentByColorToCast[color.Black] != 2 {
		t.Fatalf("Wicked Pact cast payment = %+v; want {1}{B}{B}", stacked)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Wicked Pact did not spend its full mana cost")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player2].Graveyard.Contains(first.CardInstanceID) ||
		!g.Players[game.Player2].Graveyard.Contains(second.CardInstanceID) {
		t.Fatal("Wicked Pact did not destroy both targeted nonblack creatures")
	}
	if _, stillOnBattlefield := permanentByObjectID(g, black.ObjectID); !stillOnBattlefield {
		t.Fatal("Wicked Pact affected the black creature that was not a legal target")
	}
	if g.Players[game.Player1].Life != initialLife-5 {
		t.Fatalf("Wicked Pact caster life = %d, want %d after losing 5 life", g.Players[game.Player1].Life, initialLife-5)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved Wicked Pact did not go to its owner's graveyard")
	}
}
