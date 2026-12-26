package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Jodah, Archmage Eternal, Oracle 8be4745e-36d8-430f-945e-c8a7fde9b4f6,
// printing 73c18cb4-96b1-4af2-912e-974e22877ede; pinned text: "Flying\nYou may
// pay {W}{U}{B}{R}{G} rather than pay the mana cost for spells you cast."
// Rulings URL https://api.scryfall.com/cards/73c18cb4-96b1-4af2-912e-974e22877ede/rulings
// returned three WotC rulings (2018-04-27): no combining this alternative with
// another, additional costs remain payable, X is 0, and any-color spending
// permissions still apply.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 113.6, 604.1-2, 118.9a-d, 601.2b/f-h, 107.3b, and 702.9a-c: its static
// cost grant functions from the battlefield; flying is evasion against blockers
// without flying or reach; the alternative preserves mana value and cost rules.
func TestJodahArchmageEternalCastAndFiveColorAlternative(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("8be4745e-36d8-430f-945e-c8a7fde9b4f6")
	if err != nil {
		t.Fatal(err)
	}

	g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	player := game.Player1
	jodah := addCardToHand(g, player, def)
	giveMainPhasePriority(g, player)
	g.Players[player].ManaPool.Add(mana.C, 1)
	g.Players[player].ManaPool.Add(mana.U, 1)
	g.Players[player].ManaPool.Add(mana.R, 1)
	g.Players[player].ManaPool.Add(mana.W, 1)
	castJodah := action.CastSpell(jodah, nil, 0, nil)
	if !containsAction(engine.legalActions(g, player), castJodah) || !engine.applyAction(g, player, castJodah) {
		t.Fatal("Jodah was not castable for its printed {1}{U}{R}{W} cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentForCard(g, jodah)
	if permanent == nil {
		t.Fatal("Jodah did not resolve onto the battlefield")
	}
	if view := findPermanentView(t, observe(g, player), permanent.ObjectID); !view.HasKeyword(game.Flying) {
		t.Fatal("Jodah's resolved permanent does not have flying")
	}

	giveMainPhasePriority(g, player)
	spell := addCardToHand(g, player, staticAlternativeSpell())
	fundStaticAlternative(g, player)
	castSpell := action.CastSpell(spell, nil, 0, nil)
	if !containsAction(engine.legalActions(g, player), castSpell) || !engine.applyAction(g, player, castSpell) {
		t.Fatal("Jodah did not let its controller cast the six-generic sorcery for {W}{U}{B}{R}{G}")
	}
	if got := requirePaidStaticAlternative(t, g, 5); got.SourceID != spell {
		t.Fatalf("cast source = %v, want the six-generic sorcery %v", got.SourceID, spell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[player].Graveyard.Contains(spell) {
		t.Fatal("the spell cast using Jodah did not resolve to its ordinary graveyard destination")
	}
}
