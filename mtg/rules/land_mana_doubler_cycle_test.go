package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Dictate of Karametra oracle 01cb56d7-f859-46fd-b6c9-40d2c4965b69,
// printing revision d5114607-df8f-4e44-8ef5-b6af89964bbc; Oracle text "Flash
// Whenever a player taps a land for mana, that player adds one mana of any
// type that land produced." Scryfall rulings URI
// https://api.scryfall.com/cards/d5114607-df8f-4e44-8ef5-b6af89964bbc/rulings
// returned an empty list on 2026-12-03 (response SHA-256
// 6959514f6cea4012b6cceb5fe573de3433c3927da3183236a64ab122bc02ef10).
// CR effective edition pinned for this run: 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca);
// read 106.1a-b, 106.3-6, 106.12-12a, 603.2-603.3d, 605.1b, 605.4a, and 702.8a.
// The tap must resolve a mana ability, and the extra mana is added immediately
// for the player who tapped the land, choosing a type that land produced.
// Flash allows this enchantment to be cast at instant timing.
func TestDictateOfKarametraCastsWithFlashAndMirrorsLandProducedMana(t *testing.T) {
	runLandManaDoublerScenario(t, "01cb56d7-f859-46fd-b6c9-40d2c4965b69", "Dictate of Karametra",
		[]mana.Color{mana.G, mana.G, mana.G, mana.G, mana.G}, true)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Zhur-Taa Ancient oracle 6543b60c-12b0-4e69-9074-6a2b468c5234,
// printing revision 2076308f-0f4e-4b31-9e75-c2965942e7d1; Oracle text "Whenever
// a player taps a land for mana, that player adds one mana of any type that
// land produced." Scryfall rulings URI
// https://api.scryfall.com/cards/2076308f-0f4e-4b31-9e75-c2965942e7d1/rulings
// returned an empty list on 2026-12-03 (response SHA-256
// 6959514f6cea4012b6cceb5fe573de3433c3927da3183236a64ab122bc02ef10).
// CR effective edition pinned for this run: 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca);
// read 106.1a-b, 106.3-6, 106.12-12a, 603.2-603.3d, 605.1b, and 605.4a. The
// tap must resolve a mana ability; the extra mana is added immediately for
// that player, using one type that the land produced.
func TestZhurTaaAncientCastsAndMirrorsLandProducedMana(t *testing.T) {
	runLandManaDoublerScenario(t, "6543b60c-12b0-4e69-9074-6a2b468c5234", "Zhur-Taa Ancient",
		[]mana.Color{mana.C, mana.C, mana.C, mana.R, mana.G}, false)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Mana Flare oracle 97159138-c34b-416e-b079-5c952383a243, printing revision
// a4bb303d-b230-430a-a2c3-f91a776de34e; Oracle text "Whenever a player taps a
// land for mana, that player adds one mana of any type that land produced."
// Scryfall rulings URI
// https://api.scryfall.com/cards/a4bb303d-b230-430a-a2c3-f91a776de34e/rulings
// returned three WotC rulings on 2026-12-03 (response SHA-256
// 9e646bf2fb619c0c43bcd15d9ce96b68c562eb5bd12d7c7aef583255bf1b72e8): if a
// land produces multiple types, choose one of those types; its mana isn't
// restricted by the land's restrictions or riders; the six types include C.
// CR effective edition pinned for this run: 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca);
// read 106.1a-b, 106.3-6, 106.12-12a, 603.2-603.3d, 605.1b, and 605.4a. The
// tap must resolve a mana ability; the extra mana is added immediately for
// that player, using one type that the land produced.
func TestManaFlareCastsAndMirrorsLandProducedMana(t *testing.T) {
	runLandManaDoublerScenario(t, "97159138-c34b-416e-b079-5c952383a243", "Mana Flare",
		[]mana.Color{mana.C, mana.C, mana.R}, false)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Heartbeat of Spring oracle f15911a5-f597-452e-a015-b115339f28fc, printing
// revision 8ccb1e59-b858-42cf-93f8-8a3badb3eaad; Oracle text "Whenever a player
// taps a land for mana, that player adds one mana of any type that land
// produced." Scryfall rulings URI
// https://api.scryfall.com/cards/8ccb1e59-b858-42cf-93f8-8a3badb3eaad/rulings
// returned three WotC rulings on 2026-12-03 (response SHA-256
// 111cbe3322bf3753e48b6d951e25e0d9d9525e9b528a34f54c15bfdda51da284): if a
// land produces multiple types, choose one of those types; its mana isn't
// restricted by the land's restrictions or riders; the six types include C.
// CR effective edition pinned for this run: 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca);
// read 106.1a-b, 106.3-6, 106.12-12a, 603.2-603.3d, 605.1b, and 605.4a. The
// tap must resolve a mana ability; the extra mana is added immediately for
// that player, using one type that the land produced.
func TestHeartbeatOfSpringCastsAndMirrorsLandProducedMana(t *testing.T) {
	runLandManaDoublerScenario(t, "f15911a5-f597-452e-a015-b115339f28fc", "Heartbeat of Spring",
		[]mana.Color{mana.C, mana.C, mana.G}, false)
}

type landManaDoublerChoicePolicy struct {
	simPassPolicy
	requests []game.ChoiceRequest
}

func (p *landManaDoublerChoicePolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	p.requests = append(p.requests, request)
	for _, option := range request.Options {
		if option.Label == string(mana.U) {
			return []int{option.Index}
		}
	}
	return request.DefaultSelection
}

func runLandManaDoublerScenario(t *testing.T, oracleID, name string, payment []mana.Color, castWithFlash bool) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	definition, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if definition.Name != name {
		t.Fatalf("exact %s lookup returned %q", name, definition.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	sourceID := addCardToHand(g, game.Player1, definition)
	for _, color := range payment {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	if castWithFlash {
		g.Turn.ActivePlayer = game.Player2
		g.Turn.Phase = game.PhasePrecombatMain
		g.Turn.Step = game.StepNone
		g.Turn.PriorityPlayer = game.Player1
	} else {
		setMainPhasePriority(g, game.Player1)
	}
	if !engine.applyAction(g, game.Player1, action.CastSpell(sourceID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast with its printed cost", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s cast left %d mana unspent; expected its exact printed cost to be paid", name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !simOnBattlefield(g, sourceID) {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}

	land := landManaDoublerScenarioLand()
	permanent := addCombatPermanent(g, game.Player2, land)
	setMainPhasePriority(g, game.Player2)
	choicePolicy := &landManaDoublerChoicePolicy{}
	policies := simPassPolicies()
	policies[game.Player2] = choicePolicy
	if !engine.applyActionWithChoices(g, game.Player2, action.ActivateAbility(permanent.ObjectID, 0, nil, 0), policies, &TurnLog{}) {
		t.Fatalf("the opponent could not tap a land for mana with %s on the battlefield", name)
	}

	if len(choicePolicy.requests) != 1 {
		t.Fatalf("%s requested %d mana choices, want exactly one", name, len(choicePolicy.requests))
	}
	request := choicePolicy.requests[0]
	if request.Kind != game.ChoiceResolution || request.Player != game.Player2 {
		t.Fatalf("%s choice = kind %v for player %v; want a resolution choice for the land's controller", name, request.Kind, request.Player)
	}
	choices := make(map[string]bool, len(request.Options))
	for _, option := range request.Options {
		choices[option.Label] = true
	}
	if len(choices) != 2 || !choices[string(mana.G)] || !choices[string(mana.U)] {
		t.Fatalf("%s offered mana choices %v; want only the two types the land produced", name, request.Options)
	}
	if got := g.Players[game.Player2].ManaPool.Amount(mana.G); got != 1 {
		t.Fatalf("%s produced %d green mana for the land's controller, want 1", name, got)
	}
	if got := g.Players[game.Player2].ManaPool.Amount(mana.U); got != 2 {
		t.Fatalf("%s produced %d blue mana for the land's controller, want 2 including the chosen extra mana", name, got)
	}
	if got := g.Players[game.Player2].ManaPool.Total(); got != 3 {
		t.Fatalf("%s produced %d total mana for the land's controller, want 3", name, got)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s gave %d mana to its controller instead of the player who tapped the land", name, got)
	}
	if !permanent.Tapped {
		t.Fatalf("%s's test land was not tapped for its mana ability", name)
	}
	if len(g.Stack.Objects()) != 0 {
		t.Fatalf("%s's mana trigger incorrectly used the stack", name)
	}
}

func landManaDoublerScenarioLand() *game.CardDef {
	ability := game.TapManaAbility(mana.G)
	ability.Text = "{T}: Add {G}{U}."
	ability.Content = game.Mode{Sequence: []game.Instruction{
		{Primitive: game.AddMana{Amount: game.Fixed(1), ManaColor: mana.G}},
		{Primitive: game.AddMana{Amount: game.Fixed(1), ManaColor: mana.U}},
	}}.Ability()
	return &game.CardDef{CardFace: game.CardFace{
		Name:          "Two-Type Land",
		Types:         []types.Card{types.Land},
		ManaAbilities: []game.ManaAbility{ability},
	}}
}
