package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Oracle fe4aa72b-f176-461a-aca0-1519721609b2, printing de4f53fc-69d7-49fb-885b-4cc02bf5facc
// (Fifth Edition, released 1997-03-24), Truce, Instant {2}{W}; "Each player may draw up to two
// cards. For each card less than two a player draws this way, that player gains 2 life."
// Rulings URL https://api.scryfall.com/cards/de4f53fc-69d7-49fb-885b-4cc02bf5facc/rulings
// retrieved 2026-12-25: empty list.
// Official Comprehensive Rules effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// Current official rules page https://magic.wizards.com/en/rules links this document;
// the retained local copy in .cardwork/sources/MagicCompRules-20261106.txt has SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 304.1-2, 601.2a/e/f-i, 608.2c-e, 101.4, 119.3, 121.2b-c, and 121.3-4: cast the instant
// with priority and pay its printed cost before resolution; make affected-player choices in APNAP
// order before processing draws; respect the active per-turn draw cap for a multiple-card choice;
// apply each stated life gain; an empty-library draw choice is allowed and loses at next priority.
// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Oracle ffe6371c-d137-4062-8c6e-6e9794ab25bc, printing 5f6ee294-7dbb-4872-81d1-c69c7337cf9f
// (Portal, released 1997-05-01), Temporary Truce, Sorcery {1}{W}; "Each player may draw up to two
// cards. For each card less than two a player draws this way, that player gains 2 life."
// Rulings URL https://api.scryfall.com/cards/5f6ee294-7dbb-4872-81d1-c69c7337cf9f/rulings
// retrieved 2026-12-25: empty list.
// Official Comprehensive Rules effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// Current official rules page https://magic.wizards.com/en/rules links this document;
// the retained local copy in .cardwork/sources/MagicCompRules-20261106.txt has SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 307.1-2, 601.2a/e/f-i, 608.2c-e, 101.4, 119.3, 121.2b-c, and 121.3-4: cast the sorcery
// with priority during its controller's main phase and an empty stack, paying its printed cost;
// make affected-player choices in APNAP order before processing draws; respect the active per-turn
// draw cap for a multiple-card choice; apply each stated life gain; empty-library loss waits for
// next priority.
func TestTruceDrawOrLife(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	for _, tc := range []struct {
		subtest     string
		name        string
		oracleID    string
		genericCost int
	}{
		{
			subtest:     "Truce",
			name:        "Truce",
			oracleID:    "fe4aa72b-f176-461a-aca0-1519721609b2",
			genericCost: 2,
		},
		{
			subtest:     "Temporary_Truce",
			name:        "Temporary Truce",
			oracleID:    "ffe6371c-d137-4062-8c6e-6e9794ab25bc",
			genericCost: 1,
		},
	} {
		t.Run(tc.subtest, func(t *testing.T) {
			def, err := registry.LookupOracleID(tc.oracleID)
			if err != nil || def == nil || def.Name != tc.name {
				t.Fatalf("exact %s registry lookup = %v, %v", tc.name, def, err)
			}

			for _, chosenDraws := range []int{0, 1, 2} {
				t.Run(fmt.Sprintf("choose_%d", chosenDraws), func(t *testing.T) {
					g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
					setMainPhasePriority(g, game.Player1)

					drawLimitPermanent(g, game.Player1, game.PlayerOpponent, 1)
					addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Prior draw"}})
					if !NewEngine(nil).drawCards(g, game.Player2, 1, simPassPolicies(), &TurnLog{}) {
						t.Fatal("setup draw did not use Player 2's one-card allowance")
					}
					for i := range 2 {
						addCardToLibrary(g, game.Player1, &game.CardDef{
							CardFace: game.CardFace{Name: fmt.Sprintf("Draw %d", i+1)},
						})
					}

					engine := NewEngineWithPrograms(nil, registry.Programs())
					cardID := addCardToHand(g, game.Player1, def)
					g.Players[game.Player1].ManaPool.Add(mana.C, tc.genericCost)
					g.Players[game.Player1].ManaPool.Add(mana.W, 1)
					if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
						t.Fatalf("casting %s for its printed mana cost was rejected", tc.name)
					}
					if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
						t.Fatalf("%s left %d mana after paying its printed cost", tc.name, got)
					}

					policy := &truceDrawLifeChoicePolicy{
						playerOneDraws: chosenDraws,
						requests:       make(map[game.PlayerID]game.ChoiceRequest),
						selected:       make(map[game.PlayerID]int),
					}
					policies := simPassPolicies()
					policies[game.Player1] = policy
					policies[game.Player2] = policy
					engine.resolveTopOfStackWithChoices(g, policies, &TurnLog{})

					assertTruceChoiceMaximum(t, policy.requests, game.Player1, 2)
					assertTruceChoiceMaximum(t, policy.requests, game.Player2, 0)
					if got := policy.selected[game.Player1]; got != chosenDraws {
						t.Errorf("Player 1 chose %d cards, want %d", got, chosenDraws)
					}
					if got := policy.selected[game.Player2]; got != 0 {
						t.Errorf("Player 2 chose %d cards at the exhausted draw limit, want 0", got)
					}
					if got, want := g.Players[game.Player1].Hand.Size(), chosenDraws; got != want {
						t.Errorf("Player 1 hand size = %d, want %d cards drawn", got, want)
					}
					if got := g.Players[game.Player2].Hand.Size(); got != 1 {
						t.Errorf("Player 2 hand size = %d, want only the card drawn before the spell", got)
					}
					if got, want := g.Players[game.Player1].Life, 40+2*(2-chosenDraws); got != want {
						t.Errorf("Player 1 life = %d, want %d for drawing %d cards", got, want, chosenDraws)
					}
					if got := g.Players[game.Player2].Life; got != 44 {
						t.Errorf("Player 2 life = %d, want 44 after being unable to draw and gaining 4", got)
					}
				})
			}
		})
	}
}

type truceDrawLifeChoicePolicy struct {
	simPassPolicy
	playerOneDraws int
	requests       map[game.PlayerID]game.ChoiceRequest
	selected       map[game.PlayerID]int
}

func (p *truceDrawLifeChoicePolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind != game.ChoiceNumber {
		return request.DefaultSelection
	}
	p.requests[request.Player] = request

	selected := p.playerOneDraws
	if request.Player == game.Player2 && request.NumberRange.Exists && request.NumberRange.Val.Maximum.Exists {
		selected = request.NumberRange.Val.Maximum.Val
	}
	p.selected[request.Player] = selected
	return []int{selected}
}

func assertTruceChoiceMaximum(
	t *testing.T,
	requests map[game.PlayerID]game.ChoiceRequest,
	player game.PlayerID,
	want int,
) {
	t.Helper()
	request, ok := requests[player]
	if !ok {
		t.Fatalf("Player %v did not receive the card's draw-number choice", player)
	}
	if !request.NumberRange.Exists || !request.NumberRange.Val.Maximum.Exists ||
		request.NumberRange.Val.Maximum.Val != want {
		t.Errorf("Player %v draw-choice maximum = %v, want %d", player, request.NumberRange, want)
	}
}
