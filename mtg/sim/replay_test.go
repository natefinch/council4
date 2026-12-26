package sim

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/agent"
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules"
	"github.com/natefinch/council4/opt"
)

// genericAgents seats a GenericStrategy agent at every seat. The agent answers
// engine-mediated choices (it is a rules.ChoiceAgent), so recording exercises the
// choice path when a scenario supplies spells such as the scry fixture below.
func genericAgents(uint64) [game.NumPlayers]rules.PlayerAgent {
	var agents [game.NumPlayers]rules.PlayerAgent
	for i := range agents {
		agents[i] = agent.Agent{Strategy: agent.GenericStrategy{}}
	}
	return agents
}

func recordableConfig(seed uint64) Config {
	cfg := smokeConfig(1, seed)
	cfg.NewAgents = genericAgents
	return cfg
}

func TestRecordedGameReplaysIdentically(t *testing.T) {
	cfg := recordableConfig(2024)
	result, record := RecordGame(cfg, 0)

	// The recorded result matches a plain run of the same game.
	if !reflect.DeepEqual(result, RunOne(cfg, 0)) {
		t.Fatal("RecordGame result differs from RunOne for the same game")
	}
	// Replaying the record reproduces the same result.
	replayed := Replay(cfg.Configs, record)
	if !reflect.DeepEqual(replayed, result) {
		t.Error("Replay did not reproduce the recorded GameResult")
	}
}

func TestReplayRecordRoundTripsThroughJSON(t *testing.T) {
	cfg := recordableConfig(77)
	result, record := RecordGame(cfg, 0)

	data, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("marshal record: %v", err)
	}
	var decoded ReplayRecord
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal record: %v", err)
	}
	if decoded.Seed != record.Seed {
		t.Errorf("round-tripped seed = %d, want %d", decoded.Seed, record.Seed)
	}
	if replayed := Replay(cfg.Configs, decoded); !reflect.DeepEqual(replayed, result) {
		t.Error("replay from a JSON round-tripped record did not reproduce the result")
	}
}

func TestReplayChecksTransitiveProgramVersions(t *testing.T) {
	parent := game.ProgramReference{ID: "test/parent", Version: "1"}
	child := game.ProgramReference{ID: "test/child", Version: "1"}
	newCatalog := func(dependency game.ProgramReference) cardprogram.Catalog {
		t.Helper()
		noop := func(cardprogram.Context) error { return nil }
		catalog, err := cardprogram.NewCatalog([]cardprogram.Program{
			{Reference: parent, Resolve: noop, Dependencies: []game.ProgramReference{dependency}},
			{Reference: dependency, Resolve: noop},
		})
		if err != nil {
			t.Fatal(err)
		}
		return catalog
	}
	catalog := newCatalog(child)
	cfg := recordableConfig(20261016)
	cfg.Programs, cfg.TurnLimit = &catalog, 1
	def := &game.CardDef{CardFace: game.CardFace{
		Name: "Versioned Spell", Types: []types.Card{types.Sorcery},
		SpellAbility: opt.Val(game.Mode{Program: parent}.Ability()),
	}}
	for player := range cfg.Configs {
		cfg.Configs[player].Deck = append(cfg.Configs[player].Deck, def)
	}
	result, record := RecordGame(cfg, 0)
	if !slices.Equal(record.Programs, []game.ProgramReference{child, parent}) {
		t.Fatalf("record omitted or misordered dependencies: %v", record.Programs)
	}
	if replayed := Replay(cfg.Configs, record, catalog); !reflect.DeepEqual(replayed, result) {
		t.Fatal("replay with matching dependencies changed the result")
	}
	child.Version = "2"
	changed := newCatalog(child)
	defer func() {
		if _, ok := recover().(rules.UnsupportedError); !ok {
			t.Fatal("replay accepted a changed dependency version")
		}
	}()
	Replay(cfg.Configs, record, changed)
}

func TestRecordCapturesChoices(t *testing.T) {
	// One turn of free scry spells exercises recorded engine-mediated choices.
	cfg := Config{Configs: scryDeckConfigs(), Games: 1, Seed: 9, NewAgents: genericAgents, TurnLimit: 1}
	_, record := RecordGame(cfg, 0)
	captured := false
	for _, seat := range record.Seats {
		if len(seat.Choices) > 0 {
			captured = true
		}
		if len(seat.Actions) == 0 {
			t.Error("a seat recorded no actions; expected at least priority passes")
		}
	}
	if !captured {
		t.Error("expected at least one recorded scry choice")
	}
}

type stickerReplayAgent struct{ agent.SimpleCaster }

func (stickerReplayAgent) ChooseChoice(_ rules.PlayerObservation, request game.ChoiceRequest) []int {
	if len(request.Options) > 0 {
		return []int{0}
	}
	return nil
}

