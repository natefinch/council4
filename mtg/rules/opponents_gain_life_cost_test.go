package rules

import (
	"reflect"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

// Source review: Reverent Silence, Oracle e670d1c9-5e28-4df8-aad9-d08d19dc74e9,
// Nemesis #111, printing b82d3432-2167-4a65-8221-cb7b338e60d0; pinned Oracle
// corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Verified 2026-12-29 against https://api.scryfall.com/cards/b82d3432-2167-4a65-8221-cb7b338e60d0
// and its /rulings endpoint (empty). {3}{G} Sorcery: with a Forest, the caster
// may have each other player gain 6 life instead of paying the mana cost.
// On resolution, destroy all enchantments. This is an unregistered fixture.
// Official CR, effective 2026-11-06, linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 101.4, 118.9a-d, 118.11, 119.3/7/9/10, 601.2b/f-i: pay one announced
// alternative together with any other costs, before the cast event; each gain
// is simultaneous, replacements can change it, but a prohibition makes the
// payment impossible. 608.2c and 701.8a: only resolution destroys the
// enchantments. 707.10/12: copying a spell does not cast it or pay costs.
func opponentsGainLifeAlternativeFixture() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:     "Reverent Silence",
		ManaCost: opt.Val(cost.Mana{cost.O(3), cost.G}),
		Types:    []types.Card{types.Sorcery},
		AlternativeCosts: []cost.Alternative{{
			Label:            "Have each other player gain 6 life",
			ManaCost:         opt.Val(cost.Mana{}),
			Condition:        cost.AlternativeConditionControlsPermanentSubtype,
			ConditionSubtype: types.Forest,
			AdditionalCosts:  []cost.Additional{{Kind: cost.AdditionalOpponentsGainLife, Amount: 6}},
		}},
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
			Primitive: game.Destroy{Group: game.BattlefieldGroup(game.Selection{
				RequiredTypes: []types.Card{types.Enchantment},
			})},
		}}}.Ability()),
	}}
}

func opponentsGainLifeCastGame() (*game.Game, *Engine) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone
	return g, NewEngine(nil)
}

func assertLifeTotalsAfterCost(t *testing.T, g *game.Game, want [game.NumPlayers]int) {
	t.Helper()
	for i, player := range g.Players {
		if player.Life != want[i] {
			t.Errorf("player %d life = %d, want %d", i, player.Life, want[i])
		}
	}
}

