package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Mystical Tether Oracle printing 18344498-952e-489c-8b03-bd1bef4c26ca;
// https://api.scryfall.com/cards/18344498-952e-489c-8b03-bd1bef4c26ca/rulings returned
// one WotC ruling (2024-04-12): if Tether leaves before its trigger resolves, the target
// is not exiled. Wizards CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt, verified from
// https://magic.wizards.com/en/rules: §§115.1a, 601.2b-c/f-h, 601.3c, 608.2b, 603.6/a/c,
// 610.1, 610.3a-c. The paid surcharge allows instant timing; the ETB trigger targets an
// opposing artifact or creature and exiles it until Tether leaves.
const mysticalTetherTestOracleID = "fb1a6986-39f7-4592-9039-7e30f5ccd009"

func TestMysticalTetherSurchargeExilesAndReturnsTarget(t *testing.T) {
	t.Run("Mystical Tether", func(t *testing.T) {
		def := authoredParagraphCard(t, mysticalTetherTestOracleID, "Mystical Tether")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		cardID := addCardToHand(g, game.Player1, def)
		target := addCombatCreaturePermanent(g, game.Player2)
		setMainPhasePriority(g, game.Player2)
		g.Turn.PriorityPlayer = game.Player1
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)

		cast := action.AnnounceSpell(action.CastSpellAction{
			CardID: cardID, SourceZone: zone.Hand, PayFlashSurcharge: true,
		})
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Mystical Tether could not be cast at instant timing while paying {4}{W}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Mystical Tether did not pay its mana cost and flash surcharge")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		tether := permanentByCardID(g, cardID)
		if tether == nil || !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Mystical Tether did not enter and trigger")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		requireExiled(t, g, target.CardInstanceID)

		resolveOpponentDestroy(t, engine, g, game.Player2, tether)
		if permanentByCardID(g, cardID) != nil || permanentByCardID(g, target.CardInstanceID) == nil {
			t.Fatal("the target did not return when Mystical Tether left the battlefield")
		}
		if g.Stack.Size() != 0 {
			t.Fatalf("stack size = %d, want the return to occur immediately without a stack object", g.Stack.Size())
		}
	})
}
