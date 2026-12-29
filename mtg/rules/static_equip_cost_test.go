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

// TestStaticEquipCostModifierGatedByMetalcraft proves the generic "Equipment you
// control have equip {0}" static cost-setting, gated by the Metalcraft
// "as long as you control three or more artifacts" condition: the Equip
// activation cost drops to {0} only while the controller has three or more
// artifacts, and is otherwise unchanged.
func TestStaticEquipCostModifierGatedByMetalcraft(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:  "Puresteel Paladin",
		Types: []types.Card{types.Creature},
		StaticAbilities: []game.StaticAbility{{
			Text: "Equipment you control have equip {0} as long as you control three or more artifacts.",
			Condition: opt.Val(game.Condition{
				ControlsMatching: opt.Val(game.SelectionCount{
					Selection: game.Selection{RequiredTypes: []types.Card{types.Artifact}},
					MinCount:  3,
				}),
			}),
			RuleEffects: []game.RuleEffect{{
				Kind:           game.RuleEffectCostModifier,
				AffectedPlayer: game.PlayerYou,
				CostModifier: game.CostModifier{
					Kind:           game.CostModifierAbility,
					AbilityKeyword: game.Equip,
					SetManaCost:    opt.Val(cost.Mana(nil)),
				},
			}},
		}},
	}})

	equipBody := game.EquipActivatedAbility(cost.Mana{cost.O(3)})

	if got := effectiveActivatedAbilityCost(g, game.Player1, nil, &equipBody, nil); manaString(got) != "{3}" {
		t.Fatalf("equip cost without Metalcraft = %q, want {3}", manaString(got))
	}

	for range 3 {
		addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:  "Relic",
			Types: []types.Card{types.Artifact},
		}})
	}

	if got := effectiveActivatedAbilityCost(g, game.Player1, nil, &equipBody, nil); manaString(got) != "" {
		t.Fatalf("equip cost with three artifacts = %q, want {0} (empty)", manaString(got))
	}
}

func TestTargetGatedEquipCombinesWithControllerWideReduction(t *testing.T) {
	g, engine, mauler, _, other := dwarvenMaulerEquipScenario(t)
	player := game.Player1
	g.Players[player].ManaPool.Empty()
	discount := &game.CardDef{CardFace: game.CardFace{
		Name: "Equip discount", Types: []types.Card{types.Artifact},
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
			Kind: game.RuleEffectCostModifier, AffectedPlayer: game.PlayerYou,
			CostModifier: game.CostModifier{Kind: game.CostModifierAbility, AbilityKeyword: game.Equip, GenericReduction: 1},
		}}}},
	}}
	addCombatPermanent(g, player, discount)
	addCombatPermanent(g, game.Player2, discount) // Does not discount player one's Equip.
	equipment := addCombatPermanent(g, player, &game.CardDef{CardFace: game.CardFace{
		Name: "Dual Equip", Types: []types.Card{types.Artifact}, Subtypes: []types.Sub{types.Equipment},
		ActivatedAbilities: []game.ActivatedAbility{
			game.EquipRestrictedActivatedAbility(cost.Mana{cost.O(1)}, nil, []types.Sub{types.Knight}),
			game.EquipActivatedAbility(cost.Mana{cost.O(3)}),
		},
	}})
	knight := addCombatPermanent(g, player, &game.CardDef{CardFace: game.CardFace{
		Name: "Knight", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Knight},
		Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
	}})
	restricted := action.ActivateAbility(equipment.ObjectID, 0, []game.Target{game.PermanentTarget(knight.ObjectID)}, 0)
	wrongSubtype := action.ActivateAbility(equipment.ObjectID, 0, []game.Target{game.PermanentTarget(mauler.ObjectID)}, 0)
	combined := action.ActivateAbility(equipment.ObjectID, 1, []game.Target{game.PermanentTarget(mauler.ObjectID)}, 0)
	globalOnly := action.ActivateAbility(equipment.ObjectID, 1, []game.Target{game.PermanentTarget(other.ObjectID)}, 0)
	actions := engine.legalActions(g, player)
	if !containsAction(actions, restricted) || !containsAction(actions, combined) ||
		containsAction(actions, wrongSubtype) || containsAction(actions, globalOnly) {
		t.Fatal("only the restricted Knight and combined-discount Mauler activations should be offered at zero mana")
	}
	if engine.applyAction(g, player, wrongSubtype) {
		t.Fatal("cost reductions made a non-Knight legal for the restricted Equip")
	}
	if !engine.applyAction(g, player, restricted) {
		t.Fatal("the controller-wide reduction did not make Equip Knight {1} free")
	}
	engine.resolveTopOfStack(g, nil)
	if equipment.AttachedTo != opt.Val(knight.ObjectID) {
		t.Fatal("restricted Equip did not attach to the Knight")
	}
	replay := g.Clone()
	for _, current := range []*game.Game{g, replay} {
		if !engine.applyAction(current, player, combined) {
			t.Fatal("both reductions together should make general Equip targeting Mauler free")
		}
		engine.resolveTopOfStack(current, nil)
		equipped, ok := permanentByObjectID(current, equipment.ObjectID)
		if !ok || equipped.AttachedTo != opt.Val(mauler.ObjectID) {
			t.Fatal("general Equip did not attach to the non-Knight Mauler")
		}
		obs := PlayerObservation{g: current, Player: player}
		if !obs.RepeatedFreeActivation(combined) || obs.RepeatedFreeActivation(globalOnly) {
			t.Fatal("the repeat-activation cost preview did not use the action's exact target")
		}
		current.Players[player].ManaPool.Add(mana.C, 3)
		if !engine.applyAction(current, player, globalOnly) || current.Players[player].ManaPool.Total() != 1 {
			t.Fatal("general Equip targeting another non-Knight should cost {2} after only the controller's discount")
		}
	}
}

