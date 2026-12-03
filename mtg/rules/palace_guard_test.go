package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review:
// Pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and the live Scryfall printing retrieved 2026-12-03 agree on Palace Guard,
// Oracle ID 5c92f375-ae6a-4be5-a499-ab87d6bdc49b, printing revision
// 51e73c28-bf82-413e-bec2-adbb52fa6993
// (https://api.scryfall.com/cards/51e73c28-bf82-413e-bec2-adbb52fa6993):
// {2}{W}, Creature — Human Soldier, 1/4, “This creature can block any number
// of creatures.”
// Rulings: https://api.scryfall.com/cards/51e73c28-bf82-413e-bec2-adbb52fa6993/rulings
// returned an empty list on 2026-12-03.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 506.1, 509.1a-c, and 509.1g-h: the card removes the blocker’s numerical
// limit, while other blocking restrictions and requirements remain; legal
// assignments make each attacker blocked.
func TestPalaceGuardPaysManaThenBlocksAnyNumber(t *testing.T) {
	const oracleID = "5c92f375-ae6a-4be5-a499-ab87d6bdc49b"

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Palace Guard" {
		t.Fatalf("checked Palace Guard identity lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	guardCard := addCardToHand(g, game.Player2, def)
	setMainPhasePriority(g, game.Player2)
	g.Players[game.Player2].ManaPool.Add(mana.C, 2)
	g.Players[game.Player2].ManaPool.Add(mana.W, 1)

	if !engine.applyAction(g, game.Player2, action.CastSpell(guardCard, nil, 0, nil)) {
		t.Fatal("Palace Guard could not be cast for {2}{W}")
	}
	if !g.Players[game.Player2].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Palace Guard = %v, want empty", g.Players[game.Player2].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var guardID id.ID
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == guardCard {
			guardID = permanent.ObjectID
			break
		}
	}
	if guardID == 0 {
		t.Fatal("Palace Guard did not resolve onto the battlefield")
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.TurnNumber++
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{}
	var blocks []game.BlockDeclaration
	for range 3 {
		attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		})
		blocks = append(blocks, game.BlockDeclaration{Blocker: guardID, Blocking: attacker.ObjectID})
	}

	declare := action.DeclareBlockers(blocks)
	if !containsAction(legalDeclareBlockersActions(g, game.Player2), declare) {
		t.Fatal("Palace Guard was not offered as blocking all three attackers")
	}
	if !engine.applyAction(g, game.Player2, declare) {
		t.Fatal("Palace Guard could not block all three attackers")
	}
	if len(g.Combat.Blockers) != len(blocks) {
		t.Fatalf("Palace Guard blocks = %d, want %d", len(g.Combat.Blockers), len(blocks))
	}
	for _, block := range blocks {
		if !g.Combat.BlockedAttackers[block.Blocking] {
			t.Fatalf("attacker %d was not marked blocked", block.Blocking)
		}
	}
}
