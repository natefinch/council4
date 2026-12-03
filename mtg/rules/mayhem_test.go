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

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sadistic Slash Oracle ID 0e471b6d-4ba4-46aa-a802-81e401cbfa56, printing
// revision c4bb1185-2ba1-42e8-908d-a249b70dcef9. Current exact Scryfall card
// data fetched 2026-12-03 from
// https://api.scryfall.com/cards/c4bb1185-2ba1-42e8-908d-a249b70dcef9 confirms
// Instant {3}{B}: "Target creature gets -5/-5 until end of turn. Mayhem {1}{B}
// (You may cast this card from your graveyard for {1}{B} if you discarded it
// this turn.)". The exact-printing rulings response from
// https://api.scryfall.com/cards/c4bb1185-2ba1-42e8-908d-a249b70dcef9/rulings
// returned HTTP 200 with an empty data list on 2026-12-03. Official
// Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified digest 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// CR 400.7, 701.9, and 702.187a-c bind Mayhem to the discarded graveyard
// object this turn; 118.9 and 601.2b/f-h apply ordinary alternative cost
// payment. CR 608.2b, 611.2a and 613.4c cover the target and temporary -5/-5;
// CR 702.40a and 707.10/12 distinguish copies from casts. The release notes
// (https://magic.wizards.com/en/news/feature/spider-man-release-notes) confirm
// normal timing and additional costs.
// This is an unregistered Engine fixture.
func mayhemFixture() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:             "Sadistic Slash",
		ManaCost:         opt.Val(cost.Mana{cost.O(3), cost.B}),
		Types:            []types.Card{types.Instant},
		OracleText:       "Target creature gets -5/-5 until end of turn.\nMayhem {1}{B} (You may cast this card from your graveyard for {1}{B} if you discarded it this turn.)",
		AlternativeCosts: []cost.Alternative{cost.MayhemAlternative(cost.Mana{cost.O(1), cost.B})},
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target creature",
				Allow:      game.TargetAllowPermanent,
				Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
			}},
			Sequence: []game.Instruction{{Primitive: game.ApplyContinuous{
				Object: opt.Val(game.TargetPermanentReference(0)),
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:          game.LayerPowerToughnessModify,
					PowerDelta:     -5,
					ToughnessDelta: -5,
				}},
				Duration: game.DurationUntilEndOfTurn,
			}}},
		}.Ability()),
	}}
}

func discardMayhemFixture(t *testing.T, g *game.Game, def *game.CardDef) id.ID {
	t.Helper()
	cardID := addCardToHand(g, game.Player1, def)
	if !discardCardFromHand(g, game.Player1, cardID) {
		t.Fatal("could not discard the Mayhem fixture")
	}
	return cardID
}

func mayhemCast(cardID id.ID, from zone.Type, target *game.Permanent) action.Action {
	return action.CastSpellFromZone(cardID, from, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
}

func TestMayhemSadisticSlashFromGraveyard(t *testing.T) {
	g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	cardID := discardMayhemFixture(t, g, mayhemFixture())
	target := addCreatureWithPowerToughness(g, game.Player2, 7, 7)
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.B, 1)
	player.ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1

	cast := mayhemCast(cardID, zone.Graveyard, target)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Sadistic Slash was not offered for its {1}{B} Mayhem cost after being discarded this turn")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Sadistic Slash from the graveyard for Mayhem")
	}
	spell, _ := g.Stack.Peek()
	if player.ManaPool.Total() != 0 || spell.SourceZone != zone.Graveyard || spell.Flashback ||
		spell.AlternativeCost != 1 || spellCastEvents(g, spell.ID) != 1 {
		t.Fatalf("wrong Mayhem payment, source, or cast event: %+v", spell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := effectivePower(g, target); got != 2 {
		t.Fatalf("target creature power = %d, want 2 after Sadistic Slash", got)
	}
	if got, ok := effectiveToughness(g, target); !ok || got != 2 {
		t.Fatalf("target creature toughness = %d (defined=%t), want 2 after Sadistic Slash", got, ok)
	}
	if !player.Graveyard.Contains(cardID) || player.Exile.Contains(cardID) {
		t.Fatal("Sadistic Slash did not return to the graveyard on resolution")
	}
	player.ManaPool.Add(mana.B, 1)
	player.ManaPool.Add(mana.C, 1)
	if containsAction(engine.legalActions(g, game.Player1), cast) || engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Mayhem let the spell be cast again without a new discard")
	}
}

