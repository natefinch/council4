package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Variable Chaser // Arc of Fortune (Oracle
// 67c603cc-ad66-4a1c-8386-5901c9c01bfb, printing
// e3afedb1-bf9d-4e31-9700-433514cc29b1) is a {2}{U} 2/3 Human Wizard with
// "Flying, prowess\nThis creature enters prepared. (While it's prepared, you
// may cast a copy of its spell. Doing so unprepares it.)"; its {2}{U} sorcery
// prepare spell reads "Each player may discard their hand and draw seven
// cards." Its rulings URI
// https://api.scryfall.com/cards/e3afedb1-bf9d-4e31-9700-433514cc29b1/rulings
// retrieved 2026-12-27 and returned 15 WotC rulings dated 2026-08-21. The
// relevant preparation rulings require the copy to persist only while the
// permanent is prepared, allow its controller to cast it, and remove prepared
// as casting begins.
// Raphael's Technique (Oracle f58a5f8b-254c-4206-bdbe-55a23798ed2d, printing
// 7ce8b00f-5a4f-4206-8eb3-e79308e91f47) is a {4}{R}{R} instant with "Sneak
// {2}{R} (You may cast this spell for {2}{R} if you also return an unblocked
// attacker you control to hand during the declare blockers step.)\nEach player
// may discard their hand and draw seven cards." Its rulings URI
// https://api.scryfall.com/cards/7ce8b00f-5a4f-4206-8eb3-e79308e91f47/rulings
// retrieved 2026-12-27 and returned four WotC rulings dated 2026-01-27,
// including that a player may choose to discard a zero-card hand.
// The official rules page https://magic.wizards.com/en/rules links the current
// Comprehensive Rules effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/sources/MagicCompRules-20261106.txt,
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 101.4-.4b, 117.1a, 118.9a,c, 304.1, 307.1, 509.1h/.2, 601.2a-i,
// 608.2c-f, 701.9a-c, 121.1-.4, 702.190a, and 723.1-.4. These require
// resolution-time choices in APNAP order before the actions, discards moving
// cards to their owners' graveyards, seven individual draws with APNAP draw
// order, ordinary instant/sorcery timing and costs, Sneak's optional cost and
// return, and preparation copies that become unprepared when cast.
func TestOptionalWheelCards(t *testing.T) {
	t.Run("VariableChaserArcOfFortune", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("67c603cc-ad66-4a1c-8386-5901c9c01bfb")
		if err != nil || def == nil || def.Name != "Variable Chaser" ||
			def.Alternate.Val.Name != "Arc of Fortune" {
			t.Fatalf("exact Variable Chaser // Arc of Fortune registry lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g, libraryCards, handCards := newOptionalWheelGame(t)

		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Variable Chaser did not cast for {2}{U}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Variable Chaser did not pay {2}{U}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		permanent := permanentForCard(g, cardID)
		if permanent == nil || !permanent.Prepared ||
			!hasKeyword(g, permanent, game.Flying) || !hasKeyword(g, permanent, game.Prowess) {
			t.Fatalf("Variable Chaser = %+v; want flying, prowess, and prepared", permanent)
		}

		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		preparedCast := action.CastSpellFaceFromZone(
			cardID, zone.Battlefield, game.FaceAlternate, nil, 0, nil,
		)
		if !engine.applyAction(g, game.Player1, preparedCast) {
			t.Fatal("Arc of Fortune's prepared copy did not cast for {2}{U}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 || permanent.Prepared {
			t.Fatal("casting Arc of Fortune failed to pay {2}{U} or unprepare Variable Chaser")
		}
		stacked, ok := g.Stack.Peek()
		if !ok || !stacked.Copy || stacked.SourceZone != zone.Exile || stacked.SourceCardID != cardID {
			t.Fatalf("Arc of Fortune stack object = %+v; want its prepared copy cast from exile", stacked)
		}
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("casting Arc of Fortune did not trigger Variable Chaser's prowess")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		assertCreaturePowerToughness(t, g, permanent, 3, 4)
		if _, ok := g.Stack.Peek(); !ok {
			t.Fatal("Arc of Fortune left the stack before resolving its spell")
		}
		resolveOptionalWheel(t, engine, g, libraryCards, handCards)
	})

	t.Run("RaphaelsTechnique", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("f58a5f8b-254c-4206-bdbe-55a23798ed2d")
		if err != nil || def == nil || def.Name != "Raphael's Technique" {
			t.Fatalf("exact Raphael's Technique registry lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g, libraryCards, handCards := newOptionalWheelGame(t)

		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.R, 2)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Raphael's Technique did not cast for {4}{R}{R}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Raphael's Technique did not pay {4}{R}{R}")
		}

		resolveOptionalWheel(t, engine, g, libraryCards, handCards)
		if !g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("resolved Raphael's Technique is not in its owner's graveyard")
		}
	})
}

