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

// Source review: Oracle ID 291e4b91-17c7-4b7b-8057-f0d361424016, pinned
// printing 4e5c2be0-76ab-4873-a1fc-9ff65a9347c7, exact text: "Create X X/X
// green Ooze creature tokens." Scryfall card JSON
// https://api.scryfall.com/cards/4e5c2be0-76ab-4873-a1fc-9ff65a9347c7 and
// rulings https://api.scryfall.com/cards/4e5c2be0-76ab-4873-a1fc-9ff65a9347c7/rulings
// retrieved 2026-12-18; the rulings response contains one WotC ruling dated
// 2020-08-07 giving {2}{G} for one 1/1 at X=1, {4}{G} for two 2/2s at X=2,
// and {6}{G} for three 3/3s at X=3. Official Wizards Comprehensive Rules
// edition 2026-09-25 (the pinned rules_edition in
// testdata/card-preservation/corpus.json),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (captured PDF SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659):
// read 107.3a/i, 601.2b/f-h, 608.2c, 111.1-4 and 701.7a-b. X is announced
// while casting, sets the spell's X values and total cost, and defines the
// count and size of the tokens on resolution; the creator owns and controls
// green Ooze creature tokens named "Ooze Token", with replacement effects
// applied as specified by 701.7.
func TestGelatinousGenesisXCreatesMatchingOozeTokens(t *testing.T) {
	const oracleID = "291e4b91-17c7-4b7b-8057-f0d361424016"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Gelatinous Genesis" {
		t.Fatalf("Oracle ID lookup returned %q", def.Name)
	}

	t.Run("X_equals_2", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		spell := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		setMainPhasePriority(g, game.Player1)

		engine := NewEngineWithPrograms(nil, registry.Programs())
		if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 2, nil)) {
			t.Fatal("Gelatinous Genesis did not cast with X=2 for {4}{G}")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after casting = %d, want 0", got)
		}
		stackObject, ok := g.Stack.Peek()
		if !ok || stackObject.XValue != 2 {
			t.Fatalf("stack spell = %+v, want X=2", stackObject)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		tokenCount := 0
		for _, permanent := range g.Battlefield {
			if !permanent.Token {
				continue
			}
			token := permanent.TokenDef
			if token.Name != "Ooze Token" ||
				permanent.Owner != game.Player1 || permanent.Controller != game.Player1 ||
				!slices.Equal(token.Types, []types.Card{types.Creature}) ||
				!slices.Equal(token.Subtypes, []types.Sub{types.Ooze}) ||
				!slices.Equal(token.Colors, []color.Color{color.Green}) ||
				!token.Power.Exists || token.Power.Val.Value != 2 ||
				!token.Toughness.Exists || token.Toughness.Val.Value != 2 {
				t.Fatalf("wrong Ooze token characteristics or controller: %+v / %+v", permanent, token)
			}
			tokenCount++
		}
		if tokenCount != 2 {
			t.Fatalf("Gelatinous Genesis created %d Ooze tokens, want 2", tokenCount)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spell) {
			t.Fatal("resolved sorcery did not go to its owner's graveyard")
		}
	})
}
