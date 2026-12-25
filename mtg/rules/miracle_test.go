package rules

import (
	"math/rand/v2"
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

// Source review: Thunderous Wrath (Oracle 78260893-c443-44c8-ab45-ce86ef347d98,
// printing 804458a2-5376-462d-a2cd-fa596750c0aa), pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// https://api.scryfall.com/cards/804458a2-5376-462d-a2cd-fa596750c0aa and /rulings
// checked 2026-12-24 ({4}{R}{R} Instant, five damage to any target, miracle {R};
// no printing rulings). Official CR
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 121.2, 603.3, 603.11, 702.94a–b, 701.20a: decide while drawing, stack at
// next priority, reveal only the linked hand incarnation. CR 608.2g,
// 118.9 and 601.2: cast from resolution using ordinary targets and total cost.
// This synthetic sorcery exercises the Engine seam, not registry admission.
func miracleFixture() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: "Miracle fixture", Types: []types.Card{types.Sorcery},
		ManaCost: opt.Val(cost.Mana{cost.O(4), cost.R, cost.R}), MiracleCost: opt.Val(cost.Mana{cost.R}),
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPlayer}},
			Sequence: []game.Instruction{{Primitive: game.Damage{
				Amount: game.Fixed(2), Recipient: game.AnyTargetDamageRecipient(0),
			}}},
		}.Ability()),
	}}
}

type miraclePolicy func(PlayerObservation, game.ChoiceRequest) []int

func (miraclePolicy) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}
func (policy miraclePolicy) ChooseChoice(obs PlayerObservation, req game.ChoiceRequest) []int {
	return policy(obs, req)
}

func revealMiraclePolicy(_ PlayerObservation, req game.ChoiceRequest) []int {
	if strings.HasPrefix(req.Prompt, "Reveal the drawn card for miracle") {
		return []int{1}
	}
	return req.DefaultSelection
}

func assertMiracleReveal(t *testing.T, g *game.Game, player game.PlayerID, expected ...string) {
	t.Helper()
	var names []string
	for _, card := range NewObservation(g, game.Player3).HandOf(player) {
		if card.CardInstanceID != 0 {
			t.Fatal("public hand reveal exposes physical ID")
		}
		names = append(names, card.Name)
	}
	if !slices.Equal(names, expected) {
		t.Fatalf("public hand = %v, want %v", names, expected)
	}
}

