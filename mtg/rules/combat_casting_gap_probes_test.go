//go:build cardworkprobe

package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Tears of Rage Oracle ID 564ffd21-bffb-488d-a496-cca29f344cdc, printing
// revision 070fa2d9-6238-49f6-9d63-75ae88ced8e5: "{2}{R}{R}; Cast this spell
// only during the declare attackers step. Attacking creatures you control get
// +X/+0 until end of turn, where X is the number of attacking creatures.
// Sacrifice those creatures at the beginning of the next end step." Rulings URI
// https://api.scryfall.com/cards/070fa2d9-6238-49f6-9d63-75ae88ced8e5/rulings
// returned an empty list on 2026-12-03. Official Comprehensive Rules effective
// 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 508.1, 611.2a/c/d, 613.4c, 603.7a-c, 513.2, 701.21a, and 400.7. The
// attacker group and its resolution-time count receive the temporary power
// bonus, and the next-end-step ability must retain that same affected object
// group.
func TestTearsOfRageCapturedAttackerGroupProbe(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	first := addCombatPermanent(g, game.Player1, creatureWithPT("First attacker", 2, 2))
	second := addCombatPermanent(g, game.Player1, creatureWithPT("Second attacker", 3, 3))
	g.Combat = &game.CombatState{
		Attackers: []game.AttackDeclaration{
			{Attacker: first.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
			{Attacker: second.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		},
		AttackersDeclared: true,
	}
	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Turn.PriorityPlayer = game.Player1

	attackers := game.BattlefieldGroup(game.Selection{
		Controller:    game.ControllerYou,
		RequiredTypes: []types.Card{types.Creature},
		CombatState:   game.CombatStateAttacking,
	})
	attackingCount := game.DynamicAmount{
		Kind:       game.DynamicAmountCountSelector,
		Group:      game.BattlefieldGroup(game.Selection{CombatState: game.CombatStateAttacking}),
		Multiplier: 1,
	}
	link := game.LinkedKey("tears-of-rage-attackers")
	instructions := []game.Instruction{
		{Primitive: game.ApplyContinuous{
			ContinuousEffects: []game.ContinuousEffect{{
				Layer:             game.LayerPowerToughnessModify,
				Group:             attackers,
				PowerDeltaDynamic: opt.Val(attackingCount),
			}},
			Duration:      game.DurationUntilEndOfTurn,
			PublishLinked: link,
		}},
		{Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
			Text:                "Sacrifice those creatures at the beginning of the next end step.",
			Timing:              game.DelayedAtBeginningOfNextEndStep,
			CapturedObjectGroup: opt.Val(game.LinkedObjectReference(string(link))),
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.Sacrifice{Group: game.CapturedObjectsGroup()},
			}}}.Ability(),
		}}},
	}
	addInstructionSpellToStackForController(g, game.Player1, instructions, nil)
	engine.resolveTopOfStack(g, &TurnLog{})

	if got := effectivePower(g, first); got != 4 {
		t.Fatalf("first attacker power = %d, want 4 from the two-attacker count", got)
	}
	if got := effectivePower(g, second); got != 5 {
		t.Fatalf("second attacker power = %d, want 5 from the two-attacker count", got)
	}
	if len(g.DelayedTriggers) != 1 {
		t.Fatalf("delayed triggers = %d, want one next-end-step trigger", len(g.DelayedTriggers))
	}
	if got := len(g.DelayedTriggers[0].CapturedObjectIDs); got != 2 {
		t.Fatalf("delayed trigger captured %d attackers, want both pumped attackers", got)
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Wake the Dead Oracle ID 69bf79c3-87d1-4244-8d58-989307c91a12, printing
// revision e1780be8-26f6-4f33-9bc6-ecafc3751c8e: "{X}{B}{B}; Cast this spell
// only during combat on an opponent's turn. Return X target creature cards from
// your graveyard to the battlefield. Sacrifice those creatures at the beginning
// of the next end step." Rulings URI
// https://api.scryfall.com/cards/e1780be8-26f6-4f33-9bc6-ecafc3751c8e/rulings
// returned the 2014-11-07 ruling: "The delayed triggered ability that makes you
// sacrifice the creatures will trigger only once. If you don’t sacrifice one or
// more of those creatures at that time (perhaps because another player gained
// control of them), the ability won’t try to make you sacrifice them on future
// turns." Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 107.3a, 601.2b/c/f/h, 608.2f, 603.7a-c, 513.2, and 701.21a. The two
// target cards must enter simultaneously and be captured together by one
// next-end-step sacrifice trigger.
func TestWakeTheDeadSimultaneousPutPublishesReturnedGroup(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	first := addCardToGraveyard(g, game.Player1, creatureWithPT("First returned creature", 2, 2))
	second := addCardToGraveyard(g, game.Player1, creatureWithPT("Second returned creature", 3, 3))
	targets := []game.Target{
		currentCardTarget(t, g, first),
		currentCardTarget(t, g, second),
	}
	link := game.LinkedKey("wake-the-dead-returned")
	sources := []game.BattlefieldSource{
		game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 0}),
		game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 1}),
	}
	addInstructionSpellToStackForController(g, game.Player1, []game.Instruction{
		{Primitive: game.PutOnBattlefield{Sources: sources, PublishLinked: link}},
		{Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
			Text:                "Sacrifice those creatures at the beginning of the next end step.",
			Timing:              game.DelayedAtBeginningOfNextEndStep,
			CapturedObjectGroup: opt.Val(game.LinkedObjectReference(string(link))),
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.Sacrifice{Group: game.CapturedObjectsGroup()},
			}}}.Ability(),
		}}},
	}, targets)

	engine.resolveTopOfStack(g, &TurnLog{})
	if len(g.DelayedTriggers) != 1 || len(g.DelayedTriggers[0].CapturedObjectIDs) != 2 {
		t.Fatalf("runtime group publication captured %+v, want both simultaneously returned creatures", g.DelayedTriggers)
	}
}

