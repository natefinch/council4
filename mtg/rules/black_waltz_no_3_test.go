package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 9c84c681-40c1-4ff3-86e6-48b4ab7491e5, printing
// fe86e41b-b0f6-4aa1-8827-c095c721f304: {2}{B}{R}, Legendary Creature —
// Wizard, 2/2; Oracle text: “Flying, deathtouch” and “Whenever you cast a
// noncreature spell, Black Waltz No. 3 deals 2 damage to each opponent.”
// Scryfall rulings retrieved 2026-12-18 from
// https://api.scryfall.com/cards/fe86e41b-b0f6-4aa1-8827-c095c721f304/rulings:
// one WotC ruling (2025-06-06) says the trigger resolves before its triggering
// spell and still resolves if that spell is countered or leaves the stack.
// Official WotC CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.docx,
// read 102.3, 112.1, 117.2a/117.5, 205.2a, 601.2i, 603.2a/603.2c/603.3,
// 120.1/120.3a, 702.2a/702.2b, 702.9a/702.9b, and 806.1: spell types are
// checked on the spell on the stack; the cast event triggers the ability;
// triggered abilities wait for priority and go above the spell; damage dealt
// to a player causes life loss; free-for-all players compete as individuals;
// and flying/deathtouch are static keywords.
func TestBlackWaltzNo3OwnText(t *testing.T) {
	t.Run("BlackWaltzNo3", func(t *testing.T) {
		const oracleID = "9c84c681-40c1-4ff3-86e6-48b4ab7491e5"
		if authored.BlackWaltzNo3.OracleID != oracleID {
			t.Fatalf("Black Waltz No. 3 Oracle ID = %q, want %q", authored.BlackWaltzNo3.OracleID, oracleID)
		}

		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil || def == nil || def.Name != "Black Waltz No. 3" {
			t.Fatalf("checked Black Waltz No. 3 identity lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)

		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		spentBeforeCast := g.Players[game.Player1].ManaPool.Spent()
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("casting Black Waltz No. 3 for {2}{B}{R} failed")
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		waltz := permanentForCard(g, cardID)
		if waltz == nil || g.Players[game.Player1].ManaPool.Spent()-spentBeforeCast != 4 {
			t.Fatal("Black Waltz No. 3 did not resolve after paying {2}{B}{R}")
		}
		if !hasKeyword(g, waltz, game.Flying) || !hasKeyword(g, waltz, game.Deathtouch) {
			t.Fatal("Black Waltz No. 3 did not have flying and deathtouch")
		}

		creatureID := addCardToHand(g, game.Player1, greenCreature())
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(creatureID, nil, 0, nil)) {
			t.Fatal("casting the creature spell failed")
		}
		if engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Black Waltz No. 3 triggered for a creature spell")
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

		instantID := addCardToHand(g, game.Player1, classTestInstant())
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(instantID, nil, 0, nil)) {
			t.Fatal("casting the noncreature spell failed")
		}
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Black Waltz No. 3 did not trigger for its controller's noncreature spell")
		}
		if g.Stack.Size() != 2 {
			t.Fatalf("stack size after the cast trigger = %d, want the trigger above its spell", g.Stack.Size())
		}
		initialLife := map[game.PlayerID]int{
			game.Player1: g.Players[game.Player1].Life,
			game.Player2: g.Players[game.Player2].Life,
			game.Player3: g.Players[game.Player3].Life,
			game.Player4: g.Players[game.Player4].Life,
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		for _, opponent := range []game.PlayerID{game.Player2, game.Player3, game.Player4} {
			if got := initialLife[opponent] - g.Players[opponent].Life; got != 2 {
				t.Errorf("opponent %v lost %d life, want 2 from Black Waltz No. 3", opponent, got)
			}
		}
		if got := g.Players[game.Player1].Life - initialLife[game.Player1]; got != 0 {
			t.Errorf("Black Waltz No. 3's controller gained %d life before the instant resolved, want 0", got)
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if got := g.Players[game.Player1].Life - initialLife[game.Player1]; got != 1 {
			t.Errorf("noncreature spell's life gain = %d, want 1 after the trigger resolved first", got)
		}

		opponentInstantID := addCardToHand(g, game.Player2, classTestInstant())
		g.Players[game.Player2].ManaPool.Add(mana.U, 1)
		setMainPhasePriority(g, game.Player2)
		beforeOpponentCast := map[game.PlayerID]int{
			game.Player1: g.Players[game.Player1].Life,
			game.Player2: g.Players[game.Player2].Life,
			game.Player3: g.Players[game.Player3].Life,
			game.Player4: g.Players[game.Player4].Life,
		}
		if !engine.applyAction(g, game.Player2, action.CastSpell(opponentInstantID, nil, 0, nil)) {
			t.Fatal("casting the opponent's noncreature spell failed")
		}
		if engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Black Waltz No. 3 triggered for an opponent's spell")
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		for player, wantGain := range map[game.PlayerID]int{
			game.Player1: 0,
			game.Player2: 1,
			game.Player3: 0,
			game.Player4: 0,
		} {
			if got := g.Players[player].Life - beforeOpponentCast[player]; got != wantGain {
				t.Errorf("player %v life change after opponent's spell = %d, want %d (no Black Waltz trigger)", player, got, wantGain)
			}
		}
	})
}
