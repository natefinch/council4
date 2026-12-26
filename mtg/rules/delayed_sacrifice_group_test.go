package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: CR 400.7, 603.7b-c, 608.2b and 611.2c, effective 2026-11-06
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// The fixed group is captured once, not selected again at the end step.
// Scryfall /cards/{printing}/rulings: Tears of Rage 070fa2d9-6238-49f6-9d63-75ae88ced8e5
// has none; Wake the Dead e1780be8-26f6-4f33-9bc6-ecafc3751c8e doesn't retry
// creatures no longer controlled by the player (2014-11-07).
func TestDelayedSacrificeCapturesActualGroup(t *testing.T) {
	const key = "affected"
	for _, name := range []string{"Tears of Rage", "Wake the Dead"} {
		t.Run(name, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			other := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
			obj := &game.StackObject{ID: g.IDGen.Next(), Kind: game.StackSpell, Controller: game.Player1}
			var producer game.Primitive
			var specs []game.TargetSpec
			var cards []id.ID
			if name == "Tears of Rage" {
				g.Combat = &game.CombatState{AttackersDeclared: true}
				for range 2 {
					p := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
					cards = append(cards, p.CardInstanceID)
					g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
						Attacker: p.ObjectID, Target: game.AttackTarget{Player: game.Player2},
					})
				}
				group := game.BattlefieldGroup(game.Selection{CombatState: game.CombatStateAttacking, Controller: game.ControllerYou})
				producer = game.ApplyContinuous{PublishLinked: key, Duration: game.DurationUntilEndOfTurn,
					ContinuousEffects: []game.ContinuousEffect{
						{Group: group, Layer: game.LayerPowerToughnessModify, PowerDelta: 1},
						{Group: group, Layer: game.LayerPowerToughnessModify, PowerDelta: 1},
					}}
			} else {
				var sources []game.BattlefieldSource
				for i := range 2 {
					card := addCardToGraveyard(g, game.Player1, creatureWithPT("Returning", 2, 2))
					cards = append(cards, card)
					obj.Targets = append(obj.Targets, currentCardTarget(t, g, card))
					sources = append(sources, game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: i}))
				}
				specs = []game.TargetSpec{{MinTargets: 2, MaxTargets: 2, Allow: game.TargetAllowCard, TargetZone: zone.Graveyard}}
				producer = game.PutOnBattlefield{Sources: sources, PublishLinked: key}
			}
			sequence := []game.Instruction{
				{Primitive: producer},
				{Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
					Timing:              game.DelayedAtBeginningOfNextEndStep,
					CapturedObjectGroup: opt.Val(game.LinkedObjectReference(key)),
					Content:             game.Mode{Sequence: []game.Instruction{{Primitive: game.Sacrifice{Group: game.CapturedObjectsGroup()}}}}.Ability(),
				}}},
			}
			if err := game.ValidateInstructionSequence(sequence, specs); err != nil {
				t.Fatal(err)
			}
			rememberLinkedObject(g, linkedObjectSourceKey(g, obj, key), permanentObjectBindingRef(other))
			e.resolveInstructionSequence(g, obj, sequence, simPassPolicies(), &TurnLog{})
			first, second := permanentForCard(g, cards[0]), permanentForCard(g, cards[1])
			if len(g.DelayedTriggers) != 1 || first == nil || second == nil ||
				!slices.Equal(g.DelayedTriggers[0].CapturedObjectIDs, []id.ID{first.ObjectID, second.ObjectID}) {
				t.Fatal("expected only the two affected objects, each captured once")
			}
			g.Combat = nil
			addInstructionSpellToStackForController(g, game.Player1, immediateBlinkInstructions(game.PutOnBattlefield{}),
				[]game.Target{game.PermanentTarget(first.ObjectID)})
			e.resolveTopOfStack(g, &TurnLog{})
			if p := permanentForCard(g, cards[0]); p == nil || p.ObjectID == first.ObjectID {
				t.Fatal("first creature did not blink")
			}
			e.runEndingPhase(g, simPassPolicies())
			if permanentForCard(g, cards[0]) == nil || permanentForCard(g, cards[1]) != nil ||
				permanentForCard(g, other.CardInstanceID) == nil {
				t.Fatal("only the second creature should have been sacrificed")
			}
		})
	}
}

func TestDelayedCapturedGroupSacrificesOnlyPublishedPermanents(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:  "Orthion",
		Types: []types.Card{types.Creature},
	}})
	copyA := addCombatCreaturePermanentWithPower(g, game.Player1, 3)
	copyB := addCombatCreaturePermanentWithPower(g, game.Player1, 3)
	unrelated := addCombatCreaturePermanentWithPower(g, game.Player1, 3)
	obj := &game.StackObject{
		ID:           g.IDGen.Next(),
		Kind:         game.StackActivatedAbility,
		Controller:   game.Player1,
		SourceID:     source.ObjectID,
		SourceCardID: source.CardInstanceID,
	}
	const link = "delayed-sacrifice-1"
	key := linkedObjectSourceKey(g, obj, link)
	rememberLinkedObject(g, key, permanentLinkedObjectRef(copyA))
	rememberLinkedObject(g, key, permanentLinkedObjectRef(copyB))
	if !scheduleDelayedTrigger(g, obj, &game.DelayedTriggerDef{
		Timing:              game.DelayedAtBeginningOfNextEndStep,
		CapturedObjectGroup: opt.Val(game.LinkedObjectReference(link)),
		Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.Sacrifice{
			Group: game.CapturedObjectsGroup(),
		}}}}.Ability(),
	}) {
		t.Fatal("scheduleDelayedTrigger failed")
	}

	engine.runEndingPhase(g, [game.NumPlayers]PlayerAgent{})

	for name, permanent := range map[string]*game.Permanent{"copy A": copyA, "copy B": copyB} {
		if _, ok := permanentByObjectID(g, permanent.ObjectID); ok {
			t.Errorf("%s was not sacrificed", name)
		}
	}
	if _, ok := permanentByObjectID(g, unrelated.ObjectID); !ok {
		t.Error("unrelated permanent was sacrificed")
	}
}
