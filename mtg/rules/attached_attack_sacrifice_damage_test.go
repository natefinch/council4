package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sunfire Torch Oracle d2da26d6-b0f7-4af0-9ce8-fb8d82fe2d85 / printing
// bb040fc7-f728-4482-92af-9a320c03bb54. Read its exact current face from the
// pinned corpus. Retrieved the exact-printing rulings response from
// https://api.scryfall.com/cards/bb040fc7-f728-4482-92af-9a320c03bb54/rulings
// on 2026-12-27 (two WotC rulings dated 2023-11-10): the damage target is chosen
// for the reflexive trigger after the sacrifice, and the equipped creature is
// the source of the damage, not Sunfire Torch.
// Source review: same pinned corpus; Spare Dagger Oracle
// d895df97-e7e7-4f15-a79b-0ce8f1a252d3 / printing
// ab6b0291-00f8-45bf-9f3a-ee43739c2b77. Read its exact current face from the
// pinned corpus. Retrieved the exact-printing rulings response from
// https://api.scryfall.com/cards/ab6b0291-00f8-45bf-9f3a-ee43739c2b77/rulings
// on 2026-12-27; it returned an empty rulings list.
// Official Comprehensive Rules effective 2026-11-06, read from the current
// document linked at https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 113.7a, 115.1/115.4, 120.1-2, 301.5a-b, 508.3a, 601.2c, 603.2-3d,
// 603.12, 608.2b, 611.3a-b, 613.4c, 701.21a, and 702.6a. They require the
// trigger on a creature declared attacking (not one put attacking), a target
// chosen when the reflexive ability is put on the stack after the optional
// sacrifice succeeds, damage sourced from the creature using its last known
// information if needed, and +1 power continuously while equipped in layer 7c.
func TestAttachedAttackSacrificeDamage(t *testing.T) {
	tests := []struct {
		name        string
		oracleID    string
		damage      int
		castColor   mana.Color
		castGeneric int
	}{
		{
			name:      "Sunfire_Torch",
			oracleID:  "d2da26d6-b0f7-4af0-9ce8-fb8d82fe2d85",
			damage:    2,
			castColor: mana.R,
		},
		{
			name:        "Spare_Dagger",
			oracleID:    "d895df97-e7e7-4f15-a79b-0ce8f1a252d3",
			damage:      1,
			castGeneric: 1,
		},
	}

	registry := cards.NewDefaultRegistry()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			def, err := registry.LookupOracleID(tt.oracleID)
			if err != nil || def == nil {
				t.Fatalf("exact default-registry lookup for %s = %v, %v", tt.name, def, err)
			}

			engine := NewEngineWithPrograms(nil, registry.Programs())
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			setMainPhasePriority(g, game.Player1)
			startingLife := g.Players[game.Player2].Life
			attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
			card := addCardToHand(g, game.Player1, def)
			if tt.castColor != "" {
				g.Players[game.Player1].ManaPool.Add(tt.castColor, 1)
			}
			g.Players[game.Player1].ManaPool.Add(mana.C, tt.castGeneric+1) // printed generic cost, if any, plus Equip {1}

			if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
				t.Fatalf("could not cast %s for its printed mana cost", def.Name)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			equipment := permanentForCard(g, card)
			if equipment == nil {
				t.Fatalf("%s did not resolve as a battlefield Equipment", def.Name)
			}

			setMainPhasePriority(g, game.Player1)
			equip := action.ActivateAbility(equipment.ObjectID, 0, []game.Target{
				game.PermanentTarget(attacker.ObjectID),
			}, 0)
			if !engine.applyAction(g, game.Player1, equip) {
				t.Fatalf("could not activate %s's printed Equip {1} ability", def.Name)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if !equipment.AttachedTo.Exists || equipment.AttachedTo.Val != attacker.ObjectID {
				t.Fatalf("%s is attached to %v, want attacking creature %v", def.Name, equipment.AttachedTo, attacker.ObjectID)
			}
			if got := effectivePower(g, attacker); got != 3 {
				t.Fatalf("equipped creature power = %d, want 3", got)
			}

			g.Turn.ActivePlayer = game.Player1
			g.Turn.PriorityPlayer = game.Player1
			g.Turn.Phase = game.PhaseCombat
			g.Turn.Step = game.StepDeclareAttackers
			g.Combat = &game.CombatState{}
			declaration := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
				Attacker: attacker.ObjectID,
				Target:   game.AttackTarget{Player: game.Player2},
			}}}
			if !engine.applyDeclareAttackers(g, game.Player1, declaration) {
				t.Fatalf("%s-equipped creature could not be declared as an attacker", def.Name)
			}

			agent := &attachedAttackDamageAgent{target: game.PlayerTarget(game.Player2)}
			agents := [game.NumPlayers]PlayerAgent{game.Player1: agent}
			log := TurnLog{}
			if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &log) {
				t.Fatalf("%s did not trigger when its equipped creature attacked", def.Name)
			}
			attackTrigger, ok := g.Stack.Peek()
			if !ok || len(attackTrigger.Targets) != 0 {
				t.Fatalf("attack trigger = %+v, want no target before the optional sacrifice", attackTrigger)
			}

			engine.resolveTopOfStackWithChoices(g, agents, &log)
			if equipment := permanentForCard(g, card); equipment != nil {
				t.Fatalf("%s remained on the battlefield after accepting its sacrifice", def.Name)
			}
			if !g.Players[game.Player1].Graveyard.Contains(card) {
				t.Fatalf("%s was not sacrificed to its owner's graveyard", def.Name)
			}
			if got := effectivePower(g, attacker); got != 2 {
				t.Fatalf("attacker kept the Equipment's power bonus after it was sacrificed: got %d, want 2", got)
			}

			if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &log) {
				t.Fatalf("%s did not create its reflexive damage trigger after the sacrifice", def.Name)
			}
			reflexive, ok := g.Stack.Peek()
			if !ok || len(reflexive.Targets) != 1 || reflexive.Targets[0] != agent.target {
				t.Fatalf("%s reflexive target = %+v, want selected player %v", def.Name, reflexive, agent.target)
			}
			if !agent.sawMay || !agent.sawTarget {
				t.Fatalf("%s scenario did not make both the sacrifice choice and reflexive target choice", def.Name)
			}

			engine.resolveTopOfStackWithChoices(g, agents, &log)
			if got, want := g.Players[game.Player2].Life, startingLife-tt.damage; got != want {
				t.Fatalf("%s dealt %d damage to Player 2: life = %d, want %d", def.Name, tt.damage, got, want)
			}
			sawCreatureDamage := false
			for _, event := range g.Events {
				if event.Kind == game.EventDamageDealt && event.SourceObjectID == attacker.ObjectID &&
					event.Player == game.Player2 && event.Amount == tt.damage {
					sawCreatureDamage = true
					break
				}
			}
			if !sawCreatureDamage {
				t.Fatalf("%s damage event did not identify the equipped creature as the source", def.Name)
			}
		})
	}
}

type attachedAttackDamageAgent struct {
	target    game.Target
	sawMay    bool
	sawTarget bool
}

func (a *attachedAttackDamageAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *attachedAttackDamageAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	switch request.Kind {
	case game.ChoiceMay:
		a.sawMay = true
		return []int{1}
	case game.ChoiceTarget:
		for _, option := range request.Options {
			for _, target := range option.Targets {
				if target == a.target {
					a.sawTarget = true
					return []int{option.Index}
				}
			}
		}
	}
	return request.DefaultSelection
}
