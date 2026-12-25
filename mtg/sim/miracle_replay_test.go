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
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/rules"
	"github.com/natefinch/council4/opt"
)

type miracleReplayPolicy struct{ reveal bool }

func (miracleReplayPolicy) ChooseAction(rules.PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (p miracleReplayPolicy) ChooseChoice(_ rules.PlayerObservation, request game.ChoiceRequest) []int {
	if strings.HasPrefix(request.Prompt, "Reveal the drawn card for miracle") {
		if p.reveal {
			return []int{1}
		}
		return []int{0}
	}
	if strings.HasPrefix(request.Prompt, "Cast the card for its miracle cost") {
		return []int{1}
	}
	return request.DefaultSelection
}

func TestMiracleSeatReplay(t *testing.T) {
	def := &game.CardDef{CardFace: game.CardFace{
		Name: "Private replay miracle", Types: []types.Card{types.Sorcery},
		ManaCost: opt.Val(cost.Mana{cost.O(4)}), MiracleCost: opt.Val(cost.Mana{cost.O(0)}),
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
			Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(1)},
		}}}.Ability()),
	}}
	for _, reveal := range []bool{false, true} {
		name := "Decline"
		if reveal {
			name = "RevealAndCast"
		}
		t.Run(name, func(t *testing.T) {
			cfg := Config{Seed: 4321, Games: 1, TurnLimit: 1, NewAgents: func(uint64) [game.NumPlayers]rules.PlayerAgent {
				p := miracleReplayPolicy{reveal: reveal}
				return [game.NumPlayers]rules.PlayerAgent{p, p, p, p}
			}}
			for i := range cfg.Configs {
				for range 8 {
					cfg.Configs[i].Deck = append(cfg.Configs[i].Deck, def)
				}
			}
			result, record := RecordGame(cfg, 0)
			active := result.Turns[0].ActivePlayer
			for seat, script := range record.Seats {
				var want [][]int
				if seat == int(active) {
					if reveal {
						want = [][]int{{1}, {1}}
					} else {
						want = [][]int{{0}, {7}} // the eighth card is discarded in cleanup
					}
				}
				if !reflect.DeepEqual(script.Choices, want) {
					t.Fatalf("seat %d recorded choices %v, want %v", seat, script.Choices, want)
				}
			}
			for _, decision := range result.Turns[0].Choices {
				if strings.HasPrefix(decision.Request.Prompt, "Reveal the drawn card") {
					t.Fatal("private reveal prompt appeared in the public choice log")
				}
			}
			for _, kind := range []game.EventKind{game.EventCardRevealed, game.EventSpellCast} {
				found := slices.ContainsFunc(result.Events, func(e game.Event) bool { return e.Kind == kind })
				if found != reveal {
					t.Fatalf("event %v present = %t; want %t", kind, found, reveal)
				}
			}
			data, err := json.Marshal(record)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), def.Name) || strings.Contains(string(data), "miracle") {
				t.Fatal("seat script serialized hidden card or private prompt metadata")
			}
			var restored ReplayRecord
			if err := json.Unmarshal(data, &restored); err != nil {
				t.Fatal(err)
			}
			if replayed := Replay(cfg.Configs, restored); !reflect.DeepEqual(result, replayed) {
				t.Fatal("seat script failed to reproduce the private decision and game outcome")
			}
		})
	}
}
