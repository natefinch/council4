package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Spin Engine, Oracle ID 88e98269-fe0e-42f8-830d-776aa06a58dc,
// printing fc820134-ae9a-4c99-a869-cee7f1f6d79b, "{R}: Target creature can't
// block this creature this turn." Pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Scryfall rulings URI https://api.scryfall.com/cards/fc820134-ae9a-4c99-a869-cee7f1f6d79b/rulings
// returned an empty list on 2026-12-03 (raw response:
// .cardwork/source-review/targeted-cant-block/spin-engine-rulings.json).
// The official Wizards Comprehensive Rules effective 2026-09-25 (the pinned
// edition; SHA256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// were read from .cardwork/source-review/targeted-cant-block/MagicCompRules_20260925.txt
// and https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt.
// CR 115.1c and 602.2a-b require choosing the target while activating; 601.2f-h
// require paying {R}; 608.2b rechecks that target on resolution; 509.1a-b apply
// the restriction to blocking this source, and 611.2a/514.2 end it this turn.
func TestSpinEngineTargetedCantBlockActivation(t *testing.T) {
	runTargetedCantBlockActivationScenario(t,
		"88e98269-fe0e-42f8-830d-776aa06a58dc", "Spin Engine",
		[]mana.Color{mana.R}, []mana.Color{mana.U}, false, false, true)
}

// Source review: Screeching Griffin, Oracle ID beae83d2-20b8-47ef-83d9-25a7f90d1da2,
// printing 5e2fa710-4615-42de-8716-41b009b56d32, "Flying\n{R}: Target creature
// can't block this creature this turn." Pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Scryfall rulings URI https://api.scryfall.com/cards/5e2fa710-4615-42de-8716-41b009b56d32/rulings
// returned an empty list on 2026-12-03 (raw response:
// .cardwork/source-review/targeted-cant-block/screeching-griffin-rulings.json).
// The official Wizards Comprehensive Rules effective 2026-09-25 (the pinned
// edition; SHA256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// were read from .cardwork/source-review/targeted-cant-block/MagicCompRules_20260925.txt
// and https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt.
// CR 702.9a-b defines flying and permits a flyer to block this source; 115.1c
// and 602.2a-b require choosing the target while activating; 601.2f-h require
// paying {R}; 608.2b rechecks that target on resolution; 509.1a-b apply the
// restriction to blocking this source, and 611.2a/514.2 end it this turn.
func TestScreechingGriffinTargetedCantBlockActivation(t *testing.T) {
	runTargetedCantBlockActivationScenario(t,
		"beae83d2-20b8-47ef-83d9-25a7f90d1da2", "Screeching Griffin",
		[]mana.Color{mana.R}, []mana.Color{mana.U}, true, true, false)
}

// Source review: Duct Crawler, Oracle ID d47a7aa5-3b64-4ff8-bb10-e46a34d1993c,
// printing d913e4d2-3502-41f3-871e-59b3b13df58a, "{1}{R}: Target creature
// can't block this creature this turn." Pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Scryfall rulings URI https://api.scryfall.com/cards/d913e4d2-3502-41f3-871e-59b3b13df58a/rulings
// returned an empty list on 2026-12-03 (raw response:
// .cardwork/source-review/targeted-cant-block/duct-crawler-rulings.json).
// The official Wizards Comprehensive Rules effective 2026-09-25 (the pinned
// edition; SHA256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// were read from .cardwork/source-review/targeted-cant-block/MagicCompRules_20260925.txt
// and https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt.
// CR 115.1c and 602.2a-b require choosing the target while activating; 601.2f-h
// require paying {1}{R}; 608.2b rechecks that target on resolution; 509.1a-b
// apply the restriction to blocking this source, and 611.2a/514.2 end it this turn.
func TestDuctCrawlerTargetedCantBlockActivation(t *testing.T) {
	runTargetedCantBlockActivationScenario(t,
		"d47a7aa5-3b64-4ff8-bb10-e46a34d1993c", "Duct Crawler",
		[]mana.Color{mana.C, mana.R}, []mana.Color{mana.C, mana.U}, false, false, false)
}

