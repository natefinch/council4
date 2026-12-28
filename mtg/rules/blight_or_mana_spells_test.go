package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Bogslither's Embrace, Oracle 21695c70-f746-4d77-b6d3-e2713a5c929e,
// printing 4beca2e7-9c6d-493b-b15f-69e483a8dfff; current pinned text is
// "{1}{B} Sorcery — As an additional cost to cast this spell, blight 1 or pay
// {3}. (To blight 1, put a -1/-1 counter on a creature you control.) Exile
// target creature." Its rulings endpoint
// https://api.scryfall.com/cards/4beca2e7-9c6d-493b-b15f-69e483a8dfff/rulings
// returned six WotC rulings dated 2025-11-17. They establish that blight is
// paid during announcement, all counters go on one creature, the creature need
// not survive, and blight is unavailable without an eligible controlled creature.
// The current official CR linked from https://magic.wizards.com/en/rules,
// effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1a/115.2, 118.8, 601.2b-c/e-i, 608.2b-c, 701.6a-b, 701.68a-b, and 122.3.
// These require the optional blight or {3} branch to add to {1}{B}, the blight
// recipient to be a chosen creature you control rather than a target, and the
// creature target to be exiled only when the spell resolves.
func TestBogslithersEmbraceScenario(t *testing.T) {
	t.Run("Bogslither's Embrace", func(t *testing.T) {
		def := registeredBlightSpell(t, "21695c70-f746-4d77-b6d3-e2713a5c929e", "Bogslither's Embrace")
		for _, branch := range []struct {
			name              string
			label             string
			genericAvailable  int
			expectedManaSpent int
			genericRemaining  int
			paysWithBlight    bool
		}{
			{name: "blight", label: "Blight 1", genericAvailable: 4, expectedManaSpent: 2, genericRemaining: 3, paysWithBlight: true},
			{name: "mana", label: "Pay {3}", genericAvailable: 4, expectedManaSpent: 5},
		} {
			t.Run(branch.name, func(t *testing.T) {
				g := mainPhaseGame(game.Player1)
				engine := NewEngine(nil)
				recipient := addCombatPermanent(g, game.Player1, vanillaCreature("Blight recipient", 1, 1))
				unchosen := addCombatPermanent(g, game.Player1, vanillaCreature("Unchosen creature", 2, 2))
				target := addCombatPermanent(g, game.Player2, vanillaCreature("Exile target", 3, 3))
				cardID := addCardToHand(g, game.Player1, def)
				g.Players[game.Player1].ManaPool.Add(mana.B, 1)
				g.Players[game.Player1].ManaPool.Add(mana.C, branch.genericAvailable)

				targetRef := game.PermanentTarget(target.ObjectID)
				cast := action.CastSpell(cardID, []game.Target{targetRef}, 0, nil)
				if !actionsContain(engine.legalActions(g, game.Player1), cast) {
					t.Fatal("Bogslither's Embrace was not castable with its selected additional-cost branch")
				}
				agent, observations := blightCostChoiceAgent(
					t, branch.label, "Blight 1",
					game.PermanentTarget(recipient.ObjectID), targetRef,
				)
				policies := simPassPolicies()
				policies[game.Player1] = agent
				log := &TurnLog{}
				if !engine.applyActionWithChoices(g, game.Player1, cast, policies, log) {
					t.Fatal("Bogslither's Embrace failed to cast with the selected cost and creature target")
				}
				engine.applyStateBasedActions(g)
				if !observations.cost || !observations.target ||
					observations.recipient != branch.paysWithBlight {
					t.Fatalf("observed cost/target/recipient choices = %+v", observations)
				}

				spell, ok := g.Stack.Peek()
				if !ok || spell.SourceID != cardID ||
					!slices.Equal(spell.Targets, []game.Target{targetRef}) ||
					spell.ManaSpentToCast != branch.expectedManaSpent ||
					g.Players[game.Player1].ManaPool.Amount(mana.C) != branch.genericRemaining {
					t.Fatalf("cast stack object/payment = %+v, mana left = %d",
						spell, g.Players[game.Player1].ManaPool.Total())
				}
				counterEvent, castEvent := -1, -1
				for i, event := range g.Events {
					switch event.Kind {
					case game.EventCountersAdded:
						if event.PermanentID == recipient.ObjectID &&
							event.CounterKind == counter.MinusOneMinusOne {
							if event.Amount != 1 {
								t.Fatalf("blight placed %d counters, want one", event.Amount)
							}
							counterEvent = i
						}
					case game.EventSpellCast:
						if event.StackObjectID == spell.ID {
							castEvent = i
						}
					}
				}
				if branch.paysWithBlight {
					if counterEvent < 0 {
						t.Fatalf("blight counter event missing; events = %+v", g.Events)
					}
					if castEvent <= counterEvent {
						t.Fatalf("cast event index %d did not follow blight counter event %d", castEvent, counterEvent)
					}
					if !g.Players[game.Player1].Graveyard.Contains(recipient.CardInstanceID) {
						kept, exists := permanentByObjectID(g, recipient.ObjectID)
						t.Fatalf("paid blight counter did not kill 1/1: still on battlefield=%v permanent=%+v", exists, kept)
					}
					kept, exists := permanentByObjectID(g, unchosen.ObjectID)
					if !exists || kept.Counters.Get(counter.MinusOneMinusOne) != 0 {
						t.Fatal("blight changed a creature other than the chosen recipient")
					}
				} else {
					if counterEvent >= 0 {
						t.Fatal("the mana branch also paid the blight cost")
					}
					kept, exists := permanentByObjectID(g, recipient.ObjectID)
					if !exists || kept.Counters.Get(counter.MinusOneMinusOne) != 0 {
						t.Fatal("choosing {3} changed the creature that was available for blight")
					}
				}

				engine.resolveTopOfStack(g, &TurnLog{})
				if !g.Players[game.Player2].Exile.Contains(target.CardInstanceID) ||
					g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) ||
					!g.Players[game.Player1].Graveyard.Contains(cardID) {
					t.Fatal("Bogslither's Embrace did not exile its target and finish in its owner's graveyard")
				}
			})
		}
	})
}