func TestOpponentsGainLifeAlternativeCost(t *testing.T) {
	t.Run("Reverent Silence", func(t *testing.T) {
		g, engine := opponentsGainLifeCastGame()
		spellID := addCardToHand(g, game.Player1, opponentsGainLifeAlternativeFixture())
		enchantment := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Enchantment", Types: []types.Card{types.Enchantment},
		}})
		act := action.CastSpell(spellID, nil, 0, nil)
		addBasicLandPermanent(g, game.Player2, types.Forest)
		if containsAction(engine.legalActions(g, game.Player1), act) || engine.applyAction(g, game.Player1, act) {
			t.Fatal("an opponent's Forest allowed the caster to use the alternative")
		}
		forest := addBasicLandPermanent(g, game.Player1, types.Forest)
		forest.Tapped = true // The Forest enables the choice; it is not spent as mana.
		afterSetup := len(g.Events)
		if !containsAction(engine.legalActions(g, game.Player1), act) || !engine.applyAction(g, game.Player1, act) {
			t.Fatal("Forest-gated alternative was not offered and paid")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.AlternativeCost != 1 || spell.ManaSpentToCast != 0 || len(spell.Targets) != 0 {
			t.Fatalf("wrong spell announcement: %+v", spell)
		}
		value, ok := stackObjectManaValue(g, spell)
		if !ok || value != 4 {
			t.Fatalf("alternative changed the spell's mana value: %d (%t)", value, ok)
		}
		assertLifeTotalsAfterCost(t, g, [game.NumPlayers]int{40, 46, 46, 46})
		if _, ok := g.PermanentByID(enchantment.ObjectID); !ok {
			t.Fatal("enchantment was destroyed during payment")
		}
		var batch id.ID
		recipients := map[game.PlayerID]bool{}
		for _, event := range g.Events[afterSetup:] {
			switch event.Kind {
			case game.EventLifeGained:
				if len(recipients) == 0 {
					batch = event.SimultaneousID
				}
				if batch == 0 || batch != event.SimultaneousID || event.Amount != 6 ||
					event.Player == game.Player1 || recipients[event.Player] {
					t.Fatalf("wrong life-gain event: %+v", event)
				}
				recipients[event.Player] = true
			case game.EventSpellCast:
				if len(recipients) != 3 {
					t.Fatal("the cast event preceded one or more life gains")
				}
			}
		}
		if len(recipients) != 3 || countEventsOfKind(g.Events[afterSetup:], game.EventSpellCast) != 1 {
			t.Fatal("payment did not publish exactly one gain per opponent and one cast")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player2].Graveyard.Contains(enchantment.CardInstanceID) ||
			!g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("the enchantment and resolving spell did not reach their owners' graveyards")
		}
		assertLifeTotalsAfterCost(t, g, [game.NumPlayers]int{40, 46, 46, 46})
	})

	t.Run("replacement and eliminated player", func(t *testing.T) {
		g, engine := opponentsGainLifeCastGame()
		cardID := addCardToHand(g, game.Player1, opponentsGainLifeAlternativeFixture())
		addBasicLandPermanent(g, game.Player1, types.Forest)
		addReplacementPermanent(t, g, game.Player2, lifeGainReplacementCardDef(2, 0))
		addReplacementPermanent(t, g, game.Player3, lifeGainReplacementCardDef(1, -6))
		g.Players[game.Player4].Eliminated = true
		g.TurnOrder.Eliminate(game.Player4)
		denyLifeGainForCostTest(g, game.Player4, game.RuleEffectCantGainLife)
		observer := addTriggeredPermanent(g, game.Player2, &game.TriggerPattern{
			Event: game.EventLifeGained, Player: game.TriggerPlayerYou,
		}, nil, nil)
		before := len(g.Events)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("a replacement to zero or a departed player made the cost unpayable")
		}
		assertLifeTotalsAfterCost(t, g, [game.NumPlayers]int{40, 52, 40, 40})
		if countEventsOfKind(g.Events[before:], game.EventLifeGained) != 1 {
			t.Fatal("a replacement to zero or a departed player produced a life-gain event")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("the replaced life gain did not trigger an ability")
		}
		trigger, _ := g.Stack.Peek()
		if g.Stack.Size() != 2 || trigger.SourceID != observer.ObjectID ||
			trigger.TriggerEvent.Amount != 12 {
			t.Fatalf("life-gain trigger did not wait above the cast spell or capture the replaced amount: %+v", trigger)
		}
	})
}

func denyLifeGainForCostTest(g *game.Game, player game.PlayerID, kind game.RuleEffectKind) {
	g.RuleEffects = append(g.RuleEffects, game.RuleEffect{
		ID: g.IDGen.Next(), Kind: kind, Controller: player,
		AffectedPlayer: game.PlayerYou, Duration: game.DurationPermanent,
	})
}

func TestOpponentsGainLifeAlternativeRevalidatesBeforeSpending(t *testing.T) {
	g, _ := opponentsGainLifeCastGame()
	def := opponentsGainLifeAlternativeFixture()
	addBasicLandPermanent(g, game.Player1, types.Forest).Tapped = true
	cardID := addCardToHand(g, game.Player1, def)
	g.CostModifiers = []game.CostModifier{{Kind: game.CostModifierSpell, GenericIncrease: 1}}
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 1)
	req := payment.ForSpell(payment.SpellRequest{
		PlayerID: game.Player1, CardID: cardID, Card: def, SourceZone: zone.Hand,
	})
	plan := requireCompletePayment(t, g, req, payment.Partial{})
	denyLifeGainForCostTest(g, game.Player4, game.RuleEffectCantGainLife)
	before := len(g.Events)
	if _, ok, _ := paymentOrch.planner(g).Apply(plan); ok {
		t.Fatal("a completed plan was accepted after life gain was prohibited")
	}
	assertLifeTotalsAfterCost(t, g, [game.NumPlayers]int{40, 40, 40, 40})
	if pool.Total() != 1 || len(g.Events) != before {
		t.Fatal("rejected plan spent mana or published events")
	}
}

