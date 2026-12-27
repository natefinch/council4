package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestDeclareAttackersCastRestriction(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	card := &game.CardDef{CardFace: game.CardFace{
		Types: []types.Card{types.Instant},
		StaticAbilities: []game.StaticAbility{{
			CastRestriction: opt.Val(game.Condition{ControllerAttackedThisStep: true}),
		}},
	}}
	g.Turn.ActivePlayer = game.Player1
	attackPosition.set(g)
	g.Combat = &game.CombatState{}
	if canCastAtCurrentTiming(g, game.Player2, card) {
		t.Fatal("spell was cast before its controller was attacked")
	}
	g.Combat.DeclaredPlayerAttacks[game.Player1][game.Player2] = true
	if !canCastAtCurrentTiming(g, game.Player2, card) {
		t.Fatal("spell was not cast after its controller was attacked")
	}
	g.Turn.Step = game.StepDeclareBlockers
	if canCastAtCurrentTiming(g, game.Player2, card) {
		t.Fatal("spell was cast outside the declare attackers step")
	}
	clone := g.Clone()
	g.Combat.DeclaredPlayerAttacks[game.Player1][game.Player2] = false
	if !clone.Combat.DeclaredPlayerAttacks[game.Player1][game.Player2] {
		t.Fatal("combat attack history was not cloned independently")
	}
}

func TestRegisteredAttackedThisStepCastRestrictions(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	for _, name := range []string{
		"Champion's Victory", "Defiant Stand", "Eightfold Maze", "Just Fate",
		"Rally the Troops", "Remove", "Scorching Winds", "Treetop Defense", "Warrior's Stand",
	} {
		t.Run(name, func(t *testing.T) {
			def := registry.Lookup(name)
			if def == nil {
				t.Fatal("registered card not found")
			}
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			g.Turn.ActivePlayer = game.Player2
			attackPosition.set(g)
			g.Combat = &game.CombatState{}
			g.Combat.DeclaredPlayerAttacks[game.Player2][game.Player3] = true
			if canCastAtCurrentTiming(g, game.Player1, def) {
				t.Fatal("attacking another player satisfied this caster's restriction")
			}
			g.Combat.DeclaredPlayerAttacks[game.Player2][game.Player1] = true
			if !canCastAtCurrentTiming(g, game.Player1, def) {
				t.Fatal("the attacked caster was rejected during declare attackers")
			}
			blockPosition.set(g)
			if canCastAtCurrentTiming(g, game.Player1, def) {
				t.Fatal("a later step incorrectly satisfied the restriction")
			}
		})
	}
}
