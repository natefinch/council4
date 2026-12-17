package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"slices"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules"
	"github.com/natefinch/council4/mtg/sim"
)

type deckComparison struct {
	Original      []string         `json:"original"`
	Candidate     string           `json:"candidate"`
	Tested        int              `json:"tested"`
	Agent         string           `json:"agent"`
	Seed          uint64           `json:"seed"`
	GamesPerSeat  int              `json:"gamesPerSeat"`
	GoldfishTurns int              `json:"goldfishTurns,omitempty"`
	TurnLimit     int              `json:"turnLimit,omitempty"`
	Rotations     []pairedRotation `json:"rotations"`
	Paired        int              `json:"paired"`
	Gains         int              `json:"gainedWins"`
	Losses        int              `json:"lostWins"`
	WinDelta      *float64         `json:"winDelta,omitempty"`
	Interval      *[2]float64      `json:"interval95,omitempty"`
}

type pairedRotation struct {
	Seat         int          `json:"seat"`
	Seed         uint64       `json:"seed"`
	Original     trialSummary `json:"original"`
	Candidate    trialSummary `json:"candidate"`
	ExampleIndex *int         `json:"firstChangedWinIndex,omitempty"`
}

type trialSummary struct {
	Completed   int                       `json:"completed"`
	Wins        int                       `json:"wins"`
	Outcomes    map[rules.Termination]int `json:"outcomes"`
	Failures    []failureJSON             `json:"failures,omitempty"`
	Decisions   game.ExecutionDiagnostics `json:"decisions"`
	Limitations []rules.Limitation        `json:"limitations,omitempty"`
	Windows     []goldfishWindow          `json:"windows,omitempty"`
}

type goldfishWindow struct {
	Seed             uint64   `json:"seed"`
	ManaSpent        int      `json:"manaSpent"`
	LandsPlayed      int      `json:"landsPlayed"`
	FirstSpell       int      `json:"firstSpellTurn,omitempty"`
	FirstCommandCast int      `json:"firstCommandZoneCastTurn,omitempty"`
	InHand           []string `json:"inHand,omitempty"`
}

func summarizeTrial(r sim.SimulationResult, seat game.PlayerID, turns int) trialSummary {
	t := trialSummary{Completed: r.CompletedCount(), Wins: r.WinCounts()[seat], Outcomes: r.OutcomeCounts()}
	for _, f := range r.Failures {
		t.Failures = append(t.Failures, failureJSON{Index: f.Index, Seed: f.Seed, Reason: f.Reason})
	}
	for i, g := range r.Games {
		t.Decisions.Decisions += g.Execution.Decisions
		t.Decisions.InvalidActions += g.Execution.InvalidActions
		t.Decisions.InvalidChoices += g.Execution.InvalidChoices
		t.Decisions.ActionFallbacks += g.Execution.ActionFallbacks
		t.Decisions.ChoiceFallbacks += g.Execution.ChoiceFallbacks
		t.Decisions.SearchBudgetStops += g.Execution.SearchBudgetStops
		for _, lim := range g.Limitations {
			if !slices.Contains(t.Limitations, lim) {
				t.Limitations = append(t.Limitations, lim)
			}
		}
		if turns == 0 || g.Outcome() != rules.TerminationTurnBudget || g.TurnCount != turns {
			continue
		}
		window := goldfishWindow{Seed: r.Seeds[i]}
		for _, turn := range g.Turns {
			window.ManaSpent += turn.ManaSpent
			window.LandsPlayed += turn.LandsPlayed
			for _, entry := range turn.Actions {
				if cast, ok := entry.Action.CastSpellPayload(); ok {
					if window.FirstSpell == 0 {
						window.FirstSpell = turn.TurnNumber
					}
					if window.FirstCommandCast == 0 && cast.SourceZone == zone.Command {
						window.FirstCommandCast = turn.TurnNumber
					}
				}
			}
		}
		for _, id := range g.EndState.Players[seat].Hand {
			window.InHand = append(window.InHand, g.Cards[id].Name)
		}
		t.Windows = append(t.Windows, window)
	}
	return t
}

