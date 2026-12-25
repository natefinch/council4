package rules

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle, Glimpse the Unthinkable (552f0163-a19d-4671-888f-044fc0354875):
// "Target player mills ten cards." Scryfall printing c54a2256-673d-4d93-9e1d-7790bf254881
// has no rulings. Progenitus (e77fbc87-d78e-4602-baa0-da9b0d464dfb) and Darksteel
// Colossus (70197723-c61b-4600-b61d-41380c8f3067) replace a graveyard move
// with reveal and shuffle; Rest in Peace (d108c2b1-236e-4b8d-8445-d9749ccc4fea)
// and Leyline of the Void (aeaa3aff-608d-4723-bb7c-8daedebe9f36) instead exile
// the affected cards. Their Scryfall rulings add no mill-specific exception.
// Official CR effective 2026-11-06, linked at https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 400.2, 401.2, 404.3, 406.3, 614.6, 616.1, 701.17a-c: the top cards are
// fixed by the mill; the owner chooses replacements and can order cards
// actually arriving in their graveyard. Public arrivals don't show prior positions.
func TestGlimpseMillPublicTraceIgnoresLibraryOrder(t *testing.T) {
	set := hiddenReplacementRegistry(t)
	engine := NewEngineWithPrograms(nil, set.registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	resolveHiddenReplacementPermanent(t, g, engine, game.Player1, set.restInPeace)
	resolveHiddenReplacementPermanent(t, g, engine, game.Player1, set.leyline)
	progenitus := addCardToLibrary(g, game.Player2, set.progenitus)
	colossus := addCardToLibrary(g, game.Player2, set.registry.Lookup("Darksteel Colossus"))
	addImplementationSpellToStack(g, game.Player1, set.glimpse, []game.Target{game.PlayerTarget(game.Player2)})
	reversed := g.Clone()
	reorderLibraryTop(reversed.Players[game.Player2], []id.ID{progenitus, colossus})
	type trace struct {
		events       []game.Event
		log          *TurnLog
		replacements []game.ReplacementDecision
		exile        []CardView
	}
	run := func(state *game.Game) (out trace) {
		t.Helper()
		seen := map[string]bool{}
		agent := &controlScript{choice: func(obs PlayerObservation, req game.ChoiceRequest) []int {
			if req.Kind != game.ChoiceReplacement || !req.Private || req.Player != game.Player2 ||
				obs.DecisionMaker != game.Player2 || len(req.Options) != 3 {
				t.Fatalf("unexpected replacement choice: %+v", req)
			}
			return glimpseReplacementSelection(t, req, seen)
		}}
		out.log = &TurnLog{}
		engine.resolveTopOfStackWithChoices(state, [game.NumPlayers]PlayerAgent{game.Player2: agent}, out.log)
		if !seen["Progenitus"] || !seen["Darksteel Colossus"] || state.Execution.InvalidChoices != 0 {
			t.Fatalf("affected seat did not make both choices: %v", seen)
		}
		out.events, out.replacements = state.Events, state.ReplacementDecisions
		out.exile = NewObservation(state, game.Player3).Exile(game.Player2)
		var moves []game.Event
		for _, event := range out.events {
			if event.FromZone != zone.Library {
				continue
			}
			if event.Kind != game.EventZoneChanged || event.ToZone != zone.Exile {
				t.Fatalf("unexpected library event: %+v", event)
			}
			moves = append(moves, event)
		}
		if len(moves) != 2 || moves[0].SimultaneousID == 0 || moves[0].SimultaneousID != moves[1].SimultaneousID ||
			!slices.Contains([]id.ID{moves[0].CardID, moves[1].CardID}, progenitus) ||
			!slices.Contains([]id.ID{moves[0].CardID, moves[1].CardID}, colossus) {
			t.Fatalf("want both simultaneous arrivals, got %+v", moves)
		}
		if len(out.exile) != 2 || out.exile[0].CardInstanceID == out.exile[1].CardInstanceID ||
			!slices.ContainsFunc(out.exile, func(v CardView) bool { return v.CardInstanceID == progenitus && v.Name == "Progenitus" }) ||
			!slices.ContainsFunc(out.exile, func(v CardView) bool { return v.CardInstanceID == colossus && v.Name == "Darksteel Colossus" }) ||
			state.Players[game.Player2].Library.Size() != 0 || state.Players[game.Player2].Graveyard.Size() != 0 {
			t.Fatalf("wrong actual public arrivals: %+v", out.exile)
		}
		return out
	}
	a, b := run(g), run(reversed)
	if !reflect.DeepEqual(a.events, b.events) {
		t.Error("public event trace changed under hidden permutation")
	}
	if !reflect.DeepEqual(a.exile, b.exile) {
		t.Error("opponent's exile view changed under hidden permutation")
	}
	if !reflect.DeepEqual(a.log, b.log) || !reflect.DeepEqual(a.replacements, b.replacements) {
		t.Error("public choice trace changed under hidden permutation")
	}
	if len(a.log.Choices) != 0 || len(a.replacements) != 0 {
		t.Error("private replacement choices appeared in the public trace")
	}
}

func glimpseReplacementSelection(t *testing.T, req game.ChoiceRequest, seen map[string]bool) []int {
	t.Helper()
	for _, pair := range []struct{ card, replacement string }{
		{"Progenitus", "card or token"},
		{"Darksteel Colossus", "opponent's graveyard"},
	} {
		if !slices.ContainsFunc(req.Options, func(opt game.ChoiceOption) bool { return strings.Contains(opt.Label, pair.card) }) {
			continue
		}
		for _, opt := range req.Options {
			if strings.Contains(opt.Label, pair.replacement) && !seen[pair.card] {
				seen[pair.card] = true
				return []int{opt.Index}
			}
		}
	}
	t.Fatalf("could not choose the intended replacement: %+v", req)
	return nil
}

func TestMillBatchOrdersOnlyGraveyardArrivals(t *testing.T) {
	set := hiddenReplacementRegistry(t)
	engine := NewEngineWithPrograms(nil, set.registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	graveyardRedirectPermanent(g, game.Player1, game.TriggerControllerAny, false, types.Artifact)
	below := addCardToLibrary(g, game.Player2, vanillaCreature("Below the mill", 1, 1))
	a := addCardToLibrary(g, game.Player2, vanillaCreature("First in graveyard", 1, 1))
	b := addCardToLibrary(g, game.Player2, vanillaCreature("Second in graveyard", 1, 1))
	exiled := addCardToLibrary(g, game.Player2, set.registry.Lookup("Ornithopter"))
	shuffled := addCardToLibrary(g, game.Player2, set.progenitus)
	reversed := g.Clone()
	reorderLibraryTop(reversed.Players[game.Player2], []id.ID{a, b, exiled, shuffled})
	run := func(state *game.Game) []game.Event {
		t.Helper()
		player := state.Players[game.Player2]
		epoch := player.Library.ReorderVersion()
		var orders int
		agent := &controlScript{choice: func(obs PlayerObservation, req game.ChoiceRequest) []int {
			orders++
			if req.Kind != game.ChoiceOrder || !req.Private || req.Player != game.Player2 ||
				obs.DecisionMaker != game.Player2 || len(req.Options) != 2 ||
				req.Options[0].Card.Val.CardID != a || req.Options[1].Card.Val.CardID != b {
				t.Fatalf("want only actual graveyard arrivals, independent of library position: %+v", req)
			}
			return []int{0, 1} // The first choice, not the default, puts a on top.
		}}
		obj := &game.StackObject{Controller: game.Player1, Targets: []game.Target{game.PlayerTarget(game.Player2)}}
		log := &TurnLog{}
		agents := [game.NumPlayers]PlayerAgent{game.Player2: agent}
		engine.setReplacementChoiceContext(state, agents, log)
		defer state.ClearChoiceContext()
		engine.resolveInstructionWithChoices(state, obj, &game.Instruction{
			Primitive:     game.MoveTopOfLibrary{Player: game.TargetPlayerReference(0), Amount: game.Fixed(4), Destination: zone.Graveyard},
			PublishResult: "mill",
		}, agents, log)
		if orders != 1 || len(log.Choices) != 0 || !slices.Equal(player.Graveyard.All(), []id.ID{a, b}) {
			t.Fatalf("seat's graveyard order did not stay private or was not applied: %v", player.Graveyard.All())
		}
		if !slices.Equal(player.Exile.All(), []id.ID{exiled}) || player.Library.Size() != 2 ||
			!player.Library.Contains(below) || !player.Library.Contains(shuffled) || player.Library.ReorderVersion() != epoch+1 {
			t.Fatal("shuffle changed the fixed set of cards being milled, or redirect was lost")
		}
		var revealed []id.ID
		for _, event := range state.Events {
			if event.Kind == game.EventCardRevealed {
				revealed = append(revealed, event.CardID)
			}
		}
		if !slices.Equal(revealed, []id.ID{shuffled}) {
			t.Fatalf("wrong replacement reveals: %v", revealed)
		}
		var published []id.ID
		for _, card := range obj.ResolutionResultObjects["mill"] {
			published = append(published, card.CardID)
		}
		slices.Sort(published)
		if !slices.Equal(published, []id.ID{a, b, exiled}) || obj.ResolutionResults["mill"].Amount != 3 {
			t.Fatalf("mill result should include only the three actual public departures: %v", published)
		}
		return state.Events
	}
	if first, second := run(g), run(reversed); !reflect.DeepEqual(first, second) {
		t.Fatal("actual arrivals or replacement reveals exposed the original top-card order")
	}
}
