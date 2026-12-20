package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Ghitu Fire Oracle printing 78827acd-a526-411b-bd22-ab9b538c75dd;
// https://api.scryfall.com/cards/78827acd-a526-411b-bd22-ab9b538c75dd/rulings returned
// one WotC ruling (2004-10-04): the extra {2} is not part of the mana cost.
// Wizards CR effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified from https://magic.wizards.com/en/rules: §§107.3a, 118.8a-b,d, 601.2b-c/f-h,
// 601.3c, 702.8a, 115.1a, 115.4, 608.2b, 120.1-5. Pay the additional {2} to cast at instant
// timing; announce X during casting and deal that damage to the chosen legal target.
const ghituFireTestOracleID = "c15ae9d8-b423-4628-ad88-3f44515e0c77"

func TestGhituFireSurchargeAndDamage(t *testing.T) {
	t.Run("Ghitu Fire", func(t *testing.T) {
		def := authoredParagraphCard(t, ghituFireTestOracleID, "Ghitu Fire")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		cardID := addCardToHand(g, game.Player1, def)
		setMainPhasePriority(g, game.Player2)
		g.Turn.PriorityPlayer = game.Player1
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)

		cast := action.AnnounceSpell(action.CastSpellAction{
			CardID: cardID, SourceZone: zone.Hand, PayFlashSurcharge: true, XValue: 3,
			Targets: []game.Target{game.PlayerTarget(game.Player2)},
		})
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Ghitu Fire could not be cast at instant timing while paying {2} and X=3")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Ghitu Fire did not pay {5}{R}, including its flash surcharge")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.XValue != 3 || spell.ManaSpentToCast != 6 || !spell.FlashSurchargePaid {
			t.Fatalf("cast spell = %+v, want X=3, {5}{R} spent, and surcharge paid", spell)
		}

		life := g.Players[game.Player2].Life
		engine.resolveTopOfStack(g, &TurnLog{})
		if g.Players[game.Player2].Life != life-3 ||
			!g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatalf("Ghitu Fire result: opponent life=%d, graveyard=%v; want 3 damage and spell in graveyard",
				g.Players[game.Player2].Life, g.Players[game.Player1].Graveyard.Contains(cardID))
		}
	})
}
