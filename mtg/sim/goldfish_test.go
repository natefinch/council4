package sim

import (
	"reflect"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/rules"
)

func TestRunGoldfishIsDeterministic(t *testing.T) {
	commander := &game.CardDef{CardFace: game.CardFace{
		Name:       "Goldfish Commander",
		Supertypes: []types.Super{types.Legendary},
		Types:      []types.Card{types.Creature},
	}}
	forest := &game.CardDef{CardFace: game.CardFace{
		Name:       "Forest",
		Supertypes: []types.Super{types.Basic},
		Types:      []types.Card{types.Land},
	}}
	deck := make([]*game.CardDef, 99)
	for index := range deck {
		deck[index] = forest
	}
	cfg := GoldfishConfig{
		Player:   game.PlayerConfig{Name: "Goldfish", Commander: commander, Deck: deck},
		Seed:     42,
		MaxTurns: 10,
	}
	first := RunGoldfish(cfg)
	second := RunGoldfish(cfg)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("same goldfish config produced different results")
	}
	if first.TurnCount != 10 || !first.TurnLimitReached {
		t.Fatalf("result = %d turns, limit=%v", first.TurnCount, first.TurnLimitReached)
	}

	cfg.MaxTurns = 2
	cfg.NewAgent = func(seed uint64) rules.PlayerAgent {
		if seed == GameSeed(cfg.Seed, 1) {
			return panicAgent{}
		}
		return agentForSeat()
	}
	batch := RunGoldfishBatch(cfg, 3, 2)
	if batch.FailureCount() != 1 || batch.Failures[0].Seed != GameSeed(cfg.Seed, 1) || batch.DrawCount() != 0 || batch.OutcomeCounts()[rules.TerminationTurnBudget] != 2 {
		t.Fatalf("goldfish batch: failures=%v outcomes=%v", batch.Failures, batch.OutcomeCounts())
	}
	cfg.Seed = batch.Seeds[2]
	cfg.NewAgent = func(uint64) rules.PlayerAgent { return agentForSeat() }
	if !reflect.DeepEqual(batch.Games[2], RunGoldfish(cfg)) {
		t.Fatal("goldfish seed did not reproduce the game after a failed slot")
	}
}
