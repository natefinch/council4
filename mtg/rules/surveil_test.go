package rules

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func TestSurveilPrivateChoicesAndReplay(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	p := g.Players[game.Player1]
	under := addCardToLibrary(g, game.Player1, vanillaCreature("Surveil beyond view", 2, 2))
	binSecond := addCardToLibrary(g, game.Player1, vanillaCreature("Surveil second arrival", 2, 2))
	keepSecond := addCardToLibrary(g, game.Player1, vanillaCreature("Surveil secret second", 2, 2))
	binFirst := addCardToLibrary(g, game.Player1, vanillaCreature("Surveil first arrival", 2, 2))
	keepFirst := addCardToLibrary(g, game.Player1, vanillaCreature("Surveil secret first", 2, 2))
	oldGraveyard := addCardToGraveyard(g, game.Player1, vanillaCreature("Already in graveyard", 2, 2))
	replay := g.Clone()
	original := p.Library.All()
	epoch := p.Library.ReorderVersion()
	answers := [][]int{{1, 3}, {1, 0}, {1, 0}}
	choiceCards := [][]id.ID{original[:4], {keepFirst, keepSecond}, {binSecond, binFirst}}
	kinds := []game.ChoiceKind{game.ChoiceSurveil, game.ChoiceOrder, game.ChoiceOrder}
	seen := 0
	var recorded [][]int
	agent := &controlScript{choice: func(obs PlayerObservation, request game.ChoiceRequest) []int {
		if seen >= len(answers) || obs.Player != game.Player1 || obs.DecisionMaker != game.Player1 ||
			!request.Private || request.Kind != kinds[seen] || request.Subject.Exists ||
			len(request.Options) != len(choiceCards[seen]) || request.MaxChoices != len(choiceCards[seen]) ||
			(seen == 0 && request.MinChoices != 0) {
			t.Fatalf("unexpected surveil choice %d: %+v", seen, request)
		}
		for i, want := range choiceCards[seen] {
			option := request.Options[i]
			card, _ := g.GetCardInstance(want)
			if option.Index != i || !option.Card.Exists || option.Card.Val.CardID != want ||
				option.Card.Val.Name != card.Def.Name || option.Label != card.Def.Name {
				t.Fatalf("chooser did not see the right library card: %+v", option)
			}
		}
		if !slices.Equal(p.Library.All(), original) || !slices.Equal(p.Graveyard.All(), []id.ID{oldGraveyard}) {
			t.Fatal("surveil changed zones before decisions were complete")
		}
		assertSurveilLibraryHidden(t, g)
		recorded = append(recorded, slices.Clone(answers[seen]))
		seen++
		return answers[seen-1]
	}}
	engine := NewEngine(nil)
	log := &TurnLog{}
	engine.surveilCards(g, [game.NumPlayers]PlayerAgent{agent}, log, game.Player1, 4)
	if seen != len(answers) || len(log.Choices) != 0 {
		t.Fatalf("surveil choices = %d private/%d public, want %d private only", seen, len(log.Choices), len(answers))
	}
	wantLibrary := []id.ID{keepSecond, keepFirst, under}
	wantGraveyard := []id.ID{binFirst, binSecond, oldGraveyard}
	if !slices.Equal(p.Library.All(), wantLibrary) || !slices.Equal(p.Graveyard.All(), wantGraveyard) ||
		p.Library.ReorderVersion() != epoch {
		t.Fatalf("surveil placements: library %v, graveyard %v", p.Library.All(), p.Graveyard.All())
	}
	for _, cardID := range []id.ID{keepFirst, keepSecond, under, binFirst, binSecond} {
		card, _ := g.GetCardInstance(cardID)
		before, _ := replay.GetCardInstance(cardID)
		want := before.ZoneVersion
		if cardID == binFirst || cardID == binSecond {
			want++
		}
		if card.ZoneVersion != want {
			t.Fatalf("card %v incarnation = %d, want %d", cardID, card.ZoneVersion, want)
		}
	}
	assertSurveilLibraryHidden(t, g)
	graveyard := NewObservation(g, game.Player2).Graveyard(game.Player1)
	if len(graveyard) != 3 || graveyard[0].CardInstanceID != binFirst || graveyard[1].CardInstanceID != binSecond {
		t.Fatal("opponent cannot see the actual public graveyard arrivals")
	}

	for _, entry := range log.Entries {
		if entry.Kind == TurnLogEntryChoice {
			t.Fatalf("chronological log exposed a private decision: %+v", entry.Choice)
		}
	}
	data, err := json.Marshal(GameResult{Turns: []TurnLog{*log}})
	if err != nil || strings.Contains(string(data), "Surveil secret") || strings.Contains(string(data), "Surveil beyond view") {
		t.Fatalf("serialized log leaked a private card or failed: %v", err)
	}

	var moved []id.ID
	var batch id.ID
	surveils := 0
	for _, event := range g.Events {
		switch {
		case event.Kind == game.EventCardRevealed || slices.Contains(wantLibrary, event.CardID):
			t.Fatalf("private library card exposed by event: %+v", event)
		case event.Kind == game.EventZoneChanged && event.FromZone == zone.Library:
			if event.ToZone != zone.Graveyard || event.SimultaneousID == 0 || surveils != 0 ||
				(batch != 0 && event.SimultaneousID != batch) {
				t.Fatalf("wrong move, batch or timing: %+v", event)
			}
			batch = event.SimultaneousID
			moved = append(moved, event.CardID)
		case event.Kind == game.EventSurveil:
			if event.Player != game.Player1 || event.Amount != 4 || event.CardID != 0 || event.PlayerEventOrdinalThisTurn != 1 {
				t.Fatalf("wrong public surveil event: %+v", event)
			}
			surveils++
		}
	}
	if !slices.Equal(moved, []id.ID{binSecond, binFirst}) || surveils != 1 {
		t.Fatalf("surveil events: moved %v, surveilled %d times", moved, surveils)
	}
	replayLog := &TurnLog{}
	engine.surveilCards(replay, [game.NumPlayers]PlayerAgent{&choiceOnlyAgent{choices: recorded}}, replayLog, game.Player1, 4)
	if !slices.Equal(replay.Players[game.Player1].Library.All(), wantLibrary) ||
		!slices.Equal(replay.Players[game.Player1].Graveyard.All(), wantGraveyard) ||
		!reflect.DeepEqual(log, replayLog) || !reflect.DeepEqual(g.Events, replay.Events) {
		t.Fatal("replaying private choice indices did not reproduce the cloned game")
	}
}

