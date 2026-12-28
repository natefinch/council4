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
	"github.com/natefinch/council4/mtg/rules"
	"github.com/natefinch/council4/opt"
)

type targetedLibraryReplayAgent struct {
	cast    bool
	cardIDs []id.ID
}

func (a *targetedLibraryReplayAgent) ChooseAction(obs rules.PlayerObservation, legal []action.Action) action.Action {
	if !a.cast {
		target := game.PlayerTarget((obs.Player + 1) % game.NumPlayers)
		for _, act := range legal {
			if cast, ok := act.CastSpellPayload(); ok && slices.Equal(cast.Targets, []game.Target{target}) {
				a.cast = true
				return act
			}
		}
	}
	return action.Pass()
}

func (a *targetedLibraryReplayAgent) ChooseChoice(_ rules.PlayerObservation, req game.ChoiceRequest) []int {
	if req.Kind == game.ChoiceOrder && req.Private && len(req.Options) == 3 {
		for _, option := range req.Options {
			a.cardIDs = append(a.cardIDs, option.Card.Val.CardID)
		}
		return []int{2, 0, 1}
	}
	return req.DefaultSelection
}

func TestTargetLibraryReorderSeatReplay(t *testing.T) {
	targetRef := game.TargetPlayerReference(0)
	spell := &game.CardDef{CardFace: game.CardFace{
		Name: "Targeted replay spell", Types: []types.Card{types.Sorcery}, ManaCost: opt.Val(cost.Mana{}),
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{Constraint: "player", Allow: game.TargetAllowPlayer, MinTargets: 1, MaxTargets: 1}},
			Sequence: []game.Instruction{
				{Primitive: game.ReorderLibraryTop{Amount: game.Fixed(3), Player: targetRef, Chooser: game.ControllerReference()}},
				// Make the resulting top card observable to the test without relying on the public order log.
				{Primitive: game.Draw{Player: targetRef, Amount: game.Fixed(1)}},
			},
		}.Ability()),
	}}
	filler := &game.CardDef{CardFace: game.CardFace{Name: "Secret library filler", Types: []types.Card{types.Land}}}
	var policies [game.NumPlayers]targetedLibraryReplayAgent
	cfg := Config{Seed: 4591, Games: 1, TurnLimit: 1, NewAgents: func(uint64) [game.NumPlayers]rules.PlayerAgent {
		var agents [game.NumPlayers]rules.PlayerAgent
		for i := range agents {
			agents[i] = &policies[i]
		}
		return agents
	}}
	for i := range cfg.Configs {
		cfg.Configs[i].Deck = slices.Repeat([]*game.CardDef{spell, filler}, 16)
	}
	result, record := RecordGame(cfg, 0)
	if len(result.Turns) != 1 || result.Execution.InvalidChoices != 0 {
		t.Fatal("fixture did not complete one turn with valid choices")
	}
	turn := result.Turns[0]
	controller := turn.ActivePlayer
	target := (controller + 1) % game.NumPlayers
	cardIDs := policies[controller].cardIDs
	if len(cardIDs) != 3 {
		t.Fatalf("private request did not reach the controller: %v", cardIDs)
	}
	if len(turn.Choices) != 1 || turn.Choices[0].Request.Kind != game.ChoiceTarget {
		t.Fatalf("only the target announcement belongs in the public choice log: %+v", turn.Choices)
	}
	wantChoices := [][]int{turn.Choices[0].Selected, {2, 0, 1}}
	for seat, script := range record.Seats {
		if game.PlayerID(seat) == controller {
			if !reflect.DeepEqual(script.Choices, wantChoices) {
				t.Fatalf("controller's replay choices = %v, want target selection then private order indices %v", script.Choices, wantChoices)
			}
		} else if len(script.Choices) != 0 {
			t.Fatalf("other seat %d recorded a private decision: %v", seat, script.Choices)
		}
	}
	assertTargetDraw := func(result rules.GameResult, want id.ID) {
		t.Helper()
		if !slices.Contains(result.EndState.Players[target].Hand, want) ||
			slices.Contains(result.EndState.Players[controller].Hand, want) {
			t.Fatalf("target %v did not draw the chosen top card %v", target, want)
		}
	}
	assertTargetDraw(result, cardIDs[2])

	data, err := json.Marshal(record)
	if err != nil || strings.Contains(string(data), filler.Name) || strings.Contains(string(data), spell.Name) ||
		strings.Contains(string(data), "Put the looked-at cards") {
		t.Fatalf("seat replay stored private names/prompts or failed serialization: %v", err)
	}
	var restored ReplayRecord
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, Replay(cfg.Configs, restored)) {
		t.Fatal("JSON seat replay did not reproduce the game")
	}
	restored.Seats[controller].Choices[1] = []int{0, 1, 2}
	assertTargetDraw(Replay(cfg.Configs, restored), cardIDs[0])
}
