package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Doublecast, Jumpstart #307, Oracle ID
// 946675f5-8998-4f1b-934b-85ffe6e2f002, pinned printing revision
// 55a3153e-4259-4e03-bf79-8979d3c0db36. Oracle text: “When you next cast an
// instant or sorcery spell this turn, copy that spell. You may choose new
// targets for the copy.”
// https://api.scryfall.com/cards/55a3153e-4259-4e03-bf79-8979d3c0db36/rulings
// retrieved 2026-12-26, returned eight WotC rulings, all dated 2018-07-13: any
// instant or sorcery is copied, the copy is still created if the spell is
// countered before the trigger resolves, targets may be retained or changed to
// legal targets, modes, X and paid additional costs are copied, and the copy is
// not cast.
// Official CR effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// Sections 601.2a-i, 603.2-3, 603.7a-g, 608.2h, 707.10/707.10c and 514.3a
// require the resolved spell to schedule a single controller-scoped event
// trigger through this turn; the first qualifying completed cast fires it, and
// its copy preserves cast choices while optionally accepting new targets.
func TestDoublecastNextSpellCopy(t *testing.T) {
	t.Run("Doublecast", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		doublecast, err := registry.LookupOracleID("946675f5-8998-4f1b-934b-85ffe6e2f002")
		if err != nil || doublecast.Name != "Doublecast" {
			t.Fatalf("exact Doublecast registry lookup = %v, %v", doublecast, err)
		}
		bolt := registry.Lookup("Lightning Bolt")
		if bolt == nil {
			t.Fatal("production Lightning Bolt is missing")
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		g.Players[game.Player1].ManaPool.Add(mana.R, 3)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)

		doublecastID := addCardToHand(g, game.Player1, doublecast)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(doublecastID, nil, 0, nil)) {
			t.Fatal("Doublecast could not be cast for its {R}{R} cost")
		}
		if engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Doublecast triggered for its own cast before it created the delayed trigger")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if len(g.DelayedTriggers) != 1 {
			t.Fatalf("resolving Doublecast scheduled %d delayed triggers, want one", len(g.DelayedTriggers))
		}

		// A creature spell is not the next qualifying cast and must not consume
		// the one-shot delayed trigger.
		creatureID := addCardToHand(g, game.Player1, greenCreature())
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(creatureID, nil, 0, nil)) {
			t.Fatal("nonmatching creature spell could not be cast")
		}
		if engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Doublecast triggered for a creature spell")
		}
		if len(g.DelayedTriggers) != 1 {
			t.Fatal("nonmatching creature cast consumed Doublecast's delayed trigger")
		}

		// An opponent's instant is also not the next spell its controller casts.
		g.Players[game.Player2].ManaPool.Add(mana.R, 1)
		opponentBoltID := addCardToHand(g, game.Player2, bolt)
		g.Turn.PriorityPlayer = game.Player2
		if !engine.applyAction(g, game.Player2, action.CastSpell(
			opponentBoltID, []game.Target{game.PlayerTarget(game.Player1)}, 0, nil,
		)) {
			t.Fatal("opponent could not cast Lightning Bolt in response")
		}
		if engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Doublecast triggered for an opponent's instant")
		}
		if len(g.DelayedTriggers) != 1 {
			t.Fatal("opponent's instant consumed Doublecast's delayed trigger")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		engine.resolveTopOfStack(g, &TurnLog{})
		if permanentByCardID(g, creatureID) == nil {
			t.Fatal("nonmatching creature spell did not resolve")
		}

		newTarget := addCombatPermanent(g, game.Player3, vanillaCreature("Doublecast copy target", 4, 4))
		boltID := addCardToHand(g, game.Player1, bolt)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(
			boltID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
		)) {
			t.Fatal("Lightning Bolt could not be cast as Doublecast's qualifying spell")
		}
		original, ok := g.Stack.Peek()
		if !ok || original.Kind != game.StackSpell {
			t.Fatal("qualifying Lightning Bolt is not on the stack")
		}
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Doublecast did not trigger for the next instant cast")
		}
		trigger, ok := g.Stack.Peek()
		if !ok || trigger.Kind != game.StackTriggeredAbility || !trigger.HasTriggerEvent ||
			trigger.TriggerEvent.StackObjectID != original.ID {
			t.Fatal("Doublecast's trigger did not retain the qualifying spell event")
		}
		if len(g.DelayedTriggers) != 0 {
			t.Fatal("Doublecast's one-shot delayed trigger remained after firing")
		}

		chooser := &authoredCopyChoiceAgent{choose: func(request game.ChoiceRequest) []int {
			if request.Kind != game.ChoiceTarget || request.Player != game.Player1 {
				t.Fatalf("Doublecast target choice = %+v, want its controller choosing new targets", request)
			}
			return chooseAuthoredTargets(t, request, game.PermanentTarget(newTarget.ObjectID))
		}}
		log := TurnLog{}
		engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{game.Player1: chooser}, &log)
		copy, ok := g.Stack.Peek()
		if !ok || !copy.Copy || copy.Kind != game.StackSpell ||
			len(copy.Targets) != 1 || copy.Targets[0].PermanentID != newTarget.ObjectID {
			t.Fatalf("Doublecast copy = %+v, want a spell copy retargeted to the chosen creature", copy)
		}
		if len(log.Choices) != 1 || log.Choices[0].UsedFallback ||
			len(original.Targets) != 1 || original.Targets[0].Kind != game.TargetPlayer ||
			original.Targets[0].PlayerID != game.Player2 {
			t.Fatal("copy choice was not honored or changed the original spell's target")
		}
		if countEventsOfKind(g.Events, game.EventSpellCopied) != 1 ||
			countEventsOfKind(g.Events, game.EventSpellCast) != 4 {
			t.Fatal("Doublecast did not create one copy without casting it")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if newTarget.MarkedDamage != 3 || g.Players[game.Player2].Life != 40 {
			t.Fatalf("Doublecast copy result: target damage %d, opponent life %d; want damage 3 before original resolves",
				newTarget.MarkedDamage, g.Players[game.Player2].Life)
		}
		remaining, ok := g.Stack.Peek()
		if !ok || remaining.ID != original.ID {
			t.Fatal("original Lightning Bolt did not remain below Doublecast's copy")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if g.Players[game.Player2].Life != 37 {
			t.Fatalf("original Lightning Bolt life total = %d, want 37", g.Players[game.Player2].Life)
		}

		laterBoltID := addCardToHand(g, game.Player1, bolt)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(
			laterBoltID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
		)) {
			t.Fatal("later Lightning Bolt could not be cast")
		}
		if engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Doublecast copied a second spell instead of only the next one")
		}
		if countEventsOfKind(g.Events, game.EventSpellCopied) != 1 {
			t.Fatal("a later spell generated another Doublecast copy")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if g.Players[game.Player2].Life != 34 {
			t.Fatalf("later Lightning Bolt life total = %d, want 34", g.Players[game.Player2].Life)
		}
	})
}
