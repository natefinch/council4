package rules

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: registered Mephitic Vapors and Rest in Peace (Oracle;
// Vapors printing 20770a2a-0138-430b-a45d-96bd2e3e5b6b). Official CR
// effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 400.2, 401.2, 404.3, 406.3, 614.6, 616.1, 701.25a. Showing the cards
// that actually arrive does not show where they were in the hidden library.
func TestSurveilPublicArrivalsIndependentOfLibraryOrder(t *testing.T) {
	set := hiddenReplacementRegistry(t)
	for _, redirect := range []string{"Rest in Peace", "Dauthi Voidwalker", ""} {
		name := redirect
		if name == "" {
			name = "DefaultGraveyardOrder"
		}
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngineWithPrograms(nil, set.registry.Programs())
			destination := zone.Graveyard
			if redirect != "" {
				resolveHiddenReplacementPermanent(t, g, engine, game.Player2, set.registry.Lookup(redirect))
				destination = zone.Exile
			}
			a := addCardToLibrary(g, game.Player1, vanillaCreature("Surveil A", 2, 2))
			b := addCardToLibrary(g, game.Player1, vanillaCreature("Surveil B", 2, 2))
			addImplementationSpellToStack(g, game.Player1, set.registry.Lookup("Mephitic Vapors"), nil)
			reversed := g.Clone()
			reorderLibraryTop(reversed.Players[game.Player1], []id.ID{a, b})
			type trace struct {
				moves   []game.Event
				cardIDs []id.ID
			}
			run := func(state *game.Game) (out trace) {
				agent := &choiceOnlyAgent{choices: [][]int{{0, 1}}}
				log := &TurnLog{}
				engine.resolveTopOfStackWithChoices(state, [game.NumPlayers]PlayerAgent{agent}, log)
				for _, event := range state.Events {
					if event.Kind == game.EventZoneChanged && event.FromZone == zone.Library {
						if event.ToZone != destination || event.SimultaneousID == 0 {
							t.Fatalf("unexpected surveil arrival: %+v", event)
						}
						out.moves = append(out.moves, event)
					}
				}
				if len(out.moves) != 2 || out.moves[0].SimultaneousID != out.moves[1].SimultaneousID {
					t.Fatalf("want two simultaneous public arrivals, got %+v", out.moves)
				}
				obs := NewObservation(state, game.Player2)
				views := obs.Exile(game.Player1)
				if destination == zone.Graveyard {
					views = obs.Graveyard(game.Player1)
				}
				for _, view := range views {
					if view.Name != "Mephitic Vapors" {
						out.cardIDs = append(out.cardIDs, view.CardInstanceID)
					}
				}
				if len(out.cardIDs) != 2 || !slices.Contains(out.cardIDs, a) || !slices.Contains(out.cardIDs, b) {
					t.Fatalf("wrong opponent view of actual arrivals: %v", out.cardIDs)
				}
				if len(log.Choices) != 0 {
					t.Fatalf("placement exposed private choices: %+v", log.Choices)
				}
				return out
			}
			got, swapped := run(g), run(reversed)
			if !reflect.DeepEqual(got, swapped) {
				t.Errorf("only the hidden library order changed, but public arrivals changed: %v vs %v", got.cardIDs, swapped.cardIDs)
			}
		})
	}
}

