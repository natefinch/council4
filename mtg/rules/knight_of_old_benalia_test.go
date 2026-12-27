package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 673ddb72-d800-49c3-9ea9-ff74a0e20a97, printing revision
// 6d919fc0-0117-4dad-a368-e76b216cdd2a. Current exact-printing Scryfall card
// and rulings responses were retrieved 2026-12-26 from
// https://api.scryfall.com/cards/6d919fc0-0117-4dad-a368-e76b216cdd2a and
// https://api.scryfall.com/cards/6d919fc0-0117-4dad-a368-e76b216cdd2a/rulings;
// both returned HTTP 200 and the Oracle text matches the pin. The rulings
// response contains 15 WotC rulings (14 dated 2024-02-02 and one dated
// 2019-06-14); the latter says the ETB pump affects only creatures controlled
// when it resolves, not creatures controlled later in the turn.
// Current official WotC rules page https://magic.wizards.com/en/rules linked
// the Comprehensive Rules TXT effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read CR 601.2a,f-h (cast/payment), 603.2, 603.3a, 603.6a (ETB trigger and
// controller), 611.2a,c (duration and fixed recipient set), 613.4c (layer 7c
// +1/+1), 514.2 (end of turn), and 702.62a-d (Suspend payment, time counters,
// free cast, and haste). The ETB resolution snapshots other creatures the
// ability controller controls; Suspend 5 pays {W}, removes a counter each
// upkeep, and permits a free creature cast with haste after the last counter.
func TestKnightOfOldBenaliaEntersAndPumps(t *testing.T) {
	t.Run("Knight_of_Old_Benalia", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("673ddb72-d800-49c3-9ea9-ff74a0e20a97")
		if err != nil {
			t.Fatalf("exact Knight of Old Benalia registry lookup failed: %v", err)
		}
		if def.Name != "Knight of Old Benalia" {
			t.Fatalf("exact lookup returned %q", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		ally := addCreatureWithPowerToughness(g, game.Player1, 2, 2)
		opponent := addCreatureWithPowerToughness(g, game.Player2, 2, 2)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)
		setMainPhasePriority(g, game.Player1)
		engine := NewEngine(nil)

		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("could not cast Knight of Old Benalia for {3}{W}{W}")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.ManaSpentToCast != 5 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("wrong creature spell/payment: spell=%+v remaining mana=%d", spell, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		var knight *game.Permanent
		for _, permanent := range g.Battlefield {
			if permanent.CardInstanceID == cardID {
				knight = permanent
				break
			}
		}
		if knight == nil {
			t.Fatal("Knight of Old Benalia did not enter the battlefield")
		}
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Knight of Old Benalia's self-entry ability did not trigger")
		}
		trigger, ok := g.Stack.Peek()
		if !ok || trigger.SourceID != knight.ObjectID {
			t.Fatalf("top stack object = %+v, want Knight's ETB trigger", trigger)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		lateAlly := addCreatureWithPowerToughness(g, game.Player1, 2, 2)
		assertPT := func(name string, permanent *game.Permanent, power, toughness int) {
			t.Helper()
			if got := effectivePower(g, permanent); got != power {
				t.Errorf("%s power = %d, want %d", name, got, power)
			}
			if got, ok := effectiveToughness(g, permanent); !ok || got != toughness {
				t.Errorf("%s toughness = %d (defined=%t), want %d", name, got, ok, toughness)
			}
		}
		assertPT("Knight (excluded as source)", knight, 3, 3)
		assertPT("creature controlled at resolution", ally, 3, 3)
		assertPT("opponent's creature", opponent, 2, 2)
		assertPT("creature entering after resolution", lateAlly, 2, 2)
	})
}

func TestKnightOfOldBenaliaSuspendThenPumpsOnEntry(t *testing.T) {
	var ally *game.Permanent
	g, engine, cardID, _ := suspendFamilyCastWithSetup(
		t,
		"Knight of Old Benalia",
		"673ddb72-d800-49c3-9ea9-ff74a0e20a97",
		5,
		[]mana.Color{mana.W},
		nil,
		func(g *game.Game) {
			ally = addCreatureWithPowerToughness(g, game.Player1, 2, 2)
		},
	)
	engine.resolveTopOfStack(g, &TurnLog{})
	knight := suspendFamilyPermanent(t, g, cardID)
	if !canAttackWith(g, knight, game.Player1) {
		t.Fatal("Knight of Old Benalia cast by Suspend lacks haste")
	}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("suspended Knight's self-entry ability did not trigger")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := effectivePower(g, ally); got != 3 {
		t.Fatalf("ally power after suspended Knight entered = %d, want 3", got)
	}
	if got, ok := effectiveToughness(g, ally); !ok || got != 3 {
		t.Fatalf("ally toughness after suspended Knight entered = %d (defined=%t), want 3", got, ok)
	}
}
