package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Ironclaw Buzzardiers Oracle ID 9d546a53-5beb-40f5-b358-377810c8a75d, printing
// b07e37ea-aa8d-4443-9af6-4351994bc00c, {2}{R}, Creature — Orc Scout 2/2; exact
// text: "This creature can't block creatures with power 2 or greater. {R}: This
// creature gains flying until end of turn." Scryfall rulings URI
// https://api.scryfall.com/cards/b07e37ea-aa8d-4443-9af6-4351994bc00c/rulings,
// retrieved 2026-12-18: one WotC ruling dated 2006-09-25 says the restriction is
// checked only as blockers are declared; increasing the blocked creature's power
// afterward doesn't undo a legal block. Raw response: .cardwork/source-review/ironclaw-buzzardiers-rulings.json.
// Read the official Wizards CR 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy .cardwork/MagicCompRules-20261106.pdf, SHA-256
// 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b): 208.1
// and 613.1g govern current power; 509.1a-b govern declaring blockers and
// checking restrictions; 601.2a-i and 602.2a-b govern casting and activation
// costs; 613.1f and 702.9a govern granted flying; 611.2a and 514.2 require its
// stated duration to end at cleanup.
func TestIronclawBuzzardiersPowerThresholdAndFlying(t *testing.T) {
	runIronclawPowerThresholdScenario(t, ironclawPowerThresholdScenario{
		oracleID:    "9d546a53-5beb-40f5-b358-377810c8a75d",
		name:        "Ironclaw Buzzardiers",
		genericCost: 2,
		power:       2,
		grantFlying: true,
	})
}

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Ironclaw Orcs Oracle ID c645a616-0d7d-416c-b5f3-057b3a1666a0, printing
// abee9c59-48c2-4c2c-a3d6-ccb0d4652831, {1}{R}, Creature — Orc 2/2; exact text:
// "This creature can't block creatures with power 2 or greater." Scryfall
// rulings URI https://api.scryfall.com/cards/abee9c59-48c2-4c2c-a3d6-ccb0d4652831/rulings,
// retrieved 2026-12-18: empty rulings list (raw response:
// .cardwork/source-review/ironclaw-orcs-rulings.json). Read the official Wizards
// CR 2026-11-06 at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy .cardwork/MagicCompRules-20261106.pdf, SHA-256
// 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b): 208.1
// and 613.1g govern current power; 509.1a-b require checking the restriction
// when blockers are declared; 601.2a-i govern casting and its printed cost.
func TestIronclawOrcsPowerThreshold(t *testing.T) {
	runIronclawPowerThresholdScenario(t, ironclawPowerThresholdScenario{
		oracleID:    "c645a616-0d7d-416c-b5f3-057b3a1666a0",
		name:        "Ironclaw Orcs",
		genericCost: 1,
		power:       2,
	})
}

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Brassclaw Orcs Oracle ID c8ce324f-aa58-48f9-9f56-435e49dfff0a, printing
// cd10b1f1-9851-456a-859a-e65293323cf6, {2}{R}, Creature — Orc 3/2; exact text:
// "This creature can't block creatures with power 2 or greater." Scryfall
// rulings URI https://api.scryfall.com/cards/cd10b1f1-9851-456a-859a-e65293323cf6/rulings,
// retrieved 2026-12-18: empty rulings list (raw response:
// .cardwork/source-review/brassclaw-orcs-rulings.json). Read the official Wizards
// CR 2026-11-06 at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy .cardwork/MagicCompRules-20261106.pdf, SHA-256
// 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b): 208.1
// and 613.1g govern current power; 509.1a-b require checking the restriction
// when blockers are declared; 601.2a-i govern casting and its printed cost.
func TestBrassclawOrcsPowerThreshold(t *testing.T) {
	runIronclawPowerThresholdScenario(t, ironclawPowerThresholdScenario{
		oracleID:    "c8ce324f-aa58-48f9-9f56-435e49dfff0a",
		name:        "Brassclaw Orcs",
		genericCost: 2,
		power:       3,
	})
}

type ironclawPowerThresholdScenario struct {
	oracleID    string
	name        string
	genericCost int
	power       int
	grantFlying bool
}

