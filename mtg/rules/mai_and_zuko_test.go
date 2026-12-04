package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: TLE 68, pinned Oracle printing 4b50fe92-e596-4949-929b-54ae25a7992c
// (corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4),
// Oracle ID b86ba0aa-89f3-4924-b3c4-f7ca44468e9b: {1}{U}{B}{R}, Legendary Creature —
// Human Noble Ally, 3/5; “Firebending 3 / You may cast Ally spells and artifact
// spells as though they had flash.” Rulings URI
// https://api.scryfall.com/cards/4b50fe92-e596-4949-929b-54ae25a7992c/rulings
// retrieved 2026-12-04 (raw response in .cardwork/source-review/b86ba0aa-89f3-4924-b3c4-f7ca44468e9b/rulings.json):
// all five WotC rulings dated 2025-10-02; Firebending is a separate, stack-using
// attack trigger, keeps its red mana through combat step boundaries, and does
// not preserve other mana. Official WotC CR TXT effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (downloaded from https://magic.wizards.com/en/rules; local SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 508.3a, 603.2–603.3, 702.189a, 106.4, and 500.5/500.5a require the
// attack-declaration trigger to add three red mana and retain it until combat
// ends. 611.3/611.3a, 109.2, 205.2a/205.3a/205.3m, 702.8a, 117.1a, and
// 601.2–601.3 govern the continuing static permission, Ally/artifact spell
// characteristics, instant timing, and ordinary spell casting and costs.
func TestMaiAndZukoFirebendingAndFilteredFlash(t *testing.T) {
	const oracleID = "b86ba0aa-89f3-4924-b3c4-f7ca44468e9b"
	if authored.MaiAndZuko.OracleID != oracleID {
		t.Fatalf("Mai and Zuko Oracle ID = %q, want %q", authored.MaiAndZuko.OracleID, oracleID)
	}

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Mai and Zuko" {
		t.Fatalf("checked Mai and Zuko identity lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)

	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	spentBeforeCast := g.Players[game.Player1].ManaPool.Spent()
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("casting Mai and Zuko for {1}{U}{B}{R} failed")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	maiAndZuko := permanentForCard(g, cardID)
	if maiAndZuko == nil || g.Players[game.Player1].ManaPool.Spent()-spentBeforeCast != 4 {
		t.Fatal("Mai and Zuko did not resolve after paying {1}{U}{B}{R}")
	}
	maiAndZuko.SummoningSick = false

	attack := attackPlayer2(maiAndZuko)
	probe := &combatManaProbe{
		attack:      action.DeclareAttackers(attack.Attackers),
		paymentStep: game.StepEndOfCombat,
		red:         make(map[game.Step]int),
	}
	policies := simPassPolicies()
	policies[game.Player1] = probe
	engine.runCombatPhase(g, policies, &TurnLog{})
	if !probe.triggerOnStack {
		t.Fatal("Firebending did not put a triggered ability on the stack when Mai and Zuko attacked")
	}
	if got, seen := probe.red[game.StepEndOfCombat]; !seen || got != 3 {
		t.Fatalf("red mana at end-of-combat priority = %d (seen %v), want 3", got, seen)
	}

	allySpell := &game.CardDef{CardFace: game.CardFace{
		Name:      "Test Ally Spell",
		ManaCost:  opt.Val(cost.Mana{cost.O(1)}),
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Sub("Ally")},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
	artifactSpell := &game.CardDef{CardFace: game.CardFace{
		Name:      "Test Artifact Spell",
		ManaCost:  opt.Val(cost.Mana{cost.O(1)}),
		Types:     []types.Card{types.Artifact, types.Creature},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	}}
	allyID := addCardToHand(g, game.Player1, allySpell)
	artifactID := addCardToHand(g, game.Player1, artifactSpell)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	spentBeforeFlashCasts := g.Players[game.Player1].ManaPool.Spent()

	setMainPhasePriority(g, game.Player2)
	g.Turn.MainPhasesThisTurn = 1
	g.Turn.PriorityPlayer = game.Player1
	if !engine.applyAction(g, game.Player1, action.CastSpell(allyID, nil, 0, nil)) {
		t.Fatal("casting an Ally spell at instant timing on the opponent's turn failed")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if permanentForCard(g, allyID) == nil {
		t.Fatal("Mai and Zuko's flash permission did not resolve the Ally spell")
	}

	setMainPhasePriority(g, game.Player2)
	g.Turn.MainPhasesThisTurn = 1
	g.Turn.PriorityPlayer = game.Player1
	if !engine.applyAction(g, game.Player1, action.CastSpell(artifactID, nil, 0, nil)) {
		t.Fatal("casting an artifact spell at instant timing on the opponent's turn failed")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if permanentForCard(g, artifactID) == nil {
		t.Fatal("Mai and Zuko's flash permission did not resolve the artifact spell")
	}
	if got := g.Players[game.Player1].ManaPool.Spent() - spentBeforeFlashCasts; got != 2 {
		t.Fatalf("mana spent on the two flash-timed spells = %d, want 2", got)
	}
}