func (c *deckComparison) record(seat game.PlayerID, original, candidate sim.SimulationResult) {
	row := pairedRotation{Seat: int(seat) + 1, Seed: original.MasterSeed,
		Original: summarizeTrial(original, seat, c.GoldfishTurns), Candidate: summarizeTrial(candidate, seat, c.GoldfishTurns)}
	if c.GoldfishTurns > 0 {
		for i, g := range original.Games {
			if g.Outcome() == rules.TerminationTurnBudget && candidate.Games[i].Outcome() == rules.TerminationTurnBudget &&
				g.TurnCount == c.GoldfishTurns && candidate.Games[i].TurnCount == c.GoldfishTurns {
				c.Paired++
			}
		}
	} else {
		for i, g := range original.Games {
			if !original.Completed(i) || !candidate.Completed(i) {
				continue
			}
			c.Paired++
			other := candidate.Games[i]
			a, b := g.HasWinner && g.Winner == seat, other.HasWinner && other.Winner == seat
			if a == b {
				continue
			}
			if row.ExampleIndex == nil {
				row.ExampleIndex = &i
			}
			if b {
				c.Gains++
			} else {
				c.Losses++
			}
		}
	}
	c.Rotations = append(c.Rotations, row)
}

// The paired change is -1, 0 or 1. Hoeffding's bound remains conservative
// with few discordant pairs, unlike a zero-variance normal approximation.
func (c *deckComparison) estimate() {
	if c.GoldfishTurns != 0 || c.Paired == 0 {
		return
	}
	delta := float64(c.Gains-c.Losses) / float64(c.Paired)
	c.WinDelta = &delta
	if c.Paired == c.GamesPerSeat*game.NumPlayers {
		radius := math.Sqrt(2 * math.Log(40) / float64(c.Paired))
		c.Interval = &[2]float64{max(-1, delta-radius), min(1, delta+radius)}
	}
}

// Rotate the decks together, not just the agent. Rebuild the deck-aware
// policy for each configuration and pair both sides on the same seed stream.
func compareDecks(w io.Writer, paths []string, candidate string, workers int, out string, registry *cards.Registry, c deckComparison) error {
	if c.GamesPerSeat < 1 {
		return fmt.Errorf("-games must be at least 1 for a comparison, got %d", c.GamesPerSeat)
	}
	c.Original, c.Candidate, c.Agent = deckNames(paths), deckName(candidate), profileName(c.Agent)
	if c.GoldfishTurns > 0 {
		if len(paths) != 1 || c.Tested != 1 {
			return fmt.Errorf("goldfish comparison needs one -deck and -tested 1")
		}
		// Use the same Commander legality and program checks as multiplayer.
		paths = slices.Repeat(paths, game.NumPlayers)
	}
	before, err := loadConfigs(paths, c.Tested, registry)
	if err != nil {
		return fmt.Errorf("original: %w", err)
	}
	updated := slices.Clone(paths)
	updated[c.Tested-1] = candidate
	after, err := loadConfigs(updated, c.Tested, registry)
	if err != nil {
		return fmt.Errorf("candidate: %w", err)
	}
	programs := registry.Programs()
	for rotation := range game.NumPlayers {
		seat := game.PlayerID((c.Tested - 1 + rotation) % game.NumPlayers)
		master := sim.GameSeed(c.Seed, rotation)
		var trials [2]sim.SimulationResult
		for side, configs := range [2][game.NumPlayers]game.PlayerConfig{before, after} {
			var seated [game.NumPlayers]game.PlayerConfig
			for i, config := range configs {
				seated[(i+rotation)%game.NumPlayers] = config
			}
			if c.GoldfishTurns > 0 {
				build, err := seatAgentFor(c.Agent, seated)
				if err != nil {
					return err
				}
				trials[side] = sim.RunGoldfishBatch(sim.GoldfishConfig{Player: seated[0], Seed: master, MaxTurns: c.GoldfishTurns, Programs: &programs,
					NewAgent: func(s uint64) rules.PlayerAgent { return build(s, game.Player1) }}, c.GamesPerSeat, workers)
			} else {
				build, err := agentFactory(c.Agent, seated)
				if err != nil {
					return err
				}
				trials[side] = sim.Run(sim.Config{Configs: seated, Games: c.GamesPerSeat, Seed: master,
					Workers: workers, NewAgents: build, Programs: &programs, TurnLimit: c.TurnLimit})
			}
		}
		c.record(seat, trials[0], trials[1])
		if c.GoldfishTurns > 0 {
			break
		}
	}
	c.estimate()
	return c.write(w, out)
}

