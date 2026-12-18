package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

func castFreerunningCardFromRegistry(
	t *testing.T, name, oracleID string, payment []mana.Color,
) (*game.Game, *Engine, id.ID, *game.CardDef, *game.Permanent) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID lookup returned %q, want %s", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	source := addCombatPermanent(g, game.Player1, freerunningAttacker(types.Assassin))
	resolveFreerunningCombat(g, engine, source, game.Player2)
	g.Turn.PriorityPlayer = game.Player1

	cardID := addCardToHand(g, game.Player1, def)
	for _, color := range payment {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	cast := action.CastSpell(cardID, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) ||
		!engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s was not castable for its Freerunning cost after qualifying combat damage", name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.AlternativeCost != 1 || spell.ManaSpentToCast != len(payment) {
		t.Fatalf("%s cast = %+v, want Freerunning alternative cost and %d mana paid",
			name, spell, len(payment))
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s cast left mana unpaid", name)
	}

	return g, engine, cardID, def, source
}
