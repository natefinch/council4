package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

// Source review: #4278; pinned Nourishing, Sickening and Blazing Shoal (Oracle
// IDs 2aa0e0e5-cb6d-4518-8eff-d29f935486e0, 2da8e9d6-e8a8-46a5-a478-3e81098d2a08,
// ccba143d-ed9b-4044-bdad-f010a0e38e47). Current Scryfall rulings retrieved
// 2026-12-21 (two for Nourishing, none for Sickening or Blazing) distinguish
// X=0 in a card's hand mana value from announced X on the spell even if no
// mana was paid. Official CR effective 2026-11-06, read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 107.3a/b, 118.9a/c/d, 202.3e, 601.2b/c/f/g/h, 707.10/12, 709.4/4b.
// The announced alternative uses X itself; additional costs still apply, and a
// forced free cast cannot pay a different alternative. A split card in hand
// combines both halves. Stack copies inherit X and choices but are not cast.
// These are Engine fixtures, not implementations or registrations of the Shoals.
const exactExileLabel = "Pitch a card of mana value X"

func exactExileSpell(c color.Color, symbol cost.Symbol, targeted bool) *game.CardDef {
	mode := game.Mode{}
	if targeted {
		mode.Targets = []game.TargetSpec{{
			MinTargets: 1, MaxTargets: 1, Constraint: "creature", Allow: game.TargetAllowPermanent,
			Selection: opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
		}}
	}
	return &game.CardDef{CardFace: game.CardFace{
		Name: "Exact exile fixture", Types: []types.Card{types.Instant}, Colors: []color.Color{c},
		ManaCost: opt.Val(cost.Mana{cost.X, symbol, symbol}), SpellAbility: opt.Val(mode.Ability()),
		AlternativeCosts: []cost.Alternative{{
			Label: exactExileLabel,
			AdditionalCosts: []cost.Additional{{
				Kind: cost.AdditionalExile, Source: zone.Hand, Amount: 1, ManaValueEqualsX: true,
				MatchCardColor: true, CardColor: c,
			}},
		}},
	}}
}

func exactExileFuel(name string, c color.Color, symbols ...cost.Symbol) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Instant}, Colors: []color.Color{c}, ManaCost: opt.Val(cost.Mana(symbols)),
	}}
}

func TestExactManaValueExileAlternative(t *testing.T) {
	for _, shape := range []struct {
		name     string
		color    color.Color
		symbol   cost.Symbol
		targeted bool
	}{{"green", color.Green, cost.G, false}, {"black-targeted", color.Black, cost.B, true}, {"red-targeted", color.Red, cost.R, true}} {
		for _, tc := range []struct {
			name   string
			x      int
			values []int
			accept bool
		}{
			{"exact", 2, []int{2}, true},
			{"below", 2, []int{1}, false},
			{"above", 2, []int{3}, false},
			{"combined-total-is-not-one-card", 2, []int{1, 1}, false},
			{"handoff-X1-MV3", 1, []int{3}, false},
		} {
			t.Run(shape.name+"/"+tc.name, func(t *testing.T) {
				g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
				setMainPhasePriority(g, game.Player1)
				spell := addCardToHand(g, game.Player1, exactExileSpell(shape.color, shape.symbol, shape.targeted))
				p := g.Players[game.Player1]
				var fuel id.ID
				for _, mv := range tc.values {
					fuel = addCardToHand(g, game.Player1, exactExileFuel("Pitch fuel", shape.color, shape.symbol, cost.O(mv-1)))
				}
				var targets []game.Target
				if shape.targeted {
					target := addCombatPermanent(g, game.Player2, vanillaCreature("Legal target", 2, 2))
					targets = []game.Target{game.PermanentTarget(target.ObjectID)}
				}
				act := action.CastSpell(spell, targets, tc.x, nil)
				if containsAction(e.legalActions(g, game.Player1), act) != tc.accept ||
					e.applyAction(g, game.Player1, act) != tc.accept {
					t.Fatal("legal actions or casting disagreed with exact individual mana value")
				}
				if !tc.accept {
					if !g.Stack.IsEmpty() || p.Exile.Size() != 0 || p.Hand.Size() != 1+len(tc.values) {
						t.Fatal("unpayable cast mutated hand, exile or stack")
					}
					return
				}
				obj, ok := g.Stack.Peek()
				if !ok || obj.XValue != tc.x || obj.ManaSpentToCast != 0 || obj.AlternativeCost != 1 ||
					p.Exile.Size() != 1 || !p.Exile.Contains(fuel) || p.Hand.Contains(fuel) {
					t.Fatalf("cast did not preserve X and exile exactly one pitch card: %+v", obj)
				}
				e.resolveTopOfStack(g, &TurnLog{})
				if !p.Graveyard.Contains(spell) || !p.Exile.Contains(fuel) {
					t.Fatal("resolving the spell did not leave its paid pitch card exiled")
				}
			})
		}
	}
}

