package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and current Scryfall response retrieved 2026-12-04 agree on Vindictive Warden,
// Oracle ID 43b339ec-4d7d-41ac-a5ab-96c6a6de00e2, printing revision
// 0f34de05-39a9-425f-a3b4-3a9d46c917ac, {2}{B/R}, Creature — Human Soldier,
// 2/3, and the full text: “Menace (This creature can't be blocked except by
// two or more creatures.) Firebending 1 (Whenever this creature attacks, add
// {R}. This mana lasts until end of combat.) {3}: This creature deals 1 damage
// to each opponent.” Current rulings,
// https://api.scryfall.com/cards/0f34de05-39a9-425f-a3b4-3a9d46c917ac/rulings,
// returned five rulings, all dated 2025-10-02: Firebending uses the stack,
// retains its mana through combat steps (including after damage) until leaving
// combat, does not preserve other mana, and multiple instances trigger separately.
// Official WotC CR effective 2026-09-25 (the run's pinned edition),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx,
// read 102.2–3, 106.4, 113.3b, 118.3, 120.2b, 120.3a, 500.5/500.5a,
// 508.1m, 508.2b, 511.1–3, 602.2, 603.1–3, 605.1b, 702.111b and 702.189a:
// menace requires at least two blockers; an attack triggers a normal stack
// ability, not a mana ability; its red mana survives combat step boundaries
// through end-of-combat priority; the {3} activation deals damage to each
// opponent, causing one life loss per damage dealt.
func TestVindictiveWardenAttacksAndUsesFirebendingToDamageEachOpponent(t *testing.T) {
	const oracleID = "43b339ec-4d7d-41ac-a5ab-96c6a6de00e2"
	if authored.VindictiveWarden.OracleID != oracleID {
		t.Fatalf("Vindictive Warden Oracle ID = %q, want %q", authored.VindictiveWarden.OracleID, oracleID)
	}

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Vindictive Warden" {
		t.Fatalf("checked Vindictive Warden identity lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)

	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	spentBeforeCast := g.Players[game.Player1].ManaPool.Spent()
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("casting Vindictive Warden for {2}{B/R} failed")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	warden := permanentForCard(g, cardID)
	if warden == nil || g.Players[game.Player1].ManaPool.Spent()-spentBeforeCast != 3 {
		t.Fatal("Vindictive Warden did not resolve after paying {2}{B/R}")
	}
	warden.SummoningSick = false
	for range 2 {
		addBasicLandPermanent(g, game.Player1, types.Mountain)
	}

	initialLife := map[game.PlayerID]int{
		game.Player1: g.Players[game.Player1].Life,
		game.Player2: g.Players[game.Player2].Life,
		game.Player3: g.Players[game.Player3].Life,
		game.Player4: g.Players[game.Player4].Life,
	}
	attack := attackPlayer2(warden)
	probe := &combatManaProbe{
		attack:      action.DeclareAttackers(attack.Attackers),
		paymentStep: game.StepEndOfCombat,
		red:         make(map[game.Step]int),
		payment: func(candidate action.Action) bool {
			activation, ok := candidate.ActivateAbilityPayload()
			return ok && activation.SourceID == warden.ObjectID
		},
	}
	policies := simPassPolicies()
	policies[game.Player1] = probe
	spentBeforeActivation := g.Players[game.Player1].ManaPool.Spent()
	engine.runCombatPhase(g, policies, &TurnLog{})

	if !probe.triggerOnStack {
		t.Fatal("attacking did not put Vindictive Warden's Firebending trigger on the stack")
	}
	if got, seen := probe.red[game.StepEndOfCombat]; !seen || got != 1 {
		t.Fatalf("red mana at end-of-combat priority = %d (seen %v), want 1", got, seen)
	}
	if !probe.paid {
		t.Fatal("Vindictive Warden's {3} ability did not activate during end-of-combat priority")
	}
	if got := g.Players[game.Player1].ManaPool.Spent() - spentBeforeActivation; got != 3 {
		t.Fatalf("mana spent on opponent-damage activation = %d, want {3}", got)
	}

	for opponent, combatDamage := range map[game.PlayerID]int{
		game.Player2: 2,
		game.Player3: 0,
		game.Player4: 0,
	} {
		wantLoss := combatDamage + 1
		if got := initialLife[opponent] - g.Players[opponent].Life; got != wantLoss {
			t.Errorf("opponent %v lost %d life, want %d including Vindictive Warden's 1 damage", opponent, got, wantLoss)
		}
	}
	if got := initialLife[game.Player1] - g.Players[game.Player1].Life; got != 0 {
		t.Errorf("controller lost %d life, want no damage", got)
	}
}
