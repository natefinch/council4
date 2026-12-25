package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Scatter to the Winds, Oracle ID 13d600e6-86b4-4813-8f34-75f23717f433,
// printing revision d73ad49f-fe15-4fe5-9731-fd71d31c1e7f, exact text:
// "{1}{U}{U} Instant. Counter target spell. Awaken 3—{4}{U}{U} (If you cast
// this spell for {4}{U}{U}, also put three +1/+1 counters on target land you
// control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"
// Its Scryfall rulings URI
// https://api.scryfall.com/cards/d73ad49f-fe15-4fe5-9731-fd71d31c1e7f/rulings
// returned six WotC rulings dated 2015-08-25: Awaken is optional, adds its
// target only when paid, and grants both effects; the land keeps its prior
// types/subtypes/supertypes and mana abilities and remains colorless. The full
// response is retained at .cardwork/source-review/awaken/scatter-rulings.json.
// Read the official Wizards CR 2026-11-06 edition at
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (SHA-256 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b;
// local copy .cardwork/source-review/awaken/MagicCompRules-20261106.pdf).
// Read 601.2b-c/f-h (alternative-cost and branch-dependent target announcement
// and payment), 608.2b-c (target revalidation and instruction order), 701.6a-b
// (countered spells leave the stack for their owner's graveyard without refunds),
// 702.113a-b (Awaken's cost, conditional land target, counters, retained land
// type, Elemental creature type and haste), 115.3 (distinct target instances),
// 122.1a, 205.1b, 613.1d/f/g, 613.4b, 611.2a and 702.10b (counter-adjusted
// 0/0 base, retained land characteristics, continuous layers and persistent
// haste). These require paying the Awaken alternative, targeting both the spell
// and controlled land, countering the spell, and animating the land.
func TestScatterToTheWindsScenario(t *testing.T) {
	t.Run("awaken_counters_target_spell_and_animated_land", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("13d600e6-86b4-4813-8f34-75f23717f433")
		if err != nil {
			t.Fatalf("lookup Scatter to the Winds by Oracle ID: %v", err)
		}
		if def.Name != "Scatter to the Winds" {
			t.Fatalf("Oracle ID resolved to %q, want Scatter to the Winds", def.Name)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		targetControllerLife := g.Players[game.Player2].Life

		targetID := addCardToHand(g, game.Player2, simpleGainLifeInstant("Scatter target spell"))
		spellID := addCardToHand(g, game.Player1, def)
		setMainPhasePriority(g, game.Player2)
		if !engine.applyAction(g, game.Player2, action.CastSpell(targetID, nil, 0, nil)) {
			t.Fatal("target spell did not cast")
		}
		targetSpell, ok := g.Stack.Peek()
		if !ok || targetSpell.SourceID != targetID {
			t.Fatalf("top of stack = %+v, want target spell", targetSpell)
		}

		land := addBasicLandPermanent(g, game.Player1, types.Forest)
		land.SummoningSick = true
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)
		g.Turn.PriorityPlayer = game.Player1
		cast := action.CastSpell(spellID, []game.Target{
			game.StackObjectTarget(targetSpell.ID),
			game.PermanentTarget(land.ObjectID),
		}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Awaken cast with {4}{U}{U}, target spell, and controlled Forest is not legal")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Scatter to the Winds failed to cast")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceID != spellID || spell.AlternativeCost != 1 ||
			spell.ManaSpentToCast != 6 || len(spell.Targets) != 2 ||
			spell.Targets[0].StackObjectID != targetSpell.ID ||
			spell.Targets[1].PermanentID != land.ObjectID {
			t.Fatalf("cast spell = %+v, want Awaken paid and spell then land targets", spell)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player2].Graveyard.Contains(targetID) {
			t.Fatal("Scatter to the Winds did not counter the target spell")
		}
		if g.Players[game.Player2].Life != targetControllerLife {
			t.Fatal("the countered target spell resolved")
		}
		if _, ok := permanentByObjectID(g, land.ObjectID); !ok {
			t.Fatal("Awakened Forest left the battlefield")
		}
		if land.Counters.Get(counter.PlusOnePlusOne) != 3 ||
			!permanentHasType(g, land, types.Land) || !permanentHasType(g, land, types.Creature) ||
			!permanentHasSubtype(g, land, types.Forest) || !permanentHasSubtype(g, land, types.Elemental) {
			t.Fatal("Awakened Forest did not gain three counters and become a land Elemental creature")
		}
		if got := effectivePower(g, land); got != 3 {
			t.Fatalf("Awakened Forest power = %d, want 3", got)
		}
		if got := effectiveToughnessMust(t, g, land); got != 3 {
			t.Fatalf("Awakened Forest toughness = %d, want 3", got)
		}
		if !hasKeyword(g, land, game.Haste) {
			t.Fatal("Awakened Forest does not have haste")
		}
	})
}