func TestMayhemRequiresSameTurnDiscardOfThatGraveyardObject(t *testing.T) {
	for _, name := range []string{"same-name milled card", "discarded on prior turn", "discarded to exile", "left and returned", "different caster", "sorcery outside main phase"} {
		t.Run(name, func(t *testing.T) {
			g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			def := mayhemFixture()
			if name == "sorcery outside main phase" {
				def.Types = []types.Card{types.Sorcery}
			}
			caster := game.Player1
			target := addCreatureWithPowerToughness(g, game.Player3, 7, 7)
			var cardID id.ID
			if name == "discarded to exile" {
				def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{
					game.MadnessKeyword{Cost: cost.Mana{cost.B}},
				}}}
				cardID = discardMayhemFixture(t, g, def)
				if !moveCardBetweenZones(g, game.Player1, cardID, zone.Exile, zone.Graveyard) {
					t.Fatal("discard did not go to exile")
				}
			} else {
				cardID = discardMayhemFixture(t, g, def)
				switch name {
				case "same-name milled card":
					cardID = addCardToLibrary(g, game.Player1, def)
					if !slices.Equal(millCards(g, game.Player1, 1), []id.ID{cardID}) {
						t.Fatal("mill did not put the other copy in the graveyard")
					}
				case "discarded on prior turn":
					engine.advanceToNextTurn(g)
				case "left and returned":
					if !moveCardBetweenZones(g, game.Player1, cardID, zone.Graveyard, zone.Exile) ||
						!moveCardBetweenZones(g, game.Player1, cardID, zone.Exile, zone.Graveyard) {
						t.Fatal("could not move the discarded object out of and back to the graveyard")
					}
				case "different caster":
					caster = game.Player2
				}
			}
			g.Players[caster].ManaPool.Add(mana.B, 1)
			g.Players[caster].ManaPool.Add(mana.C, 1)
			setMainPhasePriority(g, caster)
			if name == "sorcery outside main phase" {
				g.Turn.ActivePlayer = game.Player2
			}
			cast := mayhemCast(cardID, zone.Graveyard, target)
			if containsAction(engine.legalActions(g, caster), cast) || engine.applyAction(g, caster, cast) {
				t.Fatal("Mayhem authorized an ineligible cast")
			}
			if g.Players[caster].ManaPool.Total() != 2 || !g.Players[game.Player1].Graveyard.Contains(cardID) || spellCastEventCount(g) != 0 {
				t.Fatal("failed cast changed game state")
			}
		})
	}
}

func TestMayhemCombinedCostsAndReplay(t *testing.T) {
	g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := mayhemFixture()
	def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 2}}
	def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{
		game.BuybackKeyword{Cost: cost.Mana{cost.O(1)}, AdditionalCosts: []cost.Additional{
			{Kind: cost.AdditionalPayLife, Amount: 3, ChoiceGroup: 1},
			{Kind: cost.AdditionalPayLife, Amount: 5, ChoiceGroup: 1},
		}},
	}}}
	cardID := discardMayhemFixture(t, g, def)
	target := addCreatureWithPowerToughness(g, game.Player2, 7, 7)
	cast := mayhemCast(cardID, zone.Graveyard, target)
	g.CostModifiers = append(g.CostModifiers,
		game.CostModifier{Kind: game.CostModifierSpell, GenericIncrease: 3},
		game.CostModifier{Kind: game.CostModifierSpell, GenericReduction: 2})
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.B, 1)
	player.ManaPool.Add(mana.C, 1)
	if containsAction(engine.legalActions(g, game.Player1), cast) || engine.applyAction(g, game.Player1, cast) ||
		player.ManaPool.Total() != 2 || player.Life != 40 {
		t.Fatal("unaffordable modified Mayhem cost was offered, paid, or partially charged")
	}
	player.ManaPool.Add(mana.C, 2)

	play := func(state *game.Game, buyback bool, choose func(game.ChoiceRequest) []int) *TurnLog {
		t.Helper()
		log := &TurnLog{}
		agents := [game.NumPlayers]PlayerAgent{game.Player1: &authoredCopyChoiceAgent{choose: choose}}
		if !engine.applyActionWithChoices(state, game.Player1, cast, agents, log) {
			t.Fatal("could not pay the modified Mayhem cost plus additional costs")
		}
		spell, _ := state.Stack.Peek()
		player := state.Players[game.Player1]
		wantSpent, wantLife := 3, 38
		if buyback {
			wantSpent++
			wantLife -= 3
		}
		if spell.AlternativeCost != 1 || spell.BuybackPaid != buyback ||
			spell.ManaSpentToCast != wantSpent || player.ManaPool.Total() != 4-wantSpent || player.Life != wantLife {
			t.Fatalf("wrong combined costs: spell=%+v mana=%d life=%d", spell, player.ManaPool.Total(), player.Life)
		}
		engine.resolveTopOfStack(state, log)
		if player.Hand.Contains(cardID) != buyback || player.Graveyard.Contains(cardID) == buyback {
			t.Fatal("Mayhem interfered with the selected buyback destination")
		}
		return log
	}
	for _, buyback := range []bool{false, true} {
		recorded := play(g.Clone(), buyback, func(req game.ChoiceRequest) []int {
			if req.Prompt == "Choose spell cost" {
				for _, option := range req.Options {
					if strings.Contains(option.Label, "Mayhem") && strings.Contains(option.Label, "Buyback") == buyback {
						return []int{option.Index}
					}
				}
				t.Fatalf("Mayhem buyback=%v not offered: %+v", buyback, req.Options)
			}
			return req.DefaultSelection
		})
		cursor := 0
		replayed := play(g.Clone(), buyback, func(req game.ChoiceRequest) []int {
			if cursor >= len(recorded.Choices) {
				t.Fatalf("unexpected replay choice: %s", req.Prompt)
			}
			decision := recorded.Choices[cursor]
			cursor++
			return decision.Selected
		})
		if cursor == 0 || cursor != len(recorded.Choices) || !reflect.DeepEqual(replayed.Choices, recorded.Choices) {
			t.Fatal("Mayhem cost selection did not replay from cloned discard history")
		}
	}
}

