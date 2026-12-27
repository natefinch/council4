package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const ritualCostText = "Put a -1/-1 counter on a creature you control"

// Source review: Scarscale Ritual, Oracle ID 367ec7c5-8c76-4af6-b941-a3a8c2ff67ff,
// printing 71d3f64a-ffb9-4f66-91c0-463b5d2d381b (SHM 175), pinned corpus
// SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Verified 2026-12-27 at https://api.scryfall.com/cards/71d3f64a-ffb9-4f66-91c0-463b5d2d381b
// and its /rulings endpoint: {1}{U/B} Sorcery, "As an additional cost to cast this
// spell, put a -1/-1 counter on a creature you control.\nDraw two cards."
// The sole WotC ruling (2008-05-01) says it can't be cast without a controlled creature.
// The official CR linked by https://magic.wizards.com/en/rules, effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1a, 118.3, 118.8, 122.6 and 601.2f–i make this a non-targeted battlefield
// choice paid before the cast event; 121.1–2 puts two library cards in hand on
// resolution. CR 118.9d, 118.11, 707.10 and 707.12 distinguish alternative
// mana, replacement of payment actions, stack copies, and newly cast copies.
func scarscaleRitualCostProbe() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black),
		CardFace: game.CardFace{
			Name:     "Scarscale Ritual",
			ManaCost: opt.Val(cost.Mana{cost.O(1), cost.HybridMana(mana.U, mana.B)}),
			Types:    []types.Card{types.Sorcery},
			AdditionalCosts: []cost.Additional{{
				Kind: cost.AdditionalPutCounterOnPermanent, Text: ritualCostText, Amount: 1,
				CounterKind: counter.MinusOneMinusOne, MatchPermanentType: true, PermanentType: types.Creature,
			}},
			SpellAbility: opt.Val(game.Mode{
				Sequence: []game.Instruction{{Primitive: game.Draw{Amount: game.Fixed(2), Player: game.ControllerReference()}}},
			}.Ability()),
			OracleText: "As an additional cost to cast this spell, put a -1/-1 counter on a creature you control.\nDraw two cards.",
		},
	}
}

func TestScarscaleRitualCostAndDraw(t *testing.T) {
	e, g := NewEngine(nil), mainPhaseGame(game.Player1)
	first := addCombatPermanent(g, game.Player1, vanillaCreature("First creature", 2, 2))
	chosen := addCombatPermanent(g, game.Player1, vanillaCreature("Tapped creature", 2, 2))
	chosen.Tapped = true
	addCombatPermanent(g, game.Player2, vanillaCreature("Opponent creature", 2, 2))
	addCombatPermanent(g, game.Player1, vanillaCreature("Phased creature", 2, 2)).PhasedOut = true
	addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Artifact", Types: []types.Card{types.Artifact}}})
	drawn := []id.ID{
		addCardToLibrary(g, game.Player1, vanillaCreature("Draw one", 1, 1)),
		addCardToLibrary(g, game.Player1, vanillaCreature("Draw two", 1, 1)),
	}
	card := addCardToHand(g, game.Player1, scarscaleRitualCostProbe())
	fuseAddMana(g, game.Player1, mana.C, mana.U)
	cast := action.CastSpell(card, nil, 0, nil)
	if !actionsContain(e.legalActions(g, game.Player1), cast) {
		t.Fatal("Scarscale Ritual cast was not offered with two eligible creatures and its mana")
	}
	log := &TurnLog{}
	agent := &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
		if req.Prompt != ritualCostText || req.Kind == game.ChoiceTarget || req.Private || len(req.Options) != 2 {
			t.Fatalf("want a public cost choice between the two eligible creatures, got %+v", req)
		}
		for _, option := range req.Options {
			if slices.Contains(option.Targets, game.PermanentTarget(chosen.ObjectID)) {
				return []int{option.Index}
			}
		}
		t.Fatal("the tapped creature wasn't offered")
		return nil
	}}
	replay := g.Clone()
	if !e.applyActionWithChoices(g, game.Player1, cast, reboundKickerAgents(agent), log) || len(log.Choices) != 1 {
		t.Fatal("the spell didn't cast with one recorded creature choice")
	}
	if !e.applyActionWithChoices(replay, game.Player1, cast, replayAgentsFromTurnLog(log), &TurnLog{}) {
		t.Fatal("the recorded payment didn't replay on the clone")
	}
	for _, branch := range []*game.Game{g, replay} {
		top, _ := branch.Stack.Peek()
		p := branch.Players[game.Player1]
		if top == nil || len(top.Targets) != 0 || top.ManaSpentToCast != 2 || p.ManaPool.Total() != 0 ||
			!slices.Equal(top.AdditionalCostsPaid, []string{ritualCostText}) || p.Hand.Size() != 0 || p.Library.Size() != 2 {
			t.Fatal("cast must pay mana and record the untargeted counter cost without drawing")
		}
		paid, castEvent := -1, -1
		for i, event := range branch.Events {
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
				t.Fatal("the cost creature became a spell target")
			}
		}
		recipient, _ := permanentByObjectID(branch, chosen.ObjectID)
		unselected, _ := permanentByObjectID(branch, first.ObjectID)
		if paid < 0 || paid >= castEvent || recipient.Counters.Get(counter.MinusOneMinusOne) != 1 || !unselected.Counters.IsEmpty() {
			t.Fatal("the chosen creature alone must get the counter before the cast event")
		}
		e.resolveTopOfStack(branch, &TurnLog{})
		if p.Hand.Size() != 2 || !p.Hand.Contains(drawn[0]) || !p.Hand.Contains(drawn[1]) || !p.Graveyard.Contains(card) {
			t.Fatal("Scarscale Ritual didn't draw the two library cards and go to the graveyard")
		}
	}
}

