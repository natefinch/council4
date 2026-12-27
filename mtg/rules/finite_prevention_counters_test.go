package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func finitePreventionCounterShield(amount game.Quantity) game.PreventDamage {
	return game.PreventDamage{
		Amount:          amount,
		Object:          game.TargetPermanentReference(0),
		PreventedRiders: []game.PreventedDamageRider{game.PreventedDamageRiderRecipientGetsPlusOneCounters},
	}
}

// Source review: Temper, Oracle ID 9cefff18-96b1-4090-93cc-1ca981a58fbd,
// printing e4bff910-24ab-45a0-b014-30bef6263c38. {X}{1}{W} Instant. Exact text
// below matches the pinned corpus (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
// and https://api.scryfall.com/cards/e4bff910-24ab-45a0-b014-30bef6263c38
// checked 2026-12-27. That endpoint's /rulings returned both WotC rulings
// (2004-10-04, no further pages): X can exceed the damage, but only actual
// prevented points count; counters appear with any unprevented damage,
// before checking for lethal damage.
// Official CR effective 2026-11-06, linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 107.3a/i, 601.2b-c/f-h and 608.2b-c for announced/paid X and target
// choice/revalidation; 514.2, 615.1-7, 615.12 and 616.1 for shield duration,
// remaining budget, allocation and prevention order; 120.4b-d, 120.5-6,
// 122.1a, 122.6 and 704.5g for damage results and counter-modified lethal checks.
// Engine #4348 proof only: Temper is not added to the card registry.
func TestTemperPreventsXDamageAndAddsEqualCounters(t *testing.T) {
	type hit struct{ amount, dealt, counters, capacity int }
	for _, tc := range []struct {
		name string
		hits []hit
	}{
		{"counters_save_lethally_damaged_creature", []hit{{3, 1, 2, 0}}},
		{"partial_prevention_then_exhaustion", []hit{{1, 0, 1, 1}, {2, 1, 2, 0}, {1, 1, 2, 0}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			target := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
			source := addColoredSourceCard(g, game.Player3, color.Red)
			if dealt := dealPermanentDamage(g, source, 0, game.Player3, target, 1, false); dealt != 1 {
				t.Fatalf("setup dealt %d damage to the 2/2, want 1", dealt)
			}

			draft := &game.CardDef{
				ColorIdentity: color.NewIdentity(color.White),
				CardFace: game.CardFace{
					Name:       "Temper",
					OracleText: "Prevent the next X damage that would be dealt to target creature this turn. For each 1 damage prevented this way, put a +1/+1 counter on that creature.",
					ManaCost:   opt.Val(cost.Mana{cost.X, cost.O(1), cost.W}),
					Types:      []types.Card{types.Instant},
					Colors:     []color.Color{color.White},
					SpellAbility: opt.Val(game.Mode{
						Targets: []game.TargetSpec{{
							MinTargets: 1, MaxTargets: 1, Constraint: "target creature", Allow: game.TargetAllowPermanent,
							Selection: opt.Val(game.Selection{RequiredTypesAny: []types.Card{types.Creature}}),
						}},
						Sequence: []game.Instruction{{Primitive: finitePreventionCounterShield(
							game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
						)}},
					}.Ability()),
				},
			}
			if issues := game.ValidateCardDef(draft); len(issues) != 0 {
				t.Fatalf("Temper draft is invalid: %+v", issues)
			}
			card := addCardToHand(g, game.Player1, draft)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 3)
			g.Players[game.Player1].ManaPool.Add(mana.W, 1)
			if !engine.applyAction(g, game.Player1, action.CastSpell(card, []game.Target{game.PermanentTarget(target.ObjectID)}, 2, nil)) {
				t.Fatal("Temper did not cast with X=2 and its creature target")
			}
			spell, ok := g.Stack.Peek()
			if !ok || spell.XValue != 2 || g.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatalf("cast state = stack %+v, mana %d; want X=2 with {2}{1}{W} paid", spell, g.Players[game.Player1].ManaPool.Total())
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if len(g.PreventionShields) != 1 || g.PreventionShields[0].Amount != 2 ||
				g.PreventionShields[0].PermanentID != target.ObjectID || target.Counters.Get(counter.PlusOnePlusOne) != 0 {
				t.Fatalf("after resolution shields = %+v, counters = %d; want a 2-point shield and no counters yet",
					g.PreventionShields, target.Counters.Get(counter.PlusOnePlusOne))
			}

			marked := 1
			for _, h := range tc.hits {
				dealt := dealPermanentDamage(g, source, 0, game.Player3, target, h.amount, false)
				marked += h.dealt
				if dealt != h.dealt || target.Counters.Get(counter.PlusOnePlusOne) != h.counters || target.MarkedDamage != marked {
					t.Fatalf("hit for %d: dealt=%d, +1/+1 counters=%d, marked=%d; want %d, %d, %d",
						h.amount, dealt, target.Counters.Get(counter.PlusOnePlusOne), target.MarkedDamage, h.dealt, h.counters, marked)
				}
				if h.capacity == 0 && len(g.PreventionShields) != 0 ||
					h.capacity > 0 && (len(g.PreventionShields) != 1 || g.PreventionShields[0].Amount != h.capacity) {
					t.Fatalf("after hit for %d: shields=%+v; want remaining capacity %d", h.amount, g.PreventionShields, h.capacity)
				}
				engine.applyStateBasedActions(g)
				if _, exists := permanentByObjectID(g, target.ObjectID); !exists {
					t.Fatalf("target died after hit for %d despite its new counters", h.amount)
				}
			}
		})
	}
}

