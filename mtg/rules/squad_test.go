package rules

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Shared Engine scenarios for #4230, not card registrations.
// Pinned corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and the Scryfall rulings for Ultramarines Honour Guard
// (74cd099c-8476-4f75-bc1a-8b166f696163; print 8e1915c3-6dda-49fd-be5e-9d4713f00cfd, Squad {2}),
// Roadkill Rodney (cd8761ef-b57b-456b-aa12-374ac825087e; print 3fc23e7a-5059-4c8d-85bd-224f4c1bfc1c, Squad {3}),
// and Galadhrim Brigade (da4bf807-93f3-41b7-8bfd-aa63a551754e; print d1ac1534-ce78-467d-abf4-67a2e11cfac5, Squad {1}{G}).
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// CR 601.2b/f–i, 400.7d, 603.4, 603.6a, 702.157a–b, 702.33c–d,
// 113.7a, 608.2h, 707.2, 707.10 and 707.12: only the paid instance
// triggers on entry, tokens enter together, and copying the spell is not casting it.
func TestSquadPaymentMustNotCountAsKicked(t *testing.T) {
	g, e := castCopyProvenanceGame(), NewEngine(nil)
	addTriggeredPermanent(g, game.Player2, &game.TriggerPattern{
		Event: game.EventSpellCast, Controller: game.TriggerControllerOpponent, RequireKickerPaid: true,
	}, nil, nil)
	card := addCardToHand(g, game.Player1, squadFixture(cost.Mana{cost.O(2)}))
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	act := action.AnnounceSpell(action.CastSpellAction{CardID: card, SourceZone: zone.Hand, SquadCounts: []int{2}})
	if !containsAction(e.legalCastActions(g, game.Player1), act) || !e.applyAction(g, game.Player1, act) {
		t.Fatal("two Squad payments were not offered and cast")
	}
	if e.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Squad-only payments triggered the kicked-spell observer or triggered before entry")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	requireSquadBatches(t, e, g, game.Player1, 2)
	if spellCastEventCount(g) != 1 {
		t.Fatal("Squad tokens were counted as casts")
	}
}

func TestSquadCombinedCosts(t *testing.T) {
	for _, tt := range []struct {
		name        string
		counts      []int
		generic     int
		wantMana    int
		wantBatches []int
	}{
		{"both-instances", []int{2, 1}, 8, 10, []int{1, 2}},
		{"second-instance-only", []int{0, 1}, 6, 6, []int{1}},
		{"declined", nil, 3, 3, nil},
		{"unaffordable", []int{2, 1}, 7, 0, nil},
		{"missing-instance", []int{2}, 8, 0, nil},
		{"negative-count", []int{-1, 0}, 8, 0, nil},
		{"oversized", []int{math.MaxInt, 0}, 8, 0, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, e := castCopyProvenanceGame(), NewEngine(nil)
			def := squadFixture(cost.Mana{cost.O(1), cost.G}, cost.Mana{cost.O(3)})
			def.StaticAbilities[0].KeywordAbilities = append(def.StaticAbilities[0].KeywordAbilities,
				game.KickerKeyword{Cost: cost.Mana{cost.O(1)}})
			def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalDiscard, Amount: 1}}
			def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
				{Label: "One mana", Mana: cost.Mana{cost.O(1)}},
				{Label: "Two mana", Mana: cost.Mana{cost.O(2)}},
			}}}
			if issues := game.ValidateCardDef(def); len(issues) != 0 {
				t.Fatalf("Squad fixture rejected: %+v", issues)
			}
			card := addCardToHand(g, game.Player1, def)
			fodder := addCardToHand(g, game.Player1, vanillaCreature("Discard this", 1, 1))
			p := g.Players[game.Player1]
			p.ManaPool.Add(mana.C, tt.generic)
			p.ManaPool.Add(mana.G, 2)
			act := action.AnnounceSpell(action.CastSpellAction{
				CardID: card, SourceZone: zone.Hand, SquadCounts: tt.counts, KickerPaid: true,
			})
			if cast := e.applyAction(g, game.Player1, act); cast != (tt.wantMana != 0) {
				t.Fatalf("cast = %v, want %v", cast, tt.wantMana != 0)
			}
			if tt.wantMana == 0 {
				if !p.Hand.Contains(card) || !p.Hand.Contains(fodder) || p.ManaPool.Total() != tt.generic+2 || spellCastEventCount(g) != 0 {
					t.Fatal("invalid Squad announcement paid a cost or became cast")
				}
				return
			}
			spell, _ := g.Stack.Peek()
			if !spell.KickerPaid || spell.ManaSpentToCast != tt.wantMana || !p.Graveyard.Contains(fodder) {
				t.Fatalf("combined costs: paid %d mana, want %d plus discard and kicker status", spell.ManaSpentToCast, tt.wantMana)
			}
			e.resolveTopOfStack(g, &TurnLog{})
			requireSquadBatches(t, e, g, game.Player1, tt.wantBatches...)
		})
	}
}

