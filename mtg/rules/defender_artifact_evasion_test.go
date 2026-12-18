package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Bouncing Beebles; Oracle ID 4fa46972-d953-4328-9c31-96e134234133,
// printing 8656bdd4-0c45-43f9-b2dc-d11a355ff747. Pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 agrees
// with Scryfall https://api.scryfall.com/cards/8656bdd4-0c45-43f9-b2dc-d11a355ff747,
// retrieved 2026-12-18: {2}{U}, Creature — Beeble, 2/2, “This creature can't be
// blocked as long as defending player controls an artifact.” Its rulings API
// https://api.scryfall.com/cards/8656bdd4-0c45-43f9-b2dc-d11a355ff747/rulings
// returned no rulings. Wizards Comprehensive Rules effective 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local text: .cardwork/MagicCompRules-20260925.txt), read 109.2,
// 508.5, 509.1b/h, 604.1-2, 611.3a-b, 702.14a-c: defender is the attacked
// player or battle protector; check restrictions at blocker declaration; this
// static effect continually checks any artifact, unlike matching-land landwalk.

// Source review: Scrapdiver Serpent; Oracle ID 6f45ac24-e153-4ec1-a41f-989f9547d409,
// printing ce3ba315-f4da-4022-9251-961a378b35ce. Pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 agrees
// with Scryfall https://api.scryfall.com/cards/ce3ba315-f4da-4022-9251-961a378b35ce,
// retrieved 2026-12-18: {5}{U}{U}, Creature — Serpent, 5/5, “This creature can't
// be blocked as long as defending player controls an artifact.” Its ruling API
// https://api.scryfall.com/cards/ce3ba315-f4da-4022-9251-961a378b35ce/rulings
// returned the 2011-01-01 ruling: blockability matters as declare blockers begins;
// gaining an artifact after it becomes blocked doesn't make it unblocked. Wizards
// Comprehensive Rules effective 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local text: .cardwork/MagicCompRules-20260925.txt), read 109.2,
// 508.5, 509.1b/h, 604.1-2, 611.3a-b, 702.14a-c: the attacked player or battle
// protector is the defender; restrictions apply at declaration, continuous statics
// reevaluate, already-blocked status persists, and landwalk checks matching lands.

// Source review: Neurok Spy; Oracle ID d78cb7d8-9cfc-4d16-86ea-d49fc5d65db0,
// printing 47b86a02-d40a-4615-8402-bd5700cb5101. Pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 agrees
// with Scryfall https://api.scryfall.com/cards/47b86a02-d40a-4615-8402-bd5700cb5101,
// retrieved 2026-12-18: {2}{U}, Creature — Human Rogue, 2/2, “This creature can't
// be blocked as long as defending player controls an artifact.” Its rulings API
// https://api.scryfall.com/cards/47b86a02-d40a-4615-8402-bd5700cb5101/rulings
// returned no rulings. Wizards Comprehensive Rules effective 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local text: .cardwork/MagicCompRules-20260925.txt), read 109.2,
// 508.5, 509.1b/h, 604.1-2, 611.3a-b, 702.14a-c: determine the defending
// player from the attack, check this creature's blocking restriction at declaration,
// apply its static artifact check continuously, and distinguish it from landwalk.

func TestAuthoredDefenderArtifactEvasion(t *testing.T) {
	t.Run("Bouncing Beebles", func(t *testing.T) {
		authoredDefenderArtifactEvasionScenario(t, "4fa46972-d953-4328-9c31-96e134234133", "Bouncing Beebles", 2, 1)
	})
	t.Run("Scrapdiver Serpent", func(t *testing.T) {
		authoredDefenderArtifactEvasionScenario(t, "6f45ac24-e153-4ec1-a41f-989f9547d409", "Scrapdiver Serpent", 5, 2)
	})
	t.Run("Neurok Spy", func(t *testing.T) {
		authoredDefenderArtifactEvasionScenario(t, "d78cb7d8-9cfc-4d16-86ea-d49fc5d65db0", "Neurok Spy", 2, 1)
	})
}

func authoredDefenderArtifactEvasionScenario(t *testing.T, oracleID, name string, generic, blue int) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("checked %s identity lookup = %v, %v", name, def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	g.Players[game.Player1].ManaPool.Add(mana.U, blue)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast for its printed mana cost", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting %s = %v, want empty", name, g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var attacker *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			attacker = permanent
			break
		}
	}
	if attacker == nil {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}
	attacker.SummoningSick = false

	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:  "Defender's nonland artifact",
		Types: []types.Card{types.Artifact},
	}})
	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: attacker.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
		t.Fatalf("%s could not attack after summoning sickness was cleared", name)
	}
	if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
		t.Fatalf("Engine rejected %s's attack", name)
	}
	g.Turn.Step = game.StepDeclareBlockers
	block := action.DeclareBlockers([]game.BlockDeclaration{{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID}})
	if containsAction(legalDeclareBlockersActions(g, game.Player2), block) {
		t.Fatalf("%s was offered a block while the defending player controlled an artifact", name)
	}
	if engine.applyDeclareBlockers(g, game.Player2, mustDeclareBlockersPayload(t, block)) {
		t.Fatalf("Engine accepted a block of %s while the defending player controlled an artifact", name)
	}
}