func TestFinitePreventionCounterRiderLifetime(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatCreaturePermanentWithPower(g, game.Player2, 5)
	source := addColoredSourceCard(g, game.Player3, color.Red)
	resolveInstruction(engine, g, &game.StackObject{
		Controller: game.Player1, Targets: []game.Target{game.PermanentTarget(target.ObjectID)},
	}, finitePreventionCounterShield(game.Fixed(3)), nil)
	if dealt := dealPermanentDamageEvent(g, damageEvent{
		sourceID: source, controller: game.Player3, permanent: target, amount: 1, cantBePrevented: true,
	}); dealt != 1 || target.Counters.Get(counter.PlusOnePlusOne) != 0 ||
		len(g.PreventionShields) != 1 || g.PreventionShields[0].Amount != 3 {
		t.Fatalf("unpreventable damage: dealt=%d, counters=%d, shields=%+v; want 1, 0, and unchanged shield",
			dealt, target.Counters.Get(counter.PlusOnePlusOne), g.PreventionShields)
	}
	if dealt := dealPermanentDamage(g, source, 0, game.Player3, target, 1, false); dealt != 0 ||
		target.Counters.Get(counter.PlusOnePlusOne) != 1 {
		t.Fatalf("first preventable hit: dealt=%d, counters=%d; want 0, 1", dealt, target.Counters.Get(counter.PlusOnePlusOne))
	}
	branch := g.Clone()
	branchTarget, ok := permanentByObjectID(branch, target.ObjectID)
	if !ok {
		t.Fatal("cloned target is missing")
	}
	if dealt := dealPermanentDamage(branch, source, 0, game.Player3, branchTarget, 3, false); dealt != 1 ||
		branchTarget.Counters.Get(counter.PlusOnePlusOne) != 3 || len(branch.PreventionShields) != 0 {
		t.Fatalf("clone: dealt=%d, counters=%d, shields=%+v; want 1, 3, and no remaining shield",
			dealt, branchTarget.Counters.Get(counter.PlusOnePlusOne), branch.PreventionShields)
	}
	if len(g.PreventionShields) != 1 || g.PreventionShields[0].Amount != 2 || target.Counters.Get(counter.PlusOnePlusOne) != 1 {
		t.Fatalf("clone spent original state: shields=%+v, counters=%d", g.PreventionShields, target.Counters.Get(counter.PlusOnePlusOne))
	}
	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if dealt := dealPermanentDamage(g, source, 0, game.Player3, target, 2, false); dealt != 2 ||
		target.MarkedDamage != 2 || target.Counters.Get(counter.PlusOnePlusOne) != 1 || len(g.PreventionShields) != 0 {
		t.Fatalf("after cleanup: dealt=%d, marked=%d, counters=%d, shields=%+v; want 2, 2, 1, and no shield",
			dealt, target.MarkedDamage, target.Counters.Get(counter.PlusOnePlusOne), g.PreventionShields)
	}
}

func TestFinitePreventionCounterRiderCountsRedirectedDamageInSameBatch(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	other := addCombatCreaturePermanentWithPower(g, game.Player2, 3)
	first := addCombatCreaturePermanentWithPower(g, game.Player3, 1)
	second := addCombatCreaturePermanentWithPower(g, game.Player3, 2)
	addReplacementPermanent(t, g, game.Player2, hardenedScalesReplacementCardDef())
	resolveInstruction(engine, g, &game.StackObject{
		Controller: game.Player1, Targets: []game.Target{game.PermanentTarget(target.ObjectID)},
	}, finitePreventionCounterShield(game.Fixed(2)), nil)
	resolveInstruction(engine, g, &game.StackObject{
		Controller: game.Player2, Targets: []game.Target{game.PermanentTarget(other.ObjectID), game.PermanentTarget(target.ObjectID)},
	}, game.PreventDamage{
		Amount: game.Fixed(2), Object: game.TargetPermanentReference(0),
		Redirect: game.DamageRedirectToObject, RedirectObject: game.TargetPermanentReference(1),
	}, nil)

	// In the default replacement order, the directly assigned point is
	// prevented first. Redirection then exposes the same shield to a second
	// assignment in the same event; Hardened Scales must modify one placement.
	batchID := g.IDGen.Next()
	result := resolveDamageBatch(g, []damageEvent{
		{sourceID: first.CardInstanceID, sourceObjectID: first.ObjectID, controller: game.Player3, permanent: target, amount: 1},
		{sourceID: second.CardInstanceID, sourceObjectID: second.ObjectID, controller: game.Player3, permanent: other, amount: 2},
	}, batchID, false, nil)
	if result[0].amount != 0 || result[1].amount != 1 || target.MarkedDamage != 1 || other.MarkedDamage != 0 ||
		target.Counters.Get(counter.PlusOnePlusOne) != 3 {
		t.Fatalf("dealt=%d/%d, marked=%d/%d, counters=%d; want 0/1, 1/0, and 3 (2+1 in one placement)",
			result[0].amount, result[1].amount, target.MarkedDamage, other.MarkedDamage, target.Counters.Get(counter.PlusOnePlusOne))
	}
	assertEvent(t, g.Events, game.EventCountersAdded, func(event game.Event) bool {
		return event.PermanentID == target.ObjectID && event.CounterKind == counter.PlusOnePlusOne &&
			event.Amount == 3 && event.SimultaneousID == batchID && event.Controller == game.Player1
	})
	assertEvent(t, g.Events, game.EventDamageDealt, func(event game.Event) bool {
		return event.PermanentID == target.ObjectID && event.SourceObjectID == second.ObjectID &&
			event.Amount == 1 && event.SimultaneousID == batchID
	})
}
