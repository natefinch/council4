package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Fist of Suns, Oracle 6fd5e591-fae8-4128-a4d3-a848c8a8ffda,
// printing 2a499b65-8a7e-4fbc-a09b-826b8454d857; pinned text: "You may pay
// {W}{U}{B}{R}{G} rather than pay the mana cost for spells you cast."
// Rulings URL https://api.scryfall.com/cards/2a499b65-8a7e-4fbc-a09b-826b8454d857/rulings
// returned four WotC rulings (2014-02-01 and three 2004-12-01): X is 0; this
// alternative cannot combine with another but additional costs remain payable;
// any-color spending permissions still apply.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 113.6, 604.1-2, 118.9a-d, 601.2b/f-h, and 107.3b: the battlefield
// static ability offers one optional cost, does not change mana value, and keeps
// additional costs and cost modifiers in the total.
func TestFistOfSunsCastUsesFiveColorAlternative(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("6fd5e591-fae8-4128-a4d3-a848c8a8ffda")
	if err != nil {
		t.Fatal(err)
	}

	g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	player := game.Player1
	fist := addCardToHand(g, player, def)
	giveMainPhasePriority(g, player)
	g.Players[player].ManaPool.Add(mana.C, 3)
	castFist := action.CastSpell(fist, nil, 0, nil)
	if !containsAction(engine.legalActions(g, player), castFist) || !engine.applyAction(g, player, castFist) {
		t.Fatal("Fist of Suns was not castable for its printed {3} cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentForCard(g, fist) == nil {
		t.Fatal("Fist of Suns did not resolve onto the battlefield")
	}

	giveMainPhasePriority(g, player)
	spell := addCardToHand(g, player, staticAlternativeSpell())
	fundStaticAlternative(g, player)
	castSpell := action.CastSpell(spell, nil, 0, nil)
	if !containsAction(engine.legalActions(g, player), castSpell) || !engine.applyAction(g, player, castSpell) {
		t.Fatal("Fist of Suns did not let its controller cast the six-generic sorcery for {W}{U}{B}{R}{G}")
	}
	if got := requirePaidStaticAlternative(t, g, 5); got.SourceID != spell {
		t.Fatalf("cast source = %v, want the six-generic sorcery %v", got.SourceID, spell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[player].Graveyard.Contains(spell) {
		t.Fatal("the spell cast using Fist of Suns did not resolve to its ordinary graveyard destination")
	}
}
