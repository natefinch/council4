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
// Aleatory Oracle ID da4cab2d-0068-440f-ba7c-f2d4e5fa976e, printing
// 7380af0a-8a8f-44fd-9456-14a68a2830d3: {1}{R} Instant, “Cast this spell only
// during combat after blockers are declared. Flip a coin. If you win the flip,
// target creature gets +1/+1 until end of turn. Draw a card at the beginning of
// the next turn's upkeep.”
// Scryfall rulings at
// https://api.scryfall.com/cards/7380af0a-8a8f-44fd-9456-14a68a2830d3/rulings
// were retrieved 2026-12-25 and returned two WotC rulings: 2013-09-20 says the
// spell can be cast after that combat's Declare Blockers Step begins; 2004-10-04
// says choose the target on announcement and flip the coin on resolution. Raw
// response: .cardwork/aleatory-rulings.json.
// The official Wizards Comprehensive Rules effective 2026-11-06 were verified
// from https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 117.1a/117.3a, 506.1 and 509.1-2 govern priority and the post-blockers
// window; 115.1a and 601.2c/f-h, 601.3 require the creature target at casting,
// printed timing permission, and payment. CR 705.1-2 require two equally likely
// outcomes and define the caller's matching result as a win; the Engine models
// this simple flip with its existing fair RollDie{Sides: 2} operation (2 is the
// winning face, 1 the losing face). The ruling's resolution-time flip is thus
// separate from target announcement. CR 613.4c/611.2a and 514.2 govern the
// temporary +1/+1, while 503.1 and 603.7a-d govern the one-shot next-upkeep draw.
func TestAleatoryAfterBlockersCoinAndDelayedDraw(t *testing.T) {
	t.Run("Aleatory", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID("da4cab2d-0068-440f-ba7c-f2d4e5fa976e")
		if err != nil {
			t.Fatalf("lookup Aleatory by Oracle ID: %v", err)
		}
		if def.Name != "Aleatory" {
			t.Fatalf("Oracle identity resolved to %q, want Aleatory", def.Name)
		}

		for _, wantRoll := range []int{2, 1} {
			runAleatoryOutcome(t, def, wantRoll)
		}
	})
}

func runAleatoryOutcome(t *testing.T, def *game.CardDef, wantRoll int) {
	t.Helper()
	seed1, seed2 := aleatorySeedForRoll(wantRoll)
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
		t.Fatal("target was not a legal blocker before Aleatory")
	}

	drawn := addCardToLibrary(g, game.Player1, &game.CardDef{
		CardFace: game.CardFace{Name: "Aleatory's delayed draw"},
	})
	card := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.R, 2)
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
		t.Fatal("Aleatory was castable before blockers were declared")
	}
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Aleatory was not castable for {1}{R} after blockers were declared")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("casting Aleatory failed")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Aleatory did not pay its {1}{R} cost")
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
		t.Fatal("Aleatory changed the block that had already been declared")
	}
	if len(g.DelayedTriggers) != 1 || !g.Players[game.Player1].Library.Contains(drawn) {
		t.Fatal("resolution should schedule one draw for next turn, not draw now")
	}

	engine.runEndingPhase(g, allPassAgents())
	assertPowerToughness(t, g, target, 2, 2)
	engine.advanceToNextTurn(g)
	if g.Turn.ActivePlayer != game.Player2 {
		t.Fatalf("next active player = %v, want Player2", g.Turn.ActivePlayer)
	}
	engine.runUpkeepStep(g, allPassAgents(), &TurnLog{})
	if !g.Players[game.Player1].Hand.Contains(drawn) {
		t.Fatal("Aleatory's delayed trigger did not draw for its controller at the next turn's upkeep")
	}
}

func aleatorySeedForRoll(want int) (uint64, uint64) {
	for seed1 := uint64(0); seed1 < 10000; seed1++ {
		seed2 := seed1 + 1
		if rand.New(rand.NewPCG(seed1, seed2)).IntN(2)+1 == want {
			return seed1, seed2
		}
	}
	panic("could not find a seed for a two-sided roll")
}
