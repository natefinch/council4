package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Wurmcalling Oracle ID 8dd0f86d-6f9e-47e3-97dd-3a3fc075ea93, printing
// revision 85402aef-3fb1-4e78-9103-e2e47e5f3c65. Scryfall card JSON
// https://api.scryfall.com/cards/85402aef-3fb1-4e78-9103-e2e47e5f3c65 and
// rulings https://api.scryfall.com/cards/85402aef-3fb1-4e78-9103-e2e47e5f3c65/rulings
// retrieved 2026-12-18; rulings response was empty. Oracle text (verbatim,
// newline between paragraphs): "Buyback {2}{G} (You may pay an additional
// {2}{G} as you cast this spell. If you do, put this card into your hand as it
// resolves.)" / "Create an X/X green Wurm creature token." Official CR edition
// pinned by
// testdata/card-preservation/corpus.json (effective 2026-09-25),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt;
// verified local copy .cardwork/MagicCompRules-20260925.txt (SHA-256
// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Read 107.3a/i, 601.2b/f-h, 608.2c, 702.27a and 111.1-4: announce X while
// casting, choose and pay buyback as an additional cost, and return a paid
// resolving spell to its owner's hand; create one green Wurm token with X/X,
// owned and controlled by its creator and named "Wurm Token".
func TestWurmcallingBuybackXToken(t *testing.T) {
	t.Run("X_equals_2_buyback_paid", func(t *testing.T) {
		const oracleID = "8dd0f86d-6f9e-47e3-97dd-3a3fc075ea93"
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Wurmcalling" {
			t.Fatalf("Oracle ID lookup returned %q", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		spellID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.G, 2)
		setMainPhasePriority(g, game.Player1)

		engine := NewEngineWithPrograms(nil, registry.Programs())
		agents := buybackInteractionChoiceAgent(t, game.Player1, true)
		log := &TurnLog{}
		act := action.CastSpell(spellID, nil, 2, nil)
		if !engine.applyActionWithChoices(g, game.Player1, act, agents, log) {
			t.Fatal("Wurmcalling with X=2 and buyback did not cast for {4}{G}{G}")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after casting = %d, want 0", got)
		}
		stackObject, ok := g.Stack.Peek()
		if !ok || stackObject.SourceID != spellID || stackObject.XValue != 2 ||
			!stackObject.BuybackPaid || stackObject.ManaSpentToCast != 6 {
			t.Fatalf("cast spell = %+v, want X=2 and paid buyback for six mana", stackObject)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Hand.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Wurmcalling with paid buyback did not return to its owner's hand")
		}

		tokenCount := 0
		for _, permanent := range g.Battlefield {
			if !permanent.Token {
				continue
			}
			token := permanent.TokenDef
			if token.Name != "Wurm Token" || permanent.Owner != game.Player1 ||
				permanent.Controller != game.Player1 ||
				!slices.Equal(token.Types, []types.Card{types.Creature}) ||
				!slices.Equal(token.Subtypes, []types.Sub{types.Wurm}) ||
				!slices.Equal(token.Colors, []color.Color{color.Green}) ||
				!token.Power.Exists || token.Power.Val.Value != 2 ||
				!token.Toughness.Exists || token.Toughness.Val.Value != 2 {
				t.Fatalf("wrong Wurm token characteristics or controller: %+v / %+v", permanent, token)
			}
			tokenCount++
		}
		if tokenCount != 1 {
			t.Fatalf("Wurmcalling created %d Wurm tokens, want one", tokenCount)
		}
	})
}
