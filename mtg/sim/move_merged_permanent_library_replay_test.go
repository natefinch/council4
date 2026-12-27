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

type mergedLibraryReplayPolicy struct {
	casts   int
	ordered []id.ID
}

func (p *mergedLibraryReplayPolicy) ChooseAction(obs rules.PlayerObservation, legal []action.Action) action.Action {
	if obs.Player != obs.Turn.ActivePlayer {
		return action.Pass()
	}
	for _, act := range legal {
		cast, ok := act.CastSpellPayload()
		if !ok || cast.SourceZone != zone.Hand {
			continue
		}
		if (p.casts == 0 && !cast.Mutate && len(cast.Targets) == 0) ||
			(p.casts == 1 && cast.Mutate) ||
			(p.casts == 2 && !cast.Mutate && len(cast.Targets) == 1) {
			p.casts++
			return act
		}
	}
	return action.Pass()
}

func (p *mergedLibraryReplayPolicy) ChooseChoice(_ rules.PlayerObservation, req game.ChoiceRequest) []int {
	if req.Kind == game.ChoiceOrder && req.Private && len(req.Options) == 2 {
		p.ordered = []id.ID{req.Options[1].Card.Val.CardID, req.Options[0].Card.Val.CardID}
		return []int{1, 0}
	}
	return req.DefaultSelection
}

func TestMoveMergedPermanentToLibrarySeatReplay(t *testing.T) {
	creature := &game.CardDef{CardFace: game.CardFace{
		Name: "Private replay component", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
		ManaCost: opt.Val(cost.Mana{cost.O(0)}),
		StaticAbilities: []game.StaticAbility{{
			KeywordAbilities: []game.KeywordAbility{game.MutateKeyword{Cost: cost.Mana{cost.O(0)}}},
		}},
	}}
	for _, tc := range []struct {
		name   string
		bottom bool
	}{
		{name: "Top"},
		{name: "Bottom", bottom: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mover := &game.CardDef{CardFace: game.CardFace{
				Name: "Move the merged creature", Types: []types.Card{types.Sorcery},
				ManaCost: opt.Val(cost.Mana{cost.O(0)}),
				SpellAbility: opt.Val(game.Mode{
					Targets: []game.TargetSpec{{
						MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
					}},
					Sequence: []game.Instruction{
						{Primitive: game.MovePermanent{
							Object: game.TargetPermanentReference(0), Destination: zone.Library, LibraryBottom: tc.bottom,
						}},
						{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(2)}},
					},
				}.Ability()),
			}}
			var policies [game.NumPlayers]mergedLibraryReplayPolicy
			cfg := Config{Seed: 4520, Games: 1, TurnLimit: 1, NewAgents: func(uint64) [game.NumPlayers]rules.PlayerAgent {
				var agents [game.NumPlayers]rules.PlayerAgent
				for i := range agents {
					agents[i] = &policies[i]
				}
				return agents
			}}
			for i := range cfg.Configs {
				cfg.Configs[i] = game.PlayerConfig{Deck: append(slices.Repeat([]*game.CardDef{creature}, 7), mover)}
			}

			// Cast a creature, mutate onto it, then move that one permanent to
			// an empty library and draw both cards to check the private order.
			result, record := RecordGame(cfg, 0)
			turn := result.Turns[0]
			owner := turn.ActivePlayer
			orderIndex := len(turn.Choices)
			for i, script := range record.Seats {
				if game.PlayerID(i) == owner {
					if len(script.Choices) != orderIndex+1 || !slices.Equal(script.Choices[orderIndex], []int{1, 0}) {
						t.Fatalf("owner script = %v, want %d public choices then the private ordering indices", script.Choices, orderIndex)
					}
				} else if len(script.Choices) != 0 {
					t.Fatalf("other seat %d received choices: %v", i, script.Choices)
				}
			}
			for _, choice := range turn.Choices {
				if choice.Request.Kind == game.ChoiceOrder || choice.Request.Private {
					t.Fatal("private order was written to the public turn log")
				}
			}
			assertDrawOrder := func(result rules.GameResult, want []id.ID) {
				t.Helper()
				var drawn []id.ID
				for _, event := range result.Events {
					if event.Kind == game.EventCardDrawn && event.Player == owner {
						drawn = append(drawn, event.CardID)
					}
				}
				if len(want) != 2 || len(drawn) < 2 || !slices.Equal(drawn[len(drawn)-2:], want) {
					t.Fatalf("draws %v did not end in the chosen order %v", drawn, want)
				}
			}
			assertDrawOrder(result, policies[owner].ordered)
			data, err := json.Marshal(record)
			if err != nil || strings.Contains(string(data), creature.Name) || strings.Contains(string(data), "Order the cards") {
				t.Fatalf("replay serialization leaked a card name or prompt, or failed: %v", err)
			}
			var restored ReplayRecord
			if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(record, restored) {
				t.Fatalf("JSON did not preserve the index-only seat script: %v", err)
			}
			if replayed := Replay(cfg.Configs, restored); !reflect.DeepEqual(result, replayed) {
				t.Fatal("JSON seat replay did not reproduce the chosen order and draw")
			}
			restored.Seats[owner].Choices[orderIndex] = []int{0, 1}
			want := slices.Clone(policies[owner].ordered)
			slices.Reverse(want)
			assertDrawOrder(Replay(cfg.Configs, restored), want)
		})
	}
}
