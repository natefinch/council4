package sim

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules"
	"github.com/natefinch/council4/opt"
)

type surveilReplayPolicy struct{ looked []id.ID }

func (*surveilReplayPolicy) ChooseAction(_ rules.PlayerObservation, legal []action.Action) action.Action {
	for _, act := range legal {
		if _, ok := act.CastSpellPayload(); ok {
			return act
		}
	}
	return action.Pass()
}

func (p *surveilReplayPolicy) ChooseChoice(_ rules.PlayerObservation, request game.ChoiceRequest) []int {
	switch request.Kind {
	case game.ChoiceSurveil:
		for _, option := range request.Options {
			p.looked = append(p.looked, option.Card.Val.CardID)
		}
		return []int{1, 3}
	case game.ChoiceOrder:
		if strings.Contains(request.Prompt, "graveyard") {
			if request.Options[0].Card.Val.CardID != p.looked[1] {
				return []int{1, 0}
			}
			return []int{0, 1}
		}
		return []int{1, 0}
	default:
		return request.DefaultSelection
	}
}

// Source review: Starbreach Whale (EOE 77, Oracle
// 076865e9-ee10-4a87-9180-4274202d37c1; printing 8a1a0476-7145-4493-97e5-4fc05c85e476)
// has flying, an enters ability that surveils 2, and warp {1}{U}.
// https://api.scryfall.com/cards/8a1a0476-7145-4493-97e5-4fc05c85e476/rulings returned no entries.
// CR 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (linked at https://magic.wizards.com/en/rules): 701.25a,d and 401.2,4.
// The test fixture uses the same ETB-to-Surveil route, not a Whale registration.
// Surveil 4 exercises the subset and both ordering decisions; a follow-up
// draw proves which retained card was placed first.
func TestSurveilETBSeatReplay(t *testing.T) {
	def := &game.CardDef{CardFace: game.CardFace{
		Name: "Surveil replay fixture", Types: []types.Card{types.Creature}, Supertypes: []types.Super{types.Legendary},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}), ManaCost: opt.Val(cost.Mana{cost.O(0)}),
		TriggeredAbilities: []game.TriggeredAbility{{
			Trigger: game.TriggerCondition{Type: game.TriggerWhenever, Pattern: game.TriggerPattern{
				Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
			}},
			Content: game.Mode{Sequence: []game.Instruction{
				{Primitive: game.Surveil{Player: game.ControllerReference(), Amount: game.Fixed(4)}},
				{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
			}}.Ability(),
		}},
	}}
	var policies [game.NumPlayers]surveilReplayPolicy
	cfg := Config{Seed: 3740, Games: 1, TurnLimit: 1, NewAgents: func(uint64) [game.NumPlayers]rules.PlayerAgent {
		var agents [game.NumPlayers]rules.PlayerAgent
		for i := range agents {
			agents[i] = &policies[i]
		}
		return agents
	}}
	for i := range cfg.Configs {
		cfg.Configs[i].Commander = def
		for j := range 12 {
			cfg.Configs[i].Deck = append(cfg.Configs[i].Deck, &game.CardDef{CardFace: game.CardFace{
				Name: fmt.Sprintf("Private library card %d/%d", i, j), Types: []types.Card{types.Sorcery},
			}})
		}
	}
	result, record := RecordGame(cfg, 0)
	active := result.Turns[0].ActivePlayer
	looked := policies[active].looked
	graveyardOrder := []int{0, 1}
	if len(looked) == 4 && looked[1] > looked[3] {
		graveyardOrder = []int{1, 0}
	}
	want := [][]int{{1, 3}, {1, 0}, graveyardOrder}
	for i, script := range record.Seats {
		if i == int(active) {
			if len(looked) != 4 || len(script.Choices) < len(want) || !reflect.DeepEqual(script.Choices[:len(want)], want) {
				t.Fatalf("active seat did not record the three private decisions: looked %v, selected %v", looked, script.Choices)
			}
		} else if len(policies[i].looked) != 0 || len(script.Choices) != 0 {
			t.Fatalf("opponent seat %d received a choice: %v", i, script.Choices)
		}
	}
	var buried []id.ID
	var drawn bool
	for _, event := range result.Events {
		if event.CardID == looked[0] || event.Kind == game.EventCardRevealed {
			t.Fatalf("surveil exposed the retained, undrawn card: %+v", event)
		}
		if event.Kind == game.EventZoneChanged && event.FromZone == zone.Library && event.ToZone == zone.Graveyard {
			buried = append(buried, event.CardID)
		}
		drawn = drawn || event.Kind == game.EventCardDrawn && event.CardID == looked[2]
	}
	if !reflect.DeepEqual(buried, []id.ID{looked[3], looked[1]}) || !drawn || result.Execution.InvalidChoices != 0 {
		t.Fatal("ETB surveil did not bury the selected card and draw the reordered first card")
	}
	data, err := json.Marshal(record)
	if err != nil || strings.Contains(string(data), "Private library card") || strings.Contains(string(data), "Surveil") {
		t.Fatalf("seat scripts leaked a card name or prompt, or failed serialization: %v", err)
	}
	var restored ReplayRecord
	if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(record, restored) {
		t.Fatalf("JSON did not preserve the index-only seat scripts: %v", err)
	}
	if replayed := Replay(cfg.Configs, restored); !reflect.DeepEqual(result, replayed) {
		t.Fatal("serialized seat scripts did not reproduce the actual ETB and draw")
	}
}

