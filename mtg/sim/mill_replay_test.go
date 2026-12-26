package sim

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules"
	"github.com/natefinch/council4/opt"
)

type millReplayPolicy struct {
	t                *testing.T
	target           opt.V[game.PlayerID]
	replacements     [][]int
	shuffled, exiled int
}

func (*millReplayPolicy) ChooseAction(_ rules.PlayerObservation, legal []action.Action) action.Action {
	for _, act := range legal {
		if _, ok := act.CastSpellPayload(); ok {
			return act
		}
	}
	return action.Pass()
}

func (p *millReplayPolicy) ChooseChoice(obs rules.PlayerObservation, req game.ChoiceRequest) []int {
	switch req.Kind {
	case game.ChoiceTarget:
		for _, option := range req.Options {
			if len(option.Targets) == 1 && option.Targets[0].PlayerID != req.Player {
				p.target = opt.Val(option.Targets[0].PlayerID)
				return []int{option.Index}
			}
		}
	case game.ChoiceReplacement:
		if !req.Private || req.Player != obs.DecisionMaker {
			p.t.Fatalf("replacement was not private to the affected seat: %+v", req)
		}
		// Get different destinations, so restoring the indices rather than
		// taking the default is necessary to reproduce the outcome.
		for _, option := range req.Options {
			if strings.Contains(option.Label, "Progenitus") {
				p.shuffled++
				return p.recordReplacement(option.Index)
			}
		}
		for _, option := range req.Options {
			if strings.Contains(option.Label, "opponent's graveyard") {
				p.exiled++
				return p.recordReplacement(option.Index)
			}
		}
	}
	return req.DefaultSelection
}

func (p *millReplayPolicy) recordReplacement(index int) []int {
	answer := []int{index}
	p.replacements = append(p.replacements, answer)
	return answer
}

func TestMillReplacementSeatReplay(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	glimpse := registry.Lookup("Glimpse the Unthinkable")
	rest := registry.Lookup("Rest in Peace")
	leyline := registry.Lookup("Leyline of the Void")
	progenitus := registry.Lookup("Progenitus")
	colossus := registry.Lookup("Darksteel Colossus")
	// Put the registered replacements and Glimpse's targeted resolution
	// on one free ETB to isolate the mill choice scripts from mana setup.
	fixture := &game.CardDef{CardFace: game.CardFace{
		Name: "Mill replay fixture", Types: []types.Card{types.Creature}, Supertypes: []types.Super{types.Legendary},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}), ManaCost: opt.Val(cost.Mana{cost.O(0)}),
		StaticAbilities:      []game.StaticAbility{game.NoMaximumHandSizeStaticBody},
		ReplacementAbilities: []game.ReplacementAbility{rest.ReplacementAbilities[0], leyline.ReplacementAbilities[0]},
		TriggeredAbilities: []game.TriggeredAbility{{
			Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
				Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
			}},
			Content: glimpse.SpellAbility.Val,
		}},
	}}
	var policies [game.NumPlayers]millReplayPolicy
	cfg := Config{Seed: 4407, Games: 1, TurnLimit: 1, NewAgents: func(uint64) [game.NumPlayers]rules.PlayerAgent {
		var agents [game.NumPlayers]rules.PlayerAgent
		for i := range agents {
			policies[i].t = t
			agents[i] = &policies[i]
		}
		return agents
	}}
	for i := range cfg.Configs {
		cfg.Configs[i].Commander = fixture
		for range 8 {
			cfg.Configs[i].Deck = append(cfg.Configs[i].Deck, progenitus, colossus)
		}
	}
	result, record := RecordGame(cfg, 0)
	if len(result.Turns) != 1 {
		t.Fatalf("want one turn of replay, got %d", len(result.Turns))
	}
	active := result.Turns[0].ActivePlayer
	target := policies[active].target
	if !target.Exists || target.Val == active {
		t.Fatal("mill did not target an opponent")
	}
	affected := &policies[target.Val]
	if affected.shuffled == 0 || affected.exiled == 0 || len(affected.replacements) != 9 ||
		result.Execution.InvalidChoices != 0 {
		t.Fatalf("expected nine valid private choices with both outcomes, got %+v", affected)
	}
	for i, script := range record.Seats {
		if game.PlayerID(i) == target.Val {
			if !reflect.DeepEqual(script.Choices, affected.replacements) {
				t.Fatalf("affected seat script = %v, want %v", script.Choices, affected.replacements)
			}
		} else if len(policies[i].replacements) != 0 || game.PlayerID(i) != active && len(script.Choices) != 0 {
			t.Fatalf("seat %d received another player's replacements", i)
		}
	}
	for _, turn := range result.Turns {
		for _, decision := range turn.Choices {
			if decision.Request.Kind == game.ChoiceReplacement {
				t.Fatalf("private replacement in public turn log: %+v", decision)
			}
		}
	}
	var shuffled, exiled int
	for _, event := range result.Events {
		if event.Player != target.Val || event.FromZone != zone.Library {
			continue
		}
		switch {
		case event.Kind == game.EventCardRevealed && result.Cards[event.CardID].Name == "Progenitus":
			shuffled++
		case event.Kind == game.EventZoneChanged && event.ToZone == zone.Exile && result.Cards[event.CardID].Name == "Darksteel Colossus":
			exiled++
		}
	}
	if shuffled != affected.shuffled || exiled != affected.exiled {
		t.Fatalf("choices did not yield the expected reveals (%d) and exiles (%d)", shuffled, exiled)
	}
	data, err := json.Marshal(record)
	if err != nil || strings.Contains(string(data), "Progenitus") || strings.Contains(string(data), "Darksteel Colossus") {
		t.Fatalf("failed to serialize private decisions without labels: %v", err)
	}
	var restored ReplayRecord
	if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(result, Replay(cfg.Configs, restored)) {
		t.Fatalf("serialized seat choices did not replay the same game: %v", err)
	}
}
