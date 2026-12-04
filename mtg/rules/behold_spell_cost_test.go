package rules

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: the unregistered Engine probe uses Caustic Exhale's cast
// cost (Oracle c4023e1f-26e3-4225-98d0-3d33f6654616, pinned printing
// 488152ce-2048-4ccb-b2d6-b9628958286f): {B} and behold a Dragon or pay {1}.
// The verified 2026-11-06 CR, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// 701.4a permits either a matching controlled permanent or a matching hand
// card. CR 601.2b/f–h keeps the branch additional and permits choosing before
// consuming the same object for another cost, but after mana abilities.
// The printing's Scryfall rulings and CR 701.20a–c cover hand-reveal duration
// and repeat reveals; CR 707.10 distinguishes stack copies from fresh casts.

const chooseBeholdDragon = "Choose a Dragon you control"

func beholdCostProbe() *game.CardDef {
	def := simpleGainLifeInstant("Behold Cost Probe")
	def.ManaCost = opt.Val(cost.Mana{cost.B})
	def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
		{Label: chooseBeholdDragon, Costs: []cost.Additional{{Kind: cost.AdditionalChoosePermanent, Text: chooseBeholdDragon, SubtypesAny: cost.SubtypeSet{types.Dragon}}}},
		{Label: "Reveal a Dragon card", Costs: []cost.Additional{{Kind: cost.AdditionalReveal, Source: zone.Hand, SubtypesAny: cost.SubtypeSet{types.Dragon}}}},
		{Label: "Pay {1}", Mana: cost.Mana{cost.O(1)}},
	}}}
	return def
}

func beholdDragon(name string) *game.CardDef {
	def := vanillaCreature(name, 2, 2)
	def.Subtypes = []types.Sub{types.Dragon}
	return def
}