type surveilReplacementReplayPolicy struct {
	surveilReplayPolicy
	bin          []int
	replacements [][]int
}

func (p *surveilReplacementReplayPolicy) ChooseChoice(_ rules.PlayerObservation, request game.ChoiceRequest) []int {
	switch request.Kind {
	case game.ChoiceSurveil:
		return p.bin
	case game.ChoiceReplacement:
		if request.Private {
			for _, option := range request.Options {
				if strings.Contains(option.Label, "Progenitus") == (len(p.replacements) == 0) {
					answer := []int{option.Index}
					p.replacements = append(p.replacements, answer)
					return answer
				}
			}
		}
	}
	return request.DefaultSelection
}

func TestSurveilReplacementSeatReplay(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	restInPeace := registry.Lookup("Rest in Peace")
	progenitus := registry.Lookup("Progenitus")
	if restInPeace == nil || progenitus == nil {
		t.Fatal("registered replacements are required")
	}
	// Put the public redirect on the surveil fixture so it is in effect by
	// the time the trigger resolves. Neither mana setup nor unrelated choices
	// should affect the replay script.
	def := &game.CardDef{CardFace: game.CardFace{
		Name: "Surveil replacement replay fixture", Types: []types.Card{types.Creature}, Supertypes: []types.Super{types.Legendary},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}), ManaCost: opt.Val(cost.Mana{cost.O(0)}),
		StaticAbilities:      []game.StaticAbility{game.NoMaximumHandSizeStaticBody},
		ReplacementAbilities: restInPeace.ReplacementAbilities,
		TriggeredAbilities: []game.TriggeredAbility{{
			Trigger: game.TriggerCondition{Type: game.TriggerWhenever, Pattern: game.TriggerPattern{
				Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
			}},
			Content: game.Mode{Sequence: []game.Instruction{
				{Primitive: game.Surveil{Player: game.ControllerReference(), Amount: game.Fixed(2)}},
			}}.Ability(),
		}},
	}}
	for _, tc := range []struct {
		name string
		bin  []int
	}{{"SingleSelected", []int{1}}, {"BothSelected", []int{0, 1}}} {
		t.Run(tc.name, func(t *testing.T) {
			var policies [game.NumPlayers]surveilReplacementReplayPolicy
			cfg := Config{Seed: 3740, Games: 1, TurnLimit: 1, NewAgents: func(uint64) [game.NumPlayers]rules.PlayerAgent {
				var agents [game.NumPlayers]rules.PlayerAgent
				for i := range agents {
					policies[i].bin = tc.bin
					agents[i] = &policies[i]
				}
				return agents
			}}
			for i := range cfg.Configs {
				cfg.Configs[i].Commander = def
				for range 12 {
					cfg.Configs[i].Deck = append(cfg.Configs[i].Deck, progenitus)
				}
			}
			result, record := RecordGame(cfg, 0)
			active := result.Turns[0].ActivePlayer
			for i, script := range record.Seats {
				if i == int(active) {
					answers := policies[i].replacements
					want := append([][]int{tc.bin}, answers...)
					if len(answers) != len(tc.bin) || !reflect.DeepEqual(script.Choices, want) {
						t.Fatalf("active seat did not record the private choices: %v", script.Choices)
					}
				} else if len(script.Choices) != 0 {
					t.Fatalf("opponent seat %d received a choice: %v", i, script.Choices)
				}
			}
			for _, turn := range result.Turns {
				for _, decision := range turn.Choices {
					if decision.Request.Kind == game.ChoiceReplacement {
						t.Fatalf("public replay log includes a private replacement: %+v", decision)
					}
				}
			}
			var revealed, exiled int
			for _, event := range result.Events {
				if event.Kind == game.EventCardRevealed && event.FromZone == zone.Library {
					revealed++
				}
				if event.Kind == game.EventZoneChanged && event.FromZone == zone.Library && event.ToZone == zone.Exile {
					exiled++
				}
			}
			if revealed != 1 || exiled != len(tc.bin)-1 {
				t.Fatalf("replacement outcomes: %d reveals and %d exiles", revealed, exiled)
			}
			data, err := json.Marshal(record)
			if err != nil || strings.Contains(string(data), "Progenitus") {
				t.Fatalf("seat scripts leaked a replacement label or failed serialization: %v", err)
			}
			var restored ReplayRecord
			if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(record, restored) {
				t.Fatalf("JSON did not preserve the index-only seat scripts: %v", err)
			}
			if replayed := Replay(cfg.Configs, restored); !reflect.DeepEqual(result, replayed) {
				t.Fatal("serialized replacement decisions did not replay the same outcomes")
			}
		})
	}
}
