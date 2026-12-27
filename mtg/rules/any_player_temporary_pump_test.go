package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned-corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Flailing Manticore Oracle ID 044a169e-32ae-464a-a642-8d3409e82d9f, printing
// revision 6eee8c2e-bda7-4bf9-80fe-87d96024ca8b, Mercadian Masques #187, {3}{R},
// Creature — Manticore 3/3; Oracle text:
// "Flying, first strike
// {1}: This creature gets +1/+1 until end of turn. Any player may activate this ability.
// {1}: This creature gets -1/-1 until end of turn. Any player may activate this ability."
// Scryfall rulings URI
// https://api.scryfall.com/cards/6eee8c2e-bda7-4bf9-80fe-87d96024ca8b/rulings
// retrieved 2026-12-04; complete response data was empty (retained at
// .cardwork/any-player-temporary-pump/6eee8c2e-bda7-4bf9-80fe-87d96024ca8b-rulings.json).
// Read the run-pinned official Wizards Comprehensive Rules effective
// 2026-09-25 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt;
// verified local copy .cardwork/any-player-temporary-pump/MagicCompRules-20260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Read 117.1b, 602.1a-b, 602.2-602.2b, 611.2a, 613.4c and 514.2: an activated
// ability needs priority and its activator pays {1}; the ability is controlled
// by its activator, then modifies its source's P/T in layer 7c until cleanup.
func TestFlailingManticoreAnyPlayerPumpAndShrink(t *testing.T) {
	runAnyPlayerPumpCreatureScenarios(t, anyPlayerPumpScenario{
		oracleID: "044a169e-32ae-464a-a642-8d3409e82d9f",
		name:     "Flailing Manticore",
		generic:  3,
		color:    mana.R,
		flying:   true,
		scenarios: []anyPlayerPumpActivation{
			{name: "any player pays {1} to pump", ability: 0, activator: game.Player2, delta: 1},
			{name: "any player pays {1} to shrink", ability: 1, activator: game.Player3, delta: -1},
		},
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Flailing Soldier Oracle ID 2c1dd6f4-2db5-449d-9ed8-579d98cfcfb8, assigned
// Mercadian Masques printing fb44b0f6-0608-40d6-9eaa-48e5a834701f, {R},
// Creature — Human Soldier 2/2. Oracle text matches the pin:
// "{1}: This creature gets +1/+1 until end of turn. Any player may activate
// this ability.
// {1}: This creature gets -1/-1 until end of turn. Any player may activate
// this ability."
// Scryfall card and rulings sources:
// https://api.scryfall.com/cards/fb44b0f6-0608-40d6-9eaa-48e5a834701f
// https://api.scryfall.com/cards/fb44b0f6-0608-40d6-9eaa-48e5a834701f/rulings
// Retrieved 2026-12-26; rulings response was empty (retained at
// .cardwork/flailing-soldier-rulings.json).
// Read the official Wizards Comprehensive Rules effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// Verified local copy .cardwork/MagicCompRules-20261106.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 117.1b, 602.1a-b, 602.2-2b, 113.8, 611.2a, 613.4c and 514.2:
// any player with priority may activate; the activator pays {1} and controls
// the stack ability, whose resolving +1/+1 or -1/-1 effect applies in layer 7c
// until cleanup.
func TestFlailingSoldierAnyPlayerPumpAndShrink(t *testing.T) {
	t.Run("Flailing Soldier", func(t *testing.T) {
		runAnyPlayerPumpCreatureScenarios(t, anyPlayerPumpScenario{
			oracleID: "2c1dd6f4-2db5-449d-9ed8-579d98cfcfb8",
			name:     "Flailing Soldier",
			generic:  0,
			color:    mana.R,
			scenarios: []anyPlayerPumpActivation{
				{name: "any player pays {1} to pump", ability: 0, activator: game.Player2, delta: 1},
				{name: "any player pays {1} to shrink", ability: 1, activator: game.Player3, delta: -1},
			},
		})
	})
}

// Source review: pinned-corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Fan Favorite Oracle ID 9991c9f2-cb6e-4cfe-a3b7-650212454195, printing
// revision 062fe308-f892-446d-8f85-f6e77bb00977, Battlebond #46, {3}{B},
// Creature — Human Rogue 2/2; Oracle text:
// "Assist (Another player can pay up to {3} of this spell's cost.)
// {2}: This creature gets +1/+1 until end of turn. Any player may activate this ability."
// Its Scryfall rulings URI
// https://api.scryfall.com/cards/062fe308-f892-446d-8f85-f6e77bb00977/rulings
// was retrieved 2026-12-04; the complete response has four WotC rulings dated
// 2018-06-08, retained at
// .cardwork/any-player-temporary-pump/062fe308-f892-446d-8f85-f6e77bb00977-rulings.json.
// They require targets before helper selection, generic-only helper payment,
// colored costs paid by the caster, and an assist limit based on the actual
// total generic cost. Read the same pinned official CR file and verified SHA-256
// above; read 117.1b, 601.2f-h, 602.1a-b, 602.2-602.2b, 611.2a, 613.4c, 514.2
// and 702.132a: Assist offers another player's mana window before the caster's
// and lets them pay any portion of generic cost; the activator pays {2} and
// controls the ability, which grants +1/+1 until cleanup in layer 7c.
func TestFanFavoriteAssistAndAnyPlayerPump(t *testing.T) {
	g, engine, favorite := castAssistCreature(t,
		"9991c9f2-cb6e-4cfe-a3b7-650212454195", "Fan Favorite", 3, mana.B)
	if power := effectivePower(g, favorite); power != 2 {
		t.Fatalf("Fan Favorite power after assisted cast = %d, want 2", power)
	}
	if toughness, ok := effectiveToughness(g, favorite); !ok || toughness != 2 {
		t.Fatalf("Fan Favorite toughness after assisted cast = %d (valid=%v), want 2", toughness, ok)
	}

	g.Players[game.Player3].ManaPool.Add(mana.C, 2)
	g.Turn.PriorityPlayer = game.Player3
	activate := action.ActivateAbility(favorite.ObjectID, 0, nil, 0)
	if !containsAction(engine.legalActions(g, game.Player3), activate) {
		t.Fatal("Fan Favorite's {2} pump was not offered to another player with priority")
	}
	if !engine.applyAction(g, game.Player3, activate) {
		t.Fatal("Player 3 could not pay {2} to activate Fan Favorite's pump")
	}
	if g.Players[game.Player3].ManaPool.Total() != 0 {
		t.Fatal("Fan Favorite's activator did not pay the {2} cost")
	}
	if obj, ok := g.Stack.Peek(); !ok || obj.Controller != game.Player3 {
		t.Fatalf("Fan Favorite ability stack object = %+v, want Player 3 as its controller", obj)
	}
	engine.resolveTopOfStack(g, nil)
	if power := effectivePower(g, favorite); power != 3 {
		t.Fatalf("Fan Favorite power after its ability resolves = %d, want 3", power)
	}
	if toughness, ok := effectiveToughness(g, favorite); !ok || toughness != 3 {
		t.Fatalf("Fan Favorite toughness after its ability resolves = %d (valid=%v), want 3", toughness, ok)
	}
	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if power := effectivePower(g, favorite); power != 2 {
		t.Fatalf("Fan Favorite power after cleanup = %d, want 2", power)
	}
	if toughness, ok := effectiveToughness(g, favorite); !ok || toughness != 2 {
		t.Fatalf("Fan Favorite toughness after cleanup = %d (valid=%v), want 2", toughness, ok)
	}
}

// Source review: pinned-corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Flailing Ogre Oracle ID e81fe764-8b26-40b3-8e17-741ab5e231b4, printing
// revision e400e520-b2b8-4c13-a4ea-f8810c927bf7, Mercadian Masques #188, {2}{R},
// Creature — Ogre 3/3; Oracle text:
// "{1}: This creature gets +1/+1 until end of turn. Any player may activate this ability.
// {1}: This creature gets -1/-1 until end of turn. Any player may activate this ability."
// Scryfall rulings URI
// https://api.scryfall.com/cards/e400e520-b2b8-4c13-a4ea-f8810c927bf7/rulings
// retrieved 2026-12-04; complete response data was empty (retained at
// .cardwork/any-player-temporary-pump/e400e520-b2b8-4c13-a4ea-f8810c927bf7-rulings.json).
// Read the same run-pinned official CR file and verified SHA-256 above; read
// 117.1b, 602.1a-b, 602.2-602.2b, 611.2a, 613.4c and 514.2: an activated
// ability needs priority and its activator pays {1}; the ability is controlled
// by its activator, then modifies its source's P/T in layer 7c until cleanup.
func TestFlailingOgreAnyPlayerPumpAndShrink(t *testing.T) {
	runAnyPlayerPumpCreatureScenarios(t, anyPlayerPumpScenario{
		oracleID: "e81fe764-8b26-40b3-8e17-741ab5e231b4",
		name:     "Flailing Ogre",
		generic:  2,
		color:    mana.R,
		scenarios: []anyPlayerPumpActivation{
			{name: "any player pays {1} to pump", ability: 0, activator: game.Player2, delta: 1},
			{name: "any player pays {1} to shrink", ability: 1, activator: game.Player3, delta: -1},
		},
	})
}

type anyPlayerPumpScenario struct {
	oracleID  string
	name      string
	generic   int
	color     mana.Color
	flying    bool
	scenarios []anyPlayerPumpActivation
}

type anyPlayerPumpActivation struct {
	name      string
	ability   int
	activator game.PlayerID
	delta     int
}

func runAnyPlayerPumpCreatureScenarios(t *testing.T, scenario anyPlayerPumpScenario) {
	t.Helper()
	for _, activation := range scenario.scenarios {
		t.Run(activation.name, func(t *testing.T) {
			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(scenario.oracleID)
			if err != nil {
				t.Fatalf("exact %s registry lookup failed: %v", scenario.name, err)
			}
			if def.Name != scenario.name {
				t.Fatalf("Oracle ID %s resolved to %q, want %q", scenario.oracleID, def.Name, scenario.name)
			}

			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, scenario.generic)
			g.Players[game.Player1].ManaPool.Add(scenario.color, 1)
			cardID := addCardToHand(g, game.Player1, def)
			if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
				t.Fatalf("%s could not be cast for its printed mana cost", scenario.name)
			}
			if g.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatalf("%s did not charge its controller the printed mana cost", scenario.name)
			}
			engine.resolveTopOfStack(g, nil)
			var source *game.Permanent
			for _, permanent := range g.Battlefield {
				if permanent.CardInstanceID == cardID {
					source = permanent
					break
				}
			}
			if source == nil {
				t.Fatalf("%s did not resolve onto the battlefield", scenario.name)
			}
			if scenario.flying && (!hasKeyword(g, source, game.Flying) || !hasKeyword(g, source, game.FirstStrike)) {
				t.Fatal("Flailing Manticore should have flying and first strike")
			}

			basePower := effectivePower(g, source)
			baseToughness, valid := effectiveToughness(g, source)
			if !valid {
				t.Fatal("creature had undefined toughness before activation")
			}
			g.Players[activation.activator].ManaPool.Add(mana.C, 1)
			g.Turn.PriorityPlayer = activation.activator
			activate := action.ActivateAbility(source.ObjectID, activation.ability, nil, 0)
			if !containsAction(engine.legalActions(g, activation.activator), activate) {
				t.Fatalf("%s's ability was not offered to Player %v with priority and {1}", scenario.name, activation.activator)
			}
			if !engine.applyAction(g, activation.activator, activate) {
				t.Fatalf("Player %v could not pay {1} to activate %s", activation.activator, scenario.name)
			}
			if g.Players[activation.activator].ManaPool.Total() != 0 {
				t.Fatalf("Player %v did not pay the activated ability's {1} cost", activation.activator)
			}
			if obj, ok := g.Stack.Peek(); !ok || obj.Controller != activation.activator {
				t.Fatalf("%s ability stack object = %+v, want Player %v as its controller", scenario.name, obj, activation.activator)
			}
			engine.resolveTopOfStack(g, nil)
			want := basePower + activation.delta
			if power := effectivePower(g, source); power != want {
				t.Fatalf("%s power after ability resolves = %d, want %d", scenario.name, power, want)
			}
			if toughness, ok := effectiveToughness(g, source); !ok || toughness != baseToughness+activation.delta {
				t.Fatalf("%s toughness after ability resolves = %d (valid=%v), want %d",
					scenario.name, toughness, ok, baseToughness+activation.delta)
			}

			engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
			if power := effectivePower(g, source); power != basePower {
				t.Fatalf("%s power after cleanup = %d, want %d", scenario.name, power, basePower)
			}
			if toughness, ok := effectiveToughness(g, source); !ok || toughness != baseToughness {
				t.Fatalf("%s toughness after cleanup = %d (valid=%v), want %d", scenario.name, toughness, ok, baseToughness)
			}
		})
	}
}
