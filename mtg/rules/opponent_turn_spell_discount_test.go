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

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Naiad of Hidden Coves (Oracle ID 38b4798d-47cc-4ffd-8b0b-e90b5da2ee2d),
// printing dc6ae489-658b-4c12-b204-f7b58ce84375, Oracle: "During turns other
// than yours, spells you cast cost {1} less to cast." Its Scryfall rulings URI
// https://api.scryfall.com/cards/dc6ae489-658b-4c12-b204-f7b58ce84375/rulings
// returned one WotC ruling dated 2024-11-08 when checked 2026-12-26: total
// cost starts with mana or alternative cost, adds increases, then applies
// reductions; mana value remains based on mana cost.
//
// Geyser Drake (Oracle ID 411b9158-e427-4099-bd30-3fbb22edb553), printing
// b270377b-33eb-4e5e-9d14-0da2876da74f, Oracle: "Flying\nDuring turns other
// than yours, spells you cast cost {1} less to cast." Its Scryfall rulings URI
// https://api.scryfall.com/cards/b270377b-33eb-4e5e-9d14-0da2876da74f/rulings
// returned two WotC rulings dated 2024-04-12 when checked 2026-12-26: the
// reduction changes only total cost (not mana cost/value) and cannot reduce
// colored mana.
//
// Read the official Comprehensive Rules effective November 6, 2026, linked
// from https://magic.wizards.com/en/rules and retrieved from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 102.1 identifies the active player and other players; 601.2f-h determines
// and pays the locked total cost; 118.7a limits generic reductions to generic
// mana; 702.9b says flying creatures can't be blocked except by creatures with
// flying or reach. These require an opponent-turn-only reduction to generic
// spell cost, and Geyser Drake's flying evasion to admit reach but not a
// ground-only blocker.
func TestOpponentTurnSpellDiscounts(t *testing.T) {
	t.Run("Naiad of Hidden Coves", func(t *testing.T) {
		exerciseOpponentTurnSpellDiscount(t, authored.NaiadOfHiddenCoves.OracleID, false)
	})
	t.Run("Geyser Drake", func(t *testing.T) {
		exerciseOpponentTurnSpellDiscount(t, authored.GeyserDrake.OracleID, true)
	})
}

func exerciseOpponentTurnSpellDiscount(t *testing.T, oracleID string, hasFlying bool) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	sourceDef, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact card registry lookup failed: %v", err)
	}
	if sourceDef.Name != map[string]string{
		authored.NaiadOfHiddenCoves.OracleID: "Naiad of Hidden Coves",
		authored.GeyserDrake.OracleID:        "Geyser Drake",
	}[oracleID] {
		t.Fatalf("exact card lookup returned unexpected name %q", sourceDef.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	sourceCardID := addCardToHand(g, game.Player1, sourceDef)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	sourceCast := action.CastSpell(sourceCardID, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), sourceCast) ||
		!engine.applyAction(g, game.Player1, sourceCast) {
		t.Fatal("the registered card could not be cast for its printed {2}{U} cost")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() || g.Stack.Size() != 1 {
		t.Fatal("casting the registered card did not pay its printed cost and use the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentByCardID(g, sourceCardID)
	if source == nil {
		t.Fatal("the registered card did not resolve onto the battlefield")
	}

	if hasFlying {
		groundBlocker := addCombatCreaturePermanent(g, game.Player2)
		reachBlocker := addCombatCreaturePermanent(g, game.Player2, game.Reach)
		if !hasKeyword(g, source, game.Flying) ||
			canBlockAttacker(g, groundBlocker, source) ||
			!canBlockAttacker(g, reachBlocker, source) {
			t.Fatal("Geyser Drake's flying did not exclude a ground blocker and allow reach")
		}
	}

	drawnCard := addCardToLibrary(g, game.Player1, &game.CardDef{
		CardFace: game.CardFace{Name: "Opponent-turn discount draw result"},
	})
	spell := &game.CardDef{CardFace: game.CardFace{
		Name:     "Opponent-turn discount spell",
		Types:    []types.Card{types.Instant},
		ManaCost: opt.Val(cost.Mana{cost.O(1), cost.U}),
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
			Primitive: game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()},
		}}}.Ability()),
	}}
	spellID := addCardToHand(g, game.Player1, spell)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	cast := action.CastSpell(spellID, nil, 0, nil)

	setMainPhasePriority(g, game.Player1)
	if containsAction(engine.legalActions(g, game.Player1), cast) ||
		engine.applyAction(g, game.Player1, cast) {
		t.Fatal("the generic reduction incorrectly applied during its controller's turn")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.U) != 1 ||
		!g.Players[game.Player1].Hand.Contains(spellID) || g.Stack.Size() != 0 {
		t.Fatal("the unpayable own-turn spell changed mana, hand, or stack")
	}

	g.Turn.ActivePlayer = game.Player3
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone
	g.Turn.PriorityPlayer = game.Player1
	if !containsAction(engine.legalActions(g, game.Player1), cast) ||
		!engine.applyAction(g, game.Player1, cast) {
		t.Fatal("the spell with {1}{U} did not cast for only {U} during an opponent's turn")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() || g.Stack.Size() != 1 {
		t.Fatal("the discounted cast did not pay its cost and put the spell on the stack")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Hand.Contains(drawnCard) ||
		!g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatal("the discounted spell did not resolve its draw and go to its owner's graveyard")
	}
}