func TestMiracleDrawGate(t *testing.T) {
	t.Run("OffTurnDoubledDraw", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		e := NewEngine(nil)
		log := &TurnLog{}
		drawDoublingPermanent(g, game.Player2, 2, false)
		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Other seat draw"}})
		e.drawCardWithReplacements(g, game.Player1, [game.NumPlayers]PlayerAgent{}, log, false)
		def := miracleFixture()
		second := addCardToLibrary(g, game.Player2, def)
		first := addCardToLibrary(g, game.Player2, def)
		addCardToHand(g, game.Player2, def)
		offers := 0
		agents := [game.NumPlayers]PlayerAgent{game.Player2: miraclePolicy(func(obs PlayerObservation, req game.ChoiceRequest) []int {
			offers++
			if g.Turn.ActivePlayer == game.Player2 || !req.Subject.Exists || req.Subject.Val.CardID != first ||
				!g.Players[game.Player2].Hand.Contains(first) || g.Players[game.Player2].Hand.Contains(second) ||
				!g.Stack.IsEmpty() || len(obs.AnnouncedCards()) != 0 {
				t.Fatalf("offer not private and between the two individual draws: %+v", req)
			}
			return []int{1}
		})}
		e.drawCardWithReplacements(g, game.Player2, agents, log, false)
		if offers != 1 || len(log.Choices) != 0 || !g.Stack.IsEmpty() {
			t.Fatalf("before priority: offers=%d public choices=%d stack=%d", offers, len(log.Choices), g.Stack.Size())
		}
		assertMiracleReveal(t, g, game.Player2, def.Name)
		if !e.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
			t.Fatal("expected exactly one pending Miracle trigger at priority")
		}
		obj, _ := g.Stack.Peek()
		if obj.SourceCardID != first || obj.SourceZone != zone.Hand {
			t.Fatalf("trigger source %+v does not identify the first draw", obj)
		}
		world := g.Clone()
		determinize(world, game.Player3, rand.New(rand.NewPCG(9, 12)))
		if !world.Players[game.Player2].Hand.Contains(first) {
			t.Fatal("determinization resampled the public hand card")
		}
	})

	t.Run("LaterDrawIsNotAnAlternativeAtPriority", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		e := NewEngine(nil)
		log := &TurnLog{}
		card := addCardToLibrary(g, game.Player1, miracleFixture())
		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Prior draw"}})
		agents := [game.NumPlayers]PlayerAgent{game.Player1: miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			t.Fatalf("unexpected draw choice: %s", req.Prompt)
			return nil
		})}
		e.drawCardWithReplacements(g, game.Player1, agents, log, false)
		emitEvent(g, game.Event{Kind: game.EventBeginningOfStep, Step: game.StepDraw})
		g.Turn.Step = game.StepDraw
		e.drawCardWithReplacements(g, game.Player1, agents, log, true)
		last := g.Events[len(g.Events)-1]
		if !last.FirstInDrawStep || last.PlayerEventOrdinalThisTurn != 2 || e.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("first draw-step draw incorrectly qualified as first draw this turn")
		}
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		if slices.ContainsFunc(e.legalActions(g, game.Player1), func(a action.Action) bool {
			cast, ok := a.CastSpellPayload()
			return ok && cast.CardID == card
		}) || e.applyAction(g, game.Player1, action.CastSpell(card, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)) {
			t.Fatal("second draw could be cast for its miracle cost at priority")
		}
		g.Players[game.Player1].ManaPool.Add(mana.R, 5)
		if !e.applyAction(g, game.Player1, action.CastSpell(card, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)) {
			t.Fatal("normal printed cost was unavailable")
		}
	})

	t.Run("DecliningRevealIsPrivate", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		e := NewEngine(nil)
		log := &TurnLog{}
		card := addCardToLibrary(g, game.Player1, miracleFixture())
		offers := 0
		agents := [game.NumPlayers]PlayerAgent{game.Player1: miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if !req.Subject.Exists || req.Subject.Val.CardID != card {
				t.Fatal("private subject does not identify the drawn card")
			}
			offers++
			return []int{0}
		})}
		e.drawCardWithReplacements(g, game.Player1, agents, log, false)
		assertMiracleReveal(t, g, game.Player1)
		obs := NewObservation(g, game.Player2)
		if offers != 1 || len(log.Choices) != 0 || len(obs.AnnouncedCards()) != 0 || e.putTriggeredAbilitiesOnStack(g) ||
			slices.ContainsFunc(g.Events, func(event game.Event) bool {
				return event.Kind == game.EventCardRevealed || event.RevealedCardDef != nil
			}) {
			t.Fatal("declining revealed a private draw in an observation, choice log, or announcement")
		}
	})

	t.Run("ReplacedDrawDoesNotQualifyOrConsumeFirstDraw", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		e := NewEngine(nil)
		log := &TurnLog{}
		firstDraw := addCardToLibrary(g, game.Player1, miracleFixture())
		putInHand := addCardToLibrary(g, game.Player1, miracleFixture())
		replacement := drawDigPermanent(g, game.Player1, 1, 1, game.DigRemainderGraveyard)
		agents := [game.NumPlayers]PlayerAgent{game.Player1: miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if strings.HasPrefix(req.Prompt, "Reveal the drawn card for miracle") {
				if req.Subject.Val.CardID != firstDraw {
					t.Fatalf("revealed %v, not actual first draw %v", req.Subject.Val.CardID, firstDraw)
				}
				return []int{1}
			}
			return req.DefaultSelection
		})}
		if e.drawCardWithReplacements(g, game.Player1, agents, log, false) || !g.Players[game.Player1].Hand.Contains(putInHand) {
			t.Fatal("replacement should move a card into hand without drawing")
		}
		if g.Events[len(g.Events)-1].Kind == game.EventCardRevealed || len(NewObservation(g, game.Player2).AnnouncedCards()) != 0 {
			t.Fatal("a draw replaced with a move gave a miracle offer")
		}
		if !movePermanentToZone(g, replacement, zone.Graveyard) {
			t.Fatal("could not remove draw replacement")
		}
		if !e.drawCardWithReplacements(g, game.Player1, agents, log, false) ||
			!e.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
			t.Fatal("next actual draw should qualify")
		}
	})

	t.Run("RevealPersistsThroughTriggerOrder", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		e := NewEngine(nil)
		log := &TurnLog{}
		def := miracleFixture()
		card := addCardToLibrary(g, game.Player1, def)
		ordinary := addTriggeredPermanent(g, game.Player1, &game.TriggerPattern{Event: game.EventCardDrawn}, nil, nil)
		other := addTriggeredPermanent(g, game.Player2, &game.TriggerPattern{Event: game.EventCardDrawn}, nil, nil)
		orders := 0
		agents := [game.NumPlayers]PlayerAgent{game.Player1: miraclePolicy(func(obs PlayerObservation, req game.ChoiceRequest) []int {
			if strings.HasPrefix(req.Prompt, "Reveal the drawn card for miracle") {
				return []int{1}
			}
			orders++
			assertMiracleReveal(t, g, game.Player1, def.Name)
			if len(req.Options) != 2 || req.Options[1].Label != "Miracle — "+def.Name {
				t.Fatalf("unexpected trigger order options: %v", req.Options)
			}
			return []int{1, 0}
		})}
		e.drawCardWithReplacements(g, game.Player1, agents, log, false)
		e.putTriggeredAbilitiesOnStackWithChoices(g, agents, log)
		st := g.Stack.Objects()
		if orders != 1 || len(st) != 3 || st[0].SourceID != card || st[1].SourceID != ordinary.ObjectID || st[2].SourceID != other.ObjectID {
			t.Fatal("Miracle did not participate in ordinary player ordering and APNAP")
		}
		if len(log.Triggers) != 3 || log.Triggers[0].SourceID != 0 || log.Triggers[0].SourceName != def.Name {
			t.Fatal("public trigger log must report the revealed name, not the hand instance ID")
		}
	})
}