func TestBeholdCostChoosesControlledPermanentAndReplays(t *testing.T) {
	g := mainPhaseGame(game.Player1)
	e := NewEngine(nil)
	if _, ok := createTokenPermanent(g, game.Player1, beholdDragon("Dragon token")); !ok {
		t.Fatal("could not create a controlled Dragon token")
	}
	dragon := addCombatPermanent(g, game.Player1, beholdDragon("Tapped Dragon"))
	dragon.Tapped = true
	addCombatPermanent(g, game.Player2, beholdDragon("Opponent Dragon"))
	addCombatPermanent(g, game.Player1, beholdDragon("Phased Dragon")).PhasedOut = true
	victim := addCombatPermanent(g, game.Player2, vanillaCreature("Not a Dragon", 5, 5))
	def := beholdCostProbe()
	def.SpellAbility = opt.Val(game.Mode{
		Targets: []game.TargetSpec{{MinTargets: 1, MaxTargets: 1, Constraint: "target creature", Allow: game.TargetAllowPermanent,
			Selection: opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}})}},
		Sequence: []game.Instruction{{Primitive: game.ModifyPT{
			Object: game.TargetPermanentReference(0), PowerDelta: game.Fixed(-3), ToughnessDelta: game.Fixed(-3),
			Duration: game.DurationUntilEndOfTurn,
		}}},
	}.Ability())
	spell := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	act := action.CastSpell(spell, []game.Target{game.PermanentTarget(victim.ObjectID)}, 0, nil)
	var recorded []game.ChoiceDecision
	for index, branch := range []*game.Game{g, g.Clone()} {
		if !actionsContain(e.legalActions(branch, game.Player1), act) {
			t.Fatal("casting for {B} using only a controlled Dragon was not offered")
		}
		calls := 0
		log := &TurnLog{}
		agent := &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
			calls++
			if index > 0 {
				if calls > len(recorded) {
					t.Fatal("replay requested an extra choice")
				}
				return recorded[calls-1].Selected
			}
			if req.Kind == game.ChoiceTarget {
				for _, option := range req.Options {
					if slices.Contains(option.Targets, game.PermanentTarget(victim.ObjectID)) {
						return []int{option.Index}
					}
				}
				t.Fatal("expected target was not offered")
			}
			if req.Prompt != chooseBeholdDragon {
				t.Fatalf("unexpected choice prompt: %q", req.Prompt)
			}
			if len(req.Options) != 2 || req.Private {
				t.Fatalf("payment offered %+v, want only the two controlled, unphased Dragons", req)
			}
			for _, option := range req.Options {
				if slices.Contains(option.Targets, game.PermanentTarget(dragon.ObjectID)) {
					return []int{option.Index}
				}
			}
			t.Fatal("tapped Dragon wasn't offered for the non-tap cost")
			return nil
		}}
		if !e.applyActionWithChoices(branch, game.Player1, act, reboundKickerAgents(agent), log) {
			t.Fatal("choosing a controlled Dragon failed to pay for the spell")
		}
		obj, _ := branch.Stack.Peek()
		if obj.ManaSpentToCast != 1 || !slices.Equal(obj.AdditionalCostsPaid, []string{chooseBeholdDragon}) ||
			spellCastEvents(branch, obj.ID) != 1 || countEventsOfKind(branch.Events, game.EventCardRevealed) != 0 ||
			countEventsOfKind(branch.Events, game.EventObjectBecameTarget) != 1 {
			t.Fatal("permanent payment was not a genuine {B} cast with only the printed target and no reveal")
		}
		if calls != 2 || len(log.Choices) != 2 || log.Choices[1].Request.Prompt != chooseBeholdDragon {
			t.Fatal("the target and separate payment choice were not recorded")
		}
		if index == 0 {
			recorded = log.Choices
		} else if !reflect.DeepEqual(recorded, log.Choices) {
			t.Fatal("cloned game did not replay the same nondefault permanent choice")
		}
		e.resolveTopOfStack(branch, log)
		kept, ok := permanentByObjectID(branch, dragon.ObjectID)
		affected, _ := permanentByObjectID(branch, victim.ObjectID)
		if !ok || !kept.Tapped || !branch.Players[game.Player1].Graveyard.Contains(spell) ||
			effectivePower(branch, affected) != 2 {
			t.Fatal("the chosen Dragon was changed or the paid spell failed to resolve normally")
		}
	}
}

func TestBeholdCostRevealManaAndUnaffordableBranches(t *testing.T) {
	for _, name := range []string{"reveal", "mana", "unaffordable"} {
		t.Run(name, func(t *testing.T) {
			g := mainPhaseGame(game.Player1)
			e := NewEngine(nil)
			addCombatPermanent(g, game.Player2, beholdDragon("Opponent Dragon"))
			payer := g.Players[game.Player1]
			payer.ManaPool.Add(mana.B, 1)
			var revealed id.ID
			wantMana := 1
			switch name {
			case "reveal":
				revealed = addCardToHand(g, game.Player1, beholdDragon("Hand Dragon"))
			case "mana":
				addCombatPermanent(g, game.Player1, beholdDragon("Declined Dragon"))
				payer.ManaPool.Add(mana.C, 1)
				wantMana++
			}
			spell := addCardToHand(g, game.Player1, beholdCostProbe())
			act := action.CastSpell(spell, nil, 0, nil)
			if name == "unaffordable" {
				if actionsContain(e.legalActions(g, game.Player1), act) || e.applyAction(g, game.Player1, act) ||
					!payer.Hand.Contains(spell) || payer.ManaPool.Total() != 1 || g.Stack.Size() != 0 {
					t.Fatal("an opposing Dragon paid the cost, or a rejected cast changed resources")
				}
				return
			}
			agent := &revealOrPayCostAgent{costLabel: "Pay {1}"}
			if !e.applyActionWithChoices(g, game.Player1, act, reboundKickerAgents(agent), &TurnLog{}) ||
				name == "mana" && !agent.chosen {
				t.Fatal("the selected non-battlefield branch did not cast")
			}
			obj, _ := g.Stack.Peek()
			if obj.ManaSpentToCast != wantMana || payer.ManaPool.Total() != 0 {
				t.Fatalf("spent %d, want %d", obj.ManaSpentToCast, wantMana)
			}
			reveals := abundanceEvents(g, game.EventCardRevealed)
			if name == "reveal" && (!slices.Equal(reveals, []id.ID{revealed}) || !payer.Hand.Contains(revealed)) ||
				name == "mana" && len(reveals) != 0 {
				t.Fatalf("unexpected reveal events or hand state: %v", reveals)
			}
		})
	}
}

