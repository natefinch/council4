package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
)

// Source review: Leyline of Mutation, Oracle caab67eb-65e7-4755-b116-6977e97f0844,
// printing 2359b670-41f0-4ec7-8db9-3f87f7577bc3; pinned text: "If this card is
// in your opening hand, you may begin the game with it on the battlefield.
// You may pay {W}{U}{B}{R}{G} rather than pay the mana cost for spells you cast."
// Rulings URL https://api.scryfall.com/cards/2359b670-41f0-4ec7-8db9-3f87f7577bc3/rulings
// returned four WotC rulings (2024-09-20): opening-hand actions follow mulligans
// and start with the starting player; one alternative may be chosen, additional
// costs remain payable, X is 0, and any-color spending permissions still apply.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 103.6/103.6a, 113.6, 604.1-2, 118.9a-d, 601.2b/f-h, and 107.3b: the
// optional placement happens after mulligans before the first turn, then the
// battlefield ability offers one alternative without changing mana value.
func TestLeylineOfMutationBeginsOnBattlefieldAndGrantsAlternative(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("caab67eb-65e7-4755-b116-6977e97f0844")
	if err != nil {
		t.Fatal(err)
	}

	g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	player := game.Player1
	leyline := addCardToHand(g, player, def)
	engine.performOpeningHandBattlefieldActions(g, agentsAll(&recordingChoiceAgent{answer: []int{1}}))
	if permanentForCard(g, leyline) == nil {
		t.Fatal("Leyline of Mutation was not put onto the battlefield from its opening hand")
	}

	giveMainPhasePriority(g, player)
	spell := addCardToHand(g, player, staticAlternativeSpell())
	fundStaticAlternative(g, player)
	castSpell := action.CastSpell(spell, nil, 0, nil)
	if !containsAction(engine.legalActions(g, player), castSpell) || !engine.applyAction(g, player, castSpell) {
		t.Fatal("Leyline of Mutation did not let its controller cast the six-generic sorcery for {W}{U}{B}{R}{G}")
	}
	if got := requirePaidStaticAlternative(t, g, 5); got.SourceID != spell {
		t.Fatalf("cast source = %v, want the six-generic sorcery %v", got.SourceID, spell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[player].Graveyard.Contains(spell) {
		t.Fatal("the spell cast using Leyline of Mutation did not resolve to its ordinary graveyard destination")
	}
}