func newOptionalWheelGame(t *testing.T) (
	*game.Game,
	map[game.PlayerID][]id.ID,
	map[game.PlayerID][]id.ID,
) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)

	libraries := make(map[game.PlayerID][]id.ID, game.NumPlayers)
	for _, player := range []game.PlayerID{
		game.Player1, game.Player2, game.Player3, game.Player4,
	} {
		for i := range 8 {
			libraries[player] = append(libraries[player], addCardToLibrary(g, player, &game.CardDef{
				CardFace: game.CardFace{Name: fmt.Sprintf("Optional wheel draw %d", i+1)},
			}))
		}
	}

	hands := map[game.PlayerID][]id.ID{
		game.Player2: {
			addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player 2 card one"}}),
			addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player 2 card two"}}),
		},
		game.Player3: {
			addCardToHand(g, game.Player3, &game.CardDef{CardFace: game.CardFace{Name: "Player 3 card"}}),
		},
		game.Player4: {
			addCardToHand(g, game.Player4, &game.CardDef{CardFace: game.CardFace{Name: "Player 4 card"}}),
		},
	}
	return g, libraries, hands
}

func resolveOptionalWheel(
	t *testing.T,
	engine *Engine,
	g *game.Game,
	libraryCards map[game.PlayerID][]id.ID,
	handCards map[game.PlayerID][]id.ID,
) {
	t.Helper()
	var requests []game.ChoiceRequest
	accepts := map[game.PlayerID]bool{
		game.Player1: true,
		game.Player2: true,
		game.Player3: false,
		game.Player4: true,
	}
	var agents [game.NumPlayers]PlayerAgent
	players := []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4}
	for _, player := range players {
		agents[player] = &optionalWheelChoiceAgent{
			accept:   accepts[player],
			requests: &requests,
		}
	}
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

	if len(requests) != len(players) {
		t.Fatalf("received %d choice requests, want one for each player", len(requests))
	}
	for i, player := range players {
		request := requests[i]
		if request.Player != player {
			t.Fatalf("choice order = %v, want APNAP order %v", choiceRequestPlayers(requests), players)
		}
		if request.Kind != game.ChoiceMay || request.DecisionKind != game.DecisionRules ||
			request.Prompt != "Discard your hand and draw seven cards?" ||
			len(request.Options) != 2 || request.Options[0].Index != 0 ||
			request.Options[0].Label != "No" || request.Options[1].Index != 1 ||
			request.Options[1].Label != "Yes" || len(request.DefaultSelection) != 1 ||
			request.DefaultSelection[0] != 0 {
			t.Errorf("Player %d received incorrect optional discard/draw request: %+v", player, request)
		}
	}
	for _, player := range players {
		accepted := accepts[player]
		drawn, remaining := 0, 0
		for _, cardID := range libraryCards[player] {
			if g.Players[player].Hand.Contains(cardID) {
				drawn++
			}
			if g.Players[player].Library.Contains(cardID) {
				remaining++
			}
		}
		if accepted && (drawn != 7 || remaining != 1) {
			t.Errorf("Player %d accepted: %d cards drawn, %d remain in library; want 7 and 1",
				player, drawn, remaining)
		}
		if !accepted && (drawn != 0 || remaining != 8) {
			t.Errorf("Player %d declined: %d cards drawn, %d remain in library; want 0 and 8",
				player, drawn, remaining)
		}
		for _, cardID := range handCards[player] {
			inHand := g.Players[player].Hand.Contains(cardID)
			inGraveyard := g.Players[player].Graveyard.Contains(cardID)
			if accepted && (inHand || !inGraveyard) {
				t.Errorf("Player %d's accepted hand card %v: hand=%v graveyard=%v",
					player, cardID, inHand, inGraveyard)
			}
			if !accepted && (!inHand || inGraveyard) {
				t.Errorf("Player %d's declined hand card %v: hand=%v graveyard=%v",
					player, cardID, inHand, inGraveyard)
			}
		}
	}
}

func choiceRequestPlayers(requests []game.ChoiceRequest) []game.PlayerID {
	players := make([]game.PlayerID, len(requests))
	for i, request := range requests {
		players[i] = request.Player
	}
	return players
}

type optionalWheelChoiceAgent struct {
	accept   bool
	requests *[]game.ChoiceRequest
}

func (optionalWheelChoiceAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *optionalWheelChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	*a.requests = append(*a.requests, request)
	if a.accept {
		return []int{1}
	}
	return []int{0}
}
