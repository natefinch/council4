package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Rout Oracle printing 15ce585a-67fc-4e7a-92ff-a27292179dfa;
// https://api.scryfall.com/cards/15ce585a-67fc-4e7a-92ff-a27292179dfa/rulings returned
// an empty list. Wizards CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt, verified from
// https://magic.wizards.com/en/rules: §§118.8a-b,d, 601.2b/f-h, 601.3c, 702.8a,
// 701.8a-c, 701.19a-c. Pay the additional {2} for instant timing; destroy all creatures,
// with the cannot-be-regenerated effect preventing regeneration shields from applying.
const routTestOracleID = "d69aa624-23d1-406a-b7e0-9140a6f57929"

func TestRoutSurchargeDestroysAllCreatures(t *testing.T) {
	t.Run("Rout", func(t *testing.T) {
		def := authoredParagraphCard(t, routTestOracleID, "Rout")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		cardID := addCardToHand(g, game.Player1, def)
		shielded := addCombatCreaturePermanent(g, game.Player1)
		unshielded := addCombatCreaturePermanent(g, game.Player2)
		shielded.RegenerationShields = 1
		setMainPhasePriority(g, game.Player2)
		g.Turn.PriorityPlayer = game.Player1
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)

		cast := action.AnnounceSpell(action.CastSpellAction{
			CardID: cardID, SourceZone: zone.Hand, PayFlashSurcharge: true,
		})
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Rout could not be cast at instant timing while paying {5}{W}{W}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Rout did not pay its mana cost and flash surcharge")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Graveyard.Contains(shielded.CardInstanceID) ||
			!g.Players[game.Player2].Graveyard.Contains(unshielded.CardInstanceID) {
			t.Fatal("Rout did not destroy all creatures, including the creature with a regeneration shield")
		}
	})
}
