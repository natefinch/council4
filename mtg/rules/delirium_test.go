package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Delirium Oracle ID a00e5eb6-b916-4cd6-8ff2-c02f4929abc7, printing revision
// c52981ea-1173-4f4b-a929-705a11c6e381, Oracle: "{1}{B}{R}; Cast this spell only
// during an opponent's turn. Tap target creature that player controls. That
// creature deals damage equal to its power to the player. Prevent all combat
// damage that would be dealt to and dealt by the creature this turn." Scryfall's
// card and rulings endpoints for this printing were retrieved 2026-12-26:
// https://api.scryfall.com/cards/c52981ea-1173-4f4b-a929-705a11c6e381 and
// https://api.scryfall.com/cards/c52981ea-1173-4f4b-a929-705a11c6e381/rulings.
// The rulings response contained the 2004-10-04 Wizards ruling: "Tapping the
// creature is part of the effect and not the cost, therefore you can cast this
// targeting a tapped creature." The official Comprehensive Rules, effective
// November 6, 2026,
// linked from https://magic.wizards.com/en/rules at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// sections 102.1, 601.2c/e, 608.2b/c/h, 120.2b, 120.4b, and 615.1/1a/4/6:
// the active player is whose turn it is; target legality is checked at casting
// and resolution; the effect follows its instructions in order, the creature
// is the source of power-based damage, and prevention applies to combat damage
// before it is dealt.
func TestDeliriumScenario(t *testing.T) {
	t.Run("Delirium", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("a00e5eb6-b916-4cd6-8ff2-c02f4929abc7")
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Delirium" {
			t.Fatalf("Oracle ID lookup returned %q, want Delirium", def.Name)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

		target := addCombatCreaturePermanentWithPower(g, game.Player2, 4)
		target.Tapped = true // It is already attacking; the ruling permits this target.
		unblockedAttacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		unblockedAttacker.Tapped = true
		blocker := addCombatCreaturePermanentWithPower(g, game.Player1, 3)
		otherOpponentCreature := addCombatCreaturePermanentWithPower(g, game.Player3, 2)
		g.Combat = blockedCombat(target, blocker)
		g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
			Attacker: unblockedAttacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player1},
		})
		g.Turn.ActivePlayer = game.Player2
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		g.Turn.PriorityPlayer = game.Player1

		firstSpell := addCardToHand(g, game.Player1, def)
		fuseAddMana(g, game.Player1, mana.C, mana.B, mana.R)
		firstCast := action.CastSpell(firstSpell, []game.Target{
			game.PermanentTarget(target.ObjectID),
		}, 0, nil)
		legal := engine.legalActions(g, game.Player1)
		if !containsAction(legal, firstCast) {
			t.Fatal("Delirium was not offered for {1}{B}{R} targeting the active player's tapped attacking creature")
		}
		wrongOpponentCast := action.CastSpell(firstSpell, []game.Target{
			game.PermanentTarget(otherOpponentCreature.ObjectID),
		}, 0, nil)
		if containsAction(legal, wrongOpponentCast) || engine.applyAction(g, game.Player1, wrongOpponentCast) {
			t.Fatal("Delirium allowed a creature controlled by a nonactive opponent")
		}
		activeLife := g.Players[game.Player2].Life
		if !engine.applyAction(g, game.Player1, firstCast) {
			t.Fatal("Delirium announcement failed")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Delirium did not pay {1}{B}{R}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !target.Tapped || g.Players[game.Player2].Life != activeLife-4 {
			t.Fatalf("target tapped=%v, active player life=%d; want tapped and %d after its 4-power damage",
				target.Tapped, g.Players[game.Player2].Life, activeLife-4)
		}
		if !g.Players[game.Player1].Graveyard.Contains(firstSpell) {
			t.Fatal("resolved Delirium did not go to its owner's graveyard")
		}

		g.Turn.Step = game.StepCombatDamage
		defendingLife := g.Players[game.Player1].Life
		engine.resolveCombatDamage(g, &TurnLog{})
		if target.MarkedDamage != 0 || blocker.MarkedDamage != 0 {
			t.Fatalf("combat damage to/by Delirium's target was %d/%d, want both prevented",
				target.MarkedDamage, blocker.MarkedDamage)
		}
		if got := defendingLife - g.Players[game.Player1].Life; got != 2 {
			t.Fatalf("unrelated attacker dealt %d combat damage, want 2", got)
		}

		// A fresh opponent-turn window proves that tapping is an effect on an
		// untapped target, not an announcement cost or legality requirement.
		tapTestGame := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(tapTestGame, game.Player1)
		tapTestGame.Turn.ActivePlayer = game.Player2
		untappedTarget := addCombatCreaturePermanentWithPower(tapTestGame, game.Player2, 2)
		tapTestSpell := addCardToHand(tapTestGame, game.Player1, def)
		fuseAddMana(tapTestGame, game.Player1, mana.C, mana.B, mana.R)
		tapTestEngine := NewEngineWithPrograms(nil, registry.Programs())
		tapTestCast := action.CastSpell(tapTestSpell, []game.Target{
			game.PermanentTarget(untappedTarget.ObjectID),
		}, 0, nil)
		if !containsAction(tapTestEngine.legalActions(tapTestGame, game.Player1), tapTestCast) ||
			!tapTestEngine.applyAction(tapTestGame, game.Player1, tapTestCast) {
			t.Fatal("Delirium could not be cast for {1}{B}{R} targeting the active player's untapped creature")
		}
		untappedPlayerLife := tapTestGame.Players[game.Player2].Life
		tapTestEngine.resolveTopOfStack(tapTestGame, &TurnLog{})
		if !untappedTarget.Tapped || tapTestGame.Players[game.Player2].Life != untappedPlayerLife-2 ||
			tapTestGame.Players[game.Player1].ManaPool.Total() != 0 ||
			!tapTestGame.Players[game.Player1].Graveyard.Contains(tapTestSpell) {
			t.Fatal("Delirium failed to pay, resolve its power damage, and tap the untapped target")
		}
	})
}