func TestSquadExileCastRoutes(t *testing.T) {
	for _, route := range []struct {
		name                               string
		free, copyCard, counter, shortMana bool
	}{
		{name: "paid"},
		{name: "free", free: true},
		{name: "countered", free: true, counter: true},
		{name: "cast-card-copy", free: true, copyCard: true},
		{name: "unaffordable-card-copy", free: true, copyCard: true, shortMana: true},
	} {
		t.Run(route.name, func(t *testing.T) {
			g, e := castCopyProvenanceGame(), NewEngine(nil)
			def := squadFixture(cost.Mana{cost.G})
			if route.copyCard {
				def.StaticAbilities = append(def.StaticAbilities, game.CascadeStaticBody)
			}
			card := addCardToHand(g, game.Player1, def)
			if !moveCardBetweenZones(g, game.Player1, card, zone.Hand, zone.Exile) {
				t.Fatal("could not exile fixture")
			}
			p := g.Players[game.Player1]
			p.ManaPool.Add(mana.G, 1)
			if !route.shortMana {
				p.ManaPool.Add(mana.G, 1)
			}
			if !route.free {
				p.ManaPool.Add(mana.C, 1)
			}
			agents := conspireTestAgent(func(req game.ChoiceRequest) []int {
				if req.Kind == game.ChoiceNumber && strings.Contains(req.Prompt, "squad") {
					return []int{2}
				}
				return req.DefaultSelection
			})
			log := &TurnLog{}
			castOK := false
			switch {
			case route.copyCard:
				castOK = e.castFreeCopyOfCard(g, game.Player1, card, agents, log)
			case route.free:
				cast := action.CastSpellAction{CardID: card, SourceZone: zone.Exile}
				castOK = e.castFreeOptionWithCopy(g, p, game.Player1, g.CardInstances[card], cast, false, false, agents, log)
			default:
				castOK = e.castPaidSpellFromSource(g, p, game.Player1, card, zone.Exile, agents, log)
			}
			if castOK == route.shortMana {
				t.Fatalf("cast = %v, want %v", castOK, !route.shortMana)
			}
			if route.shortMana {
				if p.ManaPool.Total() != 1 || !p.Exile.Contains(card) || spellCastEventCount(g) != 0 || !g.Stack.IsEmpty() {
					t.Fatal("unaffordable card-copy cast did not roll back")
				}
				return
			}
			spell, _ := g.Stack.Peek()
			if p.ManaPool.Total() != 0 || spell.CastCopy != route.copyCard || spellCastEventCount(g) != 1 {
				t.Fatal("exile route did not pay Squad and become cast")
			}
			if e.putTriggeredAbilitiesOnStack(g) != route.copyCard {
				t.Fatal("only the cast card copy should trigger Cascade before entry")
			}
			if route.copyCard {
				cascade, _ := g.Stack.Peek()
				if !isCascadeTrigger(cascade) || !counterStackObject(g, cascade.ID) {
					t.Fatal("cast card copy did not produce Cascade")
				}
			}
			if route.counter {
				if !counterStackObject(g, spell.ID) || !p.Graveyard.Contains(card) || e.putTriggeredAbilitiesOnStack(g) {
					t.Fatal("countered spell entered or produced a Squad trigger")
				}
				return
			}
			e.resolveTopOfStack(g, log)
			requireSquadBatches(t, e, g, game.Player1, 2)
			if spellCastEventCount(g) != 1 || p.Exile.Contains(card) != route.copyCard {
				t.Fatal("wrong number of casts or wrong destination for the physical card")
			}
		})
	}
}

