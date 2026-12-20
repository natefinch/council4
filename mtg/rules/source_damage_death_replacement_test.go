package rules

import (
	"slices"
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

// Source review: Incendiary Oracle (THB 140), Oracle 2c3ed6b9-1a2b-42ad-baa9-ee2a0ad505a7,
// printing eb6b9b5c-35ff-47ac-9b04-71257314b686: "{1}{R}: This creature gets +1/+0
// until end of turn." followed by the static text in damageDeathExileText.
// https://api.scryfall.com/cards/eb6b9b5c-35ff-47ac-9b04-71257314b686/rulings
// (2020-01-24): simultaneous deaths are redirected; later deaths after Oracle leaves are not.
//
// Source review: Kumano's Pupils (CHK 177), Oracle f7f8a186-313e-4a29-bf4e-b6a200dfd1ed,
// printing c62b233e-95fe-4cfd-ad89-86e07656bf8b: damageDeathExileText is its entire text.
// https://api.scryfall.com/cards/c62b233e-95fe-4cfd-ad89-86e07656bf8b/rulings
// (2004-12-01): applies if both die together, but not after Pupils has left.
//
// Source review: Frostwielder (CHK 167), Oracle f895ec2e-7481-4280-a5c0-38b58c440faf,
// printing a54df527-6949-4b74-821b-b051f493f3c5: damageDeathExileText followed by
// "{T}: This creature deals 1 damage to any target."
// https://api.scryfall.com/cards/a54df527-6949-4b74-821b-b051f493f3c5/rulings
// (2004-12-01): Frostwielder must be on the battlefield as the creature would die.
//
// All three texts/printings match pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Official CR 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked from https://magic.wizards.com/en/rules: 113.6/604.2/611.3b (live static),
// 115.4/302.6/602.2/611.2a (targets, activation and pump duration), 120.4b/122.1c
// (actual damage after prevention), 400.7 (new objects), 510.2 (simultaneous
// combat damage), 603.2–3/614.1,4–7/616.1 (replacement before death, not a
// trigger; affected controller chooses), 700.4/704.3,5g (death and SBA cohort).
const damageDeathExileText = "If a creature dealt damage by this creature this turn would die, exile it instead."

func sourceDamageDeathFixture(name string, power, toughness int) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: power}), Toughness: opt.Val(game.PT{Value: toughness}),
		ReplacementAbilities: []game.ReplacementAbility{game.DamagedCreatureDeathExileReplacement(damageDeathExileText)},
	}}
}

func enterDamageDeathSource(t *testing.T, g *game.Game, def *game.CardDef) *game.Permanent {
	t.Helper()
	return enterDamageDeathCardFromHand(t, g, game.Player1, addCardToHand(g, game.Player1, def))
}

func assertDamageDeathDestination(t *testing.T, g *game.Game, victim *game.Permanent, want zone.Type) game.Event {
	t.Helper()
	var move game.Event
	died := false
	for _, event := range g.Events {
		if event.PermanentID != victim.ObjectID {
			continue
		}
		switch {
		case event.Kind == game.EventZoneChanged && event.FromZone == zone.Battlefield:
			move = event
		case event.Kind == game.EventPermanentDied:
			died = true
		}
	}
	if move.ToZone != want || died != (want == zone.Graveyard) {
		t.Fatalf("destination %v, died event %t; want %v", move.ToZone, died, want)
	}
	if victim.CardInstanceID != 0 {
		player := g.Players[victim.Owner]
		if player.Graveyard.Contains(victim.CardInstanceID) != (want == zone.Graveyard) ||
			player.Exile.Contains(victim.CardInstanceID) != (want == zone.Exile) ||
			player.Hand.Contains(victim.CardInstanceID) != (want == zone.Hand) {
			t.Fatalf("card was not placed exclusively in %v among graveyard, exile and hand", want)
		}
	}
	return move
}