// Source review: Wild Unraveling, Oracle dd1a4219-437b-494f-ae0e-1d3181ffcd63,
// printing 01522fec-9136-4fa6-91a3-370a8bb08b42; current pinned text is
// "{U}{U} Instant — As an additional cost to cast this spell, blight 2 or pay
// {1}. (To blight 2, put two -1/-1 counters on a creature you control.) Counter
// target spell." Its rulings endpoint
// https://api.scryfall.com/cards/01522fec-9136-4fa6-91a3-370a8bb08b42/rulings
// returned six WotC rulings dated 2025-11-17, including that blight's counters
// go on one creature, may kill it, and cannot be prevented by acting during
// payment. The current official CR linked from https://magic.wizards.com/en/rules,
// effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1a/115.2, 118.8, 601.2b-c/e-i, 608.2b-c, 701.6a-b, 701.68a-b, and 122.3.
// These require the optional blight or {1} branch to add to {U}{U}, target
// selection and legality checks on the stack, and countering (not resolving) the
// target spell without refunding its cost.
func TestWildUnravelingScenario(t *testing.T) {
	t.Run("Wild Unraveling", func(t *testing.T) {
		def := registeredBlightSpell(t, "dd1a4219-437b-494f-ae0e-1d3181ffcd63", "Wild Unraveling")
		for _, branch := range []struct {
			name              string
			label             string
			genericAvailable  int
			expectedManaSpent int
			genericRemaining  int
			paysWithBlight    bool
		}{
			{name: "blight", label: "Blight 2", genericAvailable: 1, expectedManaSpent: 2, genericRemaining: 1, paysWithBlight: true},
			{name: "mana", label: "Pay {1}", genericAvailable: 1, expectedManaSpent: 3},
		} {
			t.Run(branch.name, func(t *testing.T) {
				g := mainPhaseGame(game.Player2)
				engine := NewEngine(nil)
				recipient := addCombatPermanent(g, game.Player1, vanillaCreature("Blight recipient", 1, 1))
				unchosen := addCombatPermanent(g, game.Player1, vanillaCreature("Unchosen creature", 4, 4))
				targetID := addCardToHand(g, game.Player2, simpleGainLifeInstant("Target spell"))
				setMainPhasePriority(g, game.Player2)
				targetCast := action.CastSpell(targetID, nil, 0, nil)
				if !engine.applyAction(g, game.Player2, targetCast) {
					t.Fatal("the target spell did not cast onto the stack")
				}
				targetSpell, ok := g.Stack.Peek()
				if !ok || targetSpell.Kind != game.StackSpell || targetSpell.SourceID != targetID {
					t.Fatalf("target spell stack object = %+v", targetSpell)
				}
				targetRef := game.StackObjectTarget(targetSpell.ID)
				beforeLife := g.Players[game.Player2].Life

				cardID := addCardToHand(g, game.Player1, def)
				g.Players[game.Player1].ManaPool.Add(mana.U, 2)
				g.Players[game.Player1].ManaPool.Add(mana.C, branch.genericAvailable)
				g.Turn.PriorityPlayer = game.Player1
				cast := action.CastSpell(cardID, []game.Target{targetRef}, 0, nil)
				if !actionsContain(engine.legalActions(g, game.Player1), cast) {
					t.Fatal("Wild Unraveling could not target the spell with its selected additional-cost branch")
				}
				agent, observations := blightCostChoiceAgent(
					t, branch.label, "Blight 2",
					game.PermanentTarget(recipient.ObjectID), targetRef,
				)
				policies := simPassPolicies()
				policies[game.Player1] = agent
				log := &TurnLog{}
				if !engine.applyActionWithChoices(g, game.Player1, cast, policies, log) {
					t.Fatal("Wild Unraveling failed to cast with the selected cost and spell target")
				}
				engine.applyStateBasedActions(g)
				if !observations.cost || !observations.target ||
					observations.recipient != branch.paysWithBlight {
					t.Fatalf("observed cost/target/recipient choices = %+v", observations)
				}
				spell, ok := g.Stack.Peek()
				if !ok || spell.SourceID != cardID ||
					!slices.Equal(spell.Targets, []game.Target{targetRef}) ||
					spell.ManaSpentToCast != branch.expectedManaSpent ||
					g.Players[game.Player1].ManaPool.Amount(mana.C) != branch.genericRemaining {
					t.Fatalf("cast stack object/payment = %+v, mana left = %d",
						spell, g.Players[game.Player1].ManaPool.Total())
				}
				counterEvent, castEvent := -1, -1
				for i, event := range g.Events {
					switch event.Kind {
					case game.EventCountersAdded:
						if event.PermanentID == recipient.ObjectID &&
							event.CounterKind == counter.MinusOneMinusOne {
							if event.Amount != 2 {
								t.Fatalf("blight placed %d counters, want both on one creature", event.Amount)
							}
							counterEvent = i
						}
					case game.EventSpellCast:
						if event.StackObjectID == spell.ID {
							castEvent = i
						}
					}
				}
				if branch.paysWithBlight {
					if counterEvent < 0 {
						t.Fatalf("blight counter event missing; events = %+v", g.Events)
					}
					if castEvent <= counterEvent {
						t.Fatalf("cast event index %d did not follow blight counter event %d", castEvent, counterEvent)
					}
					if !g.Players[game.Player1].Graveyard.Contains(recipient.CardInstanceID) {
						kept, exists := permanentByObjectID(g, recipient.ObjectID)
						t.Fatalf("paid blight counters did not kill 1/1: still on battlefield=%v permanent=%+v", exists, kept)
					}
					kept, exists := permanentByObjectID(g, unchosen.ObjectID)
					if !exists || kept.Counters.Get(counter.MinusOneMinusOne) != 0 {
						t.Fatal("blight split its counters or changed an unchosen creature")
					}
				} else {
					if counterEvent >= 0 {
						t.Fatal("the mana branch also paid the blight cost")
					}
					kept, exists := permanentByObjectID(g, recipient.ObjectID)
					if !exists || kept.Counters.Get(counter.MinusOneMinusOne) != 0 {
						t.Fatal("choosing {1} changed the creature that was available for blight")
					}
				}

				engine.resolveTopOfStack(g, &TurnLog{})
				if !g.Players[game.Player2].Graveyard.Contains(targetID) ||
					g.Players[game.Player2].Life != beforeLife ||
					!g.Players[game.Player1].Graveyard.Contains(cardID) ||
					g.Stack.Size() != 0 {
					t.Fatal("Wild Unraveling did not counter the target spell without letting it resolve")
				}
			})
		}
	})
}

