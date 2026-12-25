package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Undercover Butler printing d0b24567-8fb7-4ec0-b81b-21a141c3861a,
// Oracle ff135dc7-31c8-41d6-a5d5-626217844d09; Scryfall
// https://api.scryfall.com/cards/d0b24567-8fb7-4ec0-b81b-21a141c3861a/rulings
// returned two WotC rulings dated 2024-02-02 (retrieved 2026-12-25): only a
// directly attacked player is compared, and life totals are not rechecked on
// resolution. Official WotC CR effective 2026-11-06,
// https://magic.wizards.com/en/rules,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 508.1k,m and 508.2a govern attack-time comparison and triggering;
// 611.2a and 613.11 govern the this-turn rule effect.
func TestUndercoverButlerAttackComparisonGrant(t *testing.T) {
	def := lookupAuthoredLifeCard(t, "ff135dc7-31c8-41d6-a5d5-626217844d09", "Undercover Butler")
	scenario := func(lives [game.NumPlayers]int, attackWalker bool) (*game.Game, *Engine, *game.Permanent, *game.Permanent, game.AttackTarget) {
		g := lifeComparisonGame(lives)
		engine := NewEngine(nil)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		butler := castAuthoredLifeCreature(t, g, engine, game.Player1, def)
		// The scenario begins with the Butler already controlled since the turn began.
		butler.SummoningSick = false
		blocker := addCombatPermanent(g, game.Player2, vanillaCreature("Ordinary blocker", 2, 2))
		target := game.AttackTarget{Player: game.Player2}
		if attackWalker {
			walker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
				Name: "Defending planeswalker", Types: []types.Card{types.Planeswalker},
				Loyalty: opt.Val(3),
			}})
			target.PlaneswalkerID = walker.ObjectID
		}
		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		if !(combatEngine{engine}).applyAttackers(g, game.Player1, action.DeclareAttackersAction{
			Attackers: []game.AttackDeclaration{{Attacker: butler.ObjectID, Target: target}},
		}) {
			t.Fatal("could not declare the intended Butler attack")
		}
		return g, engine, butler, blocker, target
	}

	t.Run("tied leading player stays unblockable after totals change", func(t *testing.T) {
		g, engine, butler, blocker, _ := scenario([game.NumPlayers]int{30, 30, 20, 100}, false)
		block := action.DeclareBlockersAction{Blockers: []game.BlockDeclaration{{
			Blocker: blocker.ObjectID, Blocking: butler.ObjectID,
		}}}
		beforeEffect := g.Clone()
		beforeEffect.Turn.Step = game.StepDeclareBlockers
		if !(combatEngine{engine}).blockersLegal(beforeEffect, game.Player2, block) {
			t.Fatal("ordinary blocker could not block the otherwise-legal attack before Butler's ability resolved")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) || len(g.Stack.Objects()) != 1 {
			t.Fatal("attacking a player tied for most life did not trigger exactly once")
		}
		g.Players[game.Player2].Life = 20
		g.Players[game.Player3].Life = 40
		engine.resolveTopOfStack(g, &TurnLog{})
		g.Turn.Step = game.StepDeclareBlockers
		if (combatEngine{engine}).applyBlockers(g, game.Player2, block) {
			t.Fatal("Butler was blockable after its trigger resolved, despite life totals changing")
		}
	})

	t.Run("attacking a player below the life maximum does not trigger", func(t *testing.T) {
		g, engine, _, _, _ := scenario([game.NumPlayers]int{30, 20, 40, 100}, false)
		if engine.putTriggeredAbilitiesOnStack(g) || len(g.Stack.Objects()) != 0 {
			t.Fatal("attacking a player below the life maximum triggered Butler")
		}
	})

	t.Run("attacking a planeswalker does not trigger", func(t *testing.T) {
		g, engine, _, _, _ := scenario([game.NumPlayers]int{30, 30, 20, 100}, true)
		if engine.putTriggeredAbilitiesOnStack(g) || len(g.Stack.Objects()) != 0 {
			t.Fatal("attacking a planeswalker triggered Butler's player comparison")
		}
	})
}
