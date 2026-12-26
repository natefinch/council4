package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Magus of the Abyss (66958c48-3ac7-4f41-aa3e-adacaa24ea4f), printing and rulings
// https://api.scryfall.com/cards/9954157a-0c05-4788-8a0f-6093ebbb38c3/rulings:
// the two 2020-08-07 WotC rulings allow an indestructible target, but not an
// opponent's hexproof creature, since only the choice belongs to the upkeep player.
// Source review: The Abyss (a02a7816-c967-4503-bb08-f8db44915250), same pin,
// printing and rulings https://api.scryfall.com/cards/f11db51c-bbbc-4890-960e-d8a3eacca1e5/rulings:
// WotC's 2004-10-04 ruling separates chooser from ability controller; 2008-10-01
// addresses the world supertype, which is not part of this shared Engine probe.
// Both cards' upkeep text requires the upkeep player to choose a nonartifact
// creature they control, then destroys it without regeneration.
// Verified 2026-12-25: official CR effective 2026-11-06, linked by
// https://magic.wizards.com/en/rules at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 101.1, 113.8, 115.1d, 601.2c, 603.2b, 603.3a/d, 608.2b, 700.13, 701.8a,
// 701.19c and 702.11b govern the choice, controller, legality, and destruction;
// 707.10 and 707.10c govern copying the choice and retargeting the copy.
func TestTriggerTargetChooserDuringAnotherPlayersUpkeep(t *testing.T) {
	for _, tc := range []struct {
		name       string
		controller game.PlayerID
		upkeep     game.PlayerID
		replay     bool
		protect    bool
	}{
		{name: "upkeep_player_chooses_and_resolves", controller: game.Player1, upkeep: game.Player2, replay: true},
		{name: "rechecks_hexproof_on_resolution", controller: game.Player2, upkeep: game.Player1, protect: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			addEventPlayerTargetTriggerSource(g, tc.controller)
			first := addCombatPermanent(g, tc.upkeep, vanillaCreature("First upkeep creature", 2, 2))
			chosen := addCombatPermanent(g, tc.upkeep, vanillaCreature("Second upkeep creature", 2, 2))
			chosen.RegenerationShields = 1
			hexproof := addCombatPermanent(g, tc.upkeep, vanillaCreature("Hexproof upkeep creature", 2, 2, game.Hexproof))
			artifactDef := vanillaCreature("Artifact upkeep creature", 2, 2)
			artifactDef.Types = append(artifactDef.Types, types.Artifact)
			artifact := addCombatPermanent(g, tc.upkeep, artifactDef)
			bystander := addCombatPermanent(g, game.Player3, vanillaCreature("Bystander creature", 2, 2))

			g.Turn.Phase = game.PhaseBeginning
			g.Turn.Step = game.StepUpkeep
			g.Turn.ActivePlayer = tc.upkeep
			emitBeginningOfStepEvent(g, game.StepUpkeep)
			var agents [game.NumPlayers]PlayerAgent
			agents[tc.controller] = retargetTo(game.PermanentTarget(first.ObjectID))
			agents[tc.upkeep] = retargetTo(game.PermanentTarget(chosen.ObjectID))
			var beforePreparation *game.Game
			if tc.replay {
				beforePreparation = g.Clone()
			}
			log := &TurnLog{}
			if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
				t.Fatal("upkeep trigger did not reach the stack")
			}
			want := game.PermanentTarget(chosen.ObjectID)
			assertEventPlayerTargetTrigger(t, g, log, tc.controller, tc.upkeep, want)
			options := log.Choices[0].Request.Options
			firstTarget := game.PermanentTarget(first.ObjectID)
			if len(options) != 2 ||
				!slices.ContainsFunc(options, func(o game.ChoiceOption) bool { return slices.Equal(o.Targets, []game.Target{firstTarget}) }) ||
				!slices.ContainsFunc(options, func(o game.ChoiceOption) bool { return slices.Equal(o.Targets, []game.Target{want}) }) {
				t.Fatalf("options = %+v, want only the two legal nonartifact creatures", options)
			}
			if tc.replay {
				// The event, not mutable turn state, binds the chooser and target predicate.
				beforePreparation.Turn.ActivePlayer = game.Player3
				replayed := &TurnLog{}
				if !engine.putTriggeredAbilitiesOnStackWithChoices(beforePreparation, replayAgentsFromTurnLog(log), replayed) {
					t.Fatal("replayed upkeep trigger did not reach the stack")
				}
				assertEventPlayerTargetTrigger(t, beforePreparation, replayed, tc.controller, tc.upkeep, want)
				assertEventPlayerTriggerCopy(t, engine, beforePreparation, want, firstTarget)
			}
			if tc.protect {
				chosen.Counters.Add(counter.Hexproof, 1)
			}
			engine.resolveTopOfStack(g, log)
			if _, survives := permanentByObjectID(g, chosen.ObjectID); survives != tc.protect {
				t.Errorf("chosen creature survived = %t, want %t", survives, tc.protect)
			}
			for _, other := range []*game.Permanent{first, hexproof, artifact, bystander} {
				if _, survives := permanentByObjectID(g, other.ObjectID); !survives {
					t.Errorf("unchosen creature %v was destroyed", other.ObjectID)
				}
			}
		})
	}
	t.Run("no_legal_target_does_not_ask", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		addEventPlayerTargetTriggerSource(g, game.Player1)
		addCombatPermanent(g, game.Player2, vanillaCreature("Only upkeep creature", 2, 2, game.Hexproof))
		g.Turn.Phase = game.PhaseBeginning
		g.Turn.Step = game.StepUpkeep
		g.Turn.ActivePlayer = game.Player2
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		log := &TurnLog{}
		if NewEngine(nil).putTriggeredAbilitiesOnStackWithChoices(g, [game.NumPlayers]PlayerAgent{}, log) ||
			g.Stack.Size() != 0 || len(log.Choices) != 0 {
			t.Fatal("trigger with no legal targets was stacked or asked for a target")
		}
	})
}