func (c deckComparison) write(w io.Writer, out string) error {
	fmt.Fprintf(w, "Paired comparison: %s vs %s, agent %s, seed %d\n", c.Original[c.Tested-1], c.Candidate, c.Agent, c.Seed)
	if c.TurnLimit > 0 {
		fmt.Fprintf(w, "Table turn budget: %d (stops do not count as draws)\n", c.TurnLimit)
	}
	for _, r := range c.Rotations {
		fmt.Fprintf(w, "Seat %d, rotation seed %d: original %v; candidate %v\n", r.Seat, r.Seed, r.Original.Outcomes, r.Candidate.Outcomes)
		for i, t := range []trialSummary{r.Original, r.Candidate} {
			label := [2]string{"original", "candidate"}[i]
			fmt.Fprintf(w, "  %s: %d wins, %d completed; decisions %+v\n", label, t.Wins, t.Completed, t.Decisions)
			for _, f := range t.Failures {
				fmt.Fprintf(w, "  %s failed game %d seed %d: %s\n", label, f.Index, f.Seed, f.Reason)
			}
			for _, lim := range t.Limitations {
				fmt.Fprintf(w, "  %s limitation: %s\n", label, lim.ID)
			}
			for _, g := range t.Windows {
				fmt.Fprintf(w, "  %s seed %d: lands %d, mana spent %d, first spell %d, first command-zone cast %d (0 = none), ending hand %v\n", label, g.Seed, g.LandsPlayed, g.ManaSpent, g.FirstSpell, g.FirstCommandCast, g.InHand)
			}
		}
		if r.ExampleIndex != nil {
			fmt.Fprintf(w, "  Changed win example: game index %d (seed %d)\n", *r.ExampleIndex, sim.GameSeed(r.Seed, *r.ExampleIndex))
		}
	}
	if c.GoldfishTurns > 0 {
		fmt.Fprintf(w, "Paired %d-turn observation windows: %d/%d (not multiplayer outcomes)\n", c.GoldfishTurns, c.Paired, c.GamesPerSeat)
	} else {
		fmt.Fprintf(w, "Completed pairs: %d/%d. Gained wins: %d, lost wins: %d.\n", c.Paired, c.GamesPerSeat*game.NumPlayers, c.Gains, c.Losses)
		if c.WinDelta != nil {
			fmt.Fprintf(w, "Candidate win-rate change on completed pairs: %+.2f percentage points.\n", *c.WinDelta*100)
		}
		if c.Interval != nil {
			fmt.Fprintf(w, "Conservative 95%% paired interval: [%+.2f, %+.2f] points.\n", 100*c.Interval[0], 100*c.Interval[1])
		} else {
			fmt.Fprintln(w, "Incomplete pairs: no population estimate.")
		}
		fmt.Fprintln(w, "Policy-specific evidence only; no swap recommendation.")
	}
	if out == "" {
		return nil
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("encode comparison: %w", err)
	}
	return os.WriteFile(out, data, 0o600)
}