func assertSurveilLibraryHidden(t *testing.T, g *game.Game) {
	t.Helper()
	other := NewObservation(g, game.Player2)
	_, revealed := other.LibraryTopRevealed(game.Player1)
	_, lookable := other.LibraryTopLookable(game.Player1)
	if revealed || lookable || len(other.LibraryLookable(game.Player1)) != 0 || len(other.AnnouncedCards()) != 0 {
		t.Fatal("opponent observation can see the private surveil")
	}
}

func TestSurveilBatchReplacement(t *testing.T) {
	set := hiddenReplacementRegistry(t)
	for _, tc := range []struct {
		name                          string
		restInPeace, chooseProgenitus bool
	}{
		{name: "ShuffleAndOrderActualGraveyardArrivals", chooseProgenitus: true},
		{name: "ChoosePrivateShuffleOverExile", restInPeace: true, chooseProgenitus: true},
		{name: "ChoosePrivateExileOverShuffle", restInPeace: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngineWithPrograms(nil, set.registry.Programs())
			if tc.restInPeace {
				resolveHiddenReplacementPermanent(t, g, engine, game.Player2, set.restInPeace)
			}
			under := addCardToLibrary(g, game.Player1, vanillaCreature("Unseen", 2, 2))
			kept2 := addCardToLibrary(g, game.Player1, vanillaCreature("Retained second", 2, 2))
			second := addCardToLibrary(g, game.Player1, vanillaCreature("Selected second", 2, 2))
			kept1 := addCardToLibrary(g, game.Player1, vanillaCreature("Retained first", 2, 2))
			first := addCardToLibrary(g, game.Player1, vanillaCreature("Selected first", 2, 2))
			progenitus := addCardToLibrary(g, game.Player1, set.progenitus)
			p := g.Players[game.Player1]
			original, epoch := p.Library.All(), p.Library.ReorderVersion()
			var replacementRequests []game.ChoiceRequest
			var graveyardOrders int
			agent := &controlScript{choice: func(_ PlayerObservation, request game.ChoiceRequest) []int {
				if !slices.Equal(p.Library.All(), original) {
					t.Fatal("a replacement or placement mutated the library before all choices")
				}
				switch request.Kind {
				case game.ChoiceSurveil:
					return []int{0, 1, 3}
				case game.ChoiceReplacement:
					replacementRequests = append(replacementRequests, request)
					for _, option := range request.Options {
						if strings.Contains(option.Label, "Progenitus") == tc.chooseProgenitus {
							return []int{option.Index}
						}
					}
				case game.ChoiceOrder:
					if strings.Contains(request.Prompt, "graveyard") {
						graveyardOrders++
						if tc.restInPeace || len(request.Options) != 2 ||
							request.Options[0].Card.Val.CardID != second || request.Options[1].Card.Val.CardID != first {
							t.Fatal("non-arriving cards were offered in the graveyard order")
						}
						return []int{1, 0}
					}
					return []int{1, 0}
				}
				t.Fatalf("unexpected replacement/ordering prompt: %+v", request)
				return nil
			}}
			log := &TurnLog{}
			start := len(g.Events)
			agents := [game.NumPlayers]PlayerAgent{agent}
			engine.setReplacementChoiceContext(g, agents, log)
			engine.surveilCards(g, agents, log, game.Player1, 5)
			g.ClearChoiceContext()
			got := p.Library.All()
			if len(got) < 3 || !slices.Equal(got[:2], []id.ID{kept2, kept1}) || !slices.Contains(got, under) {
				t.Fatalf("replacement disturbed retained top order: %v", got)
			}
			if tc.restInPeace {
				if len(replacementRequests) != 1 || !replacementRequests[0].Private ||
					replacementRequests[0].Player != game.Player1 || len(replacementRequests[0].Options) != 2 ||
					!slices.ContainsFunc(replacementRequests[0].Options, func(option game.ChoiceOption) bool {
						return strings.Contains(option.Label, "Progenitus")
					}) || len(log.Choices) != 0 || len(g.ReplacementDecisions) != 0 {
					t.Fatalf("replacement decision was not exclusive to the owner: %+v", replacementRequests)
				}
				if graveyardOrders != 0 || !p.Exile.Contains(first) || !p.Exile.Contains(second) || p.Graveyard.Size() != 0 {
					t.Fatal("the regular cards did not follow the exile replacement")
				}
			} else if graveyardOrders != 1 || !slices.Equal(p.Graveyard.All(), []id.ID{first, second}) {
				t.Fatal("the two actual graveyard arrivals were not ordered")
			}
			if p.Library.Contains(progenitus) != tc.chooseProgenitus || p.Exile.Contains(progenitus) == tc.chooseProgenitus {
				t.Fatal("Progenitus did not follow the applicable replacement")
			}
			var batch id.ID
			var actualMoves, reveals int
			for _, event := range g.Events[start:] {
				switch {
				case event.Kind == game.EventCardRevealed:
					reveals++
					if event.CardID != progenitus {
						t.Fatal("replacement revealed a card other than Progenitus")
					}
				case event.Kind == game.EventZoneChanged && event.FromZone == zone.Library:
					if event.SimultaneousID == 0 || (batch != 0 && event.SimultaneousID != batch) ||
						(p.Graveyard.Contains(event.CardID) != (event.ToZone == zone.Graveyard)) ||
						(p.Exile.Contains(event.CardID) != (event.ToZone == zone.Exile)) {
						t.Fatalf("event did not describe a real simultaneous destination: %+v", event)
					}
					batch = event.SimultaneousID
					actualMoves++
				}
			}
			if tc.chooseProgenitus {
				if reveals != 1 || p.Library.ReorderVersion() != epoch+1 || actualMoves != 2 {
					t.Fatal("shuffle replacement did not reveal/shuffle once and publish only two actual moves")
				}
			} else if reveals != 0 || p.Library.ReorderVersion() != epoch || actualMoves != 3 {
				t.Fatal("exile replacement did not publish exactly three actual moves and no reveal/shuffle")
			}
		})
	}
}

