package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Wild Dogs Oracle ID 711cda97-bf57-4b22-b9c1-854ef448d27a, printing revision
// faa526aa-f569-486a-8712-47c972481cd4: {G}, Creature — Dog, 2/1; “At the
// beginning of your upkeep, if a player has more life than each other player,
// the player with the most life gains control of this creature. Cycling {2}
// ({2}, Discard this card: Draw a card.)” The exact printing's current
// Scryfall card endpoint https://api.scryfall.com/cards/faa526aa-f569-486a-8712-47c972481cd4
// and
// https://api.scryfall.com/cards/faa526aa-f569-486a-8712-47c972481cd4/rulings
// endpoints were retrieved on 2026-12-25 and match the pinned face. The
// rulings endpoint returned one WotC ruling (2022-12-08): no trigger without
// a unique life leader at upkeep, recheck on resolution, and use the
// then-current leader.
// Official Magic Comprehensive Rules effective 2026-11-06, verified from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 503.1/503.1a and 603.2b/603.3a/603.4 govern upkeep timing, trigger control,
// and both intervening-if checks; 108.3/109.4/110.2 distinguish ownership
// from control; 611.2a/611.2c and 613.1b require a no-duration resolved
// control change to persist for the affected permanent; 702.29a-b define
// cycling; 800.4a-b cover player departures and control of departed players.
func TestWildDogsUniqueLeaderUpkeep(t *testing.T) {
	t.Run("Wild Dogs", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("711cda97-bf57-4b22-b9c1-854ef448d27a")
		if err != nil {
			t.Fatalf("exact Wild Dogs registry lookup failed: %v", err)
		}
		if def.Name != "Wild Dogs" {
			t.Fatalf("exact Wild Dogs lookup returned %q", def.Name)
		}
		if issues := game.ValidateCardDef(def); len(issues) != 0 {
			t.Fatalf("registered Wild Dogs definition is invalid: %+v", issues)
		}

		engine := NewEngine(nil)
		g := comparisonState([game.NumPlayers]int{20, 30, 28, 10})
		dogsID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(dogsID, nil, 0, nil)) {
			t.Fatal("could not cast Wild Dogs for {G}")
		}
		if got := g.Players[game.Player1].ManaPool.Amount(mana.G); got != 0 {
			t.Fatalf("green mana remaining after casting Wild Dogs = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		var dog *game.Permanent
		for _, permanent := range g.Battlefield {
			if permanent.CardInstanceID == dogsID {
				dog = permanent
				break
			}
		}
		if dog == nil {
			t.Fatal("Wild Dogs did not enter the battlefield")
		}

		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseBeginning
		g.Turn.Step = game.StepUpkeep
		g.Turn.PriorityPlayer = game.Player1
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Wild Dogs did not trigger for its controller's unique-leader upkeep")
		}
		if object, ok := g.Stack.Peek(); !ok || object.Kind != game.StackTriggeredAbility ||
			object.Controller != game.Player1 {
			t.Fatalf("upkeep stack object = %+v, want Wild Dogs trigger controlled by its controller", object)
		}
		gainLife(g, game.Player3, 3)
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectiveController(g, dog); got != game.Player3 || dog.Owner != game.Player1 {
			t.Fatalf("resolved control = %v, owner = %v; want current leader Player 3, owner Player 1",
				got, dog.Owner)
		}

		cycling := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		cycledID := addCardToHand(cycling, game.Player1, def)
		drawnID := addCardToLibrary(cycling, game.Player1, &game.CardDef{
			CardFace: game.CardFace{Name: "Wild Dogs cycling draw"},
		})
		cycling.Players[game.Player1].ManaPool.Add(mana.C, 2)
		cycling.Turn.PriorityPlayer = game.Player1
		if !engine.applyAction(cycling, game.Player1, action.ActivateAbility(cycledID, 0, nil, 0)) {
			t.Fatal("could not pay {2} and activate Wild Dogs cycling")
		}
		if got := cycling.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after paying Wild Dogs cycling cost = %d, want 0", got)
		}
		if cycling.Players[game.Player1].Hand.Contains(cycledID) ||
			!cycling.Players[game.Player1].Graveyard.Contains(cycledID) {
			t.Fatal("cycling did not discard Wild Dogs from hand to graveyard")
		}
		engine.resolveTopOfStack(cycling, &TurnLog{})
		if !cycling.Players[game.Player1].Hand.Contains(drawnID) {
			t.Fatal("Wild Dogs cycling did not draw the top card on resolution")
		}
	})
}