func TestBeholdCostCanChoosePermanentAlsoSacrificedAsCost(t *testing.T) {
	g := mainPhaseGame(game.Player1)
	e := NewEngine(nil)
	dragon := addCombatPermanent(g, game.Player1, beholdDragon("Only Dragon"))
	def := beholdCostProbe()
	def.AdditionalCosts = []cost.Additional{
		{Kind: cost.AdditionalSacrifice, ChoiceGroup: 1, SubtypesAny: cost.SubtypeSet{types.Dragon}},
		{Kind: cost.AdditionalDiscard, ChoiceGroup: 1},
	}
	def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{Cost: cost.Mana{cost.O(1)}}}}}
	spell := addCardToHand(g, game.Player1, def)
	payer := g.Players[game.Player1]
	payer.ManaPool.Add(mana.B, 1)
	payer.ManaPool.Add(mana.C, 1)
	act := action.CastMultikickedSpellFaceFromZone(spell, zone.Hand, game.FaceFront, nil, 0, nil, 1)
	if !e.applyAction(g, game.Player1, act) {
		t.Fatal("only Dragon should satisfy both the choice and the subsequent sacrifice while paying kicker")
	}
	obj, _ := g.Stack.Peek()
	if !obj.KickerPaid || obj.ManaSpentToCast != 2 || !slices.Contains(obj.AdditionalCostsPaid, chooseBeholdDragon) ||
		!payer.Graveyard.Contains(dragon.CardInstanceID) {
		t.Fatal("one of the three independent costs was not paid as announced")
	}
}

func TestBeholdCostRejectsDragonConsumedByManaAbility(t *testing.T) {
	g := mainPhaseGame(game.Player1)
	e := NewEngine(nil)
	addCombatPermanent(g, game.Player1, registryCardDef(t, "Phyrexian Altar"))
	addCombatPermanent(g, game.Player1, beholdDragon("Only Dragon"))
	spell := addCardToHand(g, game.Player1, beholdCostProbe())
	act := action.CastSpell(spell, nil, 0, nil)
	if actionsContain(e.legalActions(g, game.Player1), act) {
		t.Fatal("sacrificing the only Dragon for mana cannot pay a later behold cost")
	}
	other := addCombatPermanent(g, game.Player1, vanillaCreature("Altar fuel", 2, 2))
	if !actionsContain(e.legalActions(g, game.Player1), act) || !e.applyAction(g, game.Player1, act) ||
		!g.Players[game.Player1].Graveyard.Contains(other.CardInstanceID) {
		t.Fatal("the equivalent payment preserving the Dragon was not found and used")
	}
}

