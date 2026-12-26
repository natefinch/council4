package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Temporal Manipulation (oracle 6b6ac99a-7548-4cad-9fe5-ea611618ab9e,
// printing 6270b93e-8cd2-4668-982a-f4c4628da9d9) reads "{3}{U}{U}, Sorcery:
// Take an extra turn after this one." Its Scryfall record and rulings were
// checked on 2026-12-26 at https://api.scryfall.com/cards/6270b93e-8cd2-4668-982a-f4c4628da9d9
// and https://api.scryfall.com/cards/6270b93e-8cd2-4668-982a-f4c4628da9d9/rulings;
// the WotC ruling dated 2022-12-08 says multiple granted turns are taken in
// reverse creation order. Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// sections 500.7 and 608.2c/n require the turn to be added after this one and
// the spell's instructions to resolve before its ordinary graveyard move.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Capture of Jingzhou (oracle 89aa65d9-2502-40b0-90b6-b25a8e9f6155,
// printing f87d0298-f76b-4ea8-82c4-5861c4539d8b) reads "{3}{U}{U}, Sorcery:
// Take an extra turn after this one." Its current Scryfall record and empty
// rulings list were checked on 2026-12-26 at
// https://api.scryfall.com/cards/f87d0298-f76b-4ea8-82c4-5861c4539d8b and
// https://api.scryfall.com/cards/f87d0298-f76b-4ea8-82c4-5861c4539d8b/rulings.
// Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// sections 500.7 and 608.2c/n require the turn to be added after this one and
// the spell's instructions to resolve before its ordinary graveyard move.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Temporal Mastery (oracle 5c58b8e6-c572-461e-893e-a8c05f20ba17, printing
// 0f46a800-b443-461d-87e0-5587249a42d8) reads "{5}{U}{U}, Sorcery: Take an
// extra turn after this one. Exile Temporal Mastery. Miracle {1}{U} (You may
// cast this card for its miracle cost when you draw it if it's the first card
// you drew this turn.)" Its current Scryfall record and empty rulings list were
// checked on 2026-12-26 at
// https://api.scryfall.com/cards/0f46a800-b443-461d-87e0-5587249a42d8 and
// https://api.scryfall.com/cards/0f46a800-b443-461d-87e0-5587249a42d8/rulings.
// Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// sections 601.2b/f-h, 603.11, 608.2c/n, and 702.94a-b require the first-draw
// reveal/cast window, payment of its alternative miracle cost, and an extra
// turn followed by the card's printed exile instead of the normal graveyard move.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Temporal Trespass (oracle c216b924-88ac-4853-9e95-0c345c09eeb6, printing
// a08b7a1e-b404-41ea-875f-b3468501cb4b) reads "{8}{U}{U}{U}, Sorcery: Delve
// (Each card you exile from your graveyard while casting this spell pays for
// {1}.) Take an extra turn after this one. Exile Temporal Trespass." Its
// current Scryfall record and rulings were checked on 2026-12-26 at
// https://api.scryfall.com/cards/a08b7a1e-b404-41ea-875f-b3468501cb4b and
// https://api.scryfall.com/cards/a08b7a1e-b404-41ea-875f-b3468501cb4b/rulings;
// WotC rulings dated 2021-03-19 say delve pays generic mana only, does not
// change mana cost/value, and is not an alternative cost. Official
// Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// sections 500.7, 601.2f-h, 608.2c/n and 702.66a-c require delve to apply to
// generic mana in the locked total cost and the resolving spell to take its
// granted turn before exiling itself.

func TestExtraTurnSpells(t *testing.T) {
	for _, test := range []struct {
		name     string
		oracleID string
	}{
		{name: "Temporal Manipulation", oracleID: "6b6ac99a-7548-4cad-9fe5-ea611618ab9e"},
		{name: "Capture of Jingzhou", oracleID: "89aa65d9-2502-40b0-90b6-b25a8e9f6155"},
	} {
		t.Run(test.name, func(t *testing.T) {
			def, engine := registeredExtraTurnSpell(t, test.oracleID, test.name)
			g := extraTurnGame()
			card := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.U, 5)
			setMainPhasePriority(g, game.Player1)

			if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
				t.Fatalf("%s could not be cast for {3}{U}{U}", test.name)
			}
			spell, ok := g.Stack.Peek()
			if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
				spell.ManaSpentToCast != 5 || g.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatalf("%s cast = %+v, remaining mana %d; want payment of {3}{U}{U}",
					test.name, spell, g.Players[game.Player1].ManaPool.Total())
			}

			resolveStackWithTriggers(engine, g, [game.NumPlayers]PlayerAgent{})
			if !g.Players[game.Player1].Graveyard.Contains(card) {
				t.Fatalf("%s did not resolve to its owner's graveyard", test.name)
			}
			assertExtraTurnSpellResult(t, engine, g, test.name)
		})
	}
}

