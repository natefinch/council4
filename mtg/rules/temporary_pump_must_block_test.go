package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Compelled Duel Oracle ID 256cc907-2a13-4f43-9d37-2e52034cdaf4, printing
// 2a7e501d-943e-4e6d-9d8e-6bedc32a0dd8: {1}{G} Sorcery, "Target creature gets
// +3/+3 until end of turn and must be blocked this turn if able." Its Scryfall
// rulings URI https://api.scryfall.com/cards/2a7e501d-943e-4e6d-9d8e-6bedc32a0dd8/rulings
// retrieved 2026-12-27. It returned two WotC rulings dated 2021-07-23: one
// blocker suffices (other creatures may also block it, block elsewhere, or not
// block); if every creature is unable to block, it remains unblocked; and the
// defending player is not forced to pay a cost to block it.
// Official Wizards Comprehensive Rules, effective 2026-11-06, at
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 115.1a, 307.1, 509.1a-d, 601.2c/f/h, 608.2b, 611.2a/c, 613.4c, and
// 613.11. A legal target is chosen while casting; on resolution the creature
// gets +3/+3 until end of turn and gains a rule-changing requirement to be
// blocked during the turn. CR 509.1c requires the maximum possible requirements
// to be obeyed, while the ruling confirms this one requires only one blocker.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Emergent Growth Oracle ID 2afd64dd-94b3-4bc6-8411-465b3e07f3c9, printing
// 8e396762-fe76-4b2d-b571-373ab2c240ad: {3}{G} Sorcery, "Target creature gets
// +5/+5 until end of turn and must be blocked this turn if able." Its Scryfall
// rulings URI https://api.scryfall.com/cards/8e396762-fe76-4b2d-b571-373ab2c240ad/rulings
// retrieved 2026-12-27. It returned the WotC ruling dated 2017-09-29: if the
// creature attacks, the defending player must assign at least one blocker
// during the declare blockers step if they control any creatures that could
// block it.
// Official Wizards Comprehensive Rules, effective 2026-11-06, at
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 115.1a, 307.1, 509.1a-d, 601.2c/f/h, 608.2b, 611.2a/c, 613.4c, and
// 613.11. A legal target is chosen while casting; on resolution the creature
// gets +5/+5 until end of turn and gains a rule-changing requirement to be
// blocked during the turn. CR 509.1c applies the requirement when a blocker can
// legally block, and the ruling confirms that one blocker is enough.
func TestTemporaryPumpMustBlockScenarios(t *testing.T) {
	tests := []struct {
		name        string
		oracleID    string
		genericCost int
		pump        int
	}{
		{
			name:        "Compelled Duel",
			oracleID:    "256cc907-2a13-4f43-9d37-2e52034cdaf4",
			genericCost: 1,
			pump:        3,
		},
		{
			name:        "Emergent Growth",
			oracleID:    "2afd64dd-94b3-4bc6-8411-465b3e07f3c9",
			genericCost: 3,
			pump:        5,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runTemporaryPumpMustBlockScenario(t, tc.oracleID, tc.name, tc.genericCost, tc.pump)
		})
	}
}

func runTemporaryPumpMustBlockScenario(t *testing.T, oracleID, name string, genericCost, pump int) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", name, err)
	}
	if def.Name != name || !def.HasType(types.Sorcery) {
		t.Fatalf("registered card = %s with types %v, want %s Sorcery", def.Name, def.Types, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	spellID := addCardToHand(g, game.Player1, def)
	target := addCombatPermanent(g, game.Player1, vanillaCreature(name+" target", 2, 2))
	firstBlocker := addCombatPermanent(g, game.Player2, vanillaCreature(name+" first blocker", 2, 2))
	addCombatPermanent(g, game.Player2, vanillaCreature(name+" second blocker", 2, 2))
	g.Players[game.Player1].ManaPool.Add(mana.C, genericCost)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatalf("%s did not cast targeting its creature", name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.ManaSpentToCast != genericCost+1 ||
		len(spell.Targets) != 1 || spell.Targets[0].PermanentID != target.ObjectID ||
		!g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not pay its cost for the chosen target: %+v", name, spell)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not resolve to its owner's graveyard", name)
	}
	if got := effectivePower(g, target); got != 2+pump {
		t.Fatalf("%s target power = %d, want %d", name, got, 2+pump)
	}
	if got, ok := effectiveToughness(g, target); !ok || got != 2+pump {
		t.Fatalf("%s target toughness = %d, ok = %v, want %d", name, got, ok, 2+pump)
	}

	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Turn.ActivePlayer = game.Player1
	g.Turn.PriorityPlayer = game.Player1
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: target.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
		t.Fatalf("%s's pumped creature could not attack Player 2", name)
	}

	g.Turn.Step = game.StepDeclareBlockers
	g.Turn.PriorityPlayer = game.Player2
	noBlocks := mustDeclareBlockersPayload(t, action.DeclareBlockers(nil))
	if engine.applyDeclareBlockers(g, game.Player2, noBlocks) {
		t.Fatalf("%s allowed both able blockers to decline", name)
	}
	oneBlock := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: firstBlocker.ObjectID, Blocking: target.ObjectID,
	}}))
	if !engine.applyDeclareBlockers(g, game.Player2, oneBlock) {
		t.Fatalf("%s required more than one blocker despite its must-be-blocked text", name)
	}
	if len(g.Combat.Blockers) != 1 || g.Combat.Blockers[0].Blocker != firstBlocker.ObjectID ||
		g.Combat.Blockers[0].Blocking != target.ObjectID {
		t.Fatalf("%s combat blockers = %+v, want exactly one chosen blocker", name, g.Combat.Blockers)
	}
}
