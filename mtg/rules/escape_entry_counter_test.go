package rules

import (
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

// Source review: #4249. Pinned corpus and current Scryfall Oracle agree for
// Phoenix of Ash (THB 148, Oracle 0ad557fc-6b7e-4f7e-b060-e3c8ec8acf6d,
// printing 7010ce26-16de-44cb-ba7e-3d904175b429): escapes for {2}{R}{R}.
// Source review: Underworld Rage-Hound (THB 163, Oracle a1418e8d-dea5-43e1-b041-3f6a88f9a6d7,
// printing a04eef82-fd53-41f4-9c7e-28b9ac039032): escapes for {3}{R}.
// Source review: Loathsome Chimera (THB 177, Oracle fe983088-6e0d-4544-90bd-f5ebb95c3418,
// printing 3afe6283-3642-4883-ac6e-83ae3280af9c): escapes for {4}{G}.
// Each exiles three other cards from its caster's graveyard as part of the cost
// and enters with one +1/+1 counter when it escapes. Live rulings from
// https://api.scryfall.com/cards/<printing>/rulings, dated 2020-01-24 (7/8/7),
// confirm choosing one permission, no combining alternatives, still paying
// additional costs, and normal resolution and subsequent zone changes.
// Official CR 2026-11-06 (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// 601.2b/f/h, 702.138a–c: only an actual Escape cast qualifies; 400.7d, 122.6,
// 614.1c/d, 614.12, 616.1: place counters as an entry replacement using spell
// provenance; 707.10/.10f/.12: a stack copy is not cast, while casting a card
// copy makes a new spell with its own cast facts. These fixtures isolate the
// shared rules; they do not implement or register the cards.

func escapeCounterFixture(name string, normal, escape cost.Mana) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Creature},
		ManaCost: opt.Val(normal), Power: opt.Val(game.PT{Value: 4}), Toughness: opt.Val(game.PT{Value: 1}),
		StaticAbilities: []game.StaticAbility{{KeywordAbilities: game.SimpleKeywords(game.Escape)}},
		AlternativeCosts: []cost.Alternative{{
			Label: "Escape", Mechanic: cost.AlternativeMechanicEscape, ManaCost: opt.Val(escape),
			AdditionalCosts: []cost.Additional{{
				Kind: cost.AdditionalExile, Text: "Exile three other cards from your graveyard",
				Source: zone.Graveyard, Amount: 3, ExcludeSource: true,
			}},
		}},
		ReplacementAbilities: []game.ReplacementAbility{game.EntersWithCountersIfReplacement(
			"This creature escapes with a +1/+1 counter on it.",
			&game.Condition{EventPermanentWasEscaped: true},
			game.CounterPlacement{Kind: counter.PlusOnePlusOne, Amount: 1},
		)},
	}}
}

func escapeCounterGame() (*game.Game, *Engine, *game.CardDef) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	return g, NewEngine(nil), escapeCounterFixture("Escape counter fixture",
		cost.Mana{cost.O(2), cost.G}, cost.Mana{cost.O(4), cost.G})
}

func escapeCounterFuel(g *game.Game, n int) []id.ID {
	var fuel []id.ID
	for range n {
		fuel = append(fuel, addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Escape fuel"}}))
	}
	return fuel
}

func requireEscapeEntry(t *testing.T, g *game.Game, permanent *game.Permanent, want int) {
	t.Helper()
	if permanent == nil {
		t.Fatal("spell did not enter the battlefield")
	}
	if got := permanent.Counters.Get(counter.PlusOnePlusOne); got != want {
		t.Fatalf("entry +1/+1 counters = %d, want %d", got, want)
	}
	event, ok := enteredEventFor(g, permanent)
	if !ok || event.EnterEscaped != (want > 0) {
		t.Fatalf("entry event found = %v, escaped = %v; want escaped = %v", ok, event.EnterEscaped, want > 0)
	}
}

func TestEscapeEntryCountersNamedPlays(t *testing.T) {
	for _, tc := range []struct {
		name           string
		normal, escape cost.Mana
		color          mana.Color
		total          int
	}{
		{"Phoenix of Ash", cost.Mana{cost.O(1), cost.R, cost.R}, cost.Mana{cost.O(2), cost.R, cost.R}, mana.R, 4},
		{"Underworld Rage-Hound", cost.Mana{cost.O(1), cost.R}, cost.Mana{cost.O(3), cost.R}, mana.R, 4},
		{"Loathsome Chimera", cost.Mana{cost.O(2), cost.G}, cost.Mana{cost.O(4), cost.G}, mana.G, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, e, _ := escapeCounterGame()
			card := addCardToGraveyard(g, game.Player1, escapeCounterFixture(tc.name, tc.normal, tc.escape))
			fuel := escapeCounterFuel(g, 3)
			player := g.Players[game.Player1]
			player.ManaPool.Add(tc.color, tc.total)
			castFromGraveyardOrFail(t, g, e, action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil))
			for _, other := range fuel {
				if !player.Exile.Contains(other) {
					t.Fatalf("Escape did not exile fuel %d", other)
				}
			}
			if player.ManaPool.Total() != 0 || player.Graveyard.Contains(card) || player.Exile.Contains(card) {
				t.Fatal("Escape did not pay the expected mana or move the spell from graveyard to stack")
			}
			e.resolveTopOfStack(g, &TurnLog{})
			requireEscapeEntry(t, g, permanentByCardID(g, card), 1)
		})
	}
}