func TestScarscaleRitualCannotCastWithoutControlledCreature(t *testing.T) {
	e, g := NewEngine(nil), mainPhaseGame(game.Player1)
	opposing := addCombatPermanent(g, game.Player2, vanillaCreature("Opponent creature", 2, 2))
	card := addCardToHand(g, game.Player1, scarscaleRitualCostProbe())
	fuseAddMana(g, game.Player1, mana.C, mana.B)
	cast := action.CastSpell(card, nil, 0, nil)
	if actionsContain(e.legalActions(g, game.Player1), cast) || e.applyAction(g, game.Player1, cast) ||
		g.Stack.Size() != 0 || !g.Players[game.Player1].Hand.Contains(card) ||
		g.Players[game.Player1].ManaPool.Total() != 2 || !opposing.Counters.IsEmpty() {
		t.Fatal("an opposing creature must not enable the cast or change any payment resources")
	}
}

func putCounterSpellFixture() *game.CardDef {
	def := scarscaleRitualCostProbe()
	def.Name, def.OracleText = "Put counter cost fixture", ""
	return def
}

func TestPutCounterCostCombinedPayment(t *testing.T) {
	for _, route := range []string{"decline kicker", "kicker unaffordable", "kicker sacrifices recipient"} {
		t.Run(route, func(t *testing.T) {
			e, g := NewEngine(nil), mainPhaseGame(game.Player1)
			def := putCounterSpellFixture()
			def.AdditionalCosts[0].Amount = 2
			def.AdditionalCosts[0].Text = ""
			def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{
				Cost: cost.Mana{cost.B},
				AdditionalCosts: []cost.Additional{
					{Kind: cost.AdditionalPayLife, Amount: 2, ChoiceGroup: 1},
					{Kind: cost.AdditionalSacrifice, MatchPermanentType: true, PermanentType: types.Creature, ChoiceGroup: 1},
				},
			}}}}
			recipient := addCombatPermanent(g, game.Player1, vanillaCreature("Only creature", 4, 4))
			p := g.Players[game.Player1]
			p.Life = 1
			card := addCardToHand(g, game.Player1, def)
			fuseAddMana(g, game.Player1, mana.C, mana.U)
			cast := action.CastKickedSpell(card, nil, 0, nil)
			switch route {
			case "decline kicker":
				cast = action.CastSpell(card, nil, 0, nil)
				fuseAddMana(g, game.Player1, mana.B)
			case "kicker sacrifices recipient":
				fuseAddMana(g, game.Player1, mana.B)
			}
			ok := e.applyAction(g, game.Player1, cast)
			if route == "kicker unaffordable" {
				if ok || g.Stack.Size() != 0 || !p.Hand.Contains(card) || !recipient.Counters.IsEmpty() || p.ManaPool.Total() != 2 {
					t.Fatal("unaffordable kicker partially paid the spell's costs")
				}
				return
			}
			top, _ := g.Stack.Peek()
			kicked := route == "kicker sacrifices recipient"
			if !ok || top == nil || top.KickerPaid != kicked || recipient.Counters.Get(counter.MinusOneMinusOne) != 2 ||
				p.Graveyard.Contains(recipient.CardInstanceID) != kicked || p.Life != 1 {
				t.Fatal("the one recipient should get both counters and be sacrificed only for the chosen kicker")
			}
			if kicked {
				paid, sacrificed := -1, -1
				for i, event := range g.Events {
					if event.PermanentID == recipient.ObjectID {
						switch event.Kind {
						case game.EventCountersAdded:
							paid = i
						case game.EventPermanentSacrificed:
							sacrificed = i
						}
					}
				}
				if paid < 0 || paid >= sacrificed || top.ManaSpentToCast != 3 || p.ManaPool.Total() != 0 {
					t.Fatal("the mandatory counter cost must precede the sacrifice, with all mana paid")
				}
			} else if top.ManaSpentToCast != 2 || p.ManaPool.Total() != 1 {
				t.Fatal("declining kicker should only pay two mana")
			}
		})
	}
}

