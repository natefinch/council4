package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

const wizardSRocketsTestOracleID = "755153b5-81b8-4ebc-b6f8-9296654fcaa4"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Wizard's Rockets Oracle ID 755153b5-81b8-4ebc-b6f8-9296654fcaa4, printing
// revision 1c6ed742-dfb1-41e2-8f19-184555109e34. The printing-specific Scryfall
// card response matched the pinned name, cost, type, and text; its rulings
// response returned two 2023-06-16 rulings: choose mana colors before the last
// ability draws, and the draw trigger fires whenever the artifact goes from
// battlefield to graveyard. Responses are retained in
// .cardwork/source/wizards-rockets-card.json and
// .cardwork/source/wizards-rockets-rulings.json.
// Read the official Comprehensive Rules effective 2026-09-25 from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (local copy: .cardwork/source/MagicCompRules-20260925.pdf), sections 106.1a-b,
// 106.3-4, 107.3a, 118.2-3, 602.2a-b, 605.1a, 605.3a-c, 603.3, 603.6c-d,
// 614.1d, 121.1, and 701.21a. These require the announced X to be paid as the
// activation cost and reused for mana in chosen colors, the tap and sacrifice
// costs, immediate mana-ability resolution, an entry-tapped replacement, and
// the battlefield-to-graveyard draw trigger. Prior art checked: Teferi's Isle,
// Green Mana Battery, Worldgorger Dragon, and combination-mana validation.
func TestWizardsRocketsXManaAbility(t *testing.T) {
	t.Run("Wizard's Rockets", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID(wizardSRocketsTestOracleID)
		if err != nil {
			t.Fatalf("exact Wizard's Rockets registry lookup failed: %v", err)
		}
		if def.Name != "Wizard's Rockets" {
			t.Fatalf("exact Wizard's Rockets lookup returned %q", def.Name)
		}

		engine := NewEngine(nil)
		g := mainPhaseGame(game.Player1)
		cardID := addCardToHand(g, game.Player1, def)
		firstDrawID := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "First draw for Wizard's Rockets"}})
		secondDrawID := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Second draw for Wizard's Rockets"}})
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("could not cast Wizard's Rockets for {1}")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after casting = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		source, ok := findPermanentByCardID(g, cardID)
		if !ok || !source.Tapped {
			t.Fatal("Wizard's Rockets did not enter the battlefield tapped")
		}

		g.Turn.ActivePlayer = game.Player1
		g.Turn.PriorityPlayer = game.Player1
		engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		if source.Tapped {
			t.Fatal("Wizard's Rockets did not untap during its controller's next untap step")
		}
		firstDrawn := g.Players[game.Player1].Hand.Contains(firstDrawID)
		secondDrawn := g.Players[game.Player1].Hand.Contains(secondDrawID)
		if firstDrawn == secondDrawn {
			t.Fatal("the next-turn draw did not draw exactly one card")
		}
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		setMainPhasePriority(g, game.Player1)
		agents := [game.NumPlayers]PlayerAgent{
			game.Player1: &choiceOnlyAgent{choices: [][]int{{1, 3}}},
		}
		activation := action.ActivateAbility(source.ObjectID, 0, nil, 2)
		legal := engine.legalActions(g, game.Player1)
		if !actionsContain(legal, activation) {
			if !actionsContain(legal, action.ActivateAbility(source.ObjectID, 0, nil, 0)) {
				t.Fatalf("neither X=2 nor X=0 mana-ability activation is legal; legal actions = %v", legal)
			}
			t.Fatal("X=2 mana-ability activation is missing although X=0 is offered")
		}
		if !engine.applyActionWithChoices(g, game.Player1, activation, agents, &TurnLog{}) {
			t.Fatal("could not pay {X}={2}, tap, and sacrifice Wizard's Rockets")
		}
		if g.Players[game.Player1].Hand.Contains(firstDrawID) != firstDrawn ||
			g.Players[game.Player1].Hand.Contains(secondDrawID) != secondDrawn {
			t.Fatal("draw trigger resolved before mana-color choices were completed")
		}
		if g.Stack.Size() != 0 {
			t.Fatalf("mana ability stack size = %d, want 0", g.Stack.Size())
		}
		if g.Players[game.Player1].ManaPool.Total() != 2 ||
			g.Players[game.Player1].ManaPool.Amount(mana.U) != 1 ||
			g.Players[game.Player1].ManaPool.Amount(mana.R) != 1 ||
			g.Players[game.Player1].ManaPool.Amount(mana.W) != 0 ||
			g.Players[game.Player1].ManaPool.Amount(mana.B) != 0 ||
			g.Players[game.Player1].ManaPool.Amount(mana.G) != 0 ||
			g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 {
			t.Fatalf("mana pool after activation = %+v, want one blue and one red", g.Players[game.Player1].ManaPool)
		}
		if _, ok := findPermanentByCardID(g, cardID); ok ||
			!g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("Wizard's Rockets did not leave the battlefield for its owner's graveyard")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
			t.Fatal("Wizard's Rockets did not create exactly one graveyard-entry draw trigger")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Hand.Contains(firstDrawID) ||
			!g.Players[game.Player1].Hand.Contains(secondDrawID) {
			t.Fatal("Wizard's Rockets draw trigger did not draw the remaining library card")
		}
	})
}