func TestExactManaValueExileHandCharacteristics(t *testing.T) {
	t.Run("zero-still-requires-one-and-hand-X-is-zero", func(t *testing.T) {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player1)
		spell := addCardToHand(g, game.Player1, exactExileSpell(color.Green, cost.G, false))
		act := action.CastSpell(spell, nil, 0, nil)
		if e.applyAction(g, game.Player1, act) {
			t.Fatal("X=0 waived the pitch payment")
		}
		addCardToHand(g, game.Player1, exactExileFuel("Variable with fixed symbol", color.Green, cost.X, cost.G))
		pitch := addCardToHand(g, game.Player1, exactExileFuel("Only variable symbols", color.Green, cost.X, cost.X))
		if !e.applyAction(g, game.Player1, act) || !g.Players[game.Player1].Exile.Contains(pitch) {
			t.Fatal("only the green card whose own mana cost contributes zero should pay X=0")
		}
	})
	t.Run("no-self-opponent-or-graveyard-pitch", func(t *testing.T) {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player1)
		spell := addCardToHand(g, game.Player1, exactExileSpell(color.Green, cost.G, false))
		fuel := exactExileFuel("Not in caster's hand", color.Green, cost.G, cost.G)
		addCardToGraveyard(g, game.Player1, fuel)
		addCardToHand(g, game.Player2, fuel)
		if e.applyAction(g, game.Player1, action.CastSpell(spell, nil, 2, nil)) {
			t.Fatal("accepted the casting card or a card outside the caster's hand")
		}
	})
	t.Run("split-combines-color-and-mana-value", func(t *testing.T) {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player1)
		spell := addCardToHand(g, game.Player1, exactExileSpell(color.Green, cost.G, false))
		split := exactExileFuel("Front", color.Red, cost.R)
		split.Layout, split.Alternate = game.LayoutSplit, opt.Val(exactExileFuel("Other half", color.Green, cost.G).CardFace)
		pitch := addCardToHand(g, game.Player1, split)
		if e.applyAction(g, game.Player1, action.CastSpell(spell, nil, 1, nil)) ||
			!e.applyAction(g, game.Player1, action.CastSpell(spell, nil, 2, nil)) ||
			!g.Players[game.Player1].Exile.Contains(pitch) {
			t.Fatal("split card should contribute both halves' colors and mana values")
		}
	})
}

