package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Bouncing Beebles (8656bdd4-0c45-43f9-b2dc-d11a355ff747),
// Scrapdiver Serpent (ce3ba315-f4da-4022-9251-961a378b35ce), and Neurok Spy
// (47b86a02-d40a-4615-8402-bd5700cb5101) share this static restriction.
// https://api.scryfall.com/cards/<printing-id> and /rulings, checked 2026-12-18:
// only Scrapdiver Serpent has a ruling, confirming that gaining an artifact
// after blockers are declared doesn't undo the block. The 2026-11-06 CR
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// 109.2, 508.5, 509.1b/h, 604.1-2, 611.3, and 702.14c, distinguishes this
// declaration-time restriction from landwalk.
func addDefenderArtifactEvasionAttacker(g *game.Game) *game.Permanent {
	return addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Evasive attacker",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
		StaticAbilities: []game.StaticAbility{{
			RuleEffects: []game.RuleEffect{{
				Kind:           game.RuleEffectCantBeBlockedWhileDefenderControlsArtifact,
				AffectedSource: true,
			}},
		}},
	}})
}

func TestDefenderArtifactEvasionChecksCurrentArtifactControl(t *testing.T) {
	const defender = game.Player2
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	attacker := addDefenderArtifactEvasionAttacker(g)
	vanilla := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	blocker := addCombatCreaturePermanentWithPower(g, defender, 4)
	battle := addCombatPermanent(g, game.Player3, &game.CardDef{CardFace: game.CardFace{
		Name: "Siege", Types: []types.Card{types.Battle}, Subtypes: []types.Sub{types.Siege},
	}})
	battle.BattleProtector = opt.Val(defender)
	addCombatPermanent(g, game.Player3, &game.CardDef{CardFace: game.CardFace{
		Name: "Battle controller's artifact", Types: []types.Card{types.Artifact},
	}})
	artifact := addCombatPermanent(g, defender, &game.CardDef{CardFace: game.CardFace{
		Name: "Protector's nonland artifact", Types: []types.Card{types.Artifact},
	}})
	artifact.Tapped = true
	artifact.PhasedOut = true
	land := addLandPermanent(g, game.Player1, "Attacking player's land")

	target := game.AttackTarget{Player: defender, BattleID: battle.ObjectID}
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: attacker.ObjectID, Target: target},
		{Attacker: vanilla.ObjectID, Target: target},
	}}

	check := func(stage string, target *game.Permanent, want bool) {
		t.Helper()
		block := action.DeclareBlockers([]game.BlockDeclaration{{Blocker: blocker.ObjectID, Blocking: target.ObjectID}})
		if got := containsAction(legalDeclareBlockersActions(g, defender), block); got != want {
			t.Errorf("%s: block offered = %t, want %t", stage, got, want)
		}
		submitted := mustDeclareBlockersPayload(t, block)
		if got := (combatEngine{}).blockersLegal(g, defender, submitted); got != want {
			t.Errorf("%s: submitted block legal = %t, want %t", stage, got, want)
		}
	}

	check("only the battle controller has an active artifact", attacker, true)
	artifact.PhasedOut = false
	check("the protector controls a tapped nonland artifact", attacker, false)
	check("the restriction does not apply to another attacker", vanilla, true)

	artifact.PhasedOut = true
	g.ContinuousEffects = append(g.ContinuousEffects, game.ContinuousEffect{
		ID:               g.IDGen.Next(),
		AffectedObjectID: land.ObjectID,
		Layer:            game.LayerControl,
		NewController:    opt.Val(defender),
	})
	check("the protector controls a nonartifact land", attacker, true)
	g.ContinuousEffects = append(g.ContinuousEffects, game.ContinuousEffect{
		ID:               g.IDGen.Next(),
		AffectedObjectID: land.ObjectID,
		Layer:            game.LayerType,
		AddTypes:         []types.Card{types.Artifact},
	})
	check("the land is now an artifact under the protector's control", attacker, false)
}

func TestDefenderArtifactEvasionDoesNotUndoDeclaredBlock(t *testing.T) {
	const defender = game.Player2
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	attacker := addDefenderArtifactEvasionAttacker(g)
	blocker := addCombatCreaturePermanentWithPower(g, defender, 4)
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: defender}},
	}}
	block := action.DeclareBlockers([]game.BlockDeclaration{{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID}})
	engine := NewEngine(nil)
	if !engine.applyDeclareBlockers(g, defender, mustDeclareBlockersPayload(t, block)) {
		t.Fatal("defender without an artifact could not declare a block")
	}
	addCombatPermanent(g, defender, &game.CardDef{CardFace: game.CardFace{
		Name: "Late artifact", Types: []types.Card{types.Artifact},
	}})
	life := g.Players[defender].Life

	g.Turn.Step = game.StepCombatDamage
	engine.resolveCombatDamage(g, &TurnLog{})

	if g.Players[defender].Life != life || blocker.MarkedDamage != 2 {
		t.Fatalf("declared block did not persist after the artifact arrived: defender life = %d, want %d; blocker damage = %d, want 2",
			g.Players[defender].Life, life, blocker.MarkedDamage)
	}
}
