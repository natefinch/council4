package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing revision 56f54fee-b48d-4582-8982-ca4c7b8ef553, Oracle ID
// ebb40a50-cfbc-4ec1-9c54-26a1bc2e7a6e, Textbook Tabulator, Secrets of
// Strixhaven #70: {2}{U}, Creature — Frog Wizard, 0/3; Increment (Whenever
// you cast a spell, if the amount of mana you spent is greater than this
// creature's power or toughness, put a +1/+1 counter on this creature.) When
// this creature enters, surveil 2. (Look at the top two cards of your library,
// then put any number of them into your graveyard and the rest on top of your
// library in any order.)
// https://api.scryfall.com/cards/56f54fee-b48d-4582-8982-ca4c7b8ef553/rulings
// was retrieved 2026-12-16 and returned five WotC rulings dated 2026-03-20.
// They require the strict mana-spent comparison to either current stat at cast
// and again on resolution; only a creature triggers or receives the counter;
// a changed lower stat may switch from power to toughness; and the trigger
// resolves before, independently of, the spell that caused it.
// The official Wizards Comprehensive Rules effective 2026-11-06 (the run's
// rules pin), https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// were read at 601.2f-i, 603.2c-3a, 603.4, 702.191a-b, 107.1b, 208.1/208.3,
// 113.7a, 122.1/122.1a, 613.4c, and 701.25a-d. They require actual total mana
// payment before cast triggers, one trigger per cast under the intervening-if
// check, current signed power/toughness and creature status at both checks,
// +1/+1 counters modifying both stats, and surveil moving any chosen subset
// of the looked-at cards to the graveyard while the rest stay on top.
const textbookTabulatorTestOracleID = "ebb40a50-cfbc-4ec1-9c54-26a1bc2e7a6e"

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
	kept := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Top after surveil"}})
	binned := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Surveilled card"}})
	tabulatorID := addCardToHand(g, game.Player1, tabulatorDef)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(tabulatorID, nil, 0, nil)) {
		t.Fatal("Textbook Tabulator could not be cast for {2}{U}")
	}
	tabulatorSpell, ok := g.Stack.Peek()
	if !ok || tabulatorSpell.SourceID != tabulatorID || tabulatorSpell.ManaSpentToCast != 3 {
		t.Fatalf("Textbook Tabulator cast = %+v, want its spell with three mana spent", tabulatorSpell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	tabulator := permanentForCard(g, tabulatorID)
	if tabulator == nil {
		t.Fatal("Textbook Tabulator did not resolve onto the battlefield")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Textbook Tabulator's enter trigger was not put on the stack")
	}
	enterTrigger, ok := g.Stack.Peek()
	if !ok || enterTrigger.Kind != game.StackTriggeredAbility || enterTrigger.SourceID != tabulator.ObjectID {
		t.Fatal("Textbook Tabulator's surveil trigger was not above the resolved creature")
	}
	choices := &choiceOnlyAgent{choices: [][]int{{1}, {0}}}
	surveilLog := &TurnLog{}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{choices}, surveilLog)
	library := g.Players[game.Player1].Library.All()
	if len(surveilLog.Choices) != 2 || !g.Players[game.Player1].Graveyard.Contains(binned) ||
		len(library) != 1 || library[0] != kept {
		t.Fatalf("surveil choices = %d, graveyard has binned card = %v, library = %v; want one card in graveyard and the other on top",
			len(surveilLog.Choices), g.Players[game.Player1].Graveyard.Contains(binned), library)
	}

	triggeringSpell := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:     "Four-mana Increment scenario spell",
		ManaCost: opt.Val(cost.Mana{cost.O(4)}),
		Types:    []types.Card{types.Sorcery},
	}})
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 4)
	if !engine.applyAction(g, game.Player1, action.CastSpell(triggeringSpell, nil, 0, nil)) {
		t.Fatal("four-mana scenario spell could not be cast")
	}
	castSpell, ok := g.Stack.Peek()
	if !ok || castSpell.SourceID != triggeringSpell || castSpell.ManaSpentToCast != 4 {
		t.Fatalf("scenario spell cast = %+v, want four mana spent", castSpell)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Increment did not trigger when four mana exceeded Textbook Tabulator's 0/3")
	}
	increment, ok := g.Stack.Peek()
	if !ok || increment.Kind != game.StackTriggeredAbility || increment.SourceID != tabulator.ObjectID {
		t.Fatal("Increment was not stacked above its triggering spell")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := tabulator.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("Increment put %d +1/+1 counters on Textbook Tabulator, want 1", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if g.Stack.Size() != 0 {
		t.Fatalf("stack size after scenario = %d, want 0", g.Stack.Size())
	}
}
