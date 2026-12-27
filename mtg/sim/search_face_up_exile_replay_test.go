package sim

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules"
	"github.com/natefinch/council4/opt"
)

type searchExileReplayPolicy struct {
	t        *testing.T
	cast     bool
	selected []int
	found    []id.ID
}

func (p *searchExileReplayPolicy) ChooseAction(_ rules.PlayerObservation, legal []action.Action) action.Action {
	if !p.cast {
		for _, act := range legal {
			if _, ok := act.CastSpellPayload(); ok {
				p.cast = true
				return act
			}
		}
	}
	return action.Pass()
}

func (p *searchExileReplayPolicy) ChooseChoice(obs rules.PlayerObservation, req game.ChoiceRequest) []int {
	if req.Kind != game.ChoiceSearch {
		return req.DefaultSelection
	}
	library := obs.LibraryLookable(req.Player)
	if !req.Private || len(library) != len(req.Options) || len(library) < 6 || req.MinChoices != 3 || req.MaxChoices != 3 {
		p.t.Fatalf("unexpected private search request: %+v", req)
	}
	for _, index := range []int{len(library) - 1, len(library) - 2, len(library) - 3} {
		p.selected = append(p.selected, req.Options[index].Index)
		p.found = append(p.found, library[index].CardInstanceID)
	}
	return p.selected
}

func TestSearchFaceUpExileSeatReplay(t *testing.T) {
	spell := &game.CardDef{CardFace: game.CardFace{
		Name: "Private replay search", Types: []types.Card{types.Sorcery},
		ManaCost: opt.Val(cost.Mana{}),
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
			Primitive: game.Search{
				Player: game.ControllerReference(), Amount: game.Fixed(3),
				Spec: game.SearchSpec{SourceZone: zone.Library, Destination: zone.Exile},
			},
		}}}.Ability()),
	}}
	filler := &game.CardDef{CardFace: game.CardFace{Name: "Private replay filler", Types: []types.Card{types.Land}}}
	var policies [game.NumPlayers]searchExileReplayPolicy
	cfg := Config{Seed: 4518, Games: 1, TurnLimit: 1, NewAgents: func(uint64) [game.NumPlayers]rules.PlayerAgent {
		var agents [game.NumPlayers]rules.PlayerAgent
		for i := range agents {
			policies[i].t = t
			agents[i] = &policies[i]
		}
		return agents
	}}
	for i := range cfg.Configs {
		for range 18 {
			cfg.Configs[i].Deck = append(cfg.Configs[i].Deck, spell, filler)
		}
	}
	result, record := RecordGame(cfg, 0)
	if len(result.Turns) != 1 {
		t.Fatalf("expected one turn, got %d", len(result.Turns))
	}
	active := result.Turns[0].ActivePlayer
	actor := policies[active]
	if len(actor.selected) != 3 || result.Execution.InvalidChoices != 0 {
		t.Fatal("fixture did not make one valid non-default search choice")
	}
	for seat, script := range record.Seats {
		if game.PlayerID(seat) == active {
			if !reflect.DeepEqual(script.Choices, [][]int{actor.selected}) {
				t.Fatalf("searcher's seat recorded %v, want %v", script.Choices, actor.selected)
			}
		} else if len(script.Choices) != 0 {
			t.Fatalf("seat %d received another player's private search", seat)
		}
	}
	for _, choice := range result.Turns[0].Choices {
		if choice.Request.Kind == game.ChoiceSearch {
			t.Fatal("private search answers appeared in the public choice log")
		}
	}
	var arrivals []id.ID
	for _, event := range result.Events {
		if event.Player != active || event.FromZone != zone.Library {
			continue
		}
		if event.Kind == game.EventCardRevealed {
			t.Fatalf("search emitted a pre-move reveal: %+v", event)
		}
		if event.Kind == game.EventZoneChanged && event.ToZone == zone.Exile {
			arrivals = append(arrivals, event.CardID)
		}
	}
	slices.Sort(actor.found)
	if !slices.Equal(arrivals, actor.found) {
		t.Fatalf("search did not exile the three privately selected cards: got %v, want %v", arrivals, actor.found)
	}
	data, err := json.Marshal(record)
	if err != nil || strings.Contains(string(data), spell.Name) || strings.Contains(string(data), filler.Name) {
		t.Fatalf("seat replay stored card labels instead of choice indices: %v", err)
	}
	var restored ReplayRecord
	if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(result, Replay(cfg.Configs, restored)) {
		t.Fatalf("JSON seat replay did not reproduce the selected cards and resulting game: %v", err)
	}
}
