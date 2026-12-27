package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Memory Leak, Oracle ID 256d884f-5dea-4906-a53d-cf14d43e6bc8, printing
// 3b45a493-a1c2-430e-a45c-abc1ba554877: "{2}{B}, Sorcery. Target opponent
// reveals their hand. You choose a nonland card from that player's graveyard
// or hand and exile it. Cycling {1} ({1}, Discard this card: Draw a card.)"
// https://api.scryfall.com/cards/3b45a493-a1c2-430e-a45c-abc1ba554877
// returned this exact text on 2026-12-27; its rulings endpoint
// https://api.scryfall.com/cards/3b45a493-a1c2-430e-a45c-abc1ba554877/rulings
// returned an empty data list. Official Comprehensive Rules effective
// November 6, 2026, https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// read 115.1a, 307.1, 400.2, 406.1-2, 601.2c/f-h, 602.2a-b, 608.2b-d,
// 701.20a-b, 702.29a, and 121.1. These require an opponent target selected
// while casting the sorcery, a later resolution-time choice from that
// opponent's nonland hand or graveyard cards, a move to exile, and Cycling
// {1} as a hand-only activated ability that discards Memory Leak and draws.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Never Happened, Oracle ID ec4a1a8d-4071-40e9-812e-42c746180d99, printing
// 289d3746-9e54-4983-9daa-f1a7afbdedad: "{2}{B}, Sorcery. Target opponent
// reveals their hand. You choose a nonland card from that player's graveyard
// or hand and exile it." https://api.scryfall.com/cards/289d3746-9e54-4983-9daa-f1a7afbdedad
// returned this exact text on 2026-12-27; its rulings endpoint
// https://api.scryfall.com/cards/289d3746-9e54-4983-9daa-f1a7afbdedad/rulings
// returned an empty data list. The same official November 6, 2026 rules
// document and hash above; read 115.1a, 307.1, 400.2, 406.1-2, 601.2c/f-h,
// 608.2b-d, and 701.20a-b. These require an opponent target selected while
// casting the sorcery, then a resolution-time choice of one of that opponent's
// nonland hand or graveyard cards to exile.
func TestHandGraveyardExileSpells(t *testing.T) {
	t.Run("Memory Leak", func(t *testing.T) {
		testHandGraveyardExile(t, "Memory Leak", "256d884f-5dea-4906-a53d-cf14d43e6bc8", zone.Graveyard, true)
	})
	t.Run("Never Happened", func(t *testing.T) {
		testHandGraveyardExile(t, "Never Happened", "ec4a1a8d-4071-40e9-812e-42c746180d99", zone.Hand, false)
	})
}

func testHandGraveyardExile(t *testing.T, name, oracleID string, chosenZone zone.Type, testCycling bool) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID lookup returned %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	handLand := addCardToHand(g, game.Player2, revealHandLand())
	handSpell := addCardToHand(g, game.Player2, evidenceCard(name+" hand card", 2))
	otherHandSpell := addCardToHand(g, game.Player2, evidenceCard(name+" other hand card", 1))
	graveyardLand := addCardToGraveyard(g, game.Player2, revealHandLand())
	graveyardSpell := addCardToGraveyard(g, game.Player2, evidenceCard(name+" graveyard card", 3))
	handBefore := slices.Clone(g.Players[game.Player2].Hand.All())
	spellID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		spellID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
	)) {
		t.Fatalf("%s could not be cast for {2}{B} targeting an opponent", name)
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.B) != 0 {
		t.Fatalf("%s did not pay its {2}{B} cost", name)
	}

	chosenID, chosenLabel := handSpell, name+" hand card (Hand)"
	if chosenZone == zone.Graveyard {
		chosenID, chosenLabel = graveyardSpell, name+" graveyard card (Graveyard)"
	}
	asked := 0
	chooser := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		asked++
		if req.Player != game.Player1 || req.Kind != game.ChoiceZoneSelection || req.Private ||
			req.MinChoices != 1 || req.MaxChoices != 1 || len(req.Options) != 3 {
			t.Fatalf("%s did not offer one mandatory choice among only the nonland cards: %+v", name, req)
		}
		labels := make([]string, len(req.Options))
		for index, option := range req.Options {
			labels[index] = option.Label
		}
		slices.Sort(labels)
		want := []string{name + " hand card (Hand)", name + " other hand card (Hand)", name + " graveyard card (Graveyard)"}
		slices.Sort(want)
		if !slices.Equal(labels, want) {
			t.Fatalf("%s choice options = %v, want %v", name, labels, want)
		}
		for _, viewer := range []game.PlayerID{game.Player1, game.Player3, game.Player4} {
			if got := cardViewNames(t, NewObservation(g, viewer).HandOf(game.Player2)); !slices.Equal(got, cardNames(g, handBefore)) {
				t.Fatalf("player %d did not see %s's whole revealed hand: %v", viewer, name, got)
			}
		}
		for index, option := range req.Options {
			if option.Label == chosenLabel {
				return []int{index}
			}
		}
		t.Fatalf("%s choice did not include %q", name, chosenLabel)
		return nil
	}}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{chooser}, &TurnLog{})

	if asked != 1 {
		t.Fatalf("%s asked %d choices, want one", name, asked)
	}
	if !g.Players[game.Player2].Exile.Contains(chosenID) {
		t.Fatalf("%s did not exile the chosen nonland card from %s", name, chosenZone)
	}
	if g.Players[game.Player2].Exile.Contains(handLand) || g.Players[game.Player2].Exile.Contains(graveyardLand) {
		t.Fatalf("%s exiled a land card", name)
	}
	if !g.Players[game.Player2].Hand.Contains(handLand) || !g.Players[game.Player2].Graveyard.Contains(graveyardLand) {
		t.Fatalf("%s moved a land card instead of leaving it in its original zone", name)
	}
	if chosenZone == zone.Hand && (!g.Players[game.Player2].Graveyard.Contains(graveyardSpell) ||
		!g.Players[game.Player2].Hand.Contains(otherHandSpell)) {
		t.Fatalf("%s moved an unchosen card", name)
	}
	if chosenZone == zone.Graveyard && (!g.Players[game.Player2].Hand.Contains(handSpell) ||
		!g.Players[game.Player2].Hand.Contains(otherHandSpell)) {
		t.Fatalf("%s moved an unchosen card", name)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("resolved %s did not go to its owner's graveyard", name)
	}

	if !testCycling {
		return
	}
	cycledID := addCardToHand(g, game.Player1, def)
	drawnID := addCardToLibrary(g, game.Player1, evidenceCard("Memory Leak cycling draw", 1))
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)
	cycle := action.ActivateAbility(cycledID, 1, nil, 0)
	legal := engine.legalActions(g, game.Player1)
	if !actionsContain(legal, cycle) {
		t.Fatalf("Memory Leak cycling was not legal for {1}; actions=%v", legal)
	}
	if !engine.applyAction(g, game.Player1, cycle) {
		t.Fatal("Memory Leak cycling was legal but could not be applied for {1}")
	}
	if !g.Players[game.Player1].Graveyard.Contains(cycledID) ||
		g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 {
		t.Fatal("cycling did not pay {1} and discard Memory Leak")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Hand.Contains(drawnID) {
		t.Fatal("cycling Memory Leak did not draw a card")
	}
}