func addEventPlayerTargetTriggerSource(g *game.Game, controller game.PlayerID) {
	addCombatPermanent(g, controller, &game.CardDef{CardFace: game.CardFace{
		Name:  "Upkeep Target Choice Test Source",
		Types: []types.Card{types.Enchantment},
		TriggeredAbilities: []game.TriggeredAbility{{
			TargetsChosenByEventPlayer: true,
			Trigger: game.TriggerCondition{
				Type: game.TriggerAt,
				Pattern: game.TriggerPattern{
					Event:  game.EventBeginningOfStep,
					Player: game.TriggerPlayerAny,
					Step:   game.StepUpkeep,
				},
			},
			Content: game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes:           []types.Card{types.Creature},
						ExcludedTypes:           []types.Card{types.Artifact},
						ControlledByEventPlayer: true,
					}),
				}},
				Sequence: []game.Instruction{{Primitive: game.Destroy{
					Object: game.TargetPermanentReference(0), PreventRegeneration: true,
				}}},
			}.Ability(),
		}},
	}})
}

func assertEventPlayerTargetTrigger(t *testing.T, g *game.Game, log *TurnLog, controller, chooser game.PlayerID, want game.Target) {
	t.Helper()
	trigger, ok := g.Stack.Peek()
	if !ok || trigger.Controller != controller {
		t.Fatalf("stack top = %+v, want trigger controlled by %v", trigger, controller)
	}
	if !slices.Equal(trigger.Targets, []game.Target{want}) {
		t.Errorf("trigger targets = %+v, want %+v", trigger.Targets, want)
	}
	if len(log.Choices) != 1 {
		t.Fatalf("got %d choice requests, want one target choice", len(log.Choices))
	}
	choice := log.Choices[0]
	if choice.Request.Kind != game.ChoiceTarget || choice.Request.Player != chooser ||
		choice.DecisionMaker != chooser || choice.UsedFallback {
		t.Errorf("choice kind/player/decision maker/fallback = %v/%v/%v/%t, want target choice made by %v",
			choice.Request.Kind, choice.Request.Player, choice.DecisionMaker, choice.UsedFallback, chooser)
	}
	if !slices.ContainsFunc(g.Events, func(event game.Event) bool {
		return event.Kind == game.EventCrimeCommitted && event.StackObjectID == trigger.ID && event.Player == controller
	}) {
		t.Errorf("trigger did not record a crime for its controller %v", controller)
	}
}

func assertEventPlayerTriggerCopy(t *testing.T, engine *Engine, prepared *game.Game, inherited, newTarget game.Target) {
	t.Helper()
	for _, tc := range []struct {
		name     string
		retarget bool
		want     game.Target
	}{
		{name: "copy_keeps_announced_target", want: inherited},
		{name: "copy_controller_chooses_new_target", retarget: true, want: newTarget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := prepared.Clone()
			original, _ := g.Stack.Peek()
			addEffectSpellToStack(g, game.Player3, game.CopyStackObject{
				Object: game.TargetStackObjectReference(0), MayChooseNewTargets: tc.retarget,
			}, []game.Target{game.StackObjectTarget(original.ID)})
			log := &TurnLog{}
			agents := [game.NumPlayers]PlayerAgent{game.Player3: retargetTo(newTarget)}
			engine.resolveTopOfStackWithChoices(g, agents, log)
			copyObj, ok := g.Stack.Peek()
			if !ok || !copyObj.Copy || copyObj.Controller != game.Player3 ||
				!slices.Equal(copyObj.Targets, []game.Target{tc.want}) ||
				!slices.Equal(original.Targets, []game.Target{inherited}) {
				t.Fatalf("copy = %+v, original targets = %+v; want copy target %+v and original unchanged", copyObj, original.Targets, tc.want)
			}
			if tc.retarget != (len(log.Choices) > 0) {
				t.Fatalf("copy recorded %d choices, retargeting enabled = %t", len(log.Choices), tc.retarget)
			}
			for _, choice := range log.Choices {
				if choice.DecisionMaker != game.Player3 || choice.UsedFallback {
					t.Fatalf("copy retargeting was not handled by the copy controller: %+v", choice)
				}
			}
		})
	}
}
