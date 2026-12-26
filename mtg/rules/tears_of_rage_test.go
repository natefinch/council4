package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Tears of Rage Oracle ID 564ffd21-bffb-488d-a496-cca29f344cdc, printing
// revision 070fa2d9-6238-49f6-9d63-75ae88ced8e5. Its Oracle text is "{2}{R}{R};
// Cast this spell only during the declare attackers step. Attacking creatures
// you control get +X/+0 until end of turn, where X is the number of attacking
// creatures. Sacrifice those creatures at the beginning of the next end step."
// Scryfall rulings URI
// https://api.scryfall.com/cards/070fa2d9-6238-49f6-9d63-75ae88ced8e5/rulings
// returned an empty list on 2026-12-25. Official Wizards Comprehensive Rules
// effective November 6, 2026, linked from https://magic.wizards.com/en/rules
// and read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// CR 107.3c, 508.1a/k and 508.2, 513.1-2, 514.2, 601.3, 603.7a-d, 608.2h,
// 611.2a/c-d, 400.7, and 701.21a. The resolution-time attacker count and
// affected group are fixed; the +X/+0 ends during cleanup, and the one-shot
// next-end-step trigger sacrifices only those exact permanents still there.
func TestTearsOfRageAttackingGroupAndNextEndStepSacrifice(t *testing.T) {
	t.Run("Tears of Rage", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("564ffd21-bffb-488d-a496-cca29f344cdc")
		if err != nil || def.Name != "Tears of Rage" {
			t.Fatalf("lookup registered Tears of Rage: def=%v err=%v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		first := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		second := addCombatCreaturePermanentWithPower(g, game.Player1, 3)
		untouched := addCombatCreaturePermanentWithPower(g, game.Player1, 5)
		g.Combat = &game.CombatState{
			AttackersDeclared: true,
			Attackers: []game.AttackDeclaration{
				{Attacker: first.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
				{Attacker: second.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
			},
		}
		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Turn.PriorityPlayer = game.Player1
		spell := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 2)
		cast := action.CastSpell(spell, nil, 0, nil)

		outsideAttackers := g.Clone()
		outsideAttackers.Turn.Step = game.StepDeclareBlockers
		if containsAction(engine.legalActions(outsideAttackers, game.Player1), cast) {
			t.Fatal("Tears of Rage was offered outside the declare attackers step")
		}
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Tears of Rage was not offered during the declare attackers step")
		}
		if !engine.applyAction(g, game.Player1, cast) || !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("could not cast Tears of Rage by paying {2}{R}{R}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if effectivePower(g, first) != 4 || effectivePower(g, second) != 5 ||
			effectivePower(g, untouched) != 5 {
			t.Fatal("Tears of Rage did not give the two attackers +2/+0 only")
		}

		g.Combat = nil
		g.Turn.Phase = game.PhaseEnding
		g.Turn.Step = game.StepEnd
		engine.runEndingPhase(g, allPassAgents())
		if permanentByCardID(g, first.CardInstanceID) != nil ||
			permanentByCardID(g, second.CardInstanceID) != nil ||
			permanentByCardID(g, untouched.CardInstanceID) == nil {
			t.Fatal("the next end step did not sacrifice only the pumped attackers")
		}
	})
}