func TestExactManaValueExileCombinedReplay(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	p := g.Players[game.Player1]
	def := exactExileSpell(color.Green, cost.G, false)
	pitchCost := &def.AlternativeCosts[0].AdditionalCosts[0]
	pitchCost.MatchCardType, pitchCost.CardType = true, types.Instant
	def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
		{Label: "Mana and discard", Mana: cost.Mana{cost.O(1)}, Costs: []cost.Additional{
			{Kind: cost.AdditionalDiscard, Amount: 1, MatchCardType: true, CardType: types.Creature},
		}},
		{Label: "Pay life", Costs: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 100}}},
	}}}
	card := addCardToHand(g, game.Player1, def)
	wrongColor := addCardToHand(g, game.Player1, exactExileFuel("Wrong color", color.Red, cost.O(2)))
	creature := vanillaCreature("Discard this", 2, 2)
	creature.ManaCost, creature.Colors = opt.Val(cost.Mana{cost.G, cost.G}), []color.Color{color.Green}
	discard := addCardToHand(g, game.Player1, creature)
	wrongValue := addCardToHand(g, game.Player1, exactExileFuel("Wrong value", color.Green, cost.O(3)))
	first := addCardToHand(g, game.Player1, exactExileFuel("First match", color.Green, cost.O(2)))
	second := addCardToHand(g, game.Player1, exactExileFuel("Second match", color.Green, cost.O(2)))
	act := action.CastSpell(card, nil, 2, nil)
	if e.applyAction(g, game.Player1, act) {
		t.Fatal("eligible pitch did not waive required choice-group costs")
	}
	p.ManaPool.Add(mana.C, 1)

	replay := g.Clone()
	prompts := 0
	agents := [game.NumPlayers]PlayerAgent{game.Player1: &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
		var offered []id.ID
		var choose []int
		for _, option := range req.Options {
			if option.Card.Exists {
				offered = append(offered, option.Card.Val.CardID)
				if option.Card.Val.CardID == second {
					choose = []int{option.Index}
				}
			}
		}
		if slices.Contains(offered, second) {
			prompts++
			if len(offered) != 2 || !slices.Contains(offered, first) {
				t.Fatalf("pitch choices include ineligible cards or omit a legal card: %v", offered)
			}
			return choose
		}
		return req.DefaultSelection
	}}}
	log := &TurnLog{}
	if !e.applyActionWithChoices(g, game.Player1, act, agents, log) || prompts != 1 ||
		!e.applyActionWithChoices(replay, game.Player1, act, replayAgentsFromTurnLog(log), &TurnLog{}) {
		t.Fatal("combined payment did not offer, pay and replay the selected pitch")
	}
	for _, branch := range []*game.Game{g, replay} {
		paidBy := branch.Players[game.Player1]
		obj, _ := branch.Stack.Peek()
		if obj.AlternativeCost != 1 || obj.ManaSpentToCast != 1 || paidBy.ManaPool.Total() != 0 ||
			!paidBy.Exile.Contains(second) || !paidBy.Graveyard.Contains(discard) ||
			!paidBy.Hand.Contains(first) || !paidBy.Hand.Contains(wrongValue) || !paidBy.Hand.Contains(wrongColor) {
			t.Fatal("payment or replay lost the mana, discard, exact chosen pitch or other hand cards")
		}
		exiled, cast := -1, -1
		for i, event := range branch.Events {
			if event.Kind == game.EventZoneChanged && event.CardID == second && event.ToZone == zone.Exile {
				exiled = i
			}
			if event.Kind == game.EventSpellCast && event.StackObjectID == obj.ID {
				cast = i
			}
		}
		if exiled < 0 || cast <= exiled {
			t.Fatal("pitch must be paid before cast-trigger detection")
		}
	}
}

func TestExactManaValueExileStrictChoiceAndDecline(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := exactExileSpell(color.Green, cost.G, false)
	card := addCardToHand(g, game.Player1, def)
	good := addCardToHand(g, game.Player1, exactExileFuel("Exact", color.Green, cost.O(2)))
	other := addCardToHand(g, game.Player1, exactExileFuel("Another Exact", color.Green, cost.O(2)))
	bad := addCardToHand(g, game.Player1, exactExileFuel("Inexact", color.Green, cost.O(3)))
	req := payment.ForSpell(payment.SpellRequest{PlayerID: game.Player1, CardID: card, Card: def, SourceZone: zone.Hand, XValue: 2})
	for _, ids := range [][]id.ID{{bad}, {good, other}, {}} {
		if _, ok, _ := paymentOrch.planner(g).Complete(req, payment.Partial{
			Option: opt.Val(1), Components: map[int]payment.ComponentChoice{0: {Objects: ids, Finished: true}},
		}); ok {
			t.Fatalf("accepted forged payment selection %v", ids)
		}
	}
	p := g.Players[game.Player1]
	p.ManaPool.Add(mana.G, 2)
	p.ManaPool.Add(mana.C, 2)
	concurrentOptions := false
	agents := [game.NumPlayers]PlayerAgent{game.Player1: &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
		if req.Prompt == "Choose spell cost" {
			concurrentOptions = len(req.Options) == 2 && req.Options[1].Label == exactExileLabel
			return []int{0}
		}
		return req.DefaultSelection
	}}}
	if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 2, nil), agents, &TurnLog{}) || !concurrentOptions {
		t.Fatal("declining the offered pitch did not permit a normal cast")
	}
	obj, _ := g.Stack.Peek()
	if obj.AlternativeCost != 0 || obj.ManaSpentToCast != 4 || p.ManaPool.Total() != 0 || p.Exile.Size() != 0 {
		t.Fatal("paying normal cost spent the wrong mana or pitched a card")
	}
}

