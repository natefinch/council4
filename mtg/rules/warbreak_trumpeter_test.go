package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 40e5c7fe-4d7a-41c0-8b90-ea0b46a01c9d, printing
// fc942957-1067-428c-8ee1-01f9e260efe1. Pinned and live Oracle text agree:
// Warbreak Trumpeter is a {R} 1/1 Goblin with Morph {X}{X}{R}; when it is
// turned face up, it creates X 1/1 red Goblin creature tokens.
// https://api.scryfall.com/cards/fc942957-1067-428c-8ee1-01f9e260efe1/rulings
// retrieved 2026-12-27 returned two WotC rulings dated 2004-10-04: Morph or
// another effect turning it face up triggers the ability, but reveal or
// departure does not; X in the trigger equals the X paid for Morph.
// Official Wizards Comprehensive Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked from https://magic.wizards.com/en/rules. Read 116.2b (turning a
// face-down creature face up is a priority special action), 603.2c/3d (the
// face-up event triggers the ability and the trigger is put on the stack),
// 702.37a/c/e/f (Morph casts face down for {3}, pays its Morph cost as a
// special action, and sets the X used by the permanent's other abilities),
// and 708.8 (turning face up restores normal copiable values; it is not a
// battlefield entry). This scenario plays the card's own Morph and trigger.
func TestWarbreakTrumpeterMorphsAndCreatesXTokens(t *testing.T) {
	const oracleID = "40e5c7fe-4d7a-41c0-8b90-ea0b46a01c9d"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact Warbreak Trumpeter registry lookup failed: %v", err)
	}
	if def.Name != "Warbreak Trumpeter" {
		t.Fatalf("exact Oracle lookup returned %q", def.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	castFaceDownPaying(t, engine, g, cardID, game.FaceDownMorph, 3)
	engine.resolveTopOfStack(g, &TurnLog{})

	trumpeter, ok := findPermanentByCardID(g, cardID)
	if !ok || !trumpeter.FaceDown {
		t.Fatal("expected Warbreak Trumpeter to resolve as a face-down creature")
	}

	g.Players[game.Player1].ManaPool.Add(mana.C, 4)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	turnUp := action.TurnFaceUpWithX(trumpeter.ObjectID, 2)
	if !containsAction(engine.legalActions(g, game.Player1), turnUp) {
		t.Fatal("Warbreak Trumpeter could not be turned face up by paying {4}{R} at X=2")
	}
	eventsBefore := len(g.Events)
	if !engine.applyAction(g, game.Player1, turnUp) {
		t.Fatal("paying Warbreak Trumpeter's {X}{X}{R} Morph cost failed")
	}
	if trumpeter.FaceDown || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Morph special action did not turn the creature face up and spend {4}{R}")
	}
	events := g.Events[eventsBefore:]
	assertEvent(t, events, game.EventActionCostAnnounced, func(event game.Event) bool {
		return event.PermanentID == trumpeter.ObjectID &&
			event.AnnouncedManaCost == "{X}{X}{R}" && event.XValue == 2
	})
	assertEvent(t, events, game.EventPermanentTurnedFaceUp, func(event game.Event) bool {
		return event.PermanentID == trumpeter.ObjectID && event.XValue == 2
	})
	if permanentEffectiveName(g, trumpeter) != "Warbreak Trumpeter" ||
		effectivePower(g, trumpeter) != 1 {
		t.Fatal("turned-up permanent did not regain Warbreak Trumpeter's face-up characteristics")
	}
	if toughness, _ := effectiveToughness(g, trumpeter); toughness != 1 {
		t.Fatalf("Warbreak Trumpeter toughness = %d, want 1", toughness)
	}
	if !permanentHasType(g, trumpeter, types.Creature) ||
		!permanentHasSubtype(g, trumpeter, types.Goblin) ||
		len(permanentEffectiveColors(g, trumpeter)) != 1 ||
		permanentEffectiveColors(g, trumpeter)[0] != color.Red {
		t.Fatal("turned-up permanent is not a red Goblin creature")
	}

	putMorphXTriggerOnStack(t, engine, g, trumpeter.ObjectID, 2)
	engine.resolveTopOfStack(g, &TurnLog{})
	assertMorphGoblinTokens(t, g, 2)
}