func TestBeholdCostAlternativeCastRoutes(t *testing.T) {
	for _, route := range []string{"paid exile", "free exile", "free card copy"} {
		t.Run(route, func(t *testing.T) {
			g := mainPhaseGame(game.Player1)
			e := NewEngine(nil)
			payer := g.Players[game.Player1]
			card := addExiledInstant(g, game.Player1, beholdCostProbe())
			cast := func(agents [game.NumPlayers]PlayerAgent) bool {
				switch route {
				case "paid exile":
					return e.castPaidSpellFromSource(g, payer, game.Player1, card, zone.Exile, agents, &TurnLog{})
				case "free exile":
					return e.castFreeOption(g, payer, game.Player1, g.CardInstances[card],
						action.CastSpellAction{CardID: card, SourceZone: zone.Exile}, false, agents, &TurnLog{})
				default:
					return e.castFreeCopyOfCard(g, game.Player1, card, agents, &TurnLog{})
				}
			}
			var wantMana int
			if route == "paid exile" {
				payer.ManaPool.Add(mana.B, 1)
				wantMana = 1
			}
			agents := reboundKickerAgents(&proposedSpellManaAgent{})
			if cast(agents) || !payer.Exile.Contains(card) || g.Stack.Size() != 0 || payer.ManaPool.Total() != wantMana {
				t.Fatal("casting without any payable additional branch did not fail atomically")
			}
			addCombatPermanent(g, game.Player1, beholdDragon("Exile Dragon"))
			if route == "free exile" {
				decline := &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
					for _, option := range req.Options {
						if strings.HasPrefix(option.Label, "Don't cast ") {
							return []int{option.Index}
						}
					}
					t.Fatal("the optional cast did not offer to decline")
					return nil
				}}
				if e.chooseAndCastFreeSpellFromSourceMay(g, payer, game.Player1, card, zone.Exile, game.Selection{},
					opt.V[int]{}, false, true, reboundKickerAgents(decline), &TurnLog{}) ||
					!payer.Exile.Contains(card) || g.Stack.Size() != 0 {
					t.Fatal("declining a payable free cast changed the game")
				}
			}
			if !cast(agents) {
				t.Fatal("exile route did not allow choosing a controlled Dragon")
			}
			obj, _ := g.Stack.Peek()
			copyCard := route == "free card copy"
			if obj.Copy != copyCard || obj.CastCopy != copyCard || obj.SourceZone != zone.Exile ||
				obj.ManaSpentToCast != wantMana || !slices.Equal(obj.AdditionalCostsPaid, []string{chooseBeholdDragon}) ||
				spellCastEvents(g, obj.ID) != 1 || payer.Exile.Contains(card) != copyCard {
				t.Fatal("exile route did not finish payment and emit exactly one genuine cast")
			}
		})
	}
}

func TestBeholdCostSpellCopiesDontChooseOrPayAgain(t *testing.T) {
	g := mainPhaseGame(game.Player1)
	e := NewEngine(nil)
	castInstantFor(t, e, g, game.Player1, "Earlier spell")
	e.resolveTopOfStack(g, &TurnLog{})
	dragon := addCombatPermanent(g, game.Player1, beholdDragon("Only Dragon"))
	def := beholdCostProbe()
	def.StaticAbilities = []game.StaticAbility{game.StormStaticBody}
	card := addCardToHand(g, game.Player1, def)
	payer := g.Players[game.Player1]
	payer.ManaPool.Add(mana.B, 1)
	if !e.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
		t.Fatal("original couldn't be cast")
	}
	original, _ := g.Stack.Peek()
	if !movePermanentToZone(g, dragon, zone.Graveyard) || !e.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("could not remove the Dragon and put the original's storm trigger on the stack")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	addEffectSpellToStack(g, game.Player1, game.CopyStackObject{Object: game.TargetStackObjectReference(0)},
		[]game.Target{game.StackObjectTarget(original.ID)})
	e.resolveTopOfStack(g, &TurnLog{})
	copies := stormCopiesOf(g, card)
	if len(copies) != 2 || !counterStackObjectWithDestination(g, original.ID, false, game.CounteredSpellGraveyard) {
		t.Fatal("expected a direct copy, a storm copy, and a counterable original")
	}
	for _, copy := range copies {
		if copy.CastCopy || spellCastEvents(g, copy.ID) != 0 {
			t.Fatal("a stack copy was treated as a fresh cast")
		}
		e.resolveTopOfStack(g, &TurnLog{})
	}
	if g.Stack.Size() != 0 || !payer.Graveyard.Contains(card) || payer.Life != 43 || payer.ManaPool.Total() != 0 {
		t.Fatal("the copies did not resolve without needing mana or the beheld permanent")
	}
}