func registeredBlightSpell(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s default-registry lookup failed: %v", name, err)
	}
	if def == nil || def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %v, want %q", oracleID, def, name)
	}
	return def
}

type blightChoiceObservations struct {
	cost      bool
	target    bool
	recipient bool
}

func blightCostChoiceAgent(
	t *testing.T,
	costLabel, recipientPrompt string,
	recipient, spellTarget game.Target,
) (*authoredCopyChoiceAgent, *blightChoiceObservations) {
	t.Helper()
	observed := &blightChoiceObservations{}
	agent := &authoredCopyChoiceAgent{choose: func(request game.ChoiceRequest) []int {
		if request.Kind == game.ChoicePayment && request.Prompt == "Choose spell cost" {
			for _, option := range request.Options {
				if option.Label == costLabel {
					observed.cost = true
					return []int{option.Index}
				}
			}
			t.Fatalf("spell-cost choice did not offer %q: %+v", costLabel, request.Options)
		}
		if request.Kind == game.ChoiceTarget {
			for _, option := range request.Options {
				if slices.Contains(option.Targets, spellTarget) {
					observed.target = true
					return []int{option.Index}
				}
			}
			t.Fatalf("spell target choice did not offer %+v: %+v", spellTarget, request.Options)
		}
		if request.Prompt == recipientPrompt {
			for _, option := range request.Options {
				if slices.Contains(option.Targets, recipient) {
					observed.recipient = true
					return []int{option.Index}
				}
			}
			t.Fatalf("blight cost did not offer its controlled creature %+v: %+v", recipient, request.Options)
		}
		return request.DefaultSelection
	}}
	return agent, observed
}
