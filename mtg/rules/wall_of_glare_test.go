package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// identifies Wall of Glare (Oracle ID a59897cb-7ead-494a-a1d0-c9baf79bf18b),
// printing revision 5f159193-fcf8-437c-b14a-06718a446a5c
// (https://api.scryfall.com/cards/5f159193-fcf8-437c-b14a-06718a446a5c). The
// pinned text and live Scryfall printing retrieved 2026-12-03 agree: {1}{W},
// Creature — Wall, 0/5, white; “Defender (This creature can't attack.) This
// creature can block any number of creatures.” Rulings:
// https://api.scryfall.com/cards/5f159193-fcf8-437c-b14a-06718a446a5c/rulings
// returned an empty list on 2026-12-03. The corpus manifest pins CR 2026-09-25;
// read its official Wizards DOCX at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx. The
// official rules page currently serves CR 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read
// the same 506.1, 508.1a, 509.1a-c, 509.1g-h, and 702.3a-b passages in both.
// Both editions say Defender is static and prevents attacking; the card removes
// the default one-attacker block limit. Blocking restrictions/requirements
// remain, and each legal assignment makes its attacker blocked.
func TestWallOfGlarePaysManaCannotAttackAndBlocksAnyNumber(t *testing.T) {
	const oracleID = "a59897cb-7ead-494a-a1d0-c9baf79bf18b"

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Wall of Glare" {
		t.Fatalf("checked Wall of Glare identity lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	cardID := addCardToHand(g, game.Player2, def)
	setMainPhasePriority(g, game.Player2)
	g.Players[game.Player2].ManaPool.Add(mana.C, 1)
	g.Players[game.Player2].ManaPool.Add(mana.W, 1)
	if !engine.applyAction(g, game.Player2, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("Wall of Glare could not be cast for {1}{W}")
	}
	if !g.Players[game.Player2].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Wall of Glare = %v, want empty", g.Players[game.Player2].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var wall *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			wall = permanent
			break
		}
	}
	if wall == nil {
		t.Fatal("Wall of Glare did not resolve onto the battlefield")
	}

	// Model the next turn so summoning sickness cannot mask Defender.
	g.Turn.ActivePlayer = game.Player2
	g.Turn.TurnNumber++
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	wall.SummoningSick = false
	wall.SicknessController = opt.Val(game.Player2)
	control := addCombatCreaturePermanent(g, game.Player2)
	control.SummoningSick = false
	control.SicknessController = opt.Val(game.Player2)
	wallAttack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: wall.ObjectID,
		Target:   game.AttackTarget{Player: game.Player1},
	}})
	if containsAction(legalDeclareAttackersActions(g, game.Player2), wallAttack) {
		t.Fatal("Wall of Glare was offered as an attacker despite Defender")
	}
	if engine.applyAction(g, game.Player2, wallAttack) {
		t.Fatal("Wall of Glare attacked despite Defender")
	}
	controlAttack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: control.ObjectID,
		Target:   game.AttackTarget{Player: game.Player1},
	}})
	if !containsAction(legalDeclareAttackersActions(g, game.Player2), controlAttack) {
		t.Fatal("non-Defender control attacker was not offered; attack setup is invalid")
	}
	if !engine.applyAction(g, game.Player2, controlAttack) {
		t.Fatal("Engine rejected the otherwise legal control attack")
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{}
	var blocks []game.BlockDeclaration
	for range 3 {
		attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		g.Combat.Attackers = append(g.Combat.Attackers, attackAt(attacker, game.AttackTarget{Player: game.Player2}))
		blocks = append(blocks, game.BlockDeclaration{Blocker: wall.ObjectID, Blocking: attacker.ObjectID})
	}
	declare := action.DeclareBlockers(blocks)
	if !containsAction(legalDeclareBlockersActions(g, game.Player2), declare) {
		t.Fatal("Wall of Glare was not offered as blocking all three attackers")
	}
	if !engine.applyAction(g, game.Player2, declare) {
		t.Fatal("Wall of Glare could not block all three attackers")
	}
	if len(g.Combat.Blockers) != len(blocks) {
		t.Fatalf("Wall of Glare blocks = %d, want %d", len(g.Combat.Blockers), len(blocks))
	}
	for _, block := range blocks {
		if !g.Combat.BlockedAttackers[block.Blocking] {
			t.Fatalf("attacker %d was not marked blocked", block.Blocking)
		}
	}
}