func TestExactManaValueExileCastRoutes(t *testing.T) {
	for _, route := range []string{"paid-from-exile", "paid-prepared-copy", "forced-free", "forced-free-copy"} {
		t.Run(route, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			p := g.Players[game.Player1]
			def := exactExileSpell(color.Green, cost.G, false)
			paid := strings.HasPrefix(route, "paid")
			mv := 0
			if paid {
				mv = 2
			}
			pitch := addCardToHand(g, game.Player1, exactExileFuel("Pitchable", color.Green, cost.O(mv)))
			var cast, copyCard bool
			switch route {
			case "paid-prepared-copy":
				host := vanillaCreature("Prepare host", 1, 1)
				host.Layout, host.Alternate = game.LayoutPrepare, opt.Val(def.CardFace)
				permanent := addCombatPermanent(g, game.Player1, host)
				permanent.Prepared = true
				copyCard = true
				act := action.CastSpellFaceFromZone(permanent.CardInstanceID, zone.Battlefield, game.FaceAlternate, nil, 2, nil)
				cast = preparedCopyCastLegal(g, e, game.Player1, act) && e.applyAction(g, game.Player1, act)
			default:
				spell := addCardToExile(g, game.Player1, def)
				switch route {
				case "paid-from-exile":
					g.AdventureCards[spell] = game.AdventureExile{Player: game.Player1, ZoneVersion: g.CardInstances[spell].ZoneVersion}
					act := action.CastSpellFromZone(spell, zone.Exile, nil, 2, nil)
					cast = containsAction(e.legalActions(g, game.Player1), act) && e.applyAction(g, game.Player1, act)
				case "forced-free":
					cast = e.castFreeOption(g, p, game.Player1, g.CardInstances[spell], action.CastSpellAction{CardID: spell, SourceZone: zone.Exile}, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
				case "forced-free-copy":
					copyCard = true
					cast = e.castFreeCopyOfCard(g, game.Player1, spell, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
				}
			}
			if !cast {
				t.Fatal("cast route rejected a payable spell")
			}
			obj, _ := g.Stack.Peek()
			if obj.Copy != copyCard || obj.SourceZone != zone.Exile || spellCastEvents(g, obj.ID) != 1 ||
				p.Exile.Contains(pitch) != paid || p.Hand.Contains(pitch) == paid || obj.XValue != mv ||
				(obj.AlternativeCost == 1) != paid {
				t.Fatalf("cast route did not pay/skip pitch and emit one cast event as expected: %+v", obj)
			}
		})
	}
}

func TestExactManaValueExileCopiesDoNotPayAgain(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	p := g.Players[game.Player1]
	prior := addCardToHand(g, game.Player1, plainInstantTestDef("Earlier cast", 0))
	if !e.applyAction(g, game.Player1, action.CastSpell(prior, nil, 0, nil)) {
		t.Fatal("failed to cast the storm-count setup spell")
	}
	e.resolveTopOfStack(g, &TurnLog{})

	def := exactExileSpell(color.Green, cost.G, false)
	def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: game.SimpleKeywords(game.Storm)}}
	card := addCardToHand(g, game.Player1, def)
	other := addCardToHand(g, game.Player1, exactExileFuel("Remaining fuel", color.Green, cost.O(2)))
	first := addCardToHand(g, game.Player1, exactExileFuel("Paid pitch", color.Green, cost.O(2)))
	if !e.applyAction(g, game.Player1, action.CastSpell(card, nil, 2, nil)) {
		t.Fatal("pitch cast was rejected")
	}
	if !p.Exile.Contains(first) {
		first, other = other, first
	}
	original, _ := g.Stack.Peek()
	if spellCastEvents(g, original.ID) != 1 || !e.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("pitched spell was not seen by storm")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	storm, _ := g.Stack.Peek()
	ordinary := copyStackObject(e, g, original)
	for _, copied := range []*game.StackObject{storm, ordinary} {
		if copied.ID == original.ID || !copied.Copy || copied.XValue != 2 || copied.AlternativeCost != 1 ||
			spellCastEvents(g, copied.ID) != 0 {
			t.Fatalf("stack copy lost the original choices or counted as cast: %+v", copied)
		}
	}
	e.resolveTopOfStack(g, &TurnLog{})
	e.resolveTopOfStack(g, &TurnLog{})
	if !counterStackObject(g, original.ID) || !p.Graveyard.Contains(card) ||
		!p.Exile.Contains(first) || !p.Hand.Contains(other) || p.Exile.Size() != 1 {
		t.Fatal("copying or countering charged, refunded or moved the original pitch payment")
	}
}
