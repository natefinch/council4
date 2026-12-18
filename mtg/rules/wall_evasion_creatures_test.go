package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

func castWallEvasionCard(t *testing.T, oracleID, name string, manaColor mana.Color, amount int) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()

	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact lookup returned %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(manaColor, amount)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("casting %s did not spend its full mana cost", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}
	return g, engine, permanent
}

func runWallEvasionScenario(t *testing.T, oracleID, name string, manaColor mana.Color, amount int, mustAttack bool) {
	t.Helper()

	g, engine, attacker := castWallEvasionCard(t, oracleID, name, manaColor, amount)
	controlledSinceTurnBegan(g, attacker)
	controlAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	controlledSinceTurnBegan(g, controlAttacker)

	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Turn.ActivePlayer = game.Player1
	g.Combat = &game.CombatState{}

	if mustAttack && engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, action.DeclareAttackers(nil))) {
		t.Fatalf("%s accepted an empty attack declaration despite its must-attack text", name)
	}
	attacks := mustDeclareAttackersPayload(t, action.DeclareAttackers([]game.AttackDeclaration{
		{Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: controlAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	}))
	if !engine.applyDeclareAttackers(g, game.Player1, attacks) {
		t.Fatalf("%s and the control creature could not legally attack", name)
	}

	wall := addSubtypedCombatCreature(g, game.Player2, []types.Sub{types.Wall}, nil, game.Defender)
	nonWall := addSubtypedCombatCreature(g, game.Player2, []types.Sub{types.Bear}, nil)
	g.Turn.Step = game.StepDeclareBlockers

	if !blocksLegal(g, []game.BlockDeclaration{{Blocker: wall.ObjectID, Blocking: controlAttacker.ObjectID}}) {
		t.Fatal("the Wall could not legally block the control attacker without the restriction")
	}
	wallBlock := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: wall.ObjectID, Blocking: attacker.ObjectID,
	}}))
	if engine.applyDeclareBlockers(g, game.Player2, wallBlock) {
		t.Fatalf("%s was blocked by a Wall", name)
	}

	nonWallBlock := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: nonWall.ObjectID, Blocking: attacker.ObjectID,
	}}))
	if !engine.applyDeclareBlockers(g, game.Player2, nonWallBlock) {
		t.Fatalf("%s could not be blocked by a non-Wall creature", name)
	}
}

// Source review: pinned Oracle ID 035d61a9-5ca2-4275-b8df-fcfa9f5c1b31,
// printing 0da038c4-73ff-4d82-8440-9bca2f051fd5. The current Scryfall card
// response (https://api.scryfall.com/cards/0da038c4-73ff-4d82-8440-9bca2f051fd5)
// confirms Bog Rats is a {B} 1/1 Rat with “This creature can't be blocked by
// Walls.” Its exact-printing rulings endpoint
// (https://api.scryfall.com/cards/0da038c4-73ff-4d82-8440-9bca2f051fd5/rulings)
// returned {"data":[]} on 2026-12-18. Official Comprehensive Rules effective
// 2026-09-25 (the corpus rules pin), read from https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (verified local copy .cardwork/source-review/MagicCompRules-20260925.docx,
// SHA-256 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960):
// 205.3m lists Wall as a creature subtype; 509.1a-b governs blocker choice and
// makes a block that violates the attacker's evasion restriction illegal;
// 601.2a,f-h governs casting and paying its mana cost.
func TestBogRatsWallEvasionScenario(t *testing.T) {
	runWallEvasionScenario(t, "035d61a9-5ca2-4275-b8df-fcfa9f5c1b31", "Bog Rats", mana.B, 1, false)
}

// Source review: pinned Oracle ID 302c0400-043d-42fa-abbb-488e520116ba,
// printing 8b60f86f-c78a-4dfb-bb18-e9bcf21b26c4. The current Scryfall card
// response
// (https://api.scryfall.com/cards/8b60f86f-c78a-4dfb-bb18-e9bcf21b26c4)
// confirms Rampart Crawler is a {B} 1/1 Lizard Mercenary with “This creature
// can't be blocked by Walls.” Its exact-printing rulings endpoint
// (https://api.scryfall.com/cards/8b60f86f-c78a-4dfb-bb18-e9bcf21b26c4/rulings)
// returned {"data":[]} on 2026-12-18. Official Comprehensive Rules effective
// 2026-09-25 (the corpus rules pin), read from https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (verified local copy .cardwork/source-review/MagicCompRules-20260925.docx,
// SHA-256 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960):
// 205.3m lists Wall as a creature subtype; 509.1a-b governs blocker choice and
// makes a block that violates the attacker's evasion restriction illegal;
// 601.2a,f-h governs casting and paying its mana cost.
func TestRampartCrawlerWallEvasionScenario(t *testing.T) {
	runWallEvasionScenario(t, "302c0400-043d-42fa-abbb-488e520116ba", "Rampart Crawler", mana.B, 1, false)
}

// Source review: pinned Oracle ID 4ac9116f-36bc-4d71-b696-d6ee064e1d58,
// printing f4468fff-cd6f-428c-b7a0-ff89f5bbea2e. The current Scryfall card
// response
// (https://api.scryfall.com/cards/f4468fff-cd6f-428c-b7a0-ff89f5bbea2e)
// confirms Juggernaut is a {4} 5/3 artifact creature with “This creature
// attacks each combat if able” and “This creature can't be blocked by Walls.”
// Its exact-printing rulings endpoint
// (https://api.scryfall.com/cards/f4468fff-cd6f-428c-b7a0-ff89f5bbea2e/rulings)
// returned {"data":[]} on 2026-12-18. Official Comprehensive Rules effective
// 2026-09-25 (the corpus rules pin), read from https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (verified local copy .cardwork/source-review/MagicCompRules-20260925.docx,
// SHA-256 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960):
// 205.3m lists Wall as a creature subtype; 508.1a,c-d governs eligible attacks,
// restrictions and the attack-if-able requirement; 509.1a-b makes a Wall block
// violating its evasion restriction illegal; 601.2a,f-h governs casting and
// paying the mana cost.
func TestJuggernautWallEvasionAndMustAttackScenario(t *testing.T) {
	runWallEvasionScenario(t, "4ac9116f-36bc-4d71-b696-d6ee064e1d58", "Juggernaut", mana.C, 4, true)
}
