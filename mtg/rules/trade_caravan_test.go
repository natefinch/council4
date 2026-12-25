package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Trade Caravan Oracle ID 8faccd56-dfc2-4cfc-880c-db40b935336a,
// printing/revision fdcc821b-8125-4585-ba44-4bf8c1873fbf: "At the beginning
// of your upkeep, put a currency counter on this creature. Remove two currency
// counters from this creature: Untap target basic land. Activate only during
// an opponent's upkeep." The current Scryfall card record retrieved
// 2026-12-25 agrees; its rulings endpoint
// https://api.scryfall.com/cards/fdcc821b-8125-4585-ba44-4bf8c1873fbf/rulings
// returned no rulings. Read WotC's Comprehensive Rules effective 2026-11-06,
// from https://magic.wizards.com/en/rules, verified local copy
// .cardwork/MagicCompRules-20261106.txt: 117.1b, 503.1, 603.2-3, 602.2,
// 118.3, 115.1-2, 205.4c and 122.1 govern upkeep triggering, activation and
// payment, target selection/basic-land identity, and counters.
func TestTradeCaravanUpkeepCountersAndOpponentUpkeepActivation(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("8faccd56-dfc2-4cfc-880c-db40b935336a")
	if err != nil {
		t.Fatalf("lookup Trade Caravan: %v", err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	card := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
		t.Fatal("Trade Caravan could not be cast for {W}")
	}
	engine.resolveTopOfStack(g, nil)

	var caravan *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == card {
			caravan = permanent
			break
		}
	}
	if caravan == nil {
		t.Fatal("Trade Caravan did not enter the battlefield")
	}

	for _, active := range []game.PlayerID{
		game.Player2, game.Player1, game.Player2, game.Player1, game.Player2,
	} {
		engine.advanceToNextTurn(g)
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = active, active
		g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		triggered := engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if active == game.Player1 {
			if !triggered || g.Stack.Size() != 1 {
				t.Fatalf("Trade Caravan upkeep for player %d produced %d triggers", active, g.Stack.Size())
			}
			engine.resolveTopOfStack(g, nil)
		} else if triggered || g.Stack.Size() != 0 {
			t.Fatal("Trade Caravan triggered during its opponent's upkeep")
		}
	}
	if got := caravan.Counters.Get(counter.Currency); got != 2 {
		t.Fatalf("currency counters after two of its controller's upkeeps = %d, want 2", got)
	}

	basicLand := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:       "Forest",
		Supertypes: []types.Super{types.Basic},
		Types:      []types.Card{types.Land},
		Subtypes:   []types.Sub{types.Forest},
		Colors:     []color.Color{color.Green},
	}})
	basicLand.Tapped = true
	activate := action.ActivateAbility(
		caravan.ObjectID, 0, []game.Target{game.PermanentTarget(basicLand.ObjectID)}, 0,
	)

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	if containsAction(engine.legalActions(g, game.Player1), activate) {
		t.Fatal("Trade Caravan activation was offered during its controller's upkeep")
	}
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
	if !containsAction(engine.legalActions(g, game.Player1), activate) ||
		!engine.applyAction(g, game.Player1, activate) {
		t.Fatal("Trade Caravan could not activate during an opponent's upkeep")
	}
	if got := caravan.Counters.Get(counter.Currency); got != 0 {
		t.Fatalf("currency counters after paying activation cost = %d, want 0", got)
	}
	engine.resolveTopOfStack(g, nil)
	if basicLand.Tapped {
		t.Fatal("Trade Caravan did not untap the target basic land")
	}
}