func putMiracleOnStack(t *testing.T, g *game.Game, e *Engine, def *game.CardDef, log *TurnLog) (id.ID, *game.StackObject) {
	t.Helper()
	card := addCardToLibrary(g, game.Player1, def)
	agents := [game.NumPlayers]PlayerAgent{game.Player1: miraclePolicy(revealMiraclePolicy)}
	if !e.drawCardWithReplacements(g, game.Player1, agents, log, false) || !e.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
		t.Fatal("failed to draw and place the miracle trigger")
	}
	obj, _ := g.Stack.Peek()
	return card, obj
}

func TestMiracleRevealWindow(t *testing.T) {
	for _, route := range []string{"Decline", "Counter", "LeaveAndReturn", "LeaveBeforePriority"} {
		t.Run(route, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			e := NewEngine(nil)
			log := &TurnLog{}
			def := miracleFixture()
			if route == "Decline" {
				def.Types = []types.Card{types.Instant}
			}
			card := addCardToLibrary(g, game.Player1, def)
			addCardToHand(g, game.Player1, def) // same name is not the linked object
			agents := [game.NumPlayers]PlayerAgent{game.Player1: miraclePolicy(revealMiraclePolicy)}
			e.drawCardWithReplacements(g, game.Player1, agents, log, false)
			g = g.Clone() // clone while the reveal is pending, before stack placement
			assertMiracleReveal(t, g, game.Player1, def.Name)
			moveOutAndBack := func() {
				if !moveCardBetweenZonesInBatch(g, game.Player1, card, zone.Hand, zone.Exile, false, 0) ||
					!moveCardBetweenZonesInBatch(g, game.Player1, card, zone.Exile, zone.Hand, false, 0) {
					t.Fatal("failed to move and return the exact card")
				}
				assertMiracleReveal(t, g, game.Player1)
			}
			if route == "LeaveBeforePriority" {
				moveOutAndBack()
			}
			if !e.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
				t.Fatal("a captured trigger should stack even after its source left")
			}
			trigger, _ := g.Stack.Peek()
			if route == "Counter" {
				g = g.Clone() // original stack-owned reveals survive cloning too
			}
			obs := NewObservation(g, game.Player2)
			announced := obs.AnnouncedCards()
			if len(announced) != 1 || announced[0].Name != def.Name || announced[0].CardInstanceID != 0 {
				t.Fatalf("public announcement = %+v", announced)
			}
			g.Players[game.Player1].ManaPool.Add(mana.R, 1)
			if route == "Decline" {
				setMainPhasePriority(g, game.Player1)
				if e.applyAction(g, game.Player1, action.CastSpell(card, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)) {
					t.Fatal("a revealed instant could be cast for its miracle cost before trigger resolution")
				}
			}
			mayCast := 0
			agents[game.Player1] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
				mayCast++
				assertMiracleReveal(t, g, game.Player1, def.Name)
				return []int{0}
			})
			switch route {
			case "Counter":
				assertMiracleReveal(t, g, game.Player1, def.Name)
				if !counterStackObject(g, trigger.ID) {
					t.Fatal("unable to counter trigger")
				}
			case "LeaveAndReturn":
				moveOutAndBack()
				e.resolveTopOfStackWithChoices(g, agents, log)
			default:
				e.resolveTopOfStackWithChoices(g, agents, log)
			}
			assertMiracleReveal(t, g, game.Player1)
			wantOffers := 0
			if route == "Decline" {
				wantOffers = 1
			}
			if mayCast != wantOffers || !g.Stack.IsEmpty() || !g.Players[game.Player1].Hand.Contains(card) ||
				g.Players[game.Player1].ManaPool.Total() != 1 {
				t.Fatalf("offers=%d, want %d; no cast should have occurred", mayCast, wantOffers)
			}
		})
	}
}

