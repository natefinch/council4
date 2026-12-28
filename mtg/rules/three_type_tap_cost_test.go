package rules

import (
	"reflect"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

// Source review: Guardian of the Great Door (Oracle 18ba355d-a25f-4a5d-b734-11739b0b86af,
// printing a86f3cb2-7822-4c19-bd84-cea177e5b6e9): {W}{W}, tap four untapped
// artifacts, creatures, and/or lands you control as an additional cost.
// https://api.scryfall.com/cards/a86f3cb2-7822-4c19-bd84-cea177e5b6e9/rulings
// returns a 2023-11-10 WotC ruling allowing creatures not controlled since
// the beginning of your most recent turn.
// Warlord's Elite (Oracle ee2c8714-6e85-4eb5-9bd6-057b6abfb136, printing
// 1873cc9e-30b6-498e-b008-9d11a8bbf9b9): {2}{W}, the same cost with two
// permanents. https://api.scryfall.com/cards/1873cc9e-30b6-498e-b008-9d11a8bbf9b9/rulings
// returns no rulings.
// Official CR effective November 6, 2026, linked from https://magic.wizards.com/en/rules
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// 107.5 and 302.6 limit summoning sickness to attacks and tap/untap symbols in
// activation costs; 118.3, 118.8, 601.2b/f-h, and 701.26a require payment in
// full during casting, after mana abilities, using distinct untapped objects.
// These fixtures play the costs without defining or registering either card.
func TestThreeTypeTapAdditionalCost(t *testing.T) {
	t.Run("Guardian amount with mana-producing land", func(t *testing.T) {
		g := mainPhaseGame(game.Player1)
		e := NewEngine(nil)
		def := threeTypeTapSpell(4, cost.Mana{cost.W, cost.W})
		card := addCardToHand(g, game.Player1, def)
		artifact := addTapCostFixture(g, game.Player1, "Artifact", types.Artifact)
		creature := addTapCostFixture(g, game.Player1, "Creature", types.Creature)
		creature.SummoningSick = true
		land := addTapCostFixture(g, game.Player1, "Land without mana ability", types.Land)
		multi := addTapCostFixture(g, game.Player1, "Artifact creature", types.Artifact, types.Creature)
		manaLand := addBasicLandPermanent(g, game.Player1, types.Plains)
		tapped := addTapCostFixture(g, game.Player1, "Already tapped land", types.Land)
		tapped.Tapped = true
		opponent := addTapCostFixture(g, game.Player2, "Opponent land", types.Land)
		other := addTapCostFixture(g, game.Player1, "Enchantment", types.Enchantment)
		player := g.Players[game.Player1]
		player.ManaPool.Add(mana.W, 1)

		candidates := payment.CandidatePermanentsForCost(&rulesPaymentState{g: g}, game.Player1, def.AdditionalCosts[0], nil)
		if !slices.Equal(candidates, []*game.Permanent{artifact, creature, land, multi, manaLand}) {
			t.Fatalf("candidates = %v, want exactly one of each eligible permanent", candidates)
		}

		cast := action.CastSpell(card, nil, 0, nil)
		land.Tapped = true
		if containsAction(e.legalActions(g, game.Player1), cast) || e.applyAction(g, game.Player1, cast) {
			t.Fatal("cast with only three distinct eligible payments after reserving the mana land")
		}
		if artifact.Tapped || creature.Tapped || multi.Tapped || manaLand.Tapped ||
			spellCastEventCount(g) != 0 || !player.Hand.Contains(card) || player.ManaPool.Total() != 1 {
			t.Fatal("rejected cast committed part of its payment")
		}

		land.Tapped = false
		if !containsAction(e.legalActions(g, game.Player1), cast) || !e.applyAction(g, game.Player1, cast) {
			t.Fatal("cast with four eligible tap payments and {W}{W} failed")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceID != card || spell.ManaSpentToCast != 2 || player.ManaPool.Total() != 0 {
			t.Fatalf("stack spell/payment = %+v, want a cast for two white mana", spell)
		}
		lastTap, castAt := -1, -1
		for i, event := range g.Events {
			if event.Kind == game.EventPermanentTapped {
				lastTap = i
			} else if event.Kind == game.EventSpellCast && event.StackObjectID == spell.ID {
				castAt = i
			}
		}
		if lastTap < 0 || castAt <= lastTap ||
			!artifact.Tapped || !creature.Tapped || !land.Tapped || !multi.Tapped ||
			!manaLand.Tapped || opponent.Tapped || other.Tapped ||
			countEventsOfKind(g.Events, game.EventPermanentTapped) != 5 {
			t.Fatal("cast must follow four distinct additional taps and one mana tap")
		}
		assertEvent(t, g.Events, game.EventPermanentTapped, func(event game.Event) bool {
			return event.PermanentID == manaLand.ObjectID && event.TappedForMana
		})
		e.resolveTopOfStack(g, &TurnLog{})
		if permanentForCard(g, card) == nil {
			t.Fatal("the paid creature spell did not enter the battlefield")
		}
	})

	t.Run("Warlord amount with chosen land and replay", func(t *testing.T) {
		g := mainPhaseGame(game.Player1)
		e := NewEngine(nil)
		def := threeTypeTapSpell(2, cost.Mana{cost.O(2), cost.W})
		card := addCardToHand(g, game.Player1, def)
		artifact := addTapCostFixture(g, game.Player1, "Unchosen artifact", types.Artifact)
		creature := addTapCostFixture(g, game.Player1, "Unchosen creature", types.Creature)
		multi := addTapCostFixture(g, game.Player1, "Chosen artifact creature", types.Artifact, types.Creature)
		land := addTapCostFixture(g, game.Player1, "Chosen land", types.Land)
		player := g.Players[game.Player1]
		player.ManaPool.Add(mana.W, 1)
		player.ManaPool.Add(mana.C, 2)

		cast := action.CastSpell(card, nil, 0, nil)
		replay := g.Clone()
		var log TurnLog
		chosen := []game.Target{game.PermanentTarget(land.ObjectID), game.PermanentTarget(multi.ObjectID)}
		next := 0
		agent := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if req.Kind == game.ChoicePayment && next < len(chosen) {
				for _, option := range req.Options {
					if slices.Equal(option.Targets, chosen[next:next+1]) {
						next++
						return []int{option.Index}
					}
				}
				t.Fatalf("chosen permanent was not offered: %+v", req)
			}
			return req.DefaultSelection
		}}
		if !e.applyActionWithChoices(g, game.Player1, cast, reboundKickerAgents(agent), &log) || next != 2 {
			t.Fatal("cast did not accept the chosen land and artifact creature")
		}
		assertPayment := func(gameState *game.Game) {
			t.Helper()
			for _, original := range []*game.Permanent{artifact, creature, multi, land} {
				p, exists := permanentByObjectID(gameState, original.ObjectID)
				if !exists || p.Tapped != (original == land || original == multi) {
					t.Fatalf("unexpected tap payment for permanent %v", original.ObjectID)
				}
			}
			spell, ok := gameState.Stack.Peek()
			if !ok || spell.SourceID != card || spell.ManaSpentToCast != 3 ||
				gameState.Players[game.Player1].ManaPool.Total() != 0 || spellCastEventCount(gameState) != 1 {
				t.Fatalf("wrong stack spell or mana payment: %+v", spell)
			}
		}
		assertPayment(g)
		cursor := 0
		replayer := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if cursor >= len(log.Choices) || !reflect.DeepEqual(req, log.Choices[cursor].Request) {
				t.Fatalf("replayed choice differs from recorded payment: %+v", req)
			}
			selected := log.Choices[cursor].Selected
			cursor++
			return selected
		}}
		if !e.applyActionWithChoices(replay, game.Player1, cast, reboundKickerAgents(replayer), &TurnLog{}) || cursor != len(log.Choices) {
			t.Fatal("payment choices did not replay on the clone")
		}
		assertPayment(replay)
	})
}