func TestMayhemAndIndependentGraveyardPermissions(t *testing.T) {
	for _, tc := range []struct {
		name        string
		free        bool
		pickMayhem  bool
		expectSpent int
	}{
		{name: "free permission", free: true},
		{name: "Mayhem instead of free permission", free: true, pickMayhem: true, expectSpent: 2},
		{name: "normal cost permission", expectSpent: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			player := g.Players[game.Player1]
			cardID := discardMayhemFixture(t, g, mayhemFixture())
			target := addCreatureWithPowerToughness(g, game.Player2, 7, 7)
			player.ManaPool.Add(mana.B, 1)
			player.ManaPool.Add(mana.C, 3)
			g.RuleEffects = append(g.RuleEffects, game.RuleEffect{
				ID: g.IDGen.Next(), Kind: game.RuleEffectPlayFromZone, Controller: game.Player1,
				AffectedPlayer: game.PlayerYou, Duration: game.DurationPermanent, CastFromZone: zone.Graveyard,
				AffectedCardID: cardID, WithoutPayingManaCost: tc.free,
			})
			chose := false
			agents := [game.NumPlayers]PlayerAgent{game.Player1: &authoredCopyChoiceAgent{
				choose: func(req game.ChoiceRequest) []int {
					if req.Prompt != "Choose spell cost" {
						return req.DefaultSelection
					}
					if len(req.Options) != 2 {
						t.Fatalf("want two independent routes, got %+v", req.Options)
					}
					for _, option := range req.Options {
						if strings.Contains(option.Label, "Mayhem") == tc.pickMayhem {
							chose = true
							return []int{option.Index}
						}
					}
					t.Fatalf("missing chosen route: %+v", req.Options)
					return nil
				},
			}}
			if !engine.applyActionWithChoices(g, game.Player1, mayhemCast(cardID, zone.Graveyard, target), agents, &TurnLog{}) {
				t.Fatal("graveyard cast failed")
			}
			spell, _ := g.Stack.Peek()
			if !chose || spell.ManaSpentToCast != tc.expectSpent || (spell.AlternativeCost == 1) != tc.pickMayhem {
				t.Fatalf("selected permission used another route's cost: %+v", spell)
			}
		})
	}
}

