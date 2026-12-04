package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Taunting Challenge Oracle ID 50c52320-9f84-4655-a91a-e09b71f9025c, printing
// 4620867c-a3a6-4c81-b923-24007367132e: {1}{G}{G} Sorcery, "All creatures
// able to block target creature this turn do so." Scryfall rulings URI
// https://api.scryfall.com/cards/4620867c-a3a6-4c81-b923-24007367132e/rulings
// returned an empty list on 2026-12-04. Official Wizards Comprehensive Rules,
// effective 2026-11-06 (https://magic.wizards.com/en/rules;
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// read 115.1a, 304.1, 307.1, 509.1a-c, 601.2c/f-h, 608.2b-c, and 611.2a/c.
// The spell targets one creature and, if that target remains legal on
// resolution, makes every creature able to block it block it until end of turn.
func TestTauntingChallengeForcesAllAbleBlockers(t *testing.T) {
	runForcedBlockSpellScenario(t, tauntingChallengeTestCase)
}

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Alluring Scent Oracle ID ad218276-a44b-4a61-8e42-26a27929bbbb, printing
// 543373fe-8623-4a2c-aa8f-57c80b2481ff: {1}{G}{G} Sorcery, "All creatures
// able to block target creature this turn do so." Scryfall rulings URI
// https://api.scryfall.com/cards/543373fe-8623-4a2c-aa8f-57c80b2481ff/rulings
// returned an empty list on 2026-12-04. Official Wizards Comprehensive Rules,
// effective 2026-11-06 (https://magic.wizards.com/en/rules;
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// read 115.1a, 304.1, 307.1, 509.1a-c, 601.2c/f-h, 608.2b-c, and 611.2a/c.
// The spell targets one creature and, if that target remains legal on
// resolution, makes every creature able to block it block it until end of turn.
func TestAlluringScentForcesAllAbleBlockers(t *testing.T) {
	runForcedBlockSpellScenario(t, alluringScentTestCase)
}

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Bloodscent Oracle ID b2aabfaf-5996-4b41-987a-6bd941f6ae88, printing
// dca1eb7b-e964-4c36-8fc5-e1d2a98e841f: {3}{G} Instant, "All creatures able
// to block target creature this turn do so." Scryfall rulings URI
// https://api.scryfall.com/cards/dca1eb7b-e964-4c36-8fc5-e1d2a98e841f/rulings
// returned an empty list on 2026-12-04. Official Wizards Comprehensive Rules,
// effective 2026-11-06 (https://magic.wizards.com/en/rules;
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// read 115.1a, 304.1, 307.1, 509.1a-c, 601.2c/f-h, 608.2b-c, and 611.2a/c.
// The spell targets one creature and, if that target remains legal on
// resolution, makes every creature able to block it block it until end of turn.
func TestBloodscentForcesAllAbleBlockers(t *testing.T) {
	runForcedBlockSpellScenario(t, bloodscentTestCase)
}

type forcedBlockSpellTestCase struct {
	oracleID        string
	name            string
	spellType       types.Card
	colorless       int
	green           int
	activePlayer    game.PlayerID
	attackingPlayer game.PlayerID
	defendingPlayer game.PlayerID
}

var (
	tauntingChallengeTestCase = forcedBlockSpellTestCase{
		oracleID:        "50c52320-9f84-4655-a91a-e09b71f9025c",
		name:            "Taunting Challenge",
		spellType:       types.Sorcery,
		colorless:       1,
		green:           2,
		activePlayer:    game.Player1,
		attackingPlayer: game.Player1,
		defendingPlayer: game.Player2,
	}
	alluringScentTestCase = forcedBlockSpellTestCase{
		oracleID:        "ad218276-a44b-4a61-8e42-26a27929bbbb",
		name:            "Alluring Scent",
		spellType:       types.Sorcery,
		colorless:       1,
		green:           2,
		activePlayer:    game.Player1,
		attackingPlayer: game.Player1,
		defendingPlayer: game.Player2,
	}
	bloodscentTestCase = forcedBlockSpellTestCase{
		oracleID:        "b2aabfaf-5996-4b41-987a-6bd941f6ae88",
		name:            "Bloodscent",
		spellType:       types.Instant,
		colorless:       3,
		green:           1,
		activePlayer:    game.Player2,
		attackingPlayer: game.Player2,
		defendingPlayer: game.Player1,
	}
)

func runForcedBlockSpellScenario(t *testing.T, tc forcedBlockSpellTestCase) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(tc.oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", tc.name, err)
	}
	if def.Name != tc.name || !def.HasType(tc.spellType) {
		t.Fatalf("registered card = %s with type %v, want %s with type %v", def.Name, def.Types, tc.name, tc.spellType)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	spellID := addCardToHand(g, game.Player1, def)
	target := addCombatPermanent(g, tc.attackingPlayer, vanillaCreature("Forced Block Target", 2, 2))
	firstBlocker := addCombatPermanent(g, tc.defendingPlayer, vanillaCreature("First Blocker", 2, 2))
	secondBlocker := addCombatPermanent(g, tc.defendingPlayer, vanillaCreature("Second Blocker", 2, 2))
	g.Players[game.Player1].ManaPool.Add(mana.C, tc.colorless)
	g.Players[game.Player1].ManaPool.Add(mana.G, tc.green)
	g.Turn.ActivePlayer = tc.activePlayer
	g.Turn.PriorityPlayer = game.Player1
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatalf("could not cast %s targeting the creature", tc.name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.ManaSpentToCast != tc.colorless+tc.green ||
		len(spell.Targets) != 1 || spell.Targets[0].PermanentID != target.ObjectID ||
		!g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not pay its mana cost for the selected target: %+v", tc.name, spell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not finish resolving to its owner's graveyard", tc.name)
	}

	g.Turn.ActivePlayer = tc.attackingPlayer
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Turn.PriorityPlayer = tc.attackingPlayer
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: target.ObjectID,
		Target:   game.AttackTarget{Player: tc.defendingPlayer},
	}})
	if !engine.applyDeclareAttackers(g, tc.attackingPlayer, mustDeclareAttackersPayload(t, attack)) {
		t.Fatalf("%s's targeted creature could not attack", tc.name)
	}

	g.Turn.Step = game.StepDeclareBlockers
	g.Turn.PriorityPlayer = tc.defendingPlayer
	oneBlocker := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: firstBlocker.ObjectID, Blocking: target.ObjectID,
	}})
	if engine.applyDeclareBlockers(g, tc.defendingPlayer, mustDeclareBlockersPayload(t, oneBlocker)) {
		t.Fatalf("%s allowed an able blocker to decline blocking its target", tc.name)
	}
	allBlockers := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: firstBlocker.ObjectID, Blocking: target.ObjectID},
		{Blocker: secondBlocker.ObjectID, Blocking: target.ObjectID},
	})
	if !engine.applyDeclareBlockers(g, tc.defendingPlayer, mustDeclareBlockersPayload(t, allBlockers)) {
		t.Fatalf("%s rejected the declaration in which every able creature blocks its target", tc.name)
	}
}