func TestTemporalMasteryMiracle(t *testing.T) {
	t.Run("Temporal Mastery", func(t *testing.T) {
		def, engine := registeredExtraTurnSpell(t, "5c58b8e6-c572-461e-893e-a8c05f20ba17", "Temporal Mastery")
		g := extraTurnGame()
		log := &TurnLog{}
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)
		setMainPhasePriority(g, game.Player1)
		card, _ := putMiracleOnStack(t, g, engine, def, log)

		miracleOffers := 0
		agents := [game.NumPlayers]PlayerAgent{}
		agents[game.Player1] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost") {
				miracleOffers++
				return []int{1}
			}
			return req.DefaultSelection
		})
		engine.resolveTopOfStackWithChoices(g, agents, log)
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
			spell.ManaSpentToCast != 2 || g.Players[game.Player1].ManaPool.Total() != 0 ||
			miracleOffers != 1 {
			t.Fatalf("Temporal Mastery miracle cast = %+v; offers=%d, mana=%d",
				spell, miracleOffers, g.Players[game.Player1].ManaPool.Total())
		}

		engine.resolveTopOfStackWithChoices(g, agents, log)
		if !g.Players[game.Player1].Exile.Contains(card) ||
			g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatal("Temporal Mastery did not exile itself after resolving")
		}
		assertExtraTurnSpellResult(t, engine, g, "Temporal Mastery")
	})
}

func TestTemporalTrespassDelve(t *testing.T) {
	t.Run("Temporal Trespass", func(t *testing.T) {
		def, engine := registeredExtraTurnSpell(t, "c216b924-88ac-4853-9e95-0c345c09eeb6", "Temporal Trespass")
		g := extraTurnGame()
		card := addCardToHand(g, game.Player1, def)
		var delveCards []id.ID
		for i := range 8 {
			delveCards = append(delveCards, addCardToGraveyard(g, game.Player1, &game.CardDef{
				CardFace: game.CardFace{Name: fmt.Sprintf("Delve card %d", i+1)},
			}))
		}
		g.Players[game.Player1].ManaPool.Add(mana.U, 3)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
			t.Fatal("Temporal Trespass could not be cast by delving eight cards and paying {U}{U}{U}")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
			spell.ManaSpentToCast != 3 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Temporal Trespass cast = %+v, remaining mana %d; want three blue mana plus delve",
				spell, g.Players[game.Player1].ManaPool.Total())
		}
		for _, delveCard := range delveCards {
			if !g.Players[game.Player1].Exile.Contains(delveCard) {
				t.Fatalf("delve card %d was not exiled to pay the generic cost", delveCard)
			}
		}

		resolveStackWithTriggers(engine, g, [game.NumPlayers]PlayerAgent{})
		if !g.Players[game.Player1].Exile.Contains(card) {
			t.Fatal("Temporal Trespass did not exile itself after resolving")
		}
		assertExtraTurnSpellResult(t, engine, g, "Temporal Trespass")
	})
}

func registeredExtraTurnSpell(t *testing.T, oracleID, name string) (*game.CardDef, *Engine) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact registry lookup for %s failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact registry lookup returned %q, want %q", def.Name, name)
	}
	return def, NewEngineWithPrograms(nil, registry.Programs())
}

func assertExtraTurnSpellResult(t *testing.T, engine *Engine, g *game.Game, name string) {
	t.Helper()
	if len(g.Turn.ExtraTurns) != 1 || g.Turn.ExtraTurns[0].Player != game.Player1 ||
		g.Turn.ExtraTurns[0].ID == 0 {
		t.Fatalf("%s extra turns = %+v, want one identified Player1 turn", name, g.Turn.ExtraTurns)
	}
	castingTurn := g.Turn.TurnNumber
	extraTurnID := g.Turn.ExtraTurns[0].ID
	engine.finishCurrentTurn(g, [game.NumPlayers]PlayerAgent{})
	if g.Turn.ActivePlayer != game.Player1 || g.Turn.TurnNumber != castingTurn+1 ||
		g.Turn.ExtraTurnID != extraTurnID {
		t.Fatalf("%s next turn = player %v turn %d extra %v, want its controller's extra turn",
			name, g.Turn.ActivePlayer, g.Turn.TurnNumber, g.Turn.ExtraTurnID)
	}
}
