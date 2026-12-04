package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: live Scryfall printing 4f16a1c2-0a80-45e4-b025-3aa0c0b03812,
// Oracle ID 5f5fe039-4be4-42ae-9fa4-4392328aa665, released 2026-04-24; it
// matches the pinned corpus. Oracle text: “Increment (Whenever you cast a
// spell, if the amount of mana you spent is greater than this creature's power
// or toughness, put a +1/+1 counter on this creature.) {T}: Add an amount of
// {G} equal to this creature's power.”
// The current rulings URI
// https://api.scryfall.com/cards/4f16a1c2-0a80-45e4-b025-3aa0c0b03812/rulings
// returned five WotC rulings dated 2026-03-20: Increment only triggers and
// resolves while its permanent is a creature; the actual mana spent is checked
// against either current stat when the spell is cast and checked again when the
// trigger resolves; a changing power/toughness may switch which stat qualifies;
// the comparison must be strictly greater than at least one stat; and the
// trigger resolves before the spell and still resolves if that spell is
// countered or leaves the stack.
// The verified official Wizards CR 2026-09-25 document
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx)
// was read at 601.2f-i, 603.2-4, 605.1a, 605.3a-c, 702.191a-b, 107.1b,
// 208.1, 208.3, and 122.1. These govern total mana paid/cast timing, the
// trigger and its intervening-if recheck, mana-ability activation, Increment's
// power-or-toughness comparison, creature characteristics, and +1/+1 counters.
const topiaryLecturerTestOracleID = "5f5fe039-4be4-42ae-9fa4-4392328aa665"

func TestTopiaryLecturerScenario(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	lecturerDef, err := registry.LookupOracleID(topiaryLecturerTestOracleID)
	if err != nil {
		t.Fatalf("exact Topiary Lecturer default-registry lookup failed: %v", err)
	}
	if lecturerDef.Name != "Topiary Lecturer" {
		t.Fatalf("exact Topiary Lecturer lookup returned %q", lecturerDef.Name)
	}
	disenchantDef := registry.Lookup("Disenchant")
	if disenchantDef == nil {
		t.Fatal("production Disenchant is missing")
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	lecturerCardID := addCardToHand(g, game.Player1, lecturerDef)
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:  "Increment scenario artifact",
		Types: []types.Card{types.Artifact},
	}})

	if !engine.applyAction(g, game.Player1, action.CastSpell(lecturerCardID, nil, 0, nil)) {
		t.Fatal("Topiary Lecturer could not be cast for {2}{G}")
	}
	lecturerSpell, ok := g.Stack.Peek()
	if !ok || lecturerSpell.SourceID != lecturerCardID || lecturerSpell.ManaSpentToCast != 3 {
		t.Fatalf("Topiary Lecturer cast = %+v, want its spell with three mana spent", lecturerSpell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var lecturer *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == lecturerCardID {
			lecturer = permanent
			break
		}
	}
	if lecturer == nil {
		t.Fatal("Topiary Lecturer did not resolve onto the battlefield")
	}

	addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Next-turn draw"}})
	g.Turn.TurnNumber++
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if lecturer.SummoningSick {
		t.Fatal("Topiary Lecturer remained summoning sick after its controller's next untap")
	}

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	if !engine.applyAction(g, game.Player1, action.ActivateAbility(lecturer.ObjectID, 0, nil, 0)) {
		t.Fatal("Topiary Lecturer's mana ability could not be activated")
	}
	if !lecturer.Tapped {
		t.Fatal("Topiary Lecturer's {T} cost was not paid")
	}
	if got := g.Players[game.Player1].ManaPool.Amount(mana.G); got != 1 {
		t.Fatalf("green mana produced = %d, want its current power of 1", got)
	}

	disenchantCardID := addCardToHand(g, game.Player1, disenchantDef)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		disenchantCardID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Disenchant could not be cast using the Lecturer's green mana and the remaining white mana")
	}
	disenchantSpell, ok := g.Stack.Peek()
	if !ok || disenchantSpell.SourceID != disenchantCardID || disenchantSpell.ManaSpentToCast != 2 {
		t.Fatalf("Disenchant cast = %+v, want two mana spent", disenchantSpell)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Increment did not trigger for two mana spent against the Lecturer's 1/2")
	}
	increment, ok := g.Stack.Peek()
	if !ok || increment.Kind != game.StackTriggeredAbility || increment.SourceID != lecturer.ObjectID {
		t.Fatal("Increment was not stacked above Disenchant")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := lecturer.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("Increment put %d +1/+1 counters on Topiary Lecturer, want 1", got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) {
		t.Fatal("Disenchant did not resolve its target")
	}
}
