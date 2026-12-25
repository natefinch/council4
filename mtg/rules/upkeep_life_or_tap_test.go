package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Sangrophage Oracle ID 5d03e6a7-81ea-47d3-add7-8dfdbbfec6d3, printing/revision c9ceaa1f-4c11-4f06-aa87-2f2a0deb47e1:
// "At the beginning of your upkeep, tap this creature unless you pay 2 life."
// Scryfall rulings https://api.scryfall.com/cards/c9ceaa1f-4c11-4f06-aa87-2f2a0deb47e1/rulings returned one WotC ruling (2021-03-19): "You choose whether or not to pay 2 life as the triggered ability resolves. You can pay 2 life even if Sangrophage is already tapped. (Doing so won't cause Sangrophage to become untapped, however.)"
// Read official WotC Comprehensive Rules effective 2026-11-06 from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (verified local copy .cardwork/source/MagicCompRules-20261106.txt): 109.5 and 503.1a (whose upkeep it is and when the trigger is stacked); 603.1-.3, 603.5, and 117.5 (trigger creation, stacking and resolution-time “unless” choice); 118.12a and 119.4 (optional pay-or-else cost and life-payment affordability/result); 701.26a-b (tapping does not untap an already-tapped permanent).
//
// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Carnophage Oracle ID 9ac77cfd-7d78-4c8a-bffc-17649a852114, printing/revision 889a92ca-e198-494d-9ccb-6ae2c19ec62e:
// "At the beginning of your upkeep, tap this creature unless you pay 1 life."
// Scryfall rulings https://api.scryfall.com/cards/889a92ca-e198-494d-9ccb-6ae2c19ec62e/rulings returned no rulings on 2026-12-25.
// Read official WotC Comprehensive Rules effective 2026-11-06 from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (verified local copy .cardwork/source/MagicCompRules-20261106.txt): 109.5 and 503.1a (whose upkeep it is and when the trigger is stacked); 603.1-.3, 603.5, and 117.5 (trigger creation, stacking and resolution-time “unless” choice); 118.12a and 119.4 (optional pay-or-else cost and life-payment affordability/result); 701.26a-b (tapping does not untap an already-tapped permanent).
func TestUpkeepLifeOrTap(t *testing.T) {
	for _, test := range []struct {
		name     string
		oracleID string
		black    int
		lifeCost int
	}{
		{name: "Sangrophage", oracleID: "5d03e6a7-81ea-47d3-add7-8dfdbbfec6d3", black: 2, lifeCost: 2},
		{name: "Carnophage", oracleID: "9ac77cfd-7d78-4c8a-bffc-17649a852114", black: 1, lifeCost: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)

			def, err := cards.NewDefaultRegistry().LookupOracleID(test.oracleID)
			if err != nil {
				t.Fatalf("default-registry lookup for %s failed: %v", test.name, err)
			}
			if def.Name != test.name {
				t.Fatalf("Oracle ID %s resolved to %q, want %q", test.oracleID, def.Name, test.name)
			}
			cardID := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.B, test.black)
			setMainPhasePriority(g, game.Player1)
			if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
				t.Fatalf("casting %s failed", test.name)
			}
			engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
			if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
				t.Fatalf("casting %s left %d mana, want exact printed cost", test.name, got)
			}
			source := findUpkeepLifeOrTapPermanent(g, cardID)
			if source == nil {
				t.Fatalf("%s did not enter the battlefield", test.name)
			}

			g.Players[game.Player1].Life = 10
			g.Turn.ActivePlayer = game.Player2
			g.Turn.Step = game.StepUpkeep
			emitBeginningOfStepEvent(g, game.StepUpkeep)
			engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{})
			if got := g.Stack.Size(); got != 0 {
				t.Fatalf("%s triggered during Player 2's upkeep; stack has %d objects", test.name, got)
			}

			resolveUpkeepLifeOrTapChoice(t, g, engine, 1)
			if source.Tapped {
				t.Fatalf("%s was tapped even though its controller paid the life cost", test.name)
			}
			if got, want := g.Players[game.Player1].Life, 10-test.lifeCost; got != want {
				t.Fatalf("%s controller has %d life after paying, want %d", test.name, got, want)
			}

			resolveUpkeepLifeOrTapChoice(t, g, engine, 0)
			if !source.Tapped {
				t.Fatalf("%s was not tapped after its controller declined the life payment", test.name)
			}
			if got, want := g.Players[game.Player1].Life, 10-test.lifeCost; got != want {
				t.Fatalf("%s controller has %d life after declining, want %d", test.name, got, want)
			}

			// Sangrophage's ruling clarifies the same printed instruction when
			// already tapped: the payment is still offered, but does not untap it.
			resolveUpkeepLifeOrTapChoice(t, g, engine, 1)
			if got, want := g.Players[game.Player1].Life, 10-2*test.lifeCost; got != want {
				t.Fatalf("%s controller has %d life after paying, want %d", test.name, got, want)
			}
			if !source.Tapped {
				t.Fatalf("%s became untapped after its controller paid while it was tapped", test.name)
			}
		})
	}
}

func resolveUpkeepLifeOrTapChoice(t *testing.T, g *game.Game, engine *Engine, choice int) {
	t.Helper()
	g.Turn.ActivePlayer = game.Player1
	g.Turn.Step = game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("Player 1 upkeep did not trigger")
	}
	if got := g.Stack.Size(); got != 1 {
		t.Fatalf("Player 1 upkeep produced %d triggers, want 1", got)
	}
	decision := &choiceOnlyAgent{choices: [][]int{{choice}}}
	agents := simPassPolicies()
	agents[game.Player1] = decision
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if decision.next != 1 {
		t.Fatal("the upkeep life-payment choice was not offered")
	}
}

func findUpkeepLifeOrTapPermanent(g *game.Game, cardID id.ID) *game.Permanent {
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	return nil
}