func TestThreeTypeTapAdditionalCostCombined(t *testing.T) {
	for _, tc := range []struct {
		name        string
		kick        bool
		mana        int
		wantPayment int
	}{
		{name: "kicked", kick: true, mana: 3, wantPayment: 3},
		{name: "kicker declined", mana: 3, wantPayment: 2},
		{name: "unaffordable", kick: true, mana: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := mainPhaseGame(game.Player1)
			e := NewEngine(nil)
			def := threeTypeTapSpell(2, cost.Mana{cost.O(1)})
			def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{
				game.KickerKeyword{Cost: cost.Mana{cost.O(1)}},
			}}}
			def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
				{Label: "Pay one mana", Mana: cost.Mana{cost.O(1)}},
				{Label: "Pay two life", Costs: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 2}}},
			}}}
			card := addCardToHand(g, game.Player1, def)
			multi := addTapCostFixture(g, game.Player1, "Artifact creature", types.Creature, types.Artifact)
			land := addTapCostFixture(g, game.Player1, "Land", types.Land)
			player := g.Players[game.Player1]
			life := player.Life
			player.ManaPool.Add(mana.C, tc.mana)
			cast := action.CastSpell(card, nil, 0, nil)
			if tc.kick {
				cast = action.CastKickedSpellFromZone(card, zone.Hand, nil, 0, nil)
			}
			choseMana := false
			agents := conspireTestAgent(func(req game.ChoiceRequest) []int {
				for _, option := range req.Options {
					if option.Label == "Pay one mana" {
						choseMana = true
						return []int{option.Index}
					}
				}
				return req.DefaultSelection
			})
			if got := e.applyActionWithChoices(g, game.Player1, cast, agents, &TurnLog{}); got != (tc.wantPayment != 0) {
				t.Fatalf("cast = %v; want payment of %d mana (0 means no cast)", got, tc.wantPayment)
			}
			if tc.wantPayment == 0 {
				if land.Tapped || multi.Tapped || life != player.Life || player.ManaPool.Total() != tc.mana ||
					!player.Hand.Contains(card) || !g.Stack.IsEmpty() || spellCastEventCount(g) != 0 {
					t.Fatal("unaffordable combined cost committed a partial payment or cast")
				}
				return
			}
			spell, ok := g.Stack.Peek()
			if !ok || !choseMana || !land.Tapped || !multi.Tapped ||
				spell.ManaSpentToCast != tc.wantPayment || player.ManaPool.Total() != tc.mana-tc.wantPayment || player.Life != life {
				t.Fatalf("incorrect combined payment: %+v", spell)
			}
		})
	}
}