// CR 701.24f,g: two distinct shuffle replacements still count as two
// shuffles, with the retained cards in their chosen positions at the end.
func TestSurveilTwoShuffleReplacementsPreserveRetainedTop(t *testing.T) {
	set := hiddenReplacementRegistry(t)
	colossus := set.registry.Lookup("Darksteel Colossus")
	if colossus == nil {
		t.Fatal("registered Darksteel Colossus missing")
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	p := g.Players[game.Player1]
	under := addCardToLibrary(g, game.Player1, vanillaCreature("Unseen", 2, 2))
	darksteel := addCardToLibrary(g, game.Player1, colossus)
	kept2 := addCardToLibrary(g, game.Player1, vanillaCreature("Keep second", 2, 2))
	progenitus := addCardToLibrary(g, game.Player1, set.progenitus)
	kept1 := addCardToLibrary(g, game.Player1, vanillaCreature("Keep first", 2, 2))
	epoch := p.Library.ReorderVersion()
	reversed := g.Clone()
	reorderLibraryTop(reversed.Players[game.Player1], []id.ID{kept1, darksteel, kept2, progenitus})
	engine := NewEngineWithPrograms(nil, set.registry.Programs())
	for _, state := range []*game.Game{g, reversed} {
		agents := [game.NumPlayers]PlayerAgent{&choiceOnlyAgent{choices: [][]int{{1, 3}, {1, 0}}}}
		engine.surveilCards(state, agents, &TurnLog{}, game.Player1, 4)
	}
	if !reflect.DeepEqual(g.Events, reversed.Events) {
		t.Fatal("the two replacement reveals exposed the hidden library order")
	}
	got := p.Library.All()
	if len(got) != 5 || !slices.Equal(got[:2], []id.ID{kept2, kept1}) ||
		!slices.Contains(got, under) || !slices.Contains(got, darksteel) || !slices.Contains(got, progenitus) ||
		p.Graveyard.Size() != 0 {
		t.Fatalf("replacement shuffles misplaced the looked-at cards: %v", got)
	}
	if p.Library.ReorderVersion() != epoch+2 || countEventsOfKind(g.Events, game.EventCardRevealed) != 2 ||
		countEventsOfKind(g.Events, game.EventZoneChanged) != 0 {
		t.Fatalf("two self-replacements: shuffle count = %d, want two reveals and shuffles, no moves",
			p.Library.ReorderVersion()-epoch)
	}
}

func TestSurveilChoiceBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name      string
		size, n   int
		answers   [][]int
		wantMoves int
		wantFails int
	}{
		{name: "Zero", size: 2},
		{name: "Empty", n: 3},
		{name: "ShortSingle", size: 1, n: 3, answers: [][]int{{1}}, wantMoves: 1},
		{name: "OneOfTwo", size: 2, n: 2, answers: [][]int{{0}}, wantMoves: 1},
		{name: "ShortMultipleInvalidAnswers", size: 2, n: 3, answers: [][]int{{2}, {0, 0}}, wantFails: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			p := g.Players[game.Player1]
			for range tc.size {
				addCardToLibrary(g, game.Player1, vanillaCreature("Library card", 2, 2))
			}
			original := p.Library.All()
			log := &TurnLog{}
			agent := &choiceOnlyAgent{choices: tc.answers}
			NewEngine(nil).surveilCards(g, [game.NumPlayers]PlayerAgent{agent}, log, game.Player1, tc.n)
			if agent.next != len(tc.answers) || g.Execution.ChoiceFallbacks != tc.wantFails ||
				g.Execution.InvalidChoices != tc.wantFails || !slices.Equal(p.Library.All(), original[tc.wantMoves:]) ||
				!slices.Equal(p.Graveyard.All(), original[:tc.wantMoves]) {
				t.Fatalf("unexpected short/empty/fallback outcome: choices %+v, diagnostics %+v", log.Choices, g.Execution)
			}
			wantEvents := 0
			if tc.n > 0 {
				wantEvents = 1
			}
			if countEventsOfKind(g.Events, game.EventSurveil) != wantEvents {
				t.Fatalf("surveil %d with %d cards emitted the wrong number of events", tc.n, tc.size)
			}
		})
	}
}