func TestEscapeEntryCounterRoutes(t *testing.T) {
	t.Run("hand cast", func(t *testing.T) {
		g, e, def := escapeCounterGame()
		card := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.G, 3)
		if !e.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
			t.Fatal("hand cast failed")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		requireEscapeEntry(t, g, permanentByCardID(g, card), 0)
	})
	t.Run("chosen graveyard permission", func(t *testing.T) {
		for _, label := range []string{"Normal cost", "Escape"} {
			t.Run(label, func(t *testing.T) {
				g, e, def := escapeCounterGame()
				addCombatPermanent(g, game.Player1, leonardoShape())
				card := addCardToGraveyard(g, game.Player1, def)
				escapeCounterFuel(g, 3)
				player := g.Players[game.Player1]
				player.ManaPool.Add(mana.G, 5)
				var sawBoth bool
				agent := &muldrothaChoiceAgent{choose: func(req game.ChoiceRequest) []int {
					if req.Kind == game.ChoicePayment && len(req.Options) == 2 {
						for _, option := range req.Options {
							if strings.Contains(option.Label, label) {
								sawBoth = true
								return []int{option.Index}
							}
						}
					}
					return req.DefaultSelection
				}}
				cast := action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil)
				if !e.applyActionWithChoices(g, game.Player1, cast, [game.NumPlayers]PlayerAgent{game.Player1: agent}, &TurnLog{}) || !sawBoth {
					t.Fatalf("could not select %s with both permissions payable", label)
				}
				e.resolveTopOfStack(g, &TurnLog{})
				p := permanentByCardID(g, card)
				wantCounter, wantFinality, wantFuel, wantMana := 0, 1, 0, 2
				if label == "Escape" {
					wantCounter, wantFinality, wantFuel, wantMana = 1, 0, 3, 0
				}
				requireEscapeEntry(t, g, p, wantCounter)
				if p.Counters.Get(counter.Finality) != wantFinality || player.Exile.Size() != wantFuel || player.ManaPool.Total() != wantMana {
					t.Fatalf("%s applied the other route's costs or entry rider", label)
				}
			})
		}
	})
	t.Run("granted escape", func(t *testing.T) {
		g, e, def := escapeCounterGame()
		addCombatPermanent(g, game.Player1, underworldBreachDef())
		card := addCardToGraveyard(g, game.Player1, def)
		escapeCounterFuel(g, 3)
		g.Players[game.Player1].ManaPool.Add(mana.G, 3) // Only the granted Escape is affordable.
		castFromGraveyardOrFail(t, g, e, action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil))
		e.resolveTopOfStack(g, &TurnLog{})
		requireEscapeEntry(t, g, permanentByCardID(g, card), 1)
	})
	t.Run("escape during paid resolution cast", func(t *testing.T) {
		g, e, def := escapeCounterGame()
		card := addCardToGraveyard(g, game.Player1, def)
		escapeCounterFuel(g, 3)
		player := g.Players[game.Player1]
		player.ManaPool.Add(mana.G, 5)
		if !e.castPaidTargetedSpell(g, game.Player1, card, zone.Graveyard, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) ||
			player.Exile.Size() != 3 || player.ManaPool.Total() != 0 {
			t.Fatal("casting the card during resolution did not pay its Escape cost")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		requireEscapeEntry(t, g, permanentByCardID(g, card), 1)
	})
	t.Run("countered escape then free graveyard cast", func(t *testing.T) {
		g, e, def := escapeCounterGame()
		card := addCardToGraveyard(g, game.Player1, def)
		escapeCounterFuel(g, 3)
		player := g.Players[game.Player1]
		player.ManaPool.Add(mana.G, 5)
		original := castFromGraveyardOrFail(t, g, e, action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil))
		if !counterStackObject(g, original.ID) || !player.Graveyard.Contains(card) || permanentByCardID(g, card) != nil {
			t.Fatal("countered Escape should return to the graveyard without entering")
		}
		if !e.chooseAndCastFreeSpellFromSourceMay(g, player, game.Player1, card, zone.Graveyard,
			game.Selection{}, opt.V[int]{}, false, true, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
			t.Fatal("free graveyard cast failed")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		requireEscapeEntry(t, g, permanentByCardID(g, card), 0)
	})
	t.Run("card copy cast from exile", func(t *testing.T) {
		g, e, def := escapeCounterGame()
		card := addCardToExile(g, game.Player1, def)
		cast := castCopyOfExiledCard(t, e, g, card)
		if spellCastEvents(g, cast.ID) != 1 {
			t.Fatal("the card copy was not cast")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		requireEscapeEntry(t, g, newestTokenNamed(g, def.Name), 0)
	})
}

func TestEscapeEntryCounterStackCopies(t *testing.T) {
	g, e, def := escapeCounterGame()
	def.StaticAbilities = append(def.StaticAbilities, game.StormStaticBody)
	castInstantFor(t, e, g, game.Player1, "Earlier spell")
	e.resolveTopOfStack(g, &TurnLog{})
	card := addCardToGraveyard(g, game.Player1, def)
	escapeCounterFuel(g, 3)
	g.Players[game.Player1].ManaPool.Add(mana.G, 5)
	original := castFromGraveyardOrFail(t, g, e, action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil))
	if spellCastEvents(g, original.ID) != 1 || !e.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Escape did not count as a cast and trigger Storm")
	}
	addEffectSpellToStack(g, game.Player2, game.CopyStackObject{Object: game.TargetStackObjectReference(0)},
		[]game.Target{game.StackObjectTarget(original.ID)})
	e.resolveTopOfStack(g, &TurnLog{})
	for _, route := range []string{"direct", "storm"} {
		copy, ok := g.Stack.Peek()
		if !ok || !copy.Copy || spellCastEvents(g, copy.ID) != 0 {
			t.Fatalf("%s copy was not put on the stack as an uncast spell", route)
		}
		before := len(g.Battlefield)
		e.resolveTopOfStack(g, &TurnLog{})
		if len(g.Battlefield) != before+1 {
			t.Fatalf("%s copy did not resolve to a new permanent", route)
		}
		requireEscapeEntry(t, g, newestTokenNamed(g, def.Name), 0)
		if route == "direct" {
			e.resolveTopOfStack(g, &TurnLog{}) // Storm trigger.
		}
	}
	e.resolveTopOfStack(g, &TurnLog{})
	requireEscapeEntry(t, g, permanentByCardID(g, card), 1)
}