func TestSquadStackCopies(t *testing.T) {
	for _, name := range []string{"ordinary", "storm"} {
		t.Run(name, func(t *testing.T) {
			g, e := castCopyProvenanceGame(), NewEngine(nil)
			def := squadFixture(cost.Mana{cost.O(1)})
			log := &TurnLog{}
			wantCasts := 1
			if name == "storm" {
				def.StaticAbilities = append(def.StaticAbilities, game.StormStaticBody)
				first := addCardToHand(g, game.Player1, simpleGainLifeInstant("Earlier spell"))
				if !e.applyAction(g, game.Player1, action.CastSpell(first, nil, 0, nil)) {
					t.Fatal("earlier cast failed")
				}
				e.resolveTopOfStack(g, log)
				wantCasts++
			}
			card := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.C, 3)
			cast := action.AnnounceSpell(action.CastSpellAction{CardID: card, SourceZone: zone.Hand, SquadCounts: []int{2}})
			if !e.applyAction(g, game.Player1, cast) {
				t.Fatal("Squad cast failed")
			}
			original, _ := g.Stack.Peek()
			copier := game.Player2
			if name == "storm" {
				copier = game.Player1
				if !e.putTriggeredAbilitiesOnStack(g) || !counterStackObject(g, original.ID) {
					t.Fatal("Storm did not trigger or original could not be countered")
				}
				// The Storm trigger must now copy the paid spell from LKI.
				e.resolveTopOfStack(g, log)
			} else {
				r := &effectResolver{game: g, engine: e, log: log}
				if res, _ := copyStackObjectForPlayer(r, game.CopyStackObject{}, original, copier); !res.succeeded {
					t.Fatal("ordinary spell copy failed")
				}
				counterStackObject(g, original.ID)
			}
			if e.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
				t.Fatal("spell copy did not stay distinct from a cast")
			}
			e.resolveTopOfStack(g, log)
			requireSquadBatches(t, e, g, copier, 2)
			if len(g.Battlefield) != 3 || spellCastEventCount(g) != wantCasts {
				t.Fatal("expected the resolved spell copy and two Squad copies without another cast")
			}
		})
	}
}

