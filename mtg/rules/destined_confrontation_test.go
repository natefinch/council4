package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Destined Confrontation, Oracle ID 9703140f-36ee-4427-a390-c1dbdb9e4ee9,
// printing d4605cf7-03bc-4a7f-b50a-49b83b09b54d (TLA #15), reads "{2}{W}{W}"
// and "Each player chooses any number of creatures they control with total
// power 4 or less, then sacrifices all other creatures they control." Its
// Scryfall rulings at
// https://api.scryfall.com/cards/d4605cf7-03bc-4a7f-b50a-49b83b09b54d/rulings
// returned three WotC rulings dated 2025-10-02: the per-player total is at
// most four (negative power subtracts and can let a 5-power creature survive);
// choices are APNAP and later players know earlier choices; unchosen creatures
// are sacrificed simultaneously. The current official Comprehensive Rules,
// linked from https://magic.wizards.com/en/rules, effective November 6, 2026,
// were read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 101.4/101.4b (APNAP choices and visible earlier choices), 107.1b/107.1c
// (negative power participates in calculations; "any number" includes zero),
// 117.1a (sorcery timing), 208.1 and 613.4a-d (current power and its layers),
// 601.2a/f/h (casting and paying the printed cost), 608.2c/e (ordered
// resolution and APNAP choices for sequential actions), and 701.21a
// (sacrifice moves a permanent to its owner's graveyard and is not destruction).
const destinedConfrontationTestOracleID = "9703140f-36ee-4427-a390-c1dbdb9e4ee9"

func TestDestinedConfrontationScenario(t *testing.T) {
	t.Run("Destined Confrontation", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(destinedConfrontationTestOracleID)
		if err != nil {
			t.Fatalf("exact Destined Confrontation registry lookup failed: %v", err)
		}
		if def.Name != "Destined Confrontation" {
			t.Fatalf("exact registry lookup returned %q", def.Name)
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		p1Five := addCreatureWithPowerToughness(g, game.Player1, 5, 5)
		p1Negative := addCreatureWithPowerToughness(g, game.Player1, -1, 5)
		p1Sacrificed := addCreatureWithPowerToughness(g, game.Player1, 2, 5)
		p1Land := addLandPermanent(g, game.Player1, "Unaffected land")
		p2Kept := addCreatureWithPowerToughness(g, game.Player2, 4, 4)
		p2Sacrificed := addCreatureWithPowerToughness(g, game.Player2, 5, 5)

		spellID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
			t.Fatal("Destined Confrontation did not cast for {2}{W}{W}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Destined Confrontation did not pay its {2}{W}{W} cost")
		}

		// Player 1 keeps power 5 and -1 (total 4); Player 2 keeps power 4.
		p1Choice := &edictChoiceRecorder{g: g, t: t, choice: []int{0, 1}}
		p2Choice := &edictChoiceRecorder{g: g, t: t, choice: []int{0}}
		agents := simPassPolicies()
		agents[game.Player1], agents[game.Player2] = p1Choice, p2Choice
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		if len(p1Choice.requests) != 1 || p1Choice.requests[0].MaxTotalPower != opt.Val(4) ||
			len(p1Choice.requests[0].Options) != 3 ||
			p1Choice.requests[0].Options[0].Power != opt.Val(5) ||
			p1Choice.requests[0].Options[1].Power != opt.Val(-1) {
			t.Fatalf("Player 1's choices = %#v, want creature choices power 5 and -1 bounded to 4", p1Choice.requests)
		}
		if len(p2Choice.requests) != 1 || p2Choice.requests[0].MaxTotalPower != opt.Val(4) ||
			len(p2Choice.requests[0].Options) != 2 ||
			p2Choice.requests[0].Options[0].Power != opt.Val(4) {
			t.Fatalf("Player 2's choices = %#v, want own creatures bounded to total power 4", p2Choice.requests)
		}
		if g.Execution.InvalidChoices != 0 {
			t.Fatalf("invalid choices = %d, want both players' choices to be legal", g.Execution.InvalidChoices)
		}

		for _, kept := range []*game.Permanent{p1Five, p1Negative, p2Kept, p1Land} {
			if !permanentStillPresent(g, kept.ObjectID) {
				t.Errorf("kept or unaffected permanent %v did not survive", kept.ObjectID)
			}
		}
		for _, sacrificed := range []*game.Permanent{p1Sacrificed, p2Sacrificed} {
			if permanentStillPresent(g, sacrificed.ObjectID) {
				t.Errorf("unchosen creature %v survived Destined Confrontation", sacrificed.ObjectID)
			}
		}
		if !g.Players[game.Player1].Graveyard.Contains(p1Sacrificed.CardInstanceID) ||
			!g.Players[game.Player2].Graveyard.Contains(p2Sacrificed.CardInstanceID) {
			t.Fatal("unchosen creatures were not sacrificed into their owners' graveyards")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Destined Confrontation did not go to its owner's graveyard")
		}
	})
}