func TestPutCounterCostAfterManaAbilities(t *testing.T) {
	e, g := NewEngine(nil), mainPhaseGame(game.Player1)
	addCombatPermanent(g, game.Player1, registryCardDef(t, "Phyrexian Altar"))
	first := addCombatPermanent(g, game.Player1, vanillaCreature("First creature", 2, 2))
	card := addCardToHand(g, game.Player1, putCounterSpellFixture())
	cast := action.CastSpell(card, nil, 0, nil)
	fuseAddMana(g, game.Player1, mana.C)
	p := g.Players[game.Player1]
	if actionsContain(e.legalActions(g, game.Player1), cast) || e.applyAction(g, game.Player1, cast) ||
		p.ManaPool.Total() != 1 || p.Graveyard.Contains(first.CardInstanceID) ||
		!p.Hand.Contains(card) || !first.Counters.IsEmpty() {
		t.Fatal("a creature sacrificed for mana cannot pay a later counter cost")
	}
	second := addCombatPermanent(g, game.Player1, vanillaCreature("Second creature", 2, 2))
	if !actionsContain(e.legalActions(g, game.Player1), cast) || !e.applyAction(g, game.Player1, cast) {
		t.Fatal("with a second creature, one can produce mana and the other can pay the counter")
	}
	for _, creature := range []*game.Permanent{first, second} {
		want := 1
		if p.Graveyard.Contains(creature.CardInstanceID) {
			want = 0
		}
		if creature.Counters.Get(counter.MinusOneMinusOne) != want {
			t.Fatal("the recipient must be the creature that survived the mana ability")
		}
	}
	if p.Graveyard.Size() != 1 || p.ManaPool.Total() != 0 {
		t.Fatal("expected exactly one sacrifice for mana and both mana spent")
	}
}

func TestPutCounterCostReplacement(t *testing.T) {
	for _, tc := range []struct {
		name        string
		delta, want int
	}{{"increase", 1, 2}, {"reduce to zero", -1, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			e, g := NewEngine(nil), mainPhaseGame(game.Player1)
			recipient := addCombatPermanent(g, game.Player1, vanillaCreature("Recipient", 4, 4))
			g.ReplacementEffects = append(g.ReplacementEffects, game.ReplacementEffect{
				ID: g.IDGen.Next(), MatchEvent: game.EventCountersAdded, MatchCounterKind: true,
				CounterKindFilter: counter.MinusOneMinusOne, CounterAddend: tc.delta, Duration: game.DurationPermanent,
			})
			card := addCardToHand(g, game.Player1, putCounterSpellFixture())
			fuseAddMana(g, game.Player1, mana.C, mana.U)
			if !e.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) ||
				recipient.Counters.Get(counter.MinusOneMinusOne) != tc.want {
				t.Fatal("the replaced counter placement must still pay the cost")
			}
			top, _ := g.Stack.Peek()
			events := countEventsOfKind(g.Events, game.EventCountersAdded)
			if top == nil || spellCastEvents(g, top.ID) != 1 || events != min(tc.want, 1) {
				t.Fatal("the cast must succeed and only emit a placement event for nonzero counters")
			}
		})
	}
}

