package rules

import (
	"fmt"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Thought Eater, Thought Nibbler, and Thought Devourer reduce
// their controller's maximum by 3, 2, and 4 respectively. Their 2009-10-01
// rulings apply Cursed Rack's fixed limit of four in timestamp order. Reliquary
// Tower's ruling likewise orders fixed and unlimited hand size by timestamp.
// Wizards CR (2026-09-25): 402.2, 514.1, 514.3a, 613.7a–b, and 613.11.
func TestCleanupStepMaximumHandSizeReduction(t *testing.T) {
	tests := []struct {
		name       string
		controller game.PlayerID
		handSize   int
		reductions []int
		wantHand   int
	}{
		{"ReduceByThree", game.Player1, 10, []int{3}, 4},
		{"ReduceByTwo", game.Player1, 10, []int{2}, 5},
		{"ReduceByFour", game.Player1, 10, []int{4}, 3},
		{"CumulativeAndFlooredAtZero", game.Player1, 6, []int{4, 4}, 0},
		{"OpponentReductionDoesNotApply", game.Player2, 10, []int{3}, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			g.Turn.ActivePlayer = game.Player1
			for _, amount := range tt.reductions {
				addHandSizeStatic(t, g, tt.controller, game.RuleEffectReduceMaximumHandSize, amount)
			}
			fillHands(g, tt.handSize, game.Player3, game.Player4)

			NewEngine(nil).runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, nil)

			assertCleanupHandSize(t, g, tt.handSize, tt.wantHand)
			if got := g.Players[game.Player2].Hand.Size(); got != tt.handSize {
				t.Fatalf("nonactive player's hand size = %d, want unchanged %d", got, tt.handSize)
			}
		})
	}
}

func TestCleanupStepMaximumHandSizeTimestampOrder(t *testing.T) {
	type modifier struct {
		kind   game.RuleEffectKind
		amount int
	}
	setFour := modifier{game.RuleEffectSetMaximumHandSize, 4}
	reduceThree := modifier{game.RuleEffectReduceMaximumHandSize, 3}
	noMaximum := modifier{game.RuleEffectNoMaximumHandSize, 0}
	tests := []struct {
		name          string
		first, second modifier
		wantHand      int
	}{
		{"SetBeforeReduction", setFour, reduceThree, 1},
		{"SetAfterReduction", reduceThree, setFour, 4},
		{"ResolvedNoMaximumBeforeSet", noMaximum, setFour, 4},
		{"ResolvedNoMaximumAfterSet", setFour, noMaximum, 10},
		{"ReductionAfterResolvedNoMaximum", noMaximum, reduceThree, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			g.Turn.ActivePlayer = game.Player1
			engine := NewEngine(nil)
			for _, m := range []modifier{tt.first, tt.second} {
				if m.kind == game.RuleEffectNoMaximumHandSize {
					addEffectSpellToStack(g, game.Player1, game.ApplyRule{
						RuleEffects: []game.RuleEffect{{Kind: m.kind, AffectedPlayer: game.PlayerYou}},
					}, nil)
					engine.resolveTopOfStack(g, nil)
				} else {
					addHandSizeStatic(t, g, game.Player1, m.kind, m.amount)
				}
			}
			// Reverse iteration order without changing the permanents' timestamps.
			slices.Reverse(g.Battlefield)
			fillHands(g, 10, game.Player2, game.Player3, game.Player4)

			engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, nil)

			assertCleanupHandSize(t, g, 10, tt.wantHand)
		})
	}
}

func TestEndingPhaseRepeatsCleanupAtReducedMaximum(t *testing.T) {
	g, engine, _ := rielleCleanupScenario(t, 6)
	addHandSizeStatic(t, g, game.Player1, game.RuleEffectReduceMaximumHandSize, 3)
	log := &TurnLog{}

	engine.runEndingPhaseWithLog(g, [game.NumPlayers]PlayerAgent{}, log)

	var cleanups int
	for _, event := range log.Steps {
		if event.Step == game.StepCleanup {
			cleanups++
		}
	}
	if cleanups != 2 || g.Players[game.Player1].Library.Size() != 3 {
		t.Fatalf("got %d cleanup steps and %d library cards; want two cleanup steps and two cards drawn by Rielle", cleanups, g.Players[game.Player1].Library.Size())
	}
	assertCleanupHandSize(t, g, 8, 4)
}

func addHandSizeStatic(t *testing.T, g *game.Game, controller game.PlayerID, kind game.RuleEffectKind, amount int) {
	t.Helper()
	def := &game.CardDef{CardFace: game.CardFace{
		Name:  fmt.Sprintf("Hand Size Fixture %d/%d", kind, amount),
		Types: []types.Card{types.Artifact},
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
			Kind: kind, AffectedPlayer: game.PlayerYou, MaximumHandSizeAmount: amount,
		}}}},
	}}
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("maximum hand size declaration rejected: %v", issues)
	}
	addCombatPermanent(g, controller, def)
}

func assertCleanupHandSize(t *testing.T, g *game.Game, cardsAvailable, wantHand int) {
	t.Helper()
	player := g.Players[game.Player1]
	if got := player.Hand.Size(); got != wantHand {
		t.Fatalf("hand after cleanup = %d, want %d", got, wantHand)
	}
	if got, want := len(cleanupDiscardEvents(g)), cardsAvailable-wantHand; got != want {
		t.Fatalf("discarded during cleanup = %d, want %d", got, want)
	}
}