func TestSourceDamageDeathReplacement(t *testing.T) {
	for _, tc := range []struct {
		name  string
		power int
		pump  bool
	}{
		{"Incendiary Oracle", 2, true},
		{"Kumano's Pupils", 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			def := sourceDamageDeathFixture(tc.name, tc.power, tc.power)
			if tc.pump {
				def.ActivatedAbilities = []game.ActivatedAbility{{
					Text: "{1}{R}: This creature gets +1/+0 until end of turn.", ZoneOfFunction: zone.Battlefield,
					ManaCost: opt.Val(cost.Mana{cost.O(1), cost.R}),
					Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.ModifyPT{
						Object: game.SourcePermanentReference(), PowerDelta: game.Fixed(1), Duration: game.DurationUntilEndOfTurn,
					}}}}.Ability(),
				}}
			}
			source := enterDamageDeathSource(t, g, def)
			source.SummoningSick = false // Begin at combat with an established source.
			if tc.pump {
				setMainPhasePriority(g, game.Player1)
				g.Players[game.Player1].ManaPool.Add(mana.C, 1)
				g.Players[game.Player1].ManaPool.Add(mana.R, 1)
				if !engine.applyAction(g, game.Player1, action.ActivateAbility(source.ObjectID, 0, nil, 0)) {
					t.Fatal("could not pay for the power boost")
				}
				engine.resolveTopOfStack(g, &TurnLog{})
			}
			victim := addCombatCreaturePermanentWithPower(g, game.Player2, 3)
			g.Combat = blockedCombat(source, victim)
			engine.resolveCombatDamage(g, &TurnLog{})
			engine.applyStateBasedActionsWithDeaths(g)

			sourceMove := assertDamageDeathDestination(t, g, source, zone.Graveyard)
			victimMove := assertDamageDeathDestination(t, g, victim, zone.Exile)
			if sourceMove.SimultaneousID == 0 || sourceMove.SimultaneousID != victimMove.SimultaneousID {
				t.Fatal("source and damaged creature did not leave in the same SBA cohort")
			}
		})
	}

	t.Run("Frostwielder", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		def := sourceDamageDeathFixture("Frostwielder", 1, 2)
		def.ActivatedAbilities = []game.ActivatedAbility{{
			Text: "{T}: This creature deals 1 damage to any target.", ZoneOfFunction: zone.Battlefield,
			AdditionalCosts: cost.Tap,
			Content: game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1, MaxTargets: 1, Constraint: "any target",
					Allow: game.TargetAllowPlayer | game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{RequiredTypesAny: []types.Card{
						types.Creature, types.Planeswalker, types.Battle,
					}}),
				}},
				Sequence: []game.Instruction{{Primitive: game.Damage{
					Amount: game.Fixed(1), Recipient: game.AnyTargetDamageRecipient(0),
				}}},
			}.Ability(),
		}}
		source := enterDamageDeathSource(t, g, def)
		source.SummoningSick = false
		victim := addCombatCreaturePermanentWithPower(g, game.Player2, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.ActivateAbility(
			source.ObjectID, 0, []game.Target{game.PermanentTarget(victim.ObjectID)}, 0,
		)) || !source.Tapped {
			t.Fatal("Frostwielder failed to target the creature and pay its tap cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		engine.applyStateBasedActionsWithDeaths(g)
		assertDamageDeathDestination(t, g, victim, zone.Exile)
		if _, ok := permanentByObjectID(g, source.ObjectID); !ok {
			t.Fatal("Frostwielder left the battlefield")
		}
	})
}

func TestSourceDamageDeathReplacementHistory(t *testing.T) {
	for _, scenario := range []string{
		"later death this turn", "different source", "damage prevented", "previous turn",
		"source left", "source returned", "victim returned",
	} {
		t.Run(scenario, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			source := enterDamageDeathSource(t, g, sourceDamageDeathFixture("Exile source", 1, 3))
			victim := addCombatCreaturePermanentWithPower(g, game.Player2, 3)
			damager := source
			if scenario == "different source" {
				damager = addCombatCreaturePermanentWithPower(g, game.Player1, 1)
			}
			wantDamage := 1
			if scenario == "damage prevented" {
				victim.Counters.Add(counter.Shield, 1)
				wantDamage = 0
			}
			if got := dealPermanentDamage(g, damager.CardInstanceID, damager.ObjectID, damager.Controller, victim, 1, false); got != wantDamage {
				t.Fatalf("damage dealt = %d, want %d", got, wantDamage)
			}
			switch scenario {
			case "previous turn":
				g.Turn.TurnNumber++
				markCurrentTurnEventStart(g)
			case "source left", "source returned":
				if !movePermanentToZone(g, source, zone.Hand) {
					t.Fatal("source did not leave the battlefield")
				}
				if scenario == "source returned" {
					returnDamageDeathPermanent(t, g, source)
				}
			case "victim returned":
				if !movePermanentToZone(g, victim, zone.Hand) {
					t.Fatal("a bounce should not be redirected")
				}
				victim = returnDamageDeathPermanent(t, g, victim)
			}
			if _, ok := destroyPermanent(g, victim.ObjectID); !ok {
				t.Fatal("could not destroy the victim")
			}
			want := zone.Graveyard
			if scenario == "later death this turn" {
				want = zone.Exile
			}
			assertDamageDeathDestination(t, g, victim, want)
		})
	}
}

