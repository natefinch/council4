package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned printing revision 56f54fee-b48d-4582-8982-ca4c7b8ef553,
// Oracle ID ebb40a50-cfbc-4ec1-9c54-26a1bc2e7a6e, released 2026-04-24; {2}{U},
// Creature — Frog Wizard, 0/3. Oracle text: “Increment (Whenever you cast a
// spell, if the amount of mana you spent is greater than this creature's power
// or toughness, put a +1/+1 counter on this creature.) When this creature
// enters, surveil 2. (Look at the top two cards of your library, then put any
// number of them into your graveyard and the rest on top of your library in
// any order.)” The printing's Scryfall rulings URI
// https://api.scryfall.com/cards/56f54fee-b48d-4582-8982-ca4c7b8ef553/rulings
// returned five WotC rulings, all dated 2026-03-20: Increment compares actual
// mana spent with either power or toughness, only triggers/resolves while its
// permanent is a creature, and checks again on resolution; changed stats can
// switch which comparison qualifies, and failure of both comparisons then
// prevents the counter. The trigger resolves before its spell and still
// resolves if that spell leaves the stack. Read the official Wizards
// Comprehensive Rules effective 2026-09-25 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx,
// sections 601.2f-i, 603.2-4, 603.6a, 702.191a-b, 113.7a, 208.1/208.3,
// 122.1/122.1a, and 701.25a. They require recording actual paid mana before
// cast triggers; checking Increment when it triggers and resolves; an ETB
// ability when the permanent enters; creature status and current P/T comparisons;
// +1/+1 counters modifying both stats; and surveilling two cards before choosing
// which go to the graveyard and which remain atop the library.
const textbookTabulatorTestOracleID = "ebb40a50-cfbc-4ec1-9c54-26a1bc2e7a6e"

type textbookTabulatorChoiceAgent struct {
	simPassPolicy
	graveyardCard id.ID
	requests      []game.ChoiceRequest
}

func (a *textbookTabulatorChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	a.requests = append(a.requests, request)
	if request.Kind == game.ChoiceSurveil && request.Subject.Exists && request.Subject.Val.CardID == a.graveyardCard {
		return []int{1}
	}
	return request.DefaultSelection
}

func TestTextbookTabulatorScenario(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	tabulatorDef, err := registry.LookupOracleID(textbookTabulatorTestOracleID)
	if err != nil {
		t.Fatalf("exact Textbook Tabulator default-registry lookup failed: %v", err)
	}
	if tabulatorDef.Name != "Textbook Tabulator" {
		t.Fatalf("exact Textbook Tabulator lookup returned %q", tabulatorDef.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	topCard := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Tabulator top card"}})
	graveyardCard := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Tabulator surveilled card"}})
	tabulatorCard := addCardToHand(g, game.Player1, tabulatorDef)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(tabulatorCard, nil, 0, nil)) {
		t.Fatal("Textbook Tabulator could not be cast for {2}{U}")
	}
	cast, ok := g.Stack.Peek()
	if !ok || cast.SourceID != tabulatorCard || cast.ManaSpentToCast != 3 {
		t.Fatalf("Textbook Tabulator cast = %+v, want its spell with three mana spent", cast)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	tabulator := permanentForCard(g, tabulatorCard)
	if tabulator == nil {
		t.Fatal("Textbook Tabulator did not resolve onto the battlefield")
	}

	choices := &textbookTabulatorChoiceAgent{graveyardCard: graveyardCard}
	agents := simPassPolicies()
	agents[game.Player1] = choices
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
		t.Fatal("Textbook Tabulator's enters-the-battlefield ability was not put on the stack")
	}
	trigger, ok := g.Stack.Peek()
	if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != tabulator.ObjectID {
		t.Fatalf("Textbook Tabulator ETB stack object = %+v, want its surveil trigger", trigger)
	}
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if len(choices.requests) != 2 {
		t.Fatalf("Textbook Tabulator surveil offered %d choices, want 2", len(choices.requests))
	}
	if !g.Players[game.Player1].Graveyard.Contains(graveyardCard) || g.Players[game.Player1].Library.Contains(graveyardCard) {
		t.Fatal("Textbook Tabulator did not put the chosen surveilled card into its controller's graveyard")
	}
	if !g.Players[game.Player1].Library.Contains(topCard) || g.Players[game.Player1].Graveyard.Contains(topCard) {
		t.Fatal("Textbook Tabulator did not leave the unchosen surveilled card on top of its controller's library")
	}

	spellDef := &game.CardDef{CardFace: game.CardFace{
		Name:     "Two-mana instant",
		ManaCost: opt.Val(cost.Mana{cost.O(1), cost.U}),
		Types:    []types.Card{types.Instant},
	}}
	spellCard := addCardToHand(g, game.Player1, spellDef)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spellCard, nil, 0, nil)) {
		t.Fatal("could not cast the two-mana spell that should trigger Increment")
	}
	cast, ok = g.Stack.Peek()
	if !ok || cast.ManaSpentToCast != 2 {
		t.Fatalf("triggering spell cast = %+v, want two mana spent", cast)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("two mana spent against Textbook Tabulator's 0/3 did not trigger Increment")
	}
	trigger, ok = g.Stack.Peek()
	if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != tabulator.ObjectID {
		t.Fatalf("Textbook Tabulator Increment stack object = %+v, want its trigger above the spell", trigger)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := tabulator.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("Textbook Tabulator received %d +1/+1 counters, want 1", got)
	}
	if cast, ok := g.Stack.Peek(); !ok || cast.Kind != game.StackSpell {
		t.Fatal("the triggering instant did not remain below the resolved Increment ability")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if _, ok := g.Stack.Peek(); ok {
		t.Fatal("the triggering instant remained on the stack after resolution")
	}
}
