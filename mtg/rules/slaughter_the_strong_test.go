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
// Slaughter the Strong, Oracle ID 7a3569a0-a55f-40c9-9588-92db35e26567,
// printing 9b4a42d9-4568-414d-8caf-9a7c33073059 (TDC #131), reads: "Each
// player chooses any number of creatures they control with total power 4 or
// less, then sacrifices all other creatures they control." The printing's
// Scryfall rulings at
// https://api.scryfall.com/cards/9b4a42d9-4568-414d-8caf-9a7c33073059/rulings
// were retrieved; all three WotC rulings dated 2020-11-10 clarify that each
// player's chosen creatures' combined power must be at most 4 (negative power
// subtracts), players choose APNAP knowing earlier choices, and all unchosen
// creatures are sacrificed simultaneously. The current official Comprehensive
// Rules linked from https://magic.wizards.com/en/rules, edition effective
// November 6, 2026, were read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 101.4 and 101.4b (APNAP choices and knowledge of earlier choices), 107.1b
// (negative values participate in calculations) and 107.1c ("any number"
// includes zero), 208.1 and 208.5 (power may be modified; a creature without
// a power value has power 0), 613.4a-d (layers that determine current power),
// 608.2c-e (ordered resolution and APNAP choices for actions), and 701.21a
// (sacrifice moves a permanent to its owner's graveyard and is not destruction).
const slaughterTheStrongTestOracleID = "7a3569a0-a55f-40c9-9588-92db35e26567"

func TestSlaughterTheStrongScenario(t *testing.T) {
	t.Run("Slaughter the Strong", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(slaughterTheStrongTestOracleID)
		if err != nil {
			t.Fatalf("exact Slaughter the Strong registry lookup failed: %v", err)
		}
		if def.Name != "Slaughter the Strong" {
			t.Fatalf("exact registry lookup returned %q", def.Name)
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		tooPowerful := addCombatCreaturePermanentWithPower(g, game.Player1, 5)
		p1Kept := addCombatCreaturePermanentWithPower(g, game.Player1, 1)
		opponentKept := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		opponentSacrificed := addCombatCreaturePermanentWithPower(g, game.Player2, 3)
		spellID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
			t.Fatal("Slaughter the Strong did not cast for {1}{W}{W}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Slaughter the Strong did not pay its {1}{W}{W} cost")
		}

		p1Choice := &edictChoiceRecorder{g: g, t: t, choice: []int{1}}
		p2Choice := &edictChoiceRecorder{g: g, t: t, choice: []int{0}}
		agents := simPassPolicies()
		agents[game.Player1], agents[game.Player2] = p1Choice, p2Choice
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		if len(p1Choice.requests) != 1 || p1Choice.requests[0].MaxTotalPower != opt.Val(4) {
			t.Fatalf("Player 1's keep choice = %#v, want one choice bounded to total power 4", p1Choice.requests)
		}
		if len(p2Choice.requests) != 1 || p2Choice.requests[0].MaxTotalPower != opt.Val(4) {
			t.Fatalf("Player 2's keep choice = %#v, want one choice bounded to total power 4", p2Choice.requests)
		}
		if g.Execution.InvalidChoices != 0 {
			t.Fatalf("invalid choices = %d, want both players' choices to be legal", g.Execution.InvalidChoices)
		}
		for _, unkept := range []*game.Permanent{tooPowerful, opponentSacrificed} {
			if permanentStillPresent(g, unkept.ObjectID) {
				t.Errorf("unkept creature %v survived Slaughter the Strong", unkept.ObjectID)
			}
		}
		for _, kept := range []*game.Permanent{p1Kept, opponentKept} {
			if !permanentStillPresent(g, kept.ObjectID) {
				t.Errorf("legal creature %v was sacrificed", kept.ObjectID)
			}
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Slaughter the Strong did not go to its owner's graveyard")
		}
	})
}