func TestEscapeEntryCounterCombinedCostsAndReplay(t *testing.T) {
	g, e, def := escapeCounterGame()
	def.StaticAbilities = append(def.StaticAbilities, game.StaticAbility{KeywordAbilities: []game.KeywordAbility{
		game.KickerKeyword{Cost: cost.Mana{cost.G}},
	}})
	def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
		{Label: "Pay two life", Costs: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 2}}},
		{Label: "Pay five life", Costs: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 5}}},
	}}}
	card := addCardToGraveyard(g, game.Player1, def)
	escapeCounterFuel(g, 3)
	p := g.Players[game.Player1]
	p.ManaPool.Add(mana.G, 5)
	kicked := action.CastKickedSpellFromZone(card, zone.Graveyard, nil, 0, nil)
	life := p.Life
	if e.applyAction(g, game.Player1, kicked) || p.ManaPool.Total() != 5 || p.Life != life ||
		p.Exile.Size() != 0 || !p.Graveyard.Contains(card) {
		t.Fatal("unaffordable Escape plus kicker should not spend resources or move the spell")
	}
	p.ManaPool.Add(mana.G, 1)
	replay := g.Clone()
	log := &TurnLog{}
	agent := &muldrothaChoiceAgent{choose: func(req game.ChoiceRequest) []int {
		if req.Kind == game.ChoicePayment {
			for _, option := range req.Options {
				if strings.Contains(option.Label, "Pay five life") {
					return []int{option.Index}
				}
			}
		}
		return req.DefaultSelection
	}}
	if !e.applyActionWithChoices(g, game.Player1, kicked, [game.NumPlayers]PlayerAgent{game.Player1: agent}, log) || len(log.Choices) == 0 ||
		!e.applyActionWithChoices(replay, game.Player1, kicked, replayAgentsFromTurnLog(log), &TurnLog{}) {
		t.Fatal("could not pay and replay Escape with kicker")
	}
	for _, branch := range []*game.Game{g, g.Clone(), replay} {
		player := branch.Players[game.Player1]
		if player.ManaPool.Total() != 0 || player.Exile.Size() != 3 || player.Life != life-5 {
			t.Fatal("Escape plus kicker did not pay the combined mana, exile and life costs")
		}
		e.resolveTopOfStack(branch, &TurnLog{})
		requireEscapeEntry(t, branch, permanentByCardID(branch, card), 1)
	}
}
