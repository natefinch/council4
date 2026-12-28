package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Quagmire Oracle ID 0fb54ed7-4c64-4029-b52d-2bf5343e7426, printing
// 94e2aa9e-af6a-41c6-99a8-ca9335730ddb. The exact-printing Scryfall record
// (https://api.scryfall.com/cards/94e2aa9e-af6a-41c6-99a8-ca9335730ddb),
// retrieved 2026-12-28, confirms {2}{B}, Enchantment, black identity, and
// "Creatures with swampwalk can be blocked as though they didn't have
// swampwalk." Its rulings URI,
// https://api.scryfall.com/cards/94e2aa9e-af6a-41c6-99a8-ca9335730ddb/rulings,
// returned {"object":"list","has_more":false,"data":[]}. The Wizards rules
// page https://magic.wizards.com/en/rules lists the official Comprehensive
// Rules effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 509.1b-c, 604.1-2, 611.3a-b, and 702.14a-d. Blockers check evasion
// restrictions when declared; static abilities create continuous effects
// active while their permanent remains on the battlefield with the ability;
// swampwalk prevents blocking while the defending player controls a Swamp;
// and distinct landwalk abilities are cumulative, not cancelling. Quagmire
// therefore ignores only swampwalk for blocking, preserving any other
// blocking restriction on affected creatures.
func TestQuagmireCanBeBlockedAsThoughNoSwampwalk(t *testing.T) {
	t.Run("Quagmire", func(t *testing.T) {
		const oracleID = "0fb54ed7-4c64-4029-b52d-2bf5343e7426"

		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil || def == nil || def.Name != "Quagmire" {
			t.Fatalf("checked Quagmire identity lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

		swampwalker := addLandwalkAttacker(g, game.Player2, &game.SwampwalkStaticBody)
		multiLandwalker := addCombatPermanent(g, game.Player2, evasionTestCreature(
			"Swamp and Forest Walker",
			game.SwampwalkStaticBody,
			game.ForestwalkStaticBody,
		))
		swampBlocker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		forestBlocker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		addLandPermanent(g, game.Player1, "Swamp", types.Swamp)
		addLandPermanent(g, game.Player1, "Forest", types.Forest)

		if canBlockAttacker(g, swampBlocker, swampwalker) {
			t.Fatal("fixture is wrong: the defending player's Swamp should prevent blocking the swampwalker before Quagmire")
		}
		if canBlockAttacker(g, forestBlocker, multiLandwalker) {
			t.Fatal("fixture is wrong: the defending player's Forest should prevent blocking the Forestwalk creature before Quagmire")
		}

		card := addCardToHand(g, game.Player1, def)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
			t.Fatal("Quagmire could not be cast for {2}{B}")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatalf("mana after casting Quagmire = %v, want empty", g.Players[game.Player1].ManaPool)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if permanentByCardID(g, card) == nil {
			t.Fatal("Quagmire did not resolve onto the battlefield")
		}

		// Quagmire changes blocker legality only for swampwalk; it does not
		// remove the distinct Forestwalk restriction.
		g.Turn.ActivePlayer = game.Player2
		g.Turn.TurnNumber++
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
			{Attacker: swampwalker.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
			{Attacker: multiLandwalker.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
		}}
		bothBlocks := action.DeclareBlockers([]game.BlockDeclaration{
			{Blocker: swampBlocker.ObjectID, Blocking: swampwalker.ObjectID},
			{Blocker: forestBlocker.ObjectID, Blocking: multiLandwalker.ObjectID},
		})
		if engine.applyAction(g, game.Player1, bothBlocks) {
			t.Fatal("Quagmire incorrectly ignored the creature's Forestwalk restriction")
		}
		if !engine.applyAction(g, game.Player1, action.DeclareBlockers([]game.BlockDeclaration{{
			Blocker: swampBlocker.ObjectID, Blocking: swampwalker.ObjectID,
		}})) {
			t.Fatal("Quagmire did not let a blocker be declared against a swampwalker despite the defending player's Swamp")
		}
		if !g.Combat.BlockedAttackers[swampwalker.ObjectID] {
			t.Fatal("the swampwalker was not recorded as blocked")
		}
		if g.Combat.BlockedAttackers[multiLandwalker.ObjectID] {
			t.Fatal("the Forestwalk creature was recorded as blocked despite the defending player's Forest")
		}
	})
}