func TestMiracleResolutionCast(t *testing.T) {
	for _, route := range []string{"CombinedAndStorm", "Unaffordable", "Prohibited", "NoLegalTarget", "CopiedTrigger", "CounteredSpell", "FizzledSpell"} {
		t.Run(route, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			e := NewEngine(nil)
			log := &TurnLog{}
			def := miracleFixture()
			caster := game.Player1
			payable := route != "Unaffordable" && route != "Prohibited" && route != "NoLegalTarget"
			switch route {
			case "CombinedAndStorm":
				def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{game.SimpleKeyword{Kind: game.Storm}}}}
				def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 2}}
				def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
					{Label: "Pay 3 life", Costs: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 3}}},
					{Label: "Pay {1}", Mana: cost.Mana{cost.O(1)}},
				}}}
				g.CostModifiers = []game.CostModifier{{Kind: game.CostModifierSpell, GenericIncrease: 1}}
				g.Players[caster].ManaPool.Add(mana.C, 1)
				emitEvent(g, game.Event{Kind: game.EventSpellCast, Controller: game.Player2})
			case "Prohibited":
				g.RuleEffects = append(g.RuleEffects, game.RuleEffect{
					ID: g.IDGen.Next(), Kind: game.RuleEffectCantCastFromZones, Controller: game.Player1, AffectedPlayer: game.PlayerYou,
					CantCastFromZones: []zone.Type{zone.Hand},
				})
			case "NoLegalTarget":
				for player := range g.Players {
					applyPlayerRuleEffect(e, g, game.PlayerID(player), game.RuleEffectPlayerShroud)
				}
			}
			card, trigger := putMiracleOnStack(t, g, e, def, log)
			if route == "CopiedTrigger" {
				caster = game.Player2
				addEffectSpellToStack(g, caster, game.CopyStackObject{Object: game.TargetStackObjectReference(0)}, []game.Target{game.StackObjectTarget(trigger.ID)})
				e.resolveTopOfStack(g, log)
				if !counterStackObject(g, trigger.ID) {
					t.Fatal("could not counter original trigger")
				}
				assertMiracleReveal(t, g, game.Player1)
			}
			if route != "Unaffordable" {
				addBasicLandPermanent(g, caster, types.Mountain)
			} else {
				g.Players[caster].ManaPool.Add(mana.U, 9)
			}
			life := g.Players[caster].Life
			target := game.PlayerTarget(game.Player3)
			offers := 0
			var agents [game.NumPlayers]PlayerAgent
			agents[caster] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
				if strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost") {
					offers++
					return []int{1}
				}
				if req.Kind == game.ChoiceTarget {
					for _, option := range req.Options {
						if slices.Equal(option.Targets, []game.Target{target}) {
							return []int{option.Index}
						}
					}
					t.Fatalf("ordinary cast target is missing: %+v", req)
				}
				return req.DefaultSelection
			})
			e.resolveTopOfStackWithChoices(g, agents, log)
			assertMiracleReveal(t, g, game.Player1)
			if !payable {
				if offers != 0 || !g.Stack.IsEmpty() || !g.Players[game.Player1].Hand.Contains(card) {
					t.Fatal("no legal payment/cast but Miracle offered or committed")
				}
				return
			}
			spell, ok := g.Stack.Peek()
			wantMana, wantLife := 1, life
			if route == "CombinedAndStorm" {
				wantMana, wantLife = 2, life-5
			}
			if offers != 1 || !ok || spell.Kind != game.StackSpell || g.Stack.Size() != 1 ||
				spell.SourceID != card || spell.Controller != caster || !slices.Equal(spell.Targets, []game.Target{target}) ||
				spell.ManaSpentToCast != wantMana || g.Players[caster].Life != wantLife || g.Players[game.Player1].Hand.Contains(card) {
				t.Fatalf("cast = %+v; offers=%d, life=%d, want %d and %d mana", spell, offers, g.Players[caster].Life, wantLife, wantMana)
			}
			if !slices.ContainsFunc(g.Events, func(ev game.Event) bool {
				return ev.Kind == game.EventSpellCast && ev.CardID == card && ev.FromZone == zone.Hand &&
					ev.Controller == caster && ev.ManaValue == opt.Val(6) && ev.ManaSpentToCast == opt.Val(wantMana)
			}) {
				t.Fatal("no genuine hand cast at original mana value and substituted payment")
			}
			before := g.Players[game.Player3].Life
			switch route {
			case "CounteredSpell":
				if !counterStackObject(g, spell.ID) {
					t.Fatal("miracle did not produce a counterable spell")
				}
			case "FizzledSpell":
				applyPlayerRuleEffect(e, g, game.Player3, game.RuleEffectPlayerHexproof)
				e.resolveTopOfStackWithChoices(g, agents, log)
			}
			if route == "CounteredSpell" || route == "FizzledSpell" {
				if g.Players[game.Player3].Life != before || !g.Players[game.Player1].Graveyard.Contains(card) ||
					g.Players[caster].ManaPool.Total() != 0 {
					t.Fatal("failed cast destination, damage, or payment retention")
				}
				return
			}
			if route == "CombinedAndStorm" {
				if !e.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
					t.Fatal("miracle cast did not trigger storm")
				}
				e.resolveTopOfStackWithChoices(g, agents, log)
				copy, ok := g.Stack.Peek()
				if !ok || !copy.Copy || copy.CastCopy || g.Stack.Size() != 2 || !slices.Equal(copy.Targets, spell.Targets) ||
					g.Players[caster].Life != wantLife ||
					slices.ContainsFunc(g.Events, func(event game.Event) bool {
						return event.Kind == game.EventSpellCast && event.StackObjectID == copy.ID
					}) {
					t.Fatal("storm failed to copy the paid spell's targets without charging again")
				}
				e.resolveTopOfStackWithChoices(g, agents, log)
				before -= 2
			}
			e.resolveTopOfStackWithChoices(g, agents, log)
			if g.Players[game.Player3].Life != before-2 || !g.Players[game.Player1].Graveyard.Contains(card) {
				t.Fatal("cast spell failed to resolve on chosen target or enter its owner's graveyard")
			}
		})
	}
}