func TestPutCounterCostStackCopies(t *testing.T) {
	for _, route := range []string{"direct", "storm"} {
		t.Run(route, func(t *testing.T) {
			e, g := permanentCopyEngine(t), mainPhaseGame(game.Player1)
			def := putCounterSpellFixture()
			priorCasts := 0
			if route == "storm" {
				def.StaticAbilities = []game.StaticAbility{game.StormStaticBody}
				castInstantFor(t, e, g, game.Player1, "Earlier spell")
				e.resolveTopOfStack(g, &TurnLog{})
				priorCasts++
			}
			recipient := addCombatPermanent(g, game.Player1, vanillaCreature("Recipient", 4, 4))
			card := addCardToHand(g, game.Player1, def)
			for range 2 {
				addCardToLibrary(g, game.Player1, vanillaCreature("Draw card", 1, 1))
			}
			fuseAddMana(g, game.Player1, mana.C, mana.B)
			if !e.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
				t.Fatal("paying the original cast failed")
			}
			original, _ := g.Stack.Peek()
			if route == "direct" {
				copyPermanentSpell(t, e, g, original, game.Player1)
			} else {
				if !e.putTriggeredAbilitiesOnStack(g) {
					t.Fatal("the actual cast didn't trigger storm")
				}
				e.resolveTopOfStack(g, &TurnLog{})
			}
			copied, _ := g.Stack.Peek()
			if copied == nil || !copied.Copy || copied.CastCopy || spellCastEvents(g, copied.ID) != 0 ||
				spellCastEventCount(g) != priorCasts+1 || !slices.Equal(copied.AdditionalCostsPaid, []string{ritualCostText}) {
				t.Fatal("a stack copy must retain the receipt without paying or triggering another cast")
			}
			if !counterStackObject(g, original.ID) || recipient.Counters.Get(counter.MinusOneMinusOne) != 1 ||
				!g.Players[game.Player1].Graveyard.Contains(card) || g.Players[game.Player1].Hand.Size() != 0 {
				t.Fatal("countering the original must not refund its cost or draw any cards")
			}
			e.resolveTopOfStack(g, &TurnLog{})
			if g.Stack.Size() != 0 || g.Players[game.Player1].Hand.Size() != 2 || recipient.Counters.Get(counter.MinusOneMinusOne) != 1 {
				t.Fatal("only the copy should resolve and neither copying nor resolving should put more counters")
			}
		})
	}
}

func TestPutCounterCostPreparedCopy(t *testing.T) {
	e, g := NewEngine(nil), mainPhaseGame(game.Player1)
	def := prepareCard()
	def.Alternate = opt.Val(putCounterSpellFixture().CardFace)
	source, ok := createTokenPermanent(g, game.Player1, def)
	if !ok || !source.Prepared {
		t.Fatal("couldn't create a prepared permanent")
	}
	recipient := addCombatPermanent(g, game.Player1, vanillaCreature("Another creature", 2, 2))
	fuseAddMana(g, game.Player1, mana.C, mana.B)
	agent := &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
		for _, option := range req.Options {
			if slices.Contains(option.Targets, game.PermanentTarget(recipient.ObjectID)) {
				return []int{option.Index}
			}
		}
		t.Fatalf("payment didn't offer the other creature: %+v", req)
		return nil
	}}
	cast := action.CastSpellFaceFromZone(source.ObjectID, zone.Battlefield, game.FaceAlternate, nil, 0, nil)
	if !actionsContain(e.legalActions(g, game.Player1), cast) ||
		!e.applyActionWithChoices(g, game.Player1, cast, reboundKickerAgents(agent), &TurnLog{}) {
		t.Fatal("the prepared copy didn't cast with the chosen creature as payment")
	}
	top, _ := g.Stack.Peek()
	if top == nil || !top.CastCopy || top.SourceZone != zone.Exile || top.ManaSpentToCast != 2 ||
		source.Prepared || !source.Counters.IsEmpty() || recipient.Counters.Get(counter.MinusOneMinusOne) != 1 ||
		spellCastEvents(g, top.ID) != 1 {
		t.Fatal("the prepared copy must pay for a genuine cast without putting counters on its source")
	}
}

