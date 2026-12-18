package rules

// Source review: pinned Oracle 060b1a76-22a4-48a5-a353-4d0501367956, printing bfba9fc2-8746-4693-bb75-01b5d78f7fee; pinned text and current Scryfall card endpoint verified 2026-12-18, rulings endpoint https://api.scryfall.com/cards/bfba9fc2-8746-4693-bb75-01b5d78f7fee/rulings returned no rulings. Oracle: "Ripple 4 (When you cast this spell, you may reveal the top four cards of your library. You may cast spells with the same name as this spell from among those cards without paying their mana costs. Put the rest on the bottom of your library.) / Return target permanent to its owner's hand." Official Comprehensive Rules effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (verified local copy read from the retained handoff at .cardwork/MagicCompRules-20261106.txt): read 702.60a, 603.2-3, 601.2a-i, 118.9a-d, 608.2g, 115.1a, 608.2b, and 400.3. These require the optional cast-triggered Ripple sequence, declaration and revalidation of the target permanent, and movement into that permanent's owner's hand.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

func TestSurgingAetherScenario(t *testing.T) {
	t.Run("Surging Aether", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := surgingScenarioEngine(t, authored.SurgingAether)
		copyTarget := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Copy target artifact", Types: []types.Card{types.Artifact},
		}})
		spellTarget := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Opponent artifact", Types: []types.Card{types.Artifact},
		}})
		copyID := addSurgingRippleCards(g, authored.SurgingAether.New(), 0)
		spellID := addCardToHand(g, game.Player1, authored.SurgingAether.New())
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		setSurgingMainPhase(g)

		cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(spellTarget.ObjectID)}, 0, nil)
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast Surging Aether for {3}{U} targeting a permanent")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Surging Aether did not pay its {3}{U} cost")
		}
		resolveSurgingStack(engine, g)

		if !g.Players[game.Player1].Hand.Contains(copyTarget.CardInstanceID) {
			t.Fatal("Ripple-cast Surging Aether did not return its target to its owner's hand")
		}
		if !g.Players[game.Player2].Hand.Contains(spellTarget.CardInstanceID) {
			t.Fatal("Surging Aether did not return the targeted permanent to its owner's hand")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) || !g.Players[game.Player1].Graveyard.Contains(copyID) {
			t.Fatal("the original and Ripple-cast Surging Aether did not finish in their owner's graveyard")
		}
		if got := g.Players[game.Player1].Library.Size(); got != 3 {
			t.Fatalf("library has %d cards after Ripple, want the three uncast revealed cards", got)
		}
	})
}
