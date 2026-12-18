package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Drix Fatemaker Oracle ID 583102f8-7232-4fbb-a715-087448536bb2, printing
// revision 1beb7566-305e-4091-bdc4-cf4c789ac05a: {3}{G}, Creature — Drix
// Wizard, 3/2. Oracle text: “When this creature enters, put a +1/+1 counter on
// target creature. Each creature you control with a +1/+1 counter on it has
// trample. Warp {1}{G} (You may cast this card from your hand for its warp
// cost. Exile this creature at the beginning of the next end step, then you
// may cast it from exile on a later turn.)”
// Scryfall rulings URI
// https://api.scryfall.com/cards/1beb7566-305e-4091-bdc4-cf4c789ac05a/rulings
// returned an empty list on 2026-12-18.
// Official Wizards Comprehensive Rules, effective 2026-11-06, verified from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 601.2b/f-h and 702.185a govern Warp's alternative cost; 603.7a-c and 608.3g
// govern its delayed next-end-step exile and later-cast permission. 603.1-3,
// 603.3d and 608.2b govern the ETB trigger, target choice and resolution;
// 122.1/122.1a define +1/+1 counters; 604.1-2, 611.3 and 613.1f require the
// static ability to grant trample continuously in layer 6 to qualifying
// creatures; 702.19a defines trample's combat-damage effect. The scenario
// casts Drix for Warp and resolves its targeted ETB counter through the Engine;
// TestBygoneColossusWarpThenLaterCast covers the shared Warp delayed path.
const drixFatemakerTestOracleID = "583102f8-7232-4fbb-a715-087448536bb2"

type drixFatemakerAgent struct {
	evokeCostAgent
	target id.ID
}

func (a drixFatemakerAgent) ChooseChoice(obs PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceTarget {
		for _, option := range request.Options {
			if len(option.Targets) == 1 &&
				option.Targets[0].Kind == game.TargetPermanent &&
				option.Targets[0].PermanentID == a.target {
				return []int{option.Index}
			}
		}
		return nil
	}
	return a.evokeCostAgent.ChooseChoice(obs, request)
}

func TestDrixFatemakerWarpAndCounterTrample(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(drixFatemakerTestOracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Drix Fatemaker" {
		t.Fatalf("Oracle ID lookup returned %q, want Drix Fatemaker", def.Name)
	}

	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)

	firstTarget := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	counterHolder := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	counterHolder.Counters.Add(counter.PlusOnePlusOne, 1)
	plainCreature := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	opponentCounterHolder := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	opponentCounterHolder.Counters.Add(counter.PlusOnePlusOne, 1)

	card := addCardToHand(g, game.Player1, def)
	fuseAddMana(g, game.Player1, mana.G, mana.C)
	warpAgents := [game.NumPlayers]PlayerAgent{game.Player1: drixFatemakerAgent{
		evokeCostAgent: evokeCostAgent{costLabel: "Warp"},
		target:         firstTarget.ObjectID,
	}}
	if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), warpAgents, &TurnLog{}) {
		t.Fatal("Drix Fatemaker could not be cast for Warp")
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Warp cast = %+v, mana = %d; want {1}{G} paid",
			spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, warpAgents)

	if got := firstTarget.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("first target has %d +1/+1 counters, want 1", got)
	}
	if !hasKeyword(g, firstTarget, game.Trample) ||
		!hasKeyword(g, counterHolder, game.Trample) {
		t.Fatal("your creatures with +1/+1 counters should have trample")
	}
	if hasKeyword(g, plainCreature, game.Trample) ||
		hasKeyword(g, opponentCounterHolder, game.Trample) {
		t.Fatal("creatures without your +1/+1 counter should not gain trample")
	}
}
