package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const lethalStingCostText = "Put a -1/-1 counter on a creature you control"

// Source review: Lethal Sting, Oracle ID 464749e1-9df2-47d0-8fcd-516f566022b5,
// printing revision eaded6bf-2db7-4b1d-93cc-4b7b571cd2de (Hour of Devastation 67),
// pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Verified 2026-12-28 at https://api.scryfall.com/cards/eaded6bf-2db7-4b1d-93cc-4b7b571cd2de:
// {2}{B} Sorcery, "As an additional cost to cast this spell, put a -1/-1 counter
// on a creature you control.\nDestroy target creature." Its rulings endpoint,
// https://api.scryfall.com/cards/eaded6bf-2db7-4b1d-93cc-4b7b571cd2de/rulings,
// returned one WotC ruling (2017-07-14): "If you don’t control any creatures or
// can’t put any -1/-1 counters on any creature you control, you can’t cast Lethal Sting."
// The official Comprehensive Rules linked from https://magic.wizards.com/en/rules,
// effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 109.2, 109.5, 110.1, 115.1a, 118.1, 118.3, 118.8, 122.1/122.1a, 122.6,
// 601.2b,c,f,h-i, 608.2b, and 701.8a-b require the additional cost to choose a
// creature permanent controlled by the caster without targeting it, place its
// -1/-1 counter during full cost payment before the cast event, choose a creature
// spell target during casting, then destroy that still-legal target on resolution.
func TestLethalStingCostAndDestroyTarget(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("464749e1-9df2-47d0-8fcd-516f566022b5")
	if err != nil || def == nil || def.Name != "Lethal Sting" {
		t.Fatalf("exact Lethal Sting registry lookup = %v, %v", def, err)
	}

	e, g := NewEngineWithPrograms(nil, registry.Programs()), mainPhaseGame(game.Player1)
	first := addCombatPermanent(g, game.Player1, vanillaCreature("Unchosen creature", 2, 2))
	chosen := addCombatPermanent(g, game.Player1, vanillaCreature("Cost creature", 2, 2))
	addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Artifact", Types: []types.Card{types.Artifact},
	}})
	target := addCombatPermanent(g, game.Player2, vanillaCreature("Target creature", 3, 3))
	spell := addCardToHand(g, game.Player1, def)
	fuseAddMana(g, game.Player1, mana.C, mana.C, mana.B)
	cast := action.CastSpell(spell, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !actionsContain(e.legalActions(g, game.Player1), cast) {
		t.Fatal("Lethal Sting was not offered with mana, two controlled creatures, and a legal creature target")
	}

	agent := &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
		if req.Prompt != lethalStingCostText {
			return req.DefaultSelection
		}
		if req.Kind == game.ChoiceTarget || req.Private || len(req.Options) != 2 {
			t.Fatalf("want a public non-target cost choice of the two controlled creatures only, got %+v", req)
		}
		for _, option := range req.Options {
			if slices.Contains(option.Targets, game.PermanentTarget(chosen.ObjectID)) {
				return []int{option.Index}
			}
		}
		t.Fatal("the intended controlled creature was not offered for the additional cost")
		return nil
	}}
	log := &TurnLog{}
	casted := e.applyActionWithChoices(g, game.Player1, cast, reboundKickerAgents(agent), log)
	if !casted || len(log.Choices) != 2 {
		t.Fatalf("Lethal Sting did not cast after recording its target and additional-cost choices: cast=%v choices=%+v", casted, log.Choices)
	}
	top, ok := g.Stack.Peek()
	p := g.Players[game.Player1]
	if !ok || top == nil || len(top.Targets) != 1 || top.Targets[0].PermanentID != target.ObjectID ||
		top.ManaSpentToCast != 3 || p.ManaPool.Total() != 0 ||
		!slices.Equal(top.AdditionalCostsPaid, []string{lethalStingCostText}) {
		t.Fatal("the stack object must record the opponent creature target, full mana payment, and counter cost")
	}
	paid, castEvent := -1, -1
	targetEvents := 0
	for i, event := range g.Events {
		switch event.Kind {
		case game.EventCountersAdded:
			if event.PermanentID == chosen.ObjectID && event.CounterKind == counter.MinusOneMinusOne && event.Amount == 1 {
				paid = i
			}
		case game.EventSpellCast:
			if event.StackObjectID == top.ID {
				castEvent = i
			}
		case game.EventObjectBecameTarget:
			targetEvents++
			if event.PermanentID != target.ObjectID {
				t.Fatalf("additional-cost creature was targeted: %+v", event)
			}
		}
	}
	if paid < 0 || paid >= castEvent || targetEvents != 1 ||
		chosen.Counters.Get(counter.MinusOneMinusOne) != 1 || !first.Counters.IsEmpty() {
		t.Fatal("the selected controlled creature alone must receive a non-target cost counter before the cast event")
	}
	if _, exists := permanentByObjectID(g, target.ObjectID); !exists {
		t.Fatal("Lethal Sting destroyed its target before resolving")
	}

	e.resolveTopOfStack(g, &TurnLog{})
	if _, exists := permanentByObjectID(g, target.ObjectID); exists ||
		!g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) ||
		!p.Graveyard.Contains(spell) ||
		chosen.Counters.Get(counter.MinusOneMinusOne) != 1 || first.Counters.Get(counter.MinusOneMinusOne) != 0 {
		t.Fatal("resolution must destroy the target and retain the paid counter on the chosen creature")
	}
}
