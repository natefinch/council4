package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned printing revision 6384d135-7780-4d75-9e95-71bce506948e,
// Oracle ID 20f3388f-0931-4a09-bcda-96deb01e1787: {G}{U}, Creature — Insect
// 1/1, Flash, Flying, trample, and Increment (Whenever you cast a spell, if the
// amount of mana you spent is greater than this creature's power or
// toughness, put a +1/+1 counter on this creature). The rulings URI
// https://api.scryfall.com/cards/6384d135-7780-4d75-9e95-71bce506948e/rulings
// returned five WotC rulings dated 2026-03-20: compare against either current
// stat when the spell is cast and again on resolution; a changed lower stat may
// switch from power to toughness; only a creature triggers/resolves Increment;
// the increment trigger resolves before the cast spell and independently of
// it. CR effective 2026-09-25 (production pin), official Wizards document
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx,
// rules 601.2f–i, 603.2–4, 702.191a–b, 107.1b, 208.1/.3, 122.1/.1a,
// and 613.4c: compare actual paid mana to either signed stat at cast and at
// resolution, only while the source is a creature. Flash, flying, and trample
// use 702.8a, 702.9a–b, and 702.19a–b and are outside this Engine probe.
func TestIncrementCastInterveningIf(t *testing.T) {
	sourceRef := game.SourcePermanentReference()
	cmp := func(kind game.DynamicAmountKind) game.AggregateComparison {
		return game.AggregateComparison{
			Aggregate:   game.AggregateEventSpellManaSpentToCast,
			Op:          compare.GreaterThan,
			ValueAmount: opt.Val(game.DynamicAmount{Kind: kind, Object: sourceRef}),
		}
	}
	trigger := game.TriggeredAbility{
		Trigger: game.TriggerCondition{
			Type:    game.TriggerWhenever,
			Pattern: game.TriggerPattern{Event: game.EventSpellCast, Controller: game.TriggerControllerYou},
			InterveningCondition: opt.Val(game.Condition{
				Object:        opt.Val(sourceRef),
				ObjectMatches: opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				AnyAggregates: []game.AggregateComparison{
					cmp(game.DynamicAmountObjectPower), cmp(game.DynamicAmountObjectToughness),
				},
			}),
		},
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.AddCounter{Object: sourceRef, CounterKind: counter.PlusOnePlusOne, Amount: game.Fixed(1)},
		}}}.Ability(),
	}
	for _, tc := range []struct {
		name                        string
		power, toughness, manaSpent int
		powerDelta, toughnessDelta  int
		noncreatureOnCast           bool
		noncreatureOnResolve        bool
		wantTrigger                 bool
		wantCounters                int
	}{
		{name: "two mana on a 1/1", power: 1, toughness: 1, manaSpent: 2, wantTrigger: true, wantCounters: 1},
		{name: "power qualifies then toughness qualifies", power: 1, toughness: 3, manaSpent: 2, powerDelta: 2, toughnessDelta: -2, wantTrigger: true, wantCounters: 1},
		{name: "only toughness qualifies at cast", power: 3, toughness: 1, manaSpent: 2, wantTrigger: true, wantCounters: 1},
		{name: "neither stat is strictly lower at cast", power: 2, toughness: 2, manaSpent: 2},
		{name: "neither stat is strictly lower on resolution", power: 1, toughness: 3, manaSpent: 2, powerDelta: 1, wantTrigger: true},
		{name: "noncreature at cast", power: 1, toughness: 1, manaSpent: 2, noncreatureOnCast: true},
		{name: "noncreature on resolution", power: 1, toughness: 1, manaSpent: 2, noncreatureOnResolve: true, wantTrigger: true},
		{name: "zero mana exceeds negative power", power: -1, toughness: 1, wantTrigger: true, wantCounters: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			source := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name:               "Increment test permanent",
				Types:              []types.Card{types.Artifact, types.Creature},
				Power:              opt.Val(game.PT{Value: tc.power}),
				Toughness:          opt.Val(game.PT{Value: tc.toughness}),
				TriggeredAbilities: []game.TriggeredAbility{trigger},
			}})
			removeCreatureType := func() {
				g.ContinuousEffects = append(g.ContinuousEffects, game.ContinuousEffect{
					ID: g.IDGen.Next(), Layer: game.LayerType, AffectedObjectID: source.ObjectID,
					RemoveTypes: []types.Card{types.Creature}, Duration: game.DurationPermanent,
				})
				if permanentHasType(g, source, types.Creature) {
					t.Fatal("type-changing effect did not remove the creature type")
				}
			}
			if tc.noncreatureOnCast {
				removeCreatureType()
			}
			spell := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name:     "Increment test spell",
				Types:    []types.Card{types.Sorcery},
				ManaCost: opt.Val(cost.Mana{cost.O(tc.manaSpent)}),
			}})
			if tc.manaSpent > 0 {
				g.Players[game.Player1].ManaPool.Add(mana.C, tc.manaSpent)
			}
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 0, nil)) {
				t.Fatal("test spell was not cast")
			}
			if got := engine.putTriggeredAbilitiesOnStack(g); got != tc.wantTrigger {
				t.Fatalf("put Increment on the stack = %v, want %v", got, tc.wantTrigger)
			}
			if tc.wantTrigger {
				top, ok := g.Stack.Peek()
				if !ok || top.Kind != game.StackTriggeredAbility || top.SourceID != source.ObjectID {
					t.Fatal("Increment was not stacked above its triggering spell")
				}
				if tc.noncreatureOnResolve {
					removeCreatureType()
				}
				if tc.powerDelta != 0 || tc.toughnessDelta != 0 {
					g.ContinuousEffects = append(g.ContinuousEffects, game.ContinuousEffect{
						ID: g.IDGen.Next(), Layer: game.LayerPowerToughnessModify, AffectedObjectID: source.ObjectID,
						PowerDelta: tc.powerDelta, ToughnessDelta: tc.toughnessDelta, Duration: game.DurationUntilEndOfTurn,
					})
				}
				engine.resolveTopOfStack(g, &TurnLog{})
			}
			if got := source.Counters.Get(counter.PlusOnePlusOne); got != tc.wantCounters {
				t.Errorf("+1/+1 counters = %d, want %d", got, tc.wantCounters)
			}
		})
	}
}