func TestPutCounterCostExileCastRoutes(t *testing.T) {
	for _, route := range []string{"priority exile", "paid during resolution", "free exile", "cast card copy"} {
		t.Run(route, func(t *testing.T) {
			e, g := NewEngine(nil), mainPhaseGame(game.Player1)
			p := g.Players[game.Player1]
			// Keep the trigger source ineligible for the placement cost.
			trigger := triggeredCreature(&game.TriggerPattern{
				Event: game.EventSpellCast, Controller: game.TriggerControllerYou,
			}, []game.Instruction{{Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(1)}}}, nil)
			trigger.Types = []types.Card{types.Enchantment}
			addCombatPermanent(g, game.Player1, trigger)
			def := putCounterSpellFixture()
			var card id.ID
			if route == "priority exile" {
				card = addCardToHand(g, game.Player1, def)
				priorityTestSource(g, card, zone.Exile)
			} else {
				card = addCardToExile(g, game.Player1, def)
			}
			wantMana := 0
			if route == "priority exile" || route == "paid during resolution" {
				wantMana = 2
				fuseAddMana(g, game.Player1, mana.C, mana.U)
			}
			agents := [game.NumPlayers]PlayerAgent{}
			cast := func() bool {
				switch route {
				case "priority exile":
					return e.applyActionWithChoices(g, game.Player1, action.CastSpellFromZone(card, zone.Exile, nil, 0, nil), agents, &TurnLog{})
				case "paid during resolution":
					return e.castPaidTargetedSpell(g, game.Player1, card, zone.Exile, agents, &TurnLog{})
				case "free exile":
					return e.castFreeSpellFromExile(g, game.Player1, card, agents, &TurnLog{})
				default:
					return e.castFreeCopyOfCard(g, game.Player1, card, agents, &TurnLog{})
				}
			}
			if cast() || !p.Exile.Contains(card) || p.ManaPool.Total() != wantMana || g.Stack.Size() != 0 {
				t.Fatal("the exile route must not waive the mandatory counter cost")
			}
			unselected := addCombatPermanent(g, game.Player1, vanillaCreature("Nonchosen creature", 4, 4))
			recipient := addCombatPermanent(g, game.Player1, vanillaCreature("Recipient", 4, 4))
			agents = reboundKickerAgents(&authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
				if req.Prompt != ritualCostText {
					return req.DefaultSelection
				}
				for _, option := range req.Options {
					if slices.Contains(option.Targets, game.PermanentTarget(recipient.ObjectID)) {
						return []int{option.Index}
					}
				}
				t.Fatal("the resolution cast didn't offer the intended cost creature")
				return nil
			}})
			if !cast() {
				t.Fatal("the exile route couldn't pay for the spell")
			}
			top, _ := g.Stack.Peek()
			copyCast := route == "cast card copy"
			if top == nil || top.SourceZone != zone.Exile || top.ManaSpentToCast != wantMana ||
				top.Copy != copyCast || top.CastCopy != copyCast || p.Exile.Contains(card) != copyCast ||
				!slices.Equal(top.AdditionalCostsPaid, []string{ritualCostText}) ||
				recipient.Counters.Get(counter.MinusOneMinusOne) != 1 || !unselected.Counters.IsEmpty() ||
				spellCastEvents(g, top.ID) != 1 {
				t.Fatal("the exile route must pay the counter and emit exactly one genuine cast")
			}
			life := p.Life
			if !e.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 2 {
				t.Fatal("the paid cast should trigger the cast listener once")
			}
			e.resolveTopOfStack(g, &TurnLog{})
			if p.Life != life+1 || g.Stack.Size() != 1 {
				t.Fatal("the cast listener didn't resolve above the paid spell")
			}
		})
	}
}