func returnDamageDeathPermanent(t *testing.T, g *game.Game, original *game.Permanent) *game.Permanent {
	t.Helper()
	entered := enterDamageDeathCardFromHand(t, g, original.Owner, original.CardInstanceID)
	if entered.ObjectID == original.ObjectID {
		t.Fatal("return did not create a new battlefield object")
	}
	return entered
}

func enterDamageDeathCardFromHand(t *testing.T, g *game.Game, player game.PlayerID, cardID id.ID) *game.Permanent {
	t.Helper()
	card, ok := g.GetCardInstance(cardID)
	if !ok || !g.Players[player].Hand.Remove(cardID) {
		t.Fatal("card missing from hand")
	}
	permanent, ok := createCardPermanent(g, card, player, zone.Hand)
	if !ok {
		t.Fatal("card did not enter the battlefield")
	}
	return permanent
}

func TestSourceDamageDeathReplacementCreatureGate(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	source := enterDamageDeathSource(t, g, sourceDamageDeathFixture("Exile source", 1, 3))
	token := addTokenCreaturePermanent(g, game.Player2, "Creature token")
	walker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Planeswalker", Types: []types.Card{types.Planeswalker}, Loyalty: opt.Val(1),
	}})
	// addCombatPermanent doesn't initialize loyalty counters.
	walker.Counters.Add(counter.Loyalty, 1)
	for _, victim := range []*game.Permanent{token, walker} {
		if dealPermanentDamage(g, source.CardInstanceID, source.ObjectID, source.Controller, victim, 2, false) != 2 {
			t.Fatal("source did not deal damage")
		}
	}
	NewEngine(nil).applyStateBasedActionsWithDeaths(g)
	assertDamageDeathDestination(t, g, token, zone.Exile)
	assertDamageDeathDestination(t, g, walker, zone.Graveyard)
}

type damageDeathRedirectPolicy struct {
	simPassPolicy
	requests []game.ChoiceRequest
}

func (p *damageDeathRedirectPolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceReplacement {
		p.requests = append(p.requests, request)
		for _, option := range request.Options {
			if option.Label == "Return to hand instead" {
				return []int{option.Index}
			}
		}
	}
	return request.DefaultSelection
}

func TestSourceDamageDeathReplacementCompetesForDestination(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := enterDamageDeathSource(t, g, sourceDamageDeathFixture("Exile source", 1, 3))
	victim := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Returning creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
		ReplacementAbilities: []game.ReplacementAbility{{Replacement: game.ReplacementEffect{
			Description: "Return to hand instead", MatchEvent: game.EventZoneChanged,
			MatchFromZone: true, FromZone: zone.Battlefield,
			MatchToZone: true, ToZone: zone.Graveyard, ReplaceToZone: zone.Hand,
		}}},
	}})
	policy := &damageDeathRedirectPolicy{}
	policies := simPassPolicies()
	policies[game.Player2] = policy
	engine.setReplacementChoiceContext(g, policies, &TurnLog{})
	defer g.ClearChoiceContext()

	dealPermanentDamage(g, source.CardInstanceID, source.ObjectID, source.Controller, victim, 1, false)
	engine.applyStateBasedActionsWithDeaths(g)
	if len(policy.requests) != 1 || policy.requests[0].Player != game.Player2 || len(policy.requests[0].Options) != 2 ||
		!slices.ContainsFunc(policy.requests[0].Options, func(option game.ChoiceOption) bool {
			return option.Label == damageDeathExileText
		}) {
		t.Fatalf("expected one choice between both replacements for the victim's controller; got %+v", policy.requests)
	}
	assertDamageDeathDestination(t, g, victim, zone.Hand)
}
