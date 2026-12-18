package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
)

func surgingScenarioEngine(t *testing.T, entry cardset.Entry) *Engine {
	t.Helper()
	catalog, err := cardprogram.NewCatalog(entry.Programs)
	if err != nil {
		t.Fatal(err)
	}
	return NewEngineWithPrograms(nil, catalog)
}

func addSurgingRippleCards(g *game.Game, matching *game.CardDef, matchFromTop int) game.ObjectID {
	var matchingID game.ObjectID
	for position := 3; position >= 0; position-- {
		def := &game.CardDef{CardFace: game.CardFace{
			Name: "Ripple filler " + string(rune('1'+position)), Types: []types.Card{types.Instant},
		}}
		if position == matchFromTop {
			def = matching
		}
		cardID := addCardToLibrary(g, game.Player1, def)
		if position == matchFromTop {
			matchingID = cardID
		}
	}
	return matchingID
}

func resolveSurgingStack(engine *Engine, g *game.Game) {
	log := &TurnLog{}
	for g.Stack.Size() > 0 {
		engine.putTriggeredAbilitiesOnStack(g)
		engine.resolveTopOfStack(g, log)
	}
}

func setSurgingMainPhase(g *game.Game) {
	g.Turn.ActivePlayer = game.Player1
	g.Turn.PriorityPlayer = game.Player1
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone
}