func TestSurveilTriggersSeeWholeGraveyardBatch(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := vanillaCreature("Graveyard batch watcher", 2, 2)
	def.TriggeredAbilities = []game.TriggeredAbility{{
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhenever,
			Pattern: game.TriggerPattern{
				Event: game.EventZoneChanged, Player: game.TriggerPlayerYou,
				MatchFromZone: true, FromZone: zone.Library, MatchToZone: true, ToZone: zone.Graveyard,
			},
			InterveningCondition: opt.Val(game.Condition{Aggregates: []game.AggregateComparison{
				{Aggregate: game.AggregateControllerGraveyardCardCount, Op: compare.GreaterOrEqual, Value: 2},
			}}),
		},
		Content: game.Mode{Sequence: []game.Instruction{
			{Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
		}}.Ability(),
	}}
	addCombatPermanent(g, game.Player1, def)
	for range 2 {
		addCardToLibrary(g, game.Player1, vanillaCreature("Arriving card", 2, 2))
	}
	agents := [game.NumPlayers]PlayerAgent{&choiceOnlyAgent{choices: [][]int{{0, 1}, {0, 1}}}}
	engine.surveilCards(g, agents, &TurnLog{}, game.Player1, 2)
	engine.putTriggeredAbilitiesOnStack(g)
	if g.Stack.Size() != 2 {
		t.Fatalf("per-card triggers seeing both cards in the graveyard = %d, want 2", g.Stack.Size())
	}
}