func TestWakeTheDeadSimultaneousReturnGroupDeclarationProbe(t *testing.T) {
	link := game.LinkedKey("wake-the-dead-returned")
	sources := []game.BattlefieldSource{
		game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 0}),
		game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 1}),
	}
	operation := game.PutOnBattlefield{Sources: sources, PublishLinked: link}
	targets := []game.TargetSpec{{
		MinTargets: 2,
		MaxTargets: 2,
		Allow:      game.TargetAllowCard,
		TargetZone: zone.Graveyard,
	}}
	if err := game.ValidatePrimitive(operation, targets); err != nil {
		t.Fatalf("Wake the Dead needs one simultaneous returned-card group for its delayed sacrifice, but the declaration is rejected: %v", err)
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Delirium Oracle ID a00e5eb6-b916-4cd6-8ff2-c02f4929abc7, printing revision
// c52981ea-1173-4f4b-a929-705a11c6e381: "{1}{B}{R}; Cast this spell only
// during an opponent's turn. Tap target creature that player controls. That
// creature deals damage equal to its power to the player. Prevent all combat
// damage that would be dealt to and dealt by the creature this turn." Rulings
// URI https://api.scryfall.com/cards/c52981ea-1173-4f4b-a929-705a11c6e381/rulings
// returned the 2004-10-04 ruling: "Tapping the creature is part of the effect
// and not the cost, therefore you can cast this targeting a tapped creature."
// Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 102.1, 601.2c/e, 608.2b/c, 120.2b, and 615.1. On an opponent's turn,
// "that player" is the active player; a multiplayer target must be controlled by
// that player, not merely by any opponent of the caster. Tapping is an effect,
// so this probe intentionally does not exclude an already-tapped creature.
func TestDeliriumActiveTurnTargetProbe(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	otherOpponentCreature := addCombatPermanent(g, game.Player3, creatureWithPT("Other opponent creature", 2, 2))
	spell := addCardToHand(g, game.Player1, deliriumTargetProbeDef())
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Turn.ActivePlayer = game.Player2
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone
	g.Turn.PriorityPlayer = game.Player1

	castOnNonactiveOpponent := action.CastSpell(spell, []game.Target{
		game.PermanentTarget(otherOpponentCreature.ObjectID),
	}, 0, nil)
	if containsAction(engine.legalActions(g, game.Player1), castOnNonactiveOpponent) {
		t.Fatal("Delirium offered Player 3's creature while Player 2 was the active opponent; Oracle only permits a creature controlled by the active player")
	}
}

func deliriumTargetProbeDef() *game.CardDef {
	const text = "Tap target creature that player controls."
	return &game.CardDef{CardFace: game.CardFace{
		Name:     "Delirium",
		ManaCost: opt.Val(cost.Mana{cost.O(1), cost.B, cost.R}),
		Types:    []types.Card{types.Instant},
		Colors:   []color.Color{color.Black, color.Red},
		StaticAbilities: []game.StaticAbility{{
			Text:            "Cast this spell only during an opponent's turn.",
			CastRestriction: opt.Val(game.Condition{OpponentTurn: true}),
		}},
		SpellAbility: opt.Val(game.Mode{
			Text: text,
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Allow:      game.TargetAllowPermanent,
				Selection: opt.Val(game.Selection{
					Controller:    game.ControllerOpponent,
					RequiredTypes: []types.Card{types.Creature},
				}),
			}},
		}.Ability()),
	}}
}
