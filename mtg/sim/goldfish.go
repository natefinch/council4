package sim

import (
	"github.com/natefinch/council4/mtg/agent"
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/rules"
)

// GoldfishAgentFactory builds the agent for a reproducible goldfish run.
type GoldfishAgentFactory func(seed uint64) rules.PlayerAgent

// GoldfishConfig describes one single-player, turn-limited simulation.
type GoldfishConfig struct {
	Player        game.PlayerConfig
	Seed          uint64
	MaxTurns      int
	NewAgent      GoldfishAgentFactory
	Programs      *cardprogram.Catalog
	DecisionLimit int
}

// RunGoldfishBatch uses cfg.Seed as the master seed, with the same per-index
// streams, failure capture and concurrency contract as Run. Reaching the
// requested observation window is a turn budget, not a rules draw.
func RunGoldfishBatch(cfg GoldfishConfig, games, workers int) SimulationResult {
	return runBatch(games, workers, cfg.Seed, func(seed uint64) rules.GameResult {
		one := cfg
		one.Seed = seed
		return RunGoldfish(one)
	})
}

// RunGoldfish plays one deck alone and returns its structured turn log and end
// state. The same config always reproduces the same run.
func RunGoldfish(cfg GoldfishConfig) rules.GameResult {
	if cfg.MaxTurns < 1 {
		panic("goldfish max turns must be positive")
	}
	engine := engineFor(cfg.Seed, cfg.Programs)
	engine.DecisionLimit = cfg.DecisionLimit
	g := engine.NewGoldfishGame(cfg.Player)
	playerAgent := rules.PlayerAgent(agent.Agent{Strategy: agent.GenericStrategy{}})
	if cfg.NewAgent != nil {
		playerAgent = cfg.NewAgent(cfg.Seed)
	}
	return *engine.RunGoldfish(g, playerAgent, cfg.MaxTurns)
}
