package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Restrain (Oracle 5aa66cb0-86b9-4e85-9a17-df78416d682d, printing
// f6b5c765-619c-4db9-b509-91892fb65e8f): {2}{W}, Instant, "Prevent all
// combat damage that would be dealt by target attacking creature this turn.
// Draw a card." Scryfall's printing-specific rulings URI
// https://api.scryfall.com/cards/f6b5c765-619c-4db9-b509-91892fb65e8f/rulings
// returned an empty list when retrieved 2026-12-27.
// The official Wizards rules index https://magic.wizards.com/en/rules linked
// the Comprehensive Rules effective 2026-11-06 on 2026-12-27. Read the official
// TXT at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 115.1a, 117.1a, 121.1, 304.2, 506.4, 508.1a/d, 510.1a-b, 601.2c/f-h,
// 608.2b-c, 609.7a-b, 615.1-4, and 514.2. They require casting the instant
// with priority, choosing a creature that is attacking, rechecking that target
// on resolution, and establishing a source-specific prevention shield before
// combat damage; it prevents all combat damage dealt by that attacker until
// end of turn, then Restrain draws the top library card in printed order.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Warning (Oracle c5ba0f0f-65c5-4ffa-987a-f320b401ec8f, printing
// 5cfbcb49-a640-4c0d-800f-482b813369a3): {W}, Instant, "Prevent all combat
// damage that would be dealt by target attacking creature this turn."
// Scryfall's printing-specific rulings URI
// https://api.scryfall.com/cards/5cfbcb49-a640-4c0d-800f-482b813369a3/rulings
// returned an empty list when retrieved 2026-12-27. The same official
// 2026-11-06 rules document and SHA-256 above were read for 115.1a, 506.4,
// 117.1a, 304.2, 508.1a/d, 510.1a-b, 601.2c/f-h, 608.2b, 609.7a-b, 615.1-4,
// and 514.2: cast with priority, choose an attacking creature, recheck target
// legality on resolution, and prevent that source's combat damage for the rest
// of this turn.

func TestRestrainPreventsAttackingCreatureDamageAndDraws(t *testing.T) {
	t.Run("Restrain", func(t *testing.T) {
		testAttackingCreatureDamagePreventionSpell(
			t, authored.Restrain.OracleID, "Restrain", []mana.Color{mana.C, mana.C, mana.W}, true,
		)
	})
}

func TestWarningPreventsAttackingCreatureDamage(t *testing.T) {
	t.Run("Warning", func(t *testing.T) {
		testAttackingCreatureDamagePreventionSpell(
			t, authored.Warning.OracleID, "Warning", []mana.Color{mana.W}, false,
		)
	})
}

func testAttackingCreatureDamagePreventionSpell(
	t *testing.T,
	oracleID, name string,
	manaCost []mana.Color,
	draws bool,
) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID resolved to %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	spellID := addCardToHand(g, game.Player1, def)
	targetAttacker := addCombatCreaturePermanentWithPower(g, game.Player2, 5)
	unaffectedAttacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	drawnCard := addCardToLibrary(g, game.Player1, &game.CardDef{
		CardFace: game.CardFace{Name: "Card drawn by " + name},
	})
	for _, color := range manaCost {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}

	g.Turn.ActivePlayer = game.Player2
	g.Turn.PriorityPlayer = game.Player2
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	declaration, ok := action.DeclareAttackers([]game.AttackDeclaration{
		{Attacker: targetAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
		{Attacker: unaffectedAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
	}).DeclareAttackersPayload()
	if !ok || !engine.applyDeclareAttackers(g, game.Player2, declaration) {
		t.Fatal("could not declare the two creatures as attackers")
	}
	g.Turn.Step = game.StepDeclareBlockers
	g.Turn.PriorityPlayer = game.Player1

	manaBefore := g.Players[game.Player1].ManaPool.Total()
	target := game.PermanentTarget(targetAttacker.ObjectID)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, []game.Target{target}, 0, nil)) {
		t.Fatalf("could not cast %s targeting the attacking creature", name)
	}
	if spent := manaBefore - g.Players[game.Player1].ManaPool.Total(); spent != len(manaCost) {
		t.Fatalf("%s spent %d mana, want %d", name, spent, len(manaCost))
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || len(spell.Targets) != 1 || spell.Targets[0] != target {
		t.Fatalf("%s did not retain its chosen attacker target: %+v", name, spell)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not resolve to its owner's graveyard", name)
	}
	if draws && !g.Players[game.Player1].Hand.Contains(drawnCard) {
		t.Fatalf("%s did not draw the top card of its controller's library", name)
	}
	if !draws && !g.Players[game.Player1].Library.Contains(drawnCard) {
		t.Fatalf("%s unexpectedly drew from its controller's library", name)
	}

	lifeBeforeDamage := g.Players[game.Player1].Life
	g.Turn.Step = game.StepCombatDamage
	engine.resolveCombatDamage(g, &TurnLog{})
	if got, want := g.Players[game.Player1].Life, lifeBeforeDamage-2; got != want {
		t.Fatalf("%s left defending player at %d life, want %d from only the other attacker",
			name, got, want)
	}
}