func TestThreeTypeTapAdditionalCostFromExile(t *testing.T) {
	for _, route := range []struct {
		name string
		free bool
		copy bool
	}{
		{name: "paid"},
		{name: "without mana", free: true},
		{name: "cast a card copy", free: true, copy: true},
	} {
		t.Run(route.name, func(t *testing.T) {
			g := mainPhaseGame(game.Player1)
			e := NewEngine(nil)
			def := threeTypeTapSpell(2, cost.Mana{cost.W})
			card := addCardToExile(g, game.Player1, def)
			player := g.Players[game.Player1]
			artifact := addTapCostFixture(g, game.Player1, "Artifact", types.Artifact)
			wantMana := 0
			if !route.free {
				player.ManaPool.Add(mana.W, 1)
				wantMana = 1
			}
			cast := func() bool {
				var agents [game.NumPlayers]PlayerAgent
				log := &TurnLog{}
				if route.free {
					return e.chooseAndCastFreeSpell(g, player, game.Player1, card, zone.Exile, game.Selection{},
						opt.V[int]{}, freeCastSpell{copyCard: route.copy}, false, agents, log)
				}
				return e.castPaidSpellFromSource(g, player, game.Player1, card, zone.Exile, agents, log)
			}
			if cast() || artifact.Tapped || !player.Exile.Contains(card) ||
				!g.Stack.IsEmpty() || spellCastEventCount(g) != 0 || player.ManaPool.Total() != wantMana {
				t.Fatal("exile route bypassed or partially paid the mandatory cost")
			}
			land := addTapCostFixture(g, game.Player1, "Land", types.Land)
			if !cast() {
				t.Fatal("exile route could not pay with the added land")
			}
			spell, ok := g.Stack.Peek()
			if !ok || spell.CastCopy != route.copy || !artifact.Tapped || !land.Tapped ||
				spell.ManaSpentToCast != wantMana || player.ManaPool.Total() != 0 ||
				player.Exile.Contains(card) != route.copy || spellCastEventCount(g) != 1 {
				t.Fatalf("wrong exile-route payment or cast state: %+v", spell)
			}
		})
	}
}

// CR 601.2i, 702.40a, 707.10, and 707.12 (2026-11-06): casting a card
// copy pays its costs and triggers storm; a resulting spell copy is not cast
// and doesn't pay the tap cost again.
func TestThreeTypeTapAdditionalCostStorm(t *testing.T) {
	g := mainPhaseGame(game.Player1)
	e := NewEngine(nil)
	prior := addCardToHand(g, game.Player1, simpleGainLifeInstant("Earlier spell"))
	if !e.applyAction(g, game.Player1, action.CastSpell(prior, nil, 0, nil)) {
		t.Fatal("earlier spell failed to cast")
	}
	e.resolveTopOfStack(g, &TurnLog{})

	def := threeTypeTapSpell(2, cost.Mana{cost.W})
	def.StaticAbilities = []game.StaticAbility{game.StormStaticBody}
	card := addCardToExile(g, game.Player1, def)
	addTapCostFixture(g, game.Player1, "Artifact", types.Artifact)
	addTapCostFixture(g, game.Player1, "Land", types.Land)
	if !castExiledCardCopy(e, g, game.Player1, card, nil) ||
		!e.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 2 {
		t.Fatal("casting the card copy did not put one storm trigger on the stack")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	copySpell, ok := g.Stack.Peek()
	if !ok || !copySpell.Copy || copySpell.CastCopy || g.Stack.Size() != 2 ||
		spellCastEventCount(g) != 2 || countEventsOfKind(g.Events, game.EventPermanentTapped) != 2 ||
		e.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("storm did not produce exactly one non-cast copy without repaying the tap cost")
	}
}

func threeTypeTapSpell(amount int, manaCost cost.Mana) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      "Tap cost fixture",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
		ManaCost:  opt.Val(manaCost),
		AdditionalCosts: []cost.Additional{{
			Kind:               cost.AdditionalTapPermanents,
			Amount:             amount,
			MatchPermanentType: true,
			PermanentType:      types.Artifact,
			PermanentTypeAlt:   types.Creature,
			PermanentTypeAlt2:  types.Land,
		}},
	}}
}

func addTapCostFixture(g *game.Game, controller game.PlayerID, name string, cardTypes ...types.Card) *game.Permanent {
	def := &game.CardDef{CardFace: game.CardFace{Name: name, Types: cardTypes}}
	if slices.Contains(cardTypes, types.Creature) {
		def.Power = opt.Val(game.PT{Value: 1})
		def.Toughness = opt.Val(game.PT{Value: 1})
	}
	return addCombatPermanent(g, controller, def)
}
