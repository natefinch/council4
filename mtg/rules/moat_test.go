package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: the pinned Oracle corpus (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4) and current Scryfall JSON fetched 2026-12-25 agree on Moat, Oracle ID 42208fea-8c24-451f-861d-6d70c0a7a502, printing e2dffeb3-c858-4b8c-ae1f-109721f7d2da: {2}{W}{W}, Enchantment, “Creatures without flying can't attack.” Card source: https://api.scryfall.com/cards/e2dffeb3-c858-4b8c-ae1f-109721f7d2da. Its exact-printing rulings endpoint https://api.scryfall.com/cards/e2dffeb3-c858-4b8c-ae1f-109721f7d2da/rulings returned an empty list on 2026-12-25.
// The official Wizards rules page https://magic.wizards.com/en/rules was checked 2026-12-25 and linked the effective 2026-11-06 TXT at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt. The verified local copy .cardwork/sources/CR-2026-11-06.txt has SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829. Read 604.1-2, 508.1a/c, and 702.9a-c: the static restriction remains active while the enchantment has the ability on the battlefield, and 508.1c forbids declaring a matching creature without flying as an attacker.
func TestMoatPreventsGroundCreaturesFromAttacking(t *testing.T) {
	t.Run("Moat", func(t *testing.T) {
		playNonFlyingAttackScenario(t, "42208fea-8c24-451f-861d-6d70c0a7a502", "Moat")
	})
}

// Source review: the pinned Oracle corpus (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4) and current Scryfall JSON fetched 2026-12-25 agree on Magus of the Moat, Oracle ID a035f865-b4db-4b9f-bccc-8572acd2033c, printing 20dcdda9-66a2-401f-9e1b-5603f771f56f: {2}{W}{W}, Creature — Human Wizard, 0/3, “Creatures without flying can't attack.” Card source: https://api.scryfall.com/cards/20dcdda9-66a2-401f-9e1b-5603f771f56f. Its exact-printing rulings endpoint https://api.scryfall.com/cards/20dcdda9-66a2-401f-9e1b-5603f771f56f/rulings returned an empty list on 2026-12-25.
// The official Wizards rules page https://magic.wizards.com/en/rules was checked 2026-12-25 and linked the effective 2026-11-06 TXT at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt. The verified local copy .cardwork/sources/CR-2026-11-06.txt has SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829. Read 604.1-2, 508.1a/c, and 702.9a-c: the static restriction remains active while Magus has the ability on the battlefield, and 508.1c forbids declaring a matching creature without flying as an attacker.
func TestMagusOfTheMoatPreventsGroundCreaturesFromAttacking(t *testing.T) {
	t.Run("Magus_of_the_Moat", func(t *testing.T) {
		playNonFlyingAttackScenario(t, "a035f865-b4db-4b9f-bccc-8572acd2033c", "Magus of the Moat")
	})
}

func playNonFlyingAttackScenario(t *testing.T, oracleID, name string) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("exact %s default-registry lookup = %v, %v", name, def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.W, 2)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast for {2}{W}{W}", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting %s = %v, want empty", name, g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if _, ok := findPermanentByCardID(g, cardID); !ok {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}

	groundCreature := addCombatCreaturePermanent(g, game.Player2)
	flyingCreature := addCombatCreaturePermanent(g, game.Player2, game.Flying)
	g.Turn.ActivePlayer = game.Player2
	g.Turn.PriorityPlayer = game.Player2
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}

	groundAttack := mustDeclareAttackersPayload(t, action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: groundCreature.ObjectID,
		Target:   game.AttackTarget{Player: game.Player1},
	}}))
	if engine.applyDeclareAttackers(g, game.Player2, groundAttack) {
		t.Fatalf("%s allowed a creature without flying to attack", name)
	}

	flyingAttack := mustDeclareAttackersPayload(t, action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: flyingCreature.ObjectID,
		Target:   game.AttackTarget{Player: game.Player1},
	}}))
	if !engine.applyDeclareAttackers(g, game.Player2, flyingAttack) {
		t.Fatalf("%s prevented a creature with flying from attacking", name)
	}
}