func TestOpponentsGainLifeAlternativeCopiesAndReplay(t *testing.T) {
	for _, route := range []string{"direct", "storm"} {
		t.Run(route, func(t *testing.T) {
			g, engine := opponentsGainLifeCastGame()
			def := opponentsGainLifeAlternativeFixture()
			if route == "storm" {
				castSurgeSetupSpell(t, engine, g, game.Player1)
				setup, _ := g.Stack.Peek()
				if !counterStackObject(g, setup.ID) {
					t.Fatal("could not clear the prior cast without its life gain")
				}
				def.StaticAbilities = []game.StaticAbility{game.StormStaticBody}
			} else {
				def.StaticAbilities = []game.StaticAbility{game.CascadeStaticBody}
			}
			cardID := addCardToHand(g, game.Player1, def)
			addBasicLandPermanent(g, game.Player1, types.Forest).Tapped = true
			g.Players[game.Player1].ManaPool.Add(mana.G, 1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 3)
			replay := g.Clone()
			cast := action.CastSpell(cardID, nil, 0, nil)
			var recorded, replayed TurnLog
			agents := conspireTestAgent(func(req game.ChoiceRequest) []int {
				if req.Prompt == "Choose spell cost" {
					for _, option := range req.Options {
						if strings.Contains(option.Label, "Have each other player gain 6 life") {
							return []int{option.Index}
						}
					}
					t.Fatal("conditional alternative missing from payment choice")
				}
				return req.DefaultSelection
			})
			if !engine.applyActionWithChoices(g, game.Player1, cast, agents, &recorded) || len(recorded.Choices) == 0 {
				t.Fatal("cast did not record the payment choice")
			}
			assertLifeTotalsAfterCost(t, replay, [game.NumPlayers]int{40, 40, 40, 40})
			next := 0
			if !engine.applyActionWithChoices(replay, game.Player1, cast, conspireTestAgent(func(game.ChoiceRequest) []int {
				if next >= len(recorded.Choices) {
					t.Fatal("unexpected replay choice")
				}
				selected := recorded.Choices[next].Selected
				next++
				return selected
			}), &replayed) || !reflect.DeepEqual(recorded.Choices, replayed.Choices) {
				t.Fatal("payment choice did not survive replay from a pre-cast clone")
			}
			for _, branch := range []*game.Game{g, replay} {
				original, _ := branch.Stack.Peek()
				if original.AlternativeCost != 1 {
					t.Fatalf("cast did not select the life-gain alternative: %+v", original)
				}
				if route == "storm" {
					engine.putTriggeredAbilitiesOnStack(branch)
					if trigger, ok := branch.Stack.Peek(); !ok || !isStormTrigger(trigger) {
						t.Fatal("actual cast did not trigger storm")
					}
				} else {
					engine.putTriggeredAbilitiesOnStack(branch)
					triggers := cascadeTriggersOnStack(branch)
					if len(triggers) != 1 || triggers[0].TriggerEvent.ManaValue != opt.Val(4) {
						t.Fatal("the alternative cast did not trigger cascade with the printed mana value")
					}
					branch.Stack.RemoveByID(triggers[0].ID)
					addEffectSpellToStack(branch, game.Player3, game.CopyStackObject{
						Object: game.TargetStackObjectReference(0),
					}, []game.Target{game.StackObjectTarget(original.ID)})
				}
				engine.resolveTopOfStack(branch, &TurnLog{})
				copied, _ := branch.Stack.Peek()
				if branch.Stack.Size() != 2 || !copied.Copy || copied.CastCopy || copied.AlternativeCost != 1 ||
					spellCastEvents(branch, original.ID) != 1 || spellCastEvents(branch, copied.ID) != 0 {
					t.Fatalf("stack copy changed the alternative choice or counted as cast: %+v", copied)
				}
				if engine.putTriggeredAbilitiesOnStack(branch) {
					t.Fatal("the non-cast copy generated a cast-keyed trigger")
				}
				engine.resolveTopOfStack(branch, &TurnLog{})
				if !counterStackObject(branch, original.ID) || !branch.Players[game.Player1].Graveyard.Contains(cardID) {
					t.Fatal("the original spell did not reach the graveyard when countered")
				}
				assertLifeTotalsAfterCost(t, branch, [game.NumPlayers]int{40, 46, 46, 46})
				if countEventsOfKind(branch.Events, game.EventLifeGained) != 3 {
					t.Fatal("copying, resolving or countering generated an extra payment")
				}
			}
		})
	}
}

