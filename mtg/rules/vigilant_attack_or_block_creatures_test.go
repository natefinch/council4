package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestVigilantAttackOrBlockCreatures(t *testing.T) {
	t.Run("Iron_Golem", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Iron Golem Oracle 43990801-ed4a-49ff-a96e-03faa302214f, printing
		// 5ae24ef5-b12c-48ee-935a-00e048fb8d0f: {4}, Artifact Creature — Golem,
		// 5/3, "Vigilance / This creature attacks or blocks each combat if able."
		// Scryfall card response: https://api.scryfall.com/cards/5ae24ef5-b12c-48ee-935a-00e048fb8d0f.
		// Rulings URI https://api.scryfall.com/cards/5ae24ef5-b12c-48ee-935a-00e048fb8d0f/rulings
		// returned one WotC ruling when retrieved 2026-12-27 (published
		// 2021-07-23): if it can't attack or block, including because it's
		// tapped, it doesn't; its controller isn't forced to pay an associated
		// attack/block cost. Official Comprehensive Rules,
		// effective 2026-11-06, https://magic.wizards.com/en/rules (TXT:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
		// read 601.2a/f-h, 508.1a/d/f, 509.1a/c, and 702.20a-b. These passages
		// govern paying the printed casting cost, eligible attack/block choices,
		// each-combat requirements and their nonmandatory costs, and vigilance
		// keeping an attacker untapped.
		g, engine, golem := castVigilantAttackOrBlockCard(
			t, "43990801-ed4a-49ff-a96e-03faa302214f", "Iron Golem",
			[]mana.Color{mana.C, mana.C, mana.C, mana.C},
		)
		controlledSinceTurnBegan(g, golem)
		life := g.Players[game.Player2].Life
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}

		if engine.applyDeclareAttackers(g, game.Player1, action.DeclareAttackersAction{}) {
			t.Fatal("the Golem's controller could declare no attackers while the Golem could attack")
		}
		after, ok := engine.Simulator().ResolveCombatWithAttackers(
			g,
			game.Player1,
			action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
				Attacker: golem.ObjectID,
				Target:   game.AttackTarget{Player: game.Player2},
			}}},
			simPassPolicies(),
		)
		if !ok {
			t.Fatal("combat with the Iron Golem attacking was rejected")
		}
		if got, want := after.Players[game.Player2].Life, life-5; got != want {
			t.Fatalf("defender life = %d, want %d after the 5/3 Golem attacks", got, want)
		}
		afterGolem, onBattlefield := permanentByObjectID(after, golem.ObjectID)
		if !onBattlefield || afterGolem.Tapped {
			t.Fatalf("attacking Golem = %+v, on battlefield = %v; vigilance should leave it untapped", afterGolem, onBattlefield)
		}
	})

	t.Run("Relentless_Raptor", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Relentless Raptor Oracle 4727db28-98e9-453d-90c3-2d51365d32fc, printing
		// 2d0727ba-4180-4908-93be-a8abf29a8958: {R}{W}, Creature — Dinosaur,
		// 3/3, "Vigilance / This creature attacks or blocks each combat if able."
		// Scryfall card response: https://api.scryfall.com/cards/2d0727ba-4180-4908-93be-a8abf29a8958.
		// Rulings URI https://api.scryfall.com/cards/2d0727ba-4180-4908-93be-a8abf29a8958/rulings
		// returned one WotC ruling when retrieved 2026-12-27 (published
		// 2018-01-19): if the defending player gains control of it after it
		// attacks, it must also block if able. Official Comprehensive Rules,
		// effective 2026-11-06,
		// https://magic.wizards.com/en/rules (TXT:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
		// read 601.2a/f-h, 508.1a/d/f, 509.1a/c, and 702.20a-b. These passages
		// govern payment of its printed casting cost, attack/block eligibility,
		// each-combat requirements and their nonmandatory costs, and vigilance.
		g, engine, raptor := castVigilantAttackOrBlockCard(
			t, "4727db28-98e9-453d-90c3-2d51365d32fc", "Relentless Raptor",
			[]mana.Color{mana.R, mana.W},
		)
		controlledSinceTurnBegan(g, raptor)
		opponentLife := g.Players[game.Player2].Life
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		if engine.applyDeclareAttackers(g, game.Player1, action.DeclareAttackersAction{}) {
			t.Fatal("the Raptor's controller could declare no attackers while the Raptor could attack")
		}
		afterAttack, ok := engine.Simulator().ResolveCombatWithAttackers(
			g,
			game.Player1,
			action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
				Attacker: raptor.ObjectID,
				Target:   game.AttackTarget{Player: game.Player2},
			}}},
			simPassPolicies(),
		)
		if !ok {
			t.Fatal("combat with the Relentless Raptor attacking was rejected")
		}
		if got, want := afterAttack.Players[game.Player2].Life, opponentLife-3; got != want {
			t.Fatalf("opponent life = %d, want %d after the Raptor attacks", got, want)
		}
		afterRaptor, onBattlefield := permanentByObjectID(afterAttack, raptor.ObjectID)
		if !onBattlefield || afterRaptor.Tapped {
			t.Fatalf("attacking Raptor = %+v, on battlefield = %v; vigilance should leave it untapped", afterRaptor, onBattlefield)
		}

		attacker := addCombatCreaturePermanentWithPower(afterAttack, game.Player2, 2)
		controlledSinceTurnBegan(afterAttack, attacker)
		defenderLife := afterAttack.Players[game.Player1].Life
		afterAttack.Turn.ActivePlayer, afterAttack.Turn.PriorityPlayer = game.Player2, game.Player2
		afterAttack.Turn.Phase, afterAttack.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		afterAttack.Combat = &game.CombatState{}
		policies := simPassPolicies()
		// The defender tries no blocks; the Engine must enforce the Raptor's
		// own static blocker requirement and continue with it blocking.
		policies[game.Player1] = &bandBlockingAgent{}

		after, ok := engine.Simulator().ResolveCombatWithAttackers(
			afterAttack,
			game.Player2,
			action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
				Attacker: attacker.ObjectID,
				Target:   game.AttackTarget{Player: game.Player1},
			}}},
			policies,
		)
		if !ok {
			t.Fatal("combat with the opposing creature attacking was rejected")
		}
		if after.Execution.InvalidActions == 0 {
			t.Fatal("the defender's no-block declaration was accepted despite the Raptor's requirement")
		}
		if _, declared := blockEvents(after.Events, game.EventBlockerDeclared)[[2]id.ID{raptor.ObjectID, attacker.ObjectID}]; !declared {
			t.Fatalf("the Raptor did not block the attacker; events = %+v", after.Events)
		}
		if after.Players[game.Player1].Life != defenderLife {
			t.Fatalf("defender life = %d, want %d after the Raptor blocks", after.Players[game.Player1].Life, defenderLife)
		}
		if _, attackerAlive := permanentByObjectID(after, attacker.ObjectID); attackerAlive {
			t.Fatal("the Raptor's 3/3 did not destroy the blocked 2/2 attacker")
		}
	})
}

func castVigilantAttackOrBlockCard(
	t *testing.T,
	oracleID, name string,
	payment []mana.Color,
) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()

	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact card lookup returned %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	for _, color := range payment {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s was not castable for its printed mana cost", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("casting %s did not spend the full mana cost", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}
	return g, engine, permanent
}