func TestTargetGatedEquipPreservesColoredAndTapCosts(t *testing.T) {
	g, engine, mauler, _, _ := dwarvenMaulerEquipScenario(t)
	player := game.Player1
	ability := game.EquipActivatedAbility(cost.Mana{cost.O(2), cost.W})
	ability.AdditionalCosts = cost.Tap
	equipment := addCombatPermanent(g, player, &game.CardDef{CardFace: game.CardFace{
		Name: "Equip with tap cost", Types: []types.Card{types.Artifact}, Subtypes: []types.Sub{types.Equipment},
		ActivatedAbilities: []game.ActivatedAbility{ability},
	}})
	activate := action.ActivateAbility(equipment.ObjectID, 0, []game.Target{game.PermanentTarget(mauler.ObjectID)}, 0)
	if engine.applyAction(g, player, activate) || equipment.Tapped || !g.Stack.IsEmpty() {
		t.Fatal("generic mana cannot substitute for the white mana symbol")
	}
	plains := addBasicLandPermanent(g, player, types.Plains)
	if !engine.applyAction(g, player, activate) || !plains.Tapped || !equipment.Tapped || g.Players[player].ManaPool.Total() != 3 {
		t.Fatal("the discounted activation should tap the Equipment and pay {W} without spending generic mana")
	}
}

// CR 602.2b and 601.2f–h lock the reduced total before activating mana
// abilities. CR 608.2b checks the departed target only for resolution.
func TestTargetGatedEquipLocksCostBeforeSacrificingTargetForMana(t *testing.T) {
	g, engine, mauler, equipment, other := dwarvenMaulerEquipScenario(t)
	player := game.Player1
	g.Players[player].ManaPool.Empty()
	other.PhasedOut = true // The reducer is the only creature available for the Altar.
	addCombatPermanent(g, player, registryCardDef(t, "Ashnod's Altar"))

	activate := action.ActivateAbility(equipment.ObjectID, 0, []game.Target{game.PermanentTarget(mauler.ObjectID)}, 0)
	if !engine.applyAction(g, player, activate) || g.Stack.Size() != 1 {
		t.Fatal("Equip should be payable using the mana ability that sacrifices the target")
	}
	if _, ok := permanentByObjectID(g, mauler.ObjectID); ok || g.Players[player].ManaPool.Total() != 1 {
		t.Fatal("the target should be sacrificed for {C}{C} and only the locked {1} should be paid")
	}
	engine.resolveTopOfStack(g, nil)
	if !g.Stack.IsEmpty() || equipment.AttachedTo.Exists || g.Players[player].ManaPool.Total() != 1 {
		t.Fatal("Equip should fizzle without refunding payment")
	}
}

func manaString(v opt.V[cost.Mana]) string {
	if !v.Exists {
		return ""
	}
	return v.Val.String()
}
