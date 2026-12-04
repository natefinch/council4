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
// printing revision 030b1272-5990-4bc9-8fc1-82cc05602060, Oracle ID
// 9494c499-6ead-491f-aeb0-6dbfac4d960c, Hungry Graffalon, Secrets of
// Strixhaven #151: {3}{G}, Creature — Giraffe, 3/4, Reach, and Increment
// (Whenever you cast a spell, if the amount of mana you spent is greater than
// this creature's power or toughness, put a +1/+1 counter on this creature).
// The rulings URI
// https://api.scryfall.com/cards/030b1272-5990-4bc9-8fc1-82cc05602060/rulings
// was retrieved on 2026-12-04 and returned five WotC rulings dated 2026-03-20:
// compare the paid mana against power or toughness when the spell is cast;
// recheck both stats on resolution; a stat-changing effect can switch which
// stat qualifies; only a creature triggers or receives the counter; the trigger
// resolves before its spell and still resolves if that spell is countered or
// leaves the stack.
// The verified official Wizards CR 2026-09-25 document, matching the
// repository's rules pin, is
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx.
// Read 601.2f-i (total cost and completed casts), 603.2c, 603.3a, 603.4 and
// 113.7a (trigger creation, controller, intervening-if recheck, and source
// independence), 702.191a-b (Increment), 107.1b and 208.1/.3 (signed current
// power/toughness and noncreatures), 122.1/.1a and 613.4c (+1/+1 counters
// modifying power/toughness), and 702.17a-b (Reach and blocking flying).
const hungryGraffalonTestOracleID = "9494c499-6ead-491f-aeb0-6dbfac4d960c"

func TestHungryGraffalonScenario(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	graffalonDef, err := registry.LookupOracleID(hungryGraffalonTestOracleID)
	if err != nil {
		t.Fatalf("exact Hungry Graffalon default-registry lookup failed: %v", err)
	}
	if graffalonDef.Name != "Hungry Graffalon" {
		t.Fatalf("exact Hungry Graffalon lookup returned %q", graffalonDef.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	graffalonCardID := addCardToHand(g, game.Player1, graffalonDef)
	if !engine.applyAction(g, game.Player1, action.CastSpell(graffalonCardID, nil, 0, nil)) {
		t.Fatal("Hungry Graffalon could not be cast for {3}{G}")
	}
	graffalonSpell, ok := g.Stack.Peek()
	if !ok || graffalonSpell.SourceID != graffalonCardID || graffalonSpell.ManaSpentToCast != 4 {
		t.Fatalf("Hungry Graffalon cast = %+v, want its spell with four mana spent", graffalonSpell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var graffalon *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == graffalonCardID {
			graffalon = permanent
			break
		}
	}
	if graffalon == nil {
		t.Fatal("Hungry Graffalon did not resolve onto the battlefield")
	}

	triggeringSpell := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:     "Five-mana Increment scenario spell",
		ManaCost: opt.Val(cost.Mana{cost.O(5)}),
		Types:    []types.Card{types.Sorcery},
	}})
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	if !engine.applyAction(g, game.Player1, action.CastSpell(triggeringSpell, nil, 0, nil)) {
		t.Fatal("five-mana scenario spell could not be cast")
	}
	castSpell, ok := g.Stack.Peek()
	if !ok || castSpell.SourceID != triggeringSpell || castSpell.ManaSpentToCast != 5 {
		t.Fatalf("scenario spell cast = %+v, want five mana spent", castSpell)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Increment did not trigger when five mana exceeded Hungry Graffalon's power or toughness")
	}
	increment, ok := g.Stack.Peek()
	if !ok || increment.Kind != game.StackTriggeredAbility || increment.SourceID != graffalon.ObjectID {
		t.Fatal("Increment was not stacked above its triggering spell")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := graffalon.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("Increment put %d +1/+1 counters on Hungry Graffalon, want 1", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	flyingAttacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2, game.Flying)
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
		Attacker: flyingAttacker.ObjectID,
		Target:   game.AttackTarget{Player: game.Player1},
	}}}
	blockers := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker:  graffalon.ObjectID,
		Blocking: flyingAttacker.ObjectID,
	}}))
	if !engine.applyDeclareBlockers(g, game.Player1, blockers) {
		t.Fatal("Hungry Graffalon with Reach could not block the flying attacker")
	}
	if len(g.Combat.Blockers) != 1 || g.Combat.Blockers[0] != blockers.Blockers[0] {
		t.Fatalf("declared blockers = %+v, want Hungry Graffalon blocking the flying attacker", g.Combat.Blockers)
	}
}