func TestSurveilReplacementDecisionsAreSeatOnly(t *testing.T) {
	set := hiddenReplacementRegistry(t)
	engine := NewEngineWithPrograms(nil, set.registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	resolveHiddenReplacementPermanent(t, g, engine, game.Player2, set.restInPeace)
	progenitus := addCardToLibrary(g, game.Player1, set.progenitus)
	colossus := addCardToLibrary(g, game.Player1, set.registry.Lookup("Darksteel Colossus"))
	addImplementationSpellToStack(g, game.Player1, set.registry.Lookup("Mephitic Vapors"), nil)
	reversed := g.Clone()
	reorderLibraryTop(reversed.Players[game.Player1], []id.ID{progenitus, colossus})
	run := func(state *game.Game) {
		t.Helper()
		replay := state.Clone()
		var answers [][]int
		var replacements int
		agent := &controlScript{choice: func(obs PlayerObservation, req game.ChoiceRequest) []int {
			var answer []int
			switch req.Kind {
			case game.ChoiceSurveil:
				answer = []int{0, 1}
			case game.ChoiceReplacement:
				replacements++
				want := "exile it instead"
				if slices.ContainsFunc(req.Options, func(opt game.ChoiceOption) bool { return strings.Contains(opt.Label, "Progenitus") }) {
					want = "Progenitus"
				}
				for _, option := range req.Options {
					if strings.Contains(option.Label, want) {
						answer = []int{option.Index}
						break
					}
				}
			}
			if len(answer) == 0 || !req.Private || obs.DecisionMaker != game.Player1 {
				t.Fatalf("unexpected private replacement/partition request: %+v", req)
			}
			answers = append(answers, answer)
			return answer
		}}
		log := &TurnLog{}
		engine.resolveTopOfStackWithChoices(state, [game.NumPlayers]PlayerAgent{agent}, log)
		p := state.Players[game.Player1]
		if replacements != 2 || !p.Library.Contains(progenitus) || !p.Exile.Contains(colossus) {
			t.Fatal("owner did not get both real replacement choices and their distinct outcomes")
		}
		if len(log.Choices) != 0 || len(state.ReplacementDecisions) != 0 ||
			slices.ContainsFunc(log.Entries, func(entry TurnLogEntry) bool { return entry.Kind == TurnLogEntryChoice }) {
			t.Errorf("public trace includes a private replacement decision: %+v / %+v", log.Choices, state.ReplacementDecisions)
		}
		replayedLog := &TurnLog{}
		policy := &choiceOnlyAgent{choices: answers}
		engine.resolveTopOfStackWithChoices(replay, [game.NumPlayers]PlayerAgent{policy}, replayedLog)
		if policy.next != len(answers) || !reflect.DeepEqual(state.Events, replay.Events) ||
			!reflect.DeepEqual(log, replayedLog) ||
			!slices.Equal(p.Library.All(), replay.Players[game.Player1].Library.All()) ||
			!slices.Equal(p.Exile.All(), replay.Players[game.Player1].Exile.All()) {
			t.Fatal("replaying private choice indices did not reproduce the play")
		}
	}
	run(g)
	run(reversed)
}

func TestSurveilCommanderReplacementDecisionIsPrivate(t *testing.T) {
	set := hiddenReplacementRegistry(t)
	engine := NewEngineWithPrograms(nil, set.registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	p := g.Players[game.Player1]
	commander := addCardToLibrary(g, game.Player1, set.progenitus)
	g.CommanderIDs[commander] = true
	other := addCardToLibrary(g, game.Player1, vanillaCreature("Other surveilled card", 2, 2))
	addImplementationSpellToStack(g, game.Player1, set.registry.Lookup("Mephitic Vapors"), nil)
	called := 0
	agent := &controlScript{choice: func(obs PlayerObservation, req game.ChoiceRequest) []int {
		switch req.Kind {
		case game.ChoiceSurveil:
			return []int{0, 1}
		case game.ChoiceMay:
			if !req.Private || obs.DecisionMaker != game.Player1 || !req.Subject.Exists ||
				req.Subject.Val.CardID != commander {
				t.Fatalf("unexpected commander request: %+v", req)
			}
			called++
			return []int{0} // Leave the commander in the library rather than use CR 903.9b.
		default:
			t.Fatalf("unexpected choice: %+v", req)
			return nil
		}
	}}
	log := &TurnLog{}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{agent}, log)
	if called != 1 || len(log.Choices) != 0 || !p.Library.Contains(commander) ||
		p.CommandZone.Contains(commander) || !p.Graveyard.Contains(other) {
		t.Fatal("surveil did not honor the private commander replacement decision")
	}
}
