package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Dwarven Mauler, Oracle ID 70538676-2ffb-4cad-827e-b55e81088678,
// pinned corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing bd0f0415-43af-4f5d-8999-853c5d42780d (HOB 95).
// https://api.scryfall.com/cards/bd0f0415-43af-4f5d-8999-853c5d42780d
// confirmed {R}, Creature — Dwarf Warrior, 2/1 and its static ability
// reducing its controller's Equip activation costs by {2} only when they
// target this permanent. The printing's rulings endpoint
// https://api.scryfall.com/cards/bd0f0415-43af-4f5d-8999-853c5d42780d/rulings
// returned an empty list on 2026-12-29.
//
// Official Magic Comprehensive Rules, effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (linked from https://magic.wizards.com/en/rules). Read CR 113.6 (a creature's
// static ability normally functions on the battlefield); 601.2c and 601.2f
// (targets are chosen before total cost is determined and locked in); 602.2,
// 602.2a-b (activating an ability follows the spell-announcement process and
// uses its activation cost); 118.7 and 118.7a-b (cost reductions and their
// application to generic mana); 400.7 (a permanent is a distinct object); and
// 702.6a,c,d (Equip is sorcery-speed, and each ability has its own target
// restriction). The {2} reduction applies only when the chosen Equip target
// is this exact Dwarven Mauler.
func TestDwarvenMaulerTargetGatedEquipCostReduction(t *testing.T) {
	t.Run("targeting_mauler_reduces_cost_and_attaches", func(t *testing.T) {
		g, engine, mauler, equipment, _ := dwarvenMaulerEquipScenario(t)
		activate := action.ActivateAbility(
			equipment.ObjectID, 0, []game.Target{game.PermanentTarget(mauler.ObjectID)}, 0,
		)
		if !engine.applyAction(g, game.Player1, activate) {
			t.Fatal("Equip targeting Dwarven Mauler was not activatable for {1}")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 2 {
			t.Fatalf("mana left after reduced Equip activation = %d, want 2", got)
		}
		engine.resolveTopOfStack(g, nil)
		if !equipment.AttachedTo.Exists || equipment.AttachedTo.Val != mauler.ObjectID {
			t.Fatalf("equipment attached to %v, want Dwarven Mauler %v", equipment.AttachedTo, mauler.ObjectID)
		}
	})

	t.Run("targeting_other_creature_pays_full_cost", func(t *testing.T) {
		g, engine, _, equipment, other := dwarvenMaulerEquipScenario(t)
		activate := action.ActivateAbility(
			equipment.ObjectID, 0, []game.Target{game.PermanentTarget(other.ObjectID)}, 0,
		)
		if !engine.applyAction(g, game.Player1, activate) {
			t.Fatal("Equip targeting another creature was not activatable for {3}")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana left after full-price Equip activation = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, nil)
		if !equipment.AttachedTo.Exists || equipment.AttachedTo.Val != other.ObjectID {
			t.Fatalf("equipment attached to %v, want other creature %v", equipment.AttachedTo, other.ObjectID)
		}
	})

	t.Run("one_mana_only_offers_and_accepts_the_discounted_target", func(t *testing.T) {
		g, engine, mauler, equipment, other := dwarvenMaulerEquipScenario(t)
		pool := &g.Players[game.Player1].ManaPool
		pool.Empty()
		pool.Add(mana.C, 1)
		onTarget := action.ActivateAbility(equipment.ObjectID, 0, []game.Target{game.PermanentTarget(mauler.ObjectID)}, 0)
		offTarget := action.ActivateAbility(equipment.ObjectID, 0, []game.Target{game.PermanentTarget(other.ObjectID)}, 0)
		actions := engine.legalActions(g, game.Player1)
		if !containsAction(actions, onTarget) || containsAction(actions, offTarget) {
			t.Fatal("only the Equip targeting the modifier's source should be offered")
		}
		if !engine.announcementLegal(g, game.Player1, onTarget) || engine.announcementLegal(g, game.Player1, offTarget) {
			t.Fatal("exact announcement validation disagrees with target-specific affordability")
		}
		if engine.applyAction(g, game.Player1, offTarget) || pool.Total() != 1 || !g.Stack.IsEmpty() || equipment.AttachedTo.Exists {
			t.Fatal("unaffordable Equip was not rejected atomically")
		}
		if !engine.applyAction(g, game.Player1, onTarget) || pool.Total() != 0 {
			t.Fatal("Equip targeting the source did not spend the one available mana")
		}
	})
}

func dwarvenMaulerEquipScenario(t *testing.T) (*game.Game, *Engine, *game.Permanent, *game.Permanent, *game.Permanent) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)

	maulerDef := &game.CardDef{CardFace: game.CardFace{
		Name:      "Dwarven Mauler",
		ManaCost:  opt.Val(cost.Mana{cost.R}),
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Dwarf, types.Warrior},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 1}),
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
			Kind:           game.RuleEffectCostModifier,
			AffectedPlayer: game.PlayerYou,
			CostModifier: game.CostModifier{
				Kind:             game.CostModifierAbility,
				AbilityKeyword:   game.Equip,
				GenericReduction: 2,
				TargetsSource:    true,
			},
		}}}},
	}}
	if issues := game.ValidateCardDef(maulerDef); len(issues) != 0 {
		t.Fatalf("target-gated Equip modifier rejected: %+v", issues)
	}
	mauler := addCombatPermanent(g, game.Player1, maulerDef)
	equipment := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:     "Test Equipment",
		Types:    []types.Card{types.Artifact},
		Subtypes: []types.Sub{types.Equipment},
		ActivatedAbilities: []game.ActivatedAbility{
			game.EquipActivatedAbility(cost.Mana{cost.O(3)}),
		},
	}})
	other := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Dwarven Mauler", // Same name, but not the object supplying the rule effect.
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	setMainPhasePriority(g, game.Player1)
	return g, engine, mauler, equipment, other
}
