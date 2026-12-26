package rules

import (
	"math/rand/v2"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Chaotic Strike Oracle ID 1f0b3549-2d24-49e8-85bc-55e3a5e5f6b8, Invasion
// printing 061df8e4-6947-4bbb-9fe7-52ca4fd95d65: {1}{R} Instant, “Cast this
// spell only during combat after blockers are declared. Flip a coin. If you
// win the flip, target creature gets +1/+1 until end of turn. Draw a card.”
// Scryfall rulings at
// https://api.scryfall.com/cards/061df8e4-6947-4bbb-9fe7-52ca4fd95d65/rulings
// were retrieved 2026-12-26 and returned one Wizards ruling (2013-09-20):
// during turns with multiple combat phases, it can be cast during any combat
// after the beginning of that phase's Declare Blockers Step. Raw response:
// .cardwork/chaotic-strike-rulings.json.
// The official Wizards Comprehensive Rules effective 2026-11-06 were verified
// from https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829;
// local copy .cardwork/MagicCompRules-20261106.txt). CR 506.1 and 509.1-2
// establish the Declare Blockers Step and that the active player receives
// priority after blockers are declared; 117.1a/117.3a permit casting an instant
// at that priority. CR 115.1a/601.2c require choosing the creature target as
// Chaotic Strike is cast; 601.2f-h and 601.3 govern paying {1}{R} and the
// printed timing restriction. CR 705.1-2 require an equally likely two-outcome
// flip and define a win when the caller's chosen side matches; this fair two-
// sided roll maps 2 to a win and 1 to a loss. CR 608.2b requires the target to
// remain legal on resolution. CR 611.2a and 613.4c govern the +1/+1 continuous
// effect through end of turn and its power/toughness layer; 514.2 ends it.
// CR 121.1 defines drawing as moving the top card of the library to hand.
func TestChaoticStrikePostBlockersCoinFlipAndDraw(t *testing.T) {
	t.Run("ChaoticStrike", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID("1f0b3549-2d24-49e8-85bc-55e3a5e5f6b8")
		if err != nil {
			t.Fatalf("lookup Chaotic Strike by Oracle ID: %v", err)
		}
		if def.Name != "Chaotic Strike" {
			t.Fatalf("Oracle identity resolved to %q, want Chaotic Strike", def.Name)
		}

		for _, wantRoll := range []int{2, 1} {
			runChaoticStrikeOutcome(t, def, wantRoll)
		}
	})
}

func runChaoticStrikeOutcome(t *testing.T, def *game.CardDef, wantRoll int) {
	t.Helper()
	seed1, seed2 := chaoticStrikeSeedForRoll(wantRoll)
	if got := rand.New(rand.NewPCG(seed1, seed2)).IntN(2) + 1; got != wantRoll {
		t.Fatalf("seed (%d, %d) produced roll %d, want %d", seed1, seed2, got, wantRoll)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step, g.Turn.CombatPhasesThisTurn =
		game.PhaseCombat, game.StepDeclareBlockers, 1
	engine := NewEngine(rand.New(rand.NewPCG(seed1, seed2)))
	attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	target := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	g.Combat = blockedCombat(attacker, target)
	g.Combat.DeclareBlockersStepStarted = true
	if !canBlockAttacker(g, target, attacker) {
		t.Fatal("target was not a legal blocker before Chaotic Strike")
	}

	drawn := addCardToLibrary(g, game.Player1, &game.CardDef{
		CardFace: game.CardFace{Name: "Chaotic Strike draw"},
	})
	card := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	cast := action.CastSpell(card, []game.Target{
		game.PermanentTarget(target.ObjectID),
	}, 0, nil)
	beforeBlockers := g.Clone()
	beforeBlockers.Turn.Step = game.StepDeclareAttackers
	beforeBlockers.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
		Attacker: attacker.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}}}
	if containsAction(engine.legalActions(beforeBlockers, game.Player1), cast) {
		t.Fatal("Chaotic Strike was castable before blockers were declared")
	}
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Chaotic Strike was not castable for {1}{R} after blockers were declared")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("casting Chaotic Strike failed")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Chaotic Strike did not pay its {1}{R} cost")
	}
	if !g.Players[game.Player1].Library.Contains(drawn) ||
		g.Players[game.Player1].Hand.Contains(drawn) {
		t.Fatal("Chaotic Strike drew before it resolved")
	}
	assertPowerToughness(t, g, target, 2, 2)

	engine.resolveTopOfStack(g, &TurnLog{})
	wantPower, wantToughness := 2, 2
	if wantRoll == 2 {
		wantPower, wantToughness = 3, 3
	}
	assertPowerToughness(t, g, target, wantPower, wantToughness)
	if len(g.Combat.Blockers) != 1 ||
		g.Combat.Blockers[0].Blocker != target.ObjectID ||
		g.Combat.Blockers[0].Blocking != attacker.ObjectID {
		t.Fatal("Chaotic Strike changed the block that had already been declared")
	}
	if !g.Players[game.Player1].Hand.Contains(drawn) ||
		g.Players[game.Player1].Library.Contains(drawn) {
		t.Fatal("Chaotic Strike did not draw one card for its controller on resolution")
	}

	engine.runEndingPhase(g, allPassAgents())
	assertPowerToughness(t, g, target, 2, 2)
}

func chaoticStrikeSeedForRoll(want int) (uint64, uint64) {
	for seed1 := uint64(0); seed1 < 10000; seed1++ {
		seed2 := seed1 + 1
		if rand.New(rand.NewPCG(seed1, seed2)).IntN(2)+1 == want {
			return seed1, seed2
		}
	}
	panic("could not find a seed for a two-sided roll")
}
