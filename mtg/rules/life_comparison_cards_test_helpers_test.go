package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
)

func lookupAuthoredLifeCard(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s default-registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact lookup returned %q, want %q", def.Name, name)
	}
	return def
}

func lifeComparisonGame(lives [game.NumPlayers]int) *game.Game {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	for player, life := range lives {
		g.Players[player].Life = life
	}
	eliminatePlayer(g, game.Player4)
	return g
}

func castAuthoredLifeCreature(t *testing.T, g *game.Game, engine *Engine, player game.PlayerID, def *game.CardDef) *game.Permanent {
	t.Helper()
	cardID := addCardToHand(g, player, def)
	setMainPhasePriority(g, player)
	if !engine.applyAction(g, player, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s cast failed", def.Name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	t.Fatalf("%s did not resolve onto the battlefield", def.Name)
	return nil
}
