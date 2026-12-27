package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Fanning the Flames Oracle ID 1d5f0a1c-88e0-4603-97af-8ed47766812e,
// printing 198b8ff9-f49a-45e2-bd33-c8b805f7ac42. Oracle text: "Buyback {3}
// (You may pay an additional {3} as you cast this spell. If you do, put this
// card into your hand as it resolves.) Fanning the Flames deals X damage to
// any target." Printing rulings URI
// https://api.scryfall.com/cards/198b8ff9-f49a-45e2-bd33-c8b805f7ac42/rulings
// retrieved 2026-12-26; it returned no rulings. Official Comprehensive Rules,
// effective 2026-11-06, verified from https://magic.wizards.com/en/rules,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (retained at .cardwork/MagicCompRules-20261106.txt): read 107.3a/g,
// 115.1a, 601.2b/c/f-h, 608.2b/c/n, 120.1/2b, and 702.27a. These require X to
// be announced while casting, one legal object or player target to be chosen,
// buyback to be an optional additional casting cost, X damage on resolution,
// and a resolving spell with paid buyback to return to its owner's hand.
func TestFanningTheFlamesBuybackXDamageScenario(t *testing.T) {
	t.Run("Fanning_the_Flames", func(t *testing.T) {
		const oracleID = "1d5f0a1c-88e0-4603-97af-8ed47766812e"
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Fanning the Flames" {
			t.Fatalf("Oracle ID lookup returned %q", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.R, 2)
		g.Players[game.Player1].ManaPool.Add(mana.C, 6)
		setMainPhasePriority(g, game.Player1)

		engine := NewEngine(nil)
		agents := buybackInteractionChoiceAgent(t, game.Player1, true)
		if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(
			cardID, []game.Target{game.PlayerTarget(game.Player2)}, 3, nil,
		), agents, &TurnLog{}) {
			t.Fatal("Fanning the Flames did not cast with X=3 and paid {3} buyback")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after cast = %d, want 0 after {3}{R}{R} plus buyback {3}", got)
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceID != cardID || spell.XValue != 3 ||
			!spell.BuybackPaid || spell.ManaSpentToCast != 8 {
			t.Fatalf("cast spell = %+v, want X=3, paid buyback, and eight mana spent", spell)
		}

		life := g.Players[game.Player2].Life
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != life-3 {
			t.Fatalf("target life = %d, want %d after X=3 damage", got, life-3)
		}
		if !g.Players[game.Player1].Hand.Contains(cardID) ||
			g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("Fanning the Flames with paid buyback did not return to its owner's hand")
		}
	})
}