// Source review: Kozilek's Pathfinder, Oracle ID de5a8edb-c41a-4f3a-9231-c54486ba7739,
// printing b75585bd-fdd8-44d1-8c7c-b96df5fc473e, "{C}: Target creature can't
// block this creature this turn. ({C} represents colorless mana.)" Pinned
// corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Scryfall rulings URI https://api.scryfall.com/cards/b75585bd-fdd8-44d1-8c7c-b96df5fc473e/rulings
// returned one ruling dated 2016-01-22: activating after this creature has
// already been legally blocked does not change or undo that block (raw response:
// .cardwork/source-review/targeted-cant-block/kozileks-pathfinder-rulings.json).
// The official Wizards Comprehensive Rules effective 2026-09-25 (the pinned
// edition; SHA256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// were read from .cardwork/source-review/targeted-cant-block/MagicCompRules_20260925.txt
// and https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt.
// CR 115.1c and 602.2a-b require choosing the target while activating; 601.2f-h
// require paying specifically {C}; 608.2b rechecks that target on resolution;
// 509.1a-b apply the restriction to blocking this source, and 611.2a/514.2 end
// it this turn.
func TestKozileksPathfinderTargetedCantBlockActivation(t *testing.T) {
	runTargetedCantBlockActivationScenario(t,
		"de5a8edb-c41a-4f3a-9231-c54486ba7739", "Kozilek's Pathfinder",
		[]mana.Color{mana.C}, []mana.Color{mana.R}, false, false, false)
}

func runTargetedCantBlockActivationScenario(
	t *testing.T,
	oracleID, name string,
	payment, wrongPayment []mana.Color,
	sourceHasFlying, targetHasFlying, checkSourceScope bool,
) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact Oracle ID returned %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	source := addCombatPermanent(g, game.Player1, def)
	var keywords []game.Keyword
	if targetHasFlying {
		keywords = append(keywords, game.Flying)
	}
	target := addCombatCreaturePermanentWithPower(g, game.Player2, 1, keywords...)
	if sourceHasFlying && !hasKeyword(g, source, game.Flying) {
		t.Fatal("Screeching Griffin did not have its printed flying ability")
	}
	var otherAttacker *game.Permanent
	if checkSourceScope {
		otherAttacker = addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	}
	if !canBlockAttacker(g, target, source) {
		t.Fatal("target was not otherwise able to block the source before activation")
	}

	activation := action.ActivateAbility(
		source.ObjectID, 0, []game.Target{game.PermanentTarget(target.ObjectID)}, 0)
	wrongManaGame := g.Clone()
	for _, color := range wrongPayment {
		wrongManaGame.Players[game.Player1].ManaPool.Add(color, 1)
	}
	if containsAction(engine.legalActions(wrongManaGame, game.Player1), activation) {
		t.Fatalf("%s activation was legal without its printed mana cost", name)
	}
	for _, color := range payment {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatalf("%s activation was unavailable with its printed mana cost", name)
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatalf("%s activation failed", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() || source.Tapped {
		t.Fatalf("%s did not pay exactly its mana cost without tapping", name)
	}
	stackObject, ok := g.Stack.Peek()
	if !ok || stackObject.Kind != game.StackActivatedAbility || len(stackObject.Targets) != 1 {
		t.Fatalf("%s did not put its targeted activated ability on the stack", name)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if canBlockAttacker(g, target, source) {
		t.Fatalf("%s's target could still block it after the ability resolved", name)
	}
	if checkSourceScope && !canBlockAttacker(g, target, otherAttacker) {
		t.Fatal("Spin Engine's target was wrongly prevented from blocking another attacker")
	}
}
