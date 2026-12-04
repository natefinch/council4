package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Caustic Exhale — Oracle ID c4023e1f-26e3-4225-98d0-3d33f6654616;
// printing revision 488152ce-2048-4ccb-b2d6-b9628958286f; current Oracle
// verified 2026-12-04: “As an additional cost to cast this spell, behold a
// Dragon or pay {1}. (To behold a Dragon, choose a Dragon you control or
// reveal a Dragon card from your hand.) Target creature gets -3/-3 until end
// of turn.”
// Rulings: https://api.scryfall.com/cards/488152ce-2048-4ccb-b2d6-b9628958286f/rulings
// retrieved 2026-12-04 (4 entries, 2025-04-04): subtype cards must actually
// have the subtype; “if a [quality] was beheld” checks the quality at selection;
// cost-revealed cards stay revealed while the spell is on the stack; already
// revealed cards may be revealed again to pay another cost.
// Official Wizards Comprehensive Rules, effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 118.8a-d and 601.2b/f-h (additional-cost choices, locked cost,
// mana-ability timing and payment); 601.2c and 608.2b (target declaration and
// resolution legality); 701.4a-b and 701.20a-c (Behold choices, quality at
// selection, and reveal behavior); 611.2a and 613.4c (until-end-of-turn
// duration and power/toughness modification).
func TestCausticExhaleChoosesDragonAndGivesTargetCreatureMinusThreeMinusThree(t *testing.T) {
	t.Parallel()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(authored.CausticExhale.OracleID)
	if err != nil || def.Name != "Caustic Exhale" {
		t.Fatalf("exact Caustic Exhale lookup = %v, %v", def, err)
	}

	g := mainPhaseGame(game.Player1)
	engine := NewEngineWithPrograms(nil, registry.Programs())
	dragonDef := vanillaCreature("Controlled Dragon", 3, 3)
	dragonDef.Subtypes = []types.Sub{types.Dragon}
	dragon := addCombatPermanent(g, game.Player1, dragonDef)
	target := addCombatPermanent(g, game.Player2, vanillaCreature("Target creature", 4, 4))
	spell := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)

	cast := action.CastSpell(spell, []game.Target{
		game.PermanentTarget(target.ObjectID),
	}, 0, nil)
	if !actionsContain(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Caustic Exhale was not offered with the controlled Dragon as its additional cost")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Caustic Exhale could not be cast by beholding the controlled Dragon")
	}

	stackSpell, ok := g.Stack.Peek()
	if !ok || stackSpell.Kind != game.StackSpell ||
		!slices.Contains(stackSpell.AdditionalCostsPaid, "Choose a Dragon you control") {
		t.Fatalf("Caustic Exhale stack object = %+v, want the Dragon-behold cost paid", stackSpell)
	}
	if stackSpell.ManaSpentToCast != 1 || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Caustic Exhale did not pay its {B} mana cost without paying the {1} alternative")
	}

	engine.resolveTopOfStack(g, &TurnLog{})

	if power := effectivePower(g, target); power != 1 {
		t.Fatalf("target creature power = %d, want 1 after -3/-3", power)
	}
	if toughness, valid := effectiveToughness(g, target); !valid || toughness != 1 {
		t.Fatalf("target creature toughness = %d (valid=%t), want 1 after -3/-3", toughness, valid)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved Caustic Exhale did not go to its owner's graveyard")
	}

	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if power := effectivePower(g, target); power != 4 {
		t.Fatalf("target creature power after cleanup = %d, want 4", power)
	}
	if toughness, valid := effectiveToughness(g, target); !valid || toughness != 4 {
		t.Fatalf("target creature toughness after cleanup = %d (valid=%t), want 4", toughness, valid)
	}

	if _, exists := permanentByObjectID(g, dragon.ObjectID); !exists {
		t.Fatal("beholding the Dragon moved it off the battlefield")
	}
}