func TestSquadEntryIdentity(t *testing.T) {
	t.Run("source-departed-on-clone", func(t *testing.T) {
		g, e := castCopyProvenanceGame(), NewEngine(nil)
		card := addCardToHand(g, game.Player1, squadFixture(cost.Mana{cost.O(1)}))
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		if !e.applyAction(g, game.Player1, action.AnnounceSpell(action.CastSpellAction{
			CardID: card, SourceZone: zone.Hand, SquadCounts: []int{2},
		})) {
			t.Fatal("Squad cast failed")
		}
		clone := g.Clone()
		originalSpell, _ := g.Stack.Peek()
		clonedSpell, _ := clone.Stack.Peek()
		originalSpell.SquadCounts[0] = 1 // Only the original branch's state changes.
		if clonedSpell.SquadCounts[0] != 2 {
			t.Fatal("cloned spell aliased the original Squad choices")
		}
		e.resolveTopOfStack(clone, &TurnLog{})
		source := permanentForCard(clone, card)
		source.Counters.Add(counter.PlusOnePlusOne, 1)
		if _, ok := destroyPermanent(clone, source.ObjectID); !ok {
			t.Fatal("could not destroy the source before Squad resolved")
		}
		requireSquadBatches(t, e, clone, game.Player1, 2)
		if len(clone.Battlefield) != 2 || !clone.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatal("the captured trigger did not survive its source")
		}
		for _, token := range clone.Battlefield {
			if token.Counters.Get(counter.PlusOnePlusOne) != 0 {
				t.Fatal("the Squad copy inherited noncopiable counters")
			}
		}
	})
	t.Run("lost-ability", func(t *testing.T) {
		g, e := castCopyProvenanceGame(), NewEngine(nil)
		card := addCardToHand(g, game.Player1, squadFixture(cost.Mana{cost.O(1)}))
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.ContinuousEffects = append(g.ContinuousEffects, game.ContinuousEffect{
			ID: g.IDGen.Next(), Layer: game.LayerAbility, RemoveAllAbilities: true,
			Group: game.BattlefieldGroup(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
		})
		if !e.applyAction(g, game.Player1, action.AnnounceSpell(action.CastSpellAction{
			CardID: card, SourceZone: zone.Hand, SquadCounts: []int{1},
		})) {
			t.Fatal("Squad cast failed")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		requireSquadBatches(t, e, g, game.Player1)
		if len(g.Battlefield) != 1 {
			t.Fatal("expected the original creature to enter")
		}
	})
	t.Run("different-squad-ability-on-entry", func(t *testing.T) {
		g, e := castCopyProvenanceGame(), NewEngine(nil)
		model := squadFixture(cost.Mana{cost.O(1)})
		model.Name = "Another creature with the same Squad cost"
		addCombatPermanent(g, game.Player1, model)
		def := squadFixture(cost.Mana{cost.O(1)})
		def.ReplacementAbilities = []game.ReplacementAbility{game.EntersAsCopyReplacement(
			"Enter as a copy of a creature", &game.Selection{RequiredTypes: []types.Card{types.Creature}},
			false, false, nil, false, nil, nil,
		)}
		card := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		if !e.applyAction(g, game.Player1, action.AnnounceSpell(action.CastSpellAction{
			CardID: card, SourceZone: zone.Hand, SquadCounts: []int{1},
		})) {
			t.Fatal("Squad cast failed")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		entered := permanentForCard(g, card)
		if entered == nil || permanentEffectiveName(g, entered) != model.Name || !hasKeyword(g, entered, game.Squad) {
			t.Fatal("the permanent did not enter with the copied Squad ability")
		}
		requireSquadBatches(t, e, g, game.Player1)
	})
}

func squadFixture(costs ...cost.Mana) *game.CardDef {
	def := vanillaCreature("Squad fixture", 2, 2)
	def.ManaCost = opt.Val(cost.Mana{cost.O(1)})
	def.StaticAbilities = []game.StaticAbility{{}}
	for _, manaCost := range costs {
		def.StaticAbilities[0].KeywordAbilities = append(def.StaticAbilities[0].KeywordAbilities, game.SquadKeyword{Cost: manaCost})
	}
	return def
}

func requireSquadBatches(t *testing.T, e *Engine, g *game.Game, controller game.PlayerID, want ...int) {
	t.Helper()
	e.putTriggeredAbilitiesOnStack(g)
	if g.Stack.Size() != len(want) {
		t.Fatalf("got %d triggers after entry, want %d", g.Stack.Size(), len(want))
	}
	var batches []int
	for range want {
		first := len(g.Events)
		e.resolveTopOfStack(g, &TurnLog{})
		n := 0
		var batch id.ID
		for _, event := range g.Events[first:] {
			if event.Kind != game.EventTokenCreated {
				continue
			}
			token, ok := permanentByObjectID(g, event.PermanentID)
			if !ok || !token.Token || event.Controller != controller || effectivePermanentValues(g, token).name != "Squad fixture" {
				t.Fatal("Squad did not create a copy of the entering permanent for the trigger controller")
			}
			if n == 0 {
				batch = event.SimultaneousID
			} else if batch == 0 || event.SimultaneousID != batch {
				t.Fatal("tokens from one Squad instance entered separately")
			}
			n++
		}
		batches = append(batches, n)
	}
	slices.Sort(batches)
	if !slices.Equal(batches, want) || e.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf("got token batches %v, want %v without extra triggers", batches, want)
	}
}