func TestUnfinityStickerChoicesReplay(t *testing.T) {
	ref := game.ProgramReference{ID: "test/sticker-replay", Version: "1"}
	controller := game.ControllerReference()
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: ref, Resolve: func(ctx cardprogram.Context) error {
		if _, err := ctx.Execute(game.AddPlayerCounter{
			Amount: game.Fixed(1), Player: controller, CounterKind: counter.Ticket,
		}); err != nil {
			return err
		}
		_, err := ctx.PutSticker(controller, game.BattlefieldGroup(game.Selection{ExcludedTypes: []types.Card{types.Land}}))
		return err
	}}})
	if err != nil {
		t.Fatal(err)
	}
	probe := &game.CardDef{CardFace: game.CardFace{
		Name: "Replay sticker probe", ManaCost: opt.Val(cost.Mana{}), Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		TriggeredAbilities: []game.TriggeredAbility{{
			Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
				Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
			}},
			Content: game.Mode{Program: ref}.Ability(),
		}},
	}}
	configs := scryDeckConfigs()
	for i := range configs[0].Deck {
		configs[0].Deck[i] = probe
	}
	for i := range 10 {
		configs[0].Stickers.Sheets = append(configs[0].Stickers.Sheets, game.StickerSheet{
			ID: string(rune('A' + i)),
			Stickers: []game.Sticker{{
				Kind: game.StickerPowerToughness, TicketCost: 2, Power: 2 + i, Toughness: 3,
			}},
		})
	}
	policies := genericAgents(0)
	policies[0] = stickerReplayAgent{}
	result, record := recordedRunWithLimits(configs, 42, policies, &catalog, 1, 0)
	if !slices.ContainsFunc(result.Events, func(event game.Event) bool {
		return event.Kind == game.EventCountersRemoved && event.CounterKind == counter.Ticket && event.Amount == 2
	}) || !slices.ContainsFunc(result.Turns, func(turn rules.TurnLog) bool {
		return slices.ContainsFunc(turn.Choices, func(choice game.ChoiceDecision) bool {
			return choice.Request.Prompt == "Choose a sticker to place, or decline." && len(choice.Selected) == 1
		})
	}) {
		t.Fatal("recorded game did not make and pay for a sticker choice")
	}
	if replayed := Replay(configs, record, catalog); !reflect.DeepEqual(replayed, result) {
		t.Fatal("replay changed the selected sticker, payment, or game result")
	}
}

// scryDeckConfigs builds four decks of free scry sorceries. Each cast resolves a
// scry, an engine-mediated choice the agents answer and recording must capture.
func scryDeckConfigs() [game.NumPlayers]game.PlayerConfig {
	scry := &game.CardDef{CardFace: game.CardFace{
		Name:  "Free Scry",
		Types: []types.Card{types.Sorcery},
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{
			{Primitive: game.Scry{Amount: game.Fixed(1), Player: game.ControllerReference()}},
		}}.Ability()),
	}}
	var configs [game.NumPlayers]game.PlayerConfig
	for player := range configs {
		for range 12 {
			configs[player].Deck = append(configs[player].Deck, scry)
		}
	}
	return configs
}

func TestReplayIsDeterministic(t *testing.T) {
	cfg := recordableConfig(555)
	_, record := RecordGame(cfg, 0)
	first := Replay(cfg.Configs, record)
	second := Replay(cfg.Configs, record)
	if !reflect.DeepEqual(first, second) {
		t.Error("Replay is not deterministic for the same record")
	}
}

// TestReplayWithDefaultAgentsAndTutorChoice guards the MinChoices==0 case: the
// default FirstLegal agents are not ChoiceAgents, so the engine answers the tutor
// (search) choice with its fallback. A non-choice-capable seat must replay
// through the same fallback rather than answering nil (a valid empty selection
// for a search), which would otherwise find nothing and diverge.
func TestReplayWithDefaultAgentsAndTutorChoice(t *testing.T) {
	cfg := Config{Configs: tutorConfigs(), Games: 1, Seed: 314, TurnLimit: 1} // nil NewAgents -> FirstLegal
	result, record := RecordGame(cfg, 0)

	searched := false
	for _, turn := range result.Turns {
		for _, choice := range turn.Choices {
			searched = searched || choice.Request.Kind == game.ChoiceSearch && choice.UsedFallback
		}
	}
	if !searched {
		t.Fatal("fixture did not exercise a fallback search choice")
	}
	for _, seat := range record.Seats {
		if seat.ChoiceCapable {
			t.Fatal("a FirstLegal seat should not be marked choice-capable")
		}
	}
	if replayed := Replay(cfg.Configs, record); !reflect.DeepEqual(replayed, result) {
		t.Error("replay with default agents and a tutor (MinChoices==0) choice diverged from the recording")
	}
}

// tutorConfigs builds decks of free "search your library for a creature"
// sorceries plus creatures to find, so a non-ChoiceAgent seat exercises the
// engine's fallback handling of a MinChoices==0 search choice.
func tutorConfigs() [game.NumPlayers]game.PlayerConfig {
	tutor := &game.CardDef{CardFace: game.CardFace{
		Name: "Free Tutor", ManaCost: opt.Val(cost.Mana{}),
		Types: []types.Card{types.Sorcery},
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
			Primitive: game.Search{
				Amount: game.Fixed(1),
				Player: game.ControllerReference(),
				Spec: game.SearchSpec{
					SourceZone:  zone.Library,
					Destination: zone.Hand,
					Filter: game.Selection{
						RequiredTypes: []types.Card{types.Creature},
					},
				},
			},
		}}}.Ability()),
	}}
	bear := &game.CardDef{CardFace: game.CardFace{
		Name:      "Findable Bear",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
	var configs [game.NumPlayers]game.PlayerConfig
	for player := range configs {
		for range 8 {
			configs[player].Deck = append(configs[player].Deck, tutor)
		}
		for range 4 {
			configs[player].Deck = append(configs[player].Deck, bear)
		}
	}
	return configs
}