func runIronclawPowerThresholdScenario(t *testing.T, scenario ironclawPowerThresholdScenario) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(scenario.oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", scenario.name, err)
	}
	if def.Name != scenario.name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", scenario.oracleID, def.Name, scenario.name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, scenario.genericCost)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	cardID := addCardToHand(g, game.Player1, def)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast for its printed mana cost", scenario.name)
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("%s did not charge its controller the printed mana cost", scenario.name)
	}
	engine.resolveTopOfStack(g, nil)
	var source *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			source = permanent
			break
		}
	}
	if source == nil {
		t.Fatalf("%s did not resolve onto the battlefield", scenario.name)
	}
	if got := effectivePower(g, source); got != scenario.power {
		t.Fatalf("%s power = %d, want %d", scenario.name, got, scenario.power)
	}

	belowThreshold := addCombatCreaturePermanentWithPower(g, game.Player2, 1)
	atThreshold := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	belowThreshold.Tapped = true
	atThreshold.Tapped = true
	g.Turn.ActivePlayer = game.Player2
	g.Turn.PriorityPlayer = game.Player1
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: belowThreshold.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
		{Attacker: atThreshold.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
	}}
	blockBelowThreshold := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: source.ObjectID, Blocking: belowThreshold.ObjectID,
	}})
	blockAtThreshold := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: source.ObjectID, Blocking: atThreshold.ObjectID,
	}})
	legal := legalDeclareBlockersActions(g, game.Player1)
	if !containsAction(legal, blockBelowThreshold) {
		t.Fatalf("%s could not block a 1-power creature below the threshold", scenario.name)
	}
	if containsAction(legal, blockAtThreshold) {
		t.Fatalf("%s could block a creature with power equal to the threshold", scenario.name)
	}
	legalBlockGame := g.Clone()
	if !engine.applyDeclareBlockers(legalBlockGame, game.Player1, mustDeclareBlockersPayload(t, blockBelowThreshold)) {
		t.Fatalf("%s's legal block of a 1-power creature was rejected", scenario.name)
	}
	if engine.applyDeclareBlockers(g, game.Player1, mustDeclareBlockersPayload(t, blockAtThreshold)) {
		t.Fatalf("%s's illegal block of a 2-power creature was accepted", scenario.name)
	}

	if !scenario.grantFlying {
		return
	}

	flyingAttacker := addCombatCreaturePermanentWithPower(g, game.Player2, 1, game.Flying)
	flyingAttacker.Tapped = true
	g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
		Attacker: flyingAttacker.ObjectID,
		Target:   game.AttackTarget{Player: game.Player1},
	})
	blockFlying := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: source.ObjectID, Blocking: flyingAttacker.ObjectID,
	}})
	g.Turn.PriorityPlayer = game.Player1
	if containsAction(legalDeclareBlockersActions(g, game.Player1), blockFlying) {
		t.Fatal("Ironclaw Buzzardiers blocked a flyer before gaining flying")
	}
	activateFlying := action.ActivateAbility(source.ObjectID, 0, nil, 0)
	if containsAction(engine.legalActions(g, game.Player1), activateFlying) {
		t.Fatal("Ironclaw Buzzardiers activated its {R} ability without mana")
	}
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	if !containsAction(engine.legalActions(g, game.Player1), activateFlying) {
		t.Fatal("Ironclaw Buzzardiers did not offer its {R} activated ability")
	}
	if !engine.applyAction(g, game.Player1, activateFlying) {
		t.Fatal("Ironclaw Buzzardiers could not pay {R} to activate its flying ability")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Ironclaw Buzzardiers did not spend the activation's {R}")
	}
	engine.resolveTopOfStack(g, nil)
	if !hasKeyword(g, source, game.Flying) {
		t.Fatal("Ironclaw Buzzardiers did not gain flying after the ability resolved")
	}
	g.Turn.PriorityPlayer = game.Player1
	if !containsAction(legalDeclareBlockersActions(g, game.Player1), blockFlying) {
		t.Fatal("Ironclaw Buzzardiers could not block a 1-power flyer after gaining flying")
	}
	flyingBlockGame := g.Clone()
	if !engine.applyDeclareBlockers(flyingBlockGame, game.Player1, mustDeclareBlockersPayload(t, blockFlying)) {
		t.Fatal("Ironclaw Buzzardiers' legal block of a flyer was rejected after gaining flying")
	}

	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if hasKeyword(g, source, game.Flying) {
		t.Fatal("Ironclaw Buzzardiers retained flying after cleanup")
	}
}
