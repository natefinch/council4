package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
)

func dethroneCreature(name string) *game.CardDef {
	def := vanillaCreature(name, 2, 2)
	def.TriggeredAbilities = []game.TriggeredAbility{game.DethroneTriggeredBody}
	return def
}

// TestDethroneTriggerMatchesOnlyMostLifePlayer covers the Dethrone keyword
// (CR 702.105a): the attacks trigger fires only when the attacked player has the
// most life or is tied for most among non-eliminated players.
func TestDethroneTriggerMatchesOnlyMostLifePlayer(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	attacker := addCombatPermanent(g, game.Player1, dethroneCreature("Treasonous Ogre"))
	pattern := &game.DethroneTriggeredBody.Trigger.Pattern

	attacks := func(target game.PlayerID) game.Event {
		return game.Event{
			Kind:         game.EventAttackerDeclared,
			Controller:   game.Player1,
			PermanentID:  attacker.ObjectID,
			AttackTarget: game.AttackTarget{Player: target},
		}
	}

	// All players start at 40 life, so any attacked player is tied for most.
	if !triggerMatchesEvent(g, attacker, pattern, attacks(game.Player2)) {
		t.Fatal("dethrone did not trigger against a player tied for most life")
	}

	// Raise a third player above the rest: attacking a lower-life player no
	// longer qualifies, while attacking the highest-life player does.
	g.Players[game.Player3].Life = 50
	if triggerMatchesEvent(g, attacker, pattern, attacks(game.Player2)) {
		t.Fatal("dethrone wrongly triggered against a player without the most life")
	}
	if !triggerMatchesEvent(g, attacker, pattern, attacks(game.Player3)) {
		t.Fatal("dethrone did not trigger against the player with the most life")
	}
}

// TestDethronePutsCounterOnAttacker plays the registered Treasonous Ogre
// through the shared trigger declaration and confirms the counter stays on
// the attacker even if the attacked player falls behind before resolution.
func TestDethronePutsCounterOnAttacker(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	matches := cards.NewDefaultRegistry().LookupAll("Treasonous Ogre")
	if len(matches) == 0 {
		t.Fatal("Treasonous Ogre is not registered")
	}
	g.Players[game.Player4].Life = 90
	eliminatePlayer(g, game.Player4)
	attacker := addCombatPermanent(g, game.Player1, matches[0])
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	e := NewEngine(nil)
	if !(combatEngine{e}).applyAttackers(g, game.Player1, action.DeclareAttackersAction{
		Attackers: []game.AttackDeclaration{{Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}}},
	}) || !e.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("attacking a tied living leader did not trigger dethrone")
	}
	loseLife(g, game.Player2, 1)
	e.resolveTopOfStack(g, &TurnLog{})
	if got := attacker.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("attacker has %d +1/+1 counters, want 1", got)
	}
}
