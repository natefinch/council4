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

type permanentBottomReplayPolicy struct {
	creaturesCast int
	ordered       []id.ID
}

func (p *permanentBottomReplayPolicy) ChooseAction(_ rules.PlayerObservation, legal []action.Action) action.Action {
	for _, act := range legal {
		cast, ok := act.CastSpellPayload()
		if !ok {
			continue
		}
		if p.creaturesCast < 2 && cast.SourceZone == zone.Hand {
			p.creaturesCast++
			return act
		}
		if p.creaturesCast == 2 && cast.SourceZone == zone.Command {
			return act
		}
	}
	return action.Pass()
}

func (p *permanentBottomReplayPolicy) ChooseChoice(_ rules.PlayerObservation, req game.ChoiceRequest) []int {
	if req.Kind == game.ChoiceOrder && req.Private && len(req.Options) == 2 {
		p.ordered = []id.ID{req.Options[1].Card.Val.CardID, req.Options[0].Card.Val.CardID}
		return []int{1, 0}
	}
	return req.DefaultSelection
}

func TestMovePermanentLibraryBottomSeatReplay(t *testing.T) {
	// By the active player's first main phase, all eight deck cards are in
	// hand. They cast two creatures, then the commander bottoms both and
	// draws them, making the selected permutation observable to the test.
	commander := &game.CardDef{CardFace: game.CardFace{
		Name: "Private bottom replay commander", Types: []types.Card{types.Artifact},
		Supertypes: []types.Super{types.Legendary}, ManaCost: opt.Val(cost.Mana{cost.O(0)}),
		StaticAbilities: []game.StaticAbility{game.NoMaximumHandSizeStaticBody},
		TriggeredAbilities: []game.TriggeredAbility{{
			Trigger: game.TriggerCondition{Type: game.TriggerWhenever, Pattern: game.TriggerPattern{
				Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
			}},
			Content: game.Mode{Sequence: []game.Instruction{
				{Primitive: game.MovePermanent{
					Group:       game.BattlefieldGroup(game.Selection{RequiredTypesAny: []types.Card{types.Creature}}),
					Destination: zone.Library, LibraryBottom: true,
				}},
				{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(2)}},
			}}.Ability(),
		}},
	}}
	creature := &game.CardDef{CardFace: game.CardFace{
		Name: "Private bottom replay creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}), ManaCost: opt.Val(cost.Mana{cost.O(0)}),
	}}
	var policies [game.NumPlayers]permanentBottomReplayPolicy
	cfg := Config{Seed: 4509, Games: 1, TurnLimit: 1, NewAgents: func(uint64) [game.NumPlayers]rules.PlayerAgent {
		var agents [game.NumPlayers]rules.PlayerAgent
		for i := range agents {
			agents[i] = &policies[i]
		}
		return agents
	}}
	for i := range cfg.Configs {
		cfg.Configs[i] = game.PlayerConfig{Commander: commander, Deck: slices.Repeat([]*game.CardDef{creature}, 8)}
	}

	result, record := RecordGame(cfg, 0)
	turn := result.Turns[0]
	for i, script := range record.Seats {
		if game.PlayerID(i) == turn.ActivePlayer {
			if !reflect.DeepEqual(script.Choices, [][]int{{1, 0}}) {
				t.Fatalf("owner script must record the private order as indices: %v", script.Choices)
			}
		} else if len(script.Choices) != 0 {
			t.Fatalf("opponent seat %d received a choice: %v", i, script.Choices)
		}
	}
	for _, choice := range turn.Choices {
		if choice.Request.Kind == game.ChoiceOrder {
			t.Fatal("private order was written to the public choice log")
		}
	}
	assertDrawOrder := func(result rules.GameResult, want []id.ID) {
		t.Helper()
		var drawn []id.ID
		for _, event := range result.Events {
			if event.Kind == game.EventCardDrawn && event.Player == turn.ActivePlayer {
				drawn = append(drawn, event.CardID)
			}
		}
		if len(want) != 2 || len(drawn) < 2 || !slices.Equal(drawn[len(drawn)-2:], want) {
			t.Fatalf("draws %v did not end in the chosen bottom order %v", drawn, want)
		}
	}
	assertDrawOrder(result, policies[turn.ActivePlayer].ordered)

	data, err := json.Marshal(record)
	if err != nil || strings.Contains(string(data), "Private bottom replay") || strings.Contains(string(data), "Order the cards") {
		t.Fatalf("seat script included a private prompt or card name, or failed serialization: %v", err)
	}
	var restored ReplayRecord
	if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(record, restored) {
		t.Fatalf("JSON did not preserve the index-only seat script: %v", err)
	}
	if replayed := Replay(cfg.Configs, restored); !reflect.DeepEqual(result, replayed) {
		t.Fatal("JSON seat replay did not reproduce the chosen order and draw")
	}
	// Changing just the private answer must change the ensuing draw order,
	// proving replay actually consumes the recorded permutation.
	restored.Seats[turn.ActivePlayer].Choices[0] = []int{0, 1}
	want := slices.Clone(policies[turn.ActivePlayer].ordered)
	slices.Reverse(want)
	assertDrawOrder(Replay(cfg.Configs, restored), want)
}