func TestOpponentsGainLifeAlternativeOtherCastRoutes(t *testing.T) {
	for _, route := range []string{"paid exile", "prepared copy", "free physical", "free exile copy"} {
		t.Run(route, func(t *testing.T) {
			g, engine := opponentsGainLifeCastGame()
			def := opponentsGainLifeAlternativeFixture()
			addBasicLandPermanent(g, game.Player1, types.Forest).Tapped = true
			observer := addTriggeredPermanent(g, game.Player1, instantSorceryCastOnlyTrigger(), nil, nil)
			wantAlternative := cost.AlternativeIndex(1)
			wantLife := [game.NumPlayers]int{40, 46, 46, 46}
			var castOK bool
			switch route {
			case "paid exile":
				cardID := addCardToExile(g, game.Player1, def)
				g.RuleEffects = append(g.RuleEffects, castSpellsFromExileEffect(g, game.Player1))
				castOK = engine.applyAction(g, game.Player1, action.CastSpellFromZone(cardID, zone.Exile, nil, 0, nil))
			case "prepared copy":
				source := prepareCard()
				source.Alternate = opt.Val(def.CardFace)
				permanent := addCombatPermanent(g, game.Player1, source)
				permanent.Prepared = true
				castOK = engine.applyAction(g, game.Player1, action.CastSpellFaceFromZone(
					permanent.CardInstanceID, zone.Battlefield, game.FaceAlternate, nil, 0, nil)) && !permanent.Prepared
			case "free physical", "free exile copy":
				// The imposed free alternative cannot be combined with a
				// printed alternative, even though its Forest gate is met.
				wantAlternative = 0
				wantLife = [game.NumPlayers]int{40, 40, 40, 40}
				cardID := addCardToExile(g, game.Player1, def)
				if route == "free physical" {
					castOK = engine.castFreeOption(g, g.Players[game.Player1], game.Player1, g.CardInstances[cardID],
						action.CastSpellAction{CardID: cardID, SourceZone: zone.Exile}, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
				} else {
					castOK = castExiledCardCopy(engine, g, game.Player1, cardID, nil)
				}
			}
			spell, ok := g.Stack.Peek()
			wantCopy := route == "prepared copy" || route == "free exile copy"
			if !castOK || !ok || spell.AlternativeCost != wantAlternative || spell.CastCopy != wantCopy ||
				spellCastEvents(g, spell.ID) != 1 {
				t.Fatalf("wrong cast route or payment: %+v", spell)
			}
			assertLifeTotalsAfterCost(t, g, wantLife)
			if !engine.putTriggeredAbilitiesOnStack(g) {
				t.Fatal("the genuine cast did not trigger a cast-only ability")
			}
			trigger, _ := g.Stack.Peek()
			if g.Stack.Size() != 2 || trigger.SourceID != observer.ObjectID ||
				trigger.TriggerEvent.StackObjectID != spell.ID {
				t.Fatalf("unexpected cast-only trigger: %+v", trigger)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			engine.resolveTopOfStack(g, &TurnLog{})
			assertLifeTotalsAfterCost(t, g, wantLife)
		})
	}
}

func TestOpponentsGainLifeAlternativeCombinedCosts(t *testing.T) {
	for _, tc := range []struct {
		name       string
		denial     game.RuleEffectKind
		kickerMana int
		normal     bool
		wantCast   bool
	}{
		{name: "kicked alternative", kickerMana: 1, wantCast: true},
		{name: "unaffordable kicker"},
		{name: "opponent cannot gain life", denial: game.RuleEffectCantGainLife, kickerMana: 1},
		{name: "opponent life total cannot change", denial: game.RuleEffectLifeTotalCantChange, kickerMana: 1},
		{name: "choose printed cost", normal: true, kickerMana: 1, wantCast: true},
		{name: "printed cost remains payable under prohibition", normal: true, denial: game.RuleEffectCantGainLife, kickerMana: 1, wantCast: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, engine := opponentsGainLifeCastGame()
			def := opponentsGainLifeAlternativeFixture()
			def.AdditionalCosts = []cost.Additional{
				{Kind: cost.AdditionalPayLife, Amount: 2, ChoiceGroup: 1},
				{Kind: cost.AdditionalPayLife, Amount: 99, ChoiceGroup: 1},
			}
			def.StaticAbilities = []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{Cost: cost.Mana{cost.O(1)}}},
			}}
			cardID := addCardToHand(g, game.Player1, def)
			addBasicLandPermanent(g, game.Player1, types.Forest).Tapped = true
			if tc.denial != 0 {
				// The last opponent in the batch is prohibited; others could gain.
				denyLifeGainForCostTest(g, game.Player4, tc.denial)
				addReplacementPermanent(t, g, game.Player4, lifeGainReplacementCardDef(2, 0))
			}
			pool := &g.Players[game.Player1].ManaPool
			pool.Add(mana.C, tc.kickerMana)
			if tc.normal {
				pool.Add(mana.G, 1)
				pool.Add(mana.C, 3)
			}
			beforeMana, beforeEvents := pool.Total(), len(g.Events)
			act := action.AnnounceSpell(action.CastSpellAction{CardID: cardID, SourceZone: zone.Hand, KickerPaid: true})
			var agents [game.NumPlayers]PlayerAgent
			if tc.normal {
				agents[game.Player1] = &authoredCopyChoiceAgent{choose: func(request game.ChoiceRequest) []int {
					if request.Prompt == "Choose spell cost" {
						for _, option := range request.Options {
							if strings.HasPrefix(option.Label, "Normal cost") {
								return []int{option.Index}
							}
						}
						t.Fatalf("printed payment not offered: %+v", request.Options)
					}
					return request.DefaultSelection
				}}
			}
			if got := engine.applyActionWithChoices(g, game.Player1, act, agents, &TurnLog{}); got != tc.wantCast {
				t.Fatalf("combined cast = %t, want %t", got, tc.wantCast)
			}
			if !tc.wantCast {
				assertLifeTotalsAfterCost(t, g, [game.NumPlayers]int{40, 40, 40, 40})
				if !g.Players[game.Player1].Hand.Contains(cardID) || g.Stack.Size() != 0 ||
					pool.Total() != beforeMana || len(g.Events) != beforeEvents {
					t.Fatal("unpayable cost changed resources, zones, or event history")
				}
				return
			}
			spell, ok := g.Stack.Peek()
			if !ok || !spell.KickerPaid || spell.ManaSpentToCast != beforeMana || pool.Total() != 0 {
				t.Fatalf("costs did not combine: %+v", spell)
			}
			if tc.normal {
				if spell.AlternativeCost != 0 {
					t.Fatalf("paid an unchosen alternative: %+v", spell)
				}
				assertLifeTotalsAfterCost(t, g, [game.NumPlayers]int{38, 40, 40, 40})
			} else {
				if spell.AlternativeCost != 1 {
					t.Fatalf("missed the combined alternative: %+v", spell)
				}
				assertLifeTotalsAfterCost(t, g, [game.NumPlayers]int{38, 46, 46, 46})
			}
		})
	}
}
