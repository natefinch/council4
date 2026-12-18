package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

const redTigerMechanOracleID = "94c9aea7-564d-4fc8-ae14-7b22cba18b95"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Red Tiger Mechan Oracle ID 94c9aea7-564d-4fc8-ae14-7b22cba18b95, printing
// revision b7b2fa48-cd2d-42ea-afd8-8cbd7a1bcdab: {3}{R}, Artifact Creature —
// Robot Cat, 3/3. Oracle: “Haste. Warp {1}{R} (You may cast this card from
// your hand for its warp cost. Exile this creature at the beginning of the
// next end step, then you may cast it from exile on a later turn.)”
// Scryfall card and rulings responses were retrieved 2026-12-18 from
// https://api.scryfall.com/cards/b7b2fa48-cd2d-42ea-afd8-8cbd7a1bcdab and
// https://api.scryfall.com/cards/b7b2fa48-cd2d-42ea-afd8-8cbd7a1bcdab/rulings;
// the card text matched the pinned corpus and rulings returned an empty list.
// The official Wizards Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/MagicCompRules-20261106.txt), require:
// 702.185a allows Warp only from hand for its alternate cost and, if paid,
// exiles the resulting permanent at the next end step and lets its owner cast
// it from exile after the turn ends; 601.2b/f-h and 601.3 govern announcing,
// paying, and permission to cast; 117.1a and 302.6 set ordinary creature
// timing and the attack restriction that 702.10a-b (Haste) overrides;
// 603.7a-c and 513.1-2 govern creation and next-end-step timing of the delayed
// exile trigger. The scenario pays {1}{R}, attacks with Haste that turn, exiles
// the permanent at that turn's end step, and later casts it from exile for its
// normal {3}{R} cost.
func TestRedTigerMechanWarpThenLaterCastAndHaste(t *testing.T) {
	t.Run("Red Tiger Mechan", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(redTigerMechanOracleID)
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Red Tiger Mechan" {
			t.Fatalf("Oracle ID lookup returned %q, want Red Tiger Mechan", def.Name)
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)
		card := addCardToHand(g, game.Player1, def)
		fuseAddMana(g, game.Player1, mana.C, mana.R)
		agents := warpAgents("Warp")
		castWarpFixture(t, engine, g, card)
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Warp should cost {1}{R}")
		}
		resolveStackWithTriggers(engine, g, agents)
		permanent := permanentForCard(g, card)
		if permanent == nil {
			t.Fatal("Warped Red Tiger Mechan did not resolve as a permanent")
		}

		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		attack := action.DeclareAttackers([]game.AttackDeclaration{{
			Attacker: permanent.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}})
		if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
			t.Fatal("newly cast Red Tiger Mechan could not attack despite haste")
		}
		if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
			t.Fatal("Engine rejected Red Tiger Mechan's same-turn attack")
		}

		blitzEndStep(engine, g)
		if g.Stack.Size() != 1 || permanentForCard(g, card) != permanent {
			t.Fatal("Warp did not trigger at the next end step")
		}
		resolveStackWithTriggers(engine, g, agents)
		if permanentForCard(g, card) != nil ||
			!g.Players[game.Player1].Exile.Contains(card) ||
			g.Players[game.Player1].Exile.IsFaceDown(card) {
			t.Fatal("Warp did not exile Red Tiger Mechan face up")
		}

		g.Turn.TurnNumber++
		setSorceryTiming(g, game.Player1)
		fuseAddMana(g, game.Player1, mana.C, mana.C, mana.C, mana.R)
		recast := action.CastSpellFromZone(card, zone.Exile, nil, 0, nil)
		if !engine.applyActionWithChoices(g, game.Player1, recast, agents, &TurnLog{}) {
			t.Fatal("Red Tiger Mechan could not be cast from exile on a later turn")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("the later cast should pay Red Tiger Mechan's normal {3}{R} cost")
		}
		resolveStackWithTriggers(engine, g, agents)
		if permanentForCard(g, card) == nil {
			t.Fatal("Red Tiger Mechan did not resolve from exile")
		}
	})
}