func TestMayhemHandPaidResolutionAndFreeCardCopy(t *testing.T) {
	for _, route := range []string{"hand", "paid resolution", "free card copy"} {
		t.Run(route, func(t *testing.T) {
			g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			player := g.Players[game.Player1]
			target := addCreatureWithPowerToughness(g, game.Player2, 7, 7)
			def := mayhemFixture()
			player.ManaPool.Add(mana.B, 1)
			player.ManaPool.Add(mana.C, 1)
			wantSpent, wantAlternative := 0, cost.AlternativeIndex(0)
			switch route {
			case "hand":
				cardID := addCardToHand(g, game.Player1, def)
				cast := mayhemCast(cardID, zone.Hand, target)
				if containsAction(engine.legalActions(g, game.Player1), cast) || engine.applyAction(g, game.Player1, cast) {
					t.Fatal("Mayhem cost enabled a cast from hand")
				}
				player.ManaPool.Add(mana.C, 2)
				if !engine.applyAction(g, game.Player1, cast) {
					t.Fatal("normal hand cast failed")
				}
				wantSpent = 4
			case "paid resolution":
				cardID := discardMayhemFixture(t, g, def)
				if !engine.castPaidTargetedSpell(g, game.Player1, cardID, zone.Graveyard, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
					t.Fatal("paid cast during resolution did not offer Mayhem")
				}
				wantSpent, wantAlternative = 2, 1
			case "free card copy":
				cardID := discardMayhemFixture(t, g, def)
				if !moveCardBetweenZones(g, game.Player1, cardID, zone.Graveyard, zone.Exile) {
					t.Fatal("could not exile the discarded original")
				}
				castCopyOfExiledCard(t, engine, g, cardID)
				if !player.Exile.Contains(cardID) || player.ManaPool.Total() != 2 {
					t.Fatal("casting the free copy spent mana or moved the original")
				}
			}
			spell, _ := g.Stack.Peek()
			if spell.ManaSpentToCast != wantSpent || spell.AlternativeCost != wantAlternative || spellCastEvents(g, spell.ID) != 1 {
				t.Fatalf("wrong payment, choice, or cast events for %s: %+v", route, spell)
			}
		})
	}
}

func TestMayhemDirectAndStormCopiesWithCounteredOriginal(t *testing.T) {
	g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	castInstantFor(t, engine, g, game.Player1, "Earlier spell")
	engine.resolveTopOfStack(g, &TurnLog{})
	def := mayhemFixture()
	def.StaticAbilities = []game.StaticAbility{game.StormStaticBody}
	cardID := discardMayhemFixture(t, g, def)
	target := addCreatureWithPowerToughness(g, game.Player2, 12, 12)
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.B, 1)
	player.ManaPool.Add(mana.C, 1)
	if !engine.applyAction(g, game.Player1, mayhemCast(cardID, zone.Graveyard, target)) {
		t.Fatal("Mayhem plus storm cast failed")
	}
	original, _ := g.Stack.Peek()
	player.ManaPool.Add(mana.B, 1)
	player.ManaPool.Add(mana.C, 1)
	engine.putTriggeredAbilitiesOnStack(g)
	addEffectSpellToStack(g, game.Player3, game.CopyStackObject{
		Object: game.TargetStackObjectReference(0),
	}, []game.Target{game.StackObjectTarget(original.ID)})
	engine.resolveTopOfStack(g, &TurnLog{})
	direct, _ := g.Stack.Peek()
	checkCopy := func(copy *game.StackObject) {
		t.Helper()
		if !copy.Copy || copy.CastCopy || copy.AlternativeCost != original.AlternativeCost ||
			!slices.Equal(copy.Targets, original.Targets) || spellCastEvents(g, copy.ID) != 0 {
			t.Fatalf("copy %d lost casting choices or counted as cast", copy.ID)
		}
	}
	checkCopy(direct)
	engine.resolveTopOfStack(g, &TurnLog{})
	if !counterStackObjectWithDestination(g, original.ID, false, game.CounteredSpellHand) || !player.Hand.Contains(cardID) {
		t.Fatal("countered Mayhem spell did not go to the requested normal destination")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	copies := stormCopiesOf(g, cardID)
	if len(copies) != 1 || spellCastEventCount(g) != 2 {
		t.Fatalf("Mayhem cast and copies were not counted correctly by storm: %+v", copies)
	}
	checkCopy(copies[0])
	engine.resolveTopOfStack(g, &TurnLog{})
	if effectivePower(g, target) != 2 || !player.Hand.Contains(cardID) || player.ManaPool.Total() != 2 {
		t.Fatal("the stack copies did not resolve independently or spent mana")
	}
}

func TestMayhemFizzleUsesNormalGraveyardDestination(t *testing.T) {
	g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	cardID := discardMayhemFixture(t, g, mayhemFixture())
	target := addCreatureWithPowerToughness(g, game.Player2, 7, 7)
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.B, 1)
	player.ManaPool.Add(mana.C, 1)
	if !engine.applyAction(g, game.Player1, mayhemCast(cardID, zone.Graveyard, target)) {
		t.Fatal("Mayhem cast failed")
	}
	if _, ok := destroyPermanent(g, target.ObjectID); !ok {
		t.Fatal("could not remove the only target")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !player.Graveyard.Contains(cardID) || countEventsOfKind(g.Events, game.EventSpellResolved) != 0 {
		t.Fatal("fizzled Mayhem spell resolved or did not return to the graveyard")
	}
}
