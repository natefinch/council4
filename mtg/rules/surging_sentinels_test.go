package rules

// Source review: pinned Oracle 0b98ae2a-56ac-485d-b064-a06e1e8d4055, printing 264d120a-d7e2-4b9e-ac85-c66e976c577b; pinned text and current Scryfall card endpoint verified 2026-12-18, rulings endpoint https://api.scryfall.com/cards/264d120a-d7e2-4b9e-ac85-c66e976c577b/rulings returned no rulings. Oracle: "First strike / Ripple 4 (When you cast this spell, you may reveal the top four cards of your library. You may cast spells with the same name as this spell from among those cards without paying their mana costs. Put the rest on the bottom of your library.)" Official Comprehensive Rules effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (verified local copy read from the retained handoff at .cardwork/MagicCompRules-20261106.txt): read 702.60a, 603.2-3, 601.2a-i, 118.9a-d, 608.2g, 702.7a-b, and 510.4. These require a cast-triggered Ripple sequence and first strike's separate combat damage step, in which the first-strike attacker damages a non-first-strike blocker before it can deal damage.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestSurgingSentinelsScenario(t *testing.T) {
	t.Run("Surging Sentinels", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := surgingScenarioEngine(t, authored.SurgingSentinels)
		copyID := addSurgingRippleCards(g, authored.SurgingSentinels.New(), 0)
		spellID := addCardToHand(g, game.Player1, authored.SurgingSentinels.New())
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setSurgingMainPhase(g)

		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
			t.Fatal("could not cast Surging Sentinels for {2}{W}")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Surging Sentinels did not pay its {2}{W} cost")
		}
		resolveSurgingStack(engine, g)

		attacker := permanentByCardID(g, spellID)
		if attacker == nil || permanentByCardID(g, copyID) == nil {
			t.Fatal("the original and Ripple-cast Surging Sentinels did not resolve onto the battlefield")
		}
		for _, sentinel := range []*game.Permanent{attacker, permanentByCardID(g, copyID)} {
			if effectivePower(g, sentinel) != 2 {
				t.Fatalf("Surging Sentinels power = %d, want 2", effectivePower(g, sentinel))
			}
			if toughness, ok := effectiveToughness(g, sentinel); !ok || toughness != 1 {
				t.Fatalf("Surging Sentinels toughness = %d (available %v), want 1", toughness, ok)
			}
			if !hasKeyword(g, sentinel, game.FirstStrike) {
				t.Fatal("Surging Sentinels did not have first strike")
			}
		}

		blocker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "1/1 blocker", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
		}})
		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepFirstStrikeDamage
		g.Combat = &game.CombatState{
			Attackers: []game.AttackDeclaration{{Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}}},
			Blockers:  []game.BlockDeclaration{{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID}},
		}
		engine.resolveCombatDamagePass(g, firstStrikeCombatDamage, &TurnLog{})
		engine.checkPermanentStateBasedActions(g, newPassBatchID(g))
		if _, present := permanentByObjectID(g, blocker.ObjectID); present {
			t.Fatal("Surging Sentinels did not deal first-strike damage before the blocker")
		}
		if _, present := permanentByObjectID(g, attacker.ObjectID); !present || attacker.MarkedDamage != 0 {
			t.Fatal("the first-strike attacker did not survive the first combat damage step")
		}
		if got := g.Players[game.Player1].Library.Size(); got != 3 {
			t.Fatalf("library has %d cards after Ripple, want the three uncast revealed cards", got)
		}
	})
}