func TestMiracleCostNotUsedByOtherResolutionCasts(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	log := &TurnLog{}
	def := miracleFixture()
	card := addCardToHand(g, game.Player1, def)
	moveCardBetweenZonesInBatch(g, game.Player1, card, zone.Hand, zone.Exile, false, 0)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	var agents [game.NumPlayers]PlayerAgent
	if e.castPaidTargetedSpell(g, game.Player1, card, zone.Exile, agents, log) {
		t.Fatal("ordinary paid cast from exile used miracle without a reveal")
	}
	if !e.castFreeCopyOfCard(g, game.Player1, card, agents, log) {
		t.Fatal("cast-a-copy effect could not cast without paying base mana")
	}
	copy, ok := g.Stack.Peek()
	if !ok || !copy.CastCopy || copy.ManaSpentToCast != 0 || !g.Players[game.Player1].Exile.Contains(card) {
		t.Fatal("casting a copy charged the miracle cost or moved the original")
	}
	if !slices.ContainsFunc(g.Events, func(ev game.Event) bool {
		return ev.Kind == game.EventSpellCast && ev.StackObjectID == copy.ID && ev.FromZone == zone.Exile &&
			ev.ManaValue == opt.Val(6) && ev.ManaSpentToCast == opt.Val(0)
	}) {
		t.Fatal("free cast copy was not counted as a cast at printed mana value")
	}
}
