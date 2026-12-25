package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Entreat the Angels, Oracle b349f018-c20b-48b0-9e65-d5fd56b24b88,
// printing ff4411bc-ed4e-4d54-9e1b-21fc77b0e415; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Oracle: {X}{X}{W}{W}{W} Sorcery; “Create X 4/4 white Angel creature tokens
// with flying. Miracle {X}{W}{W} (You may cast this card for its miracle cost
// when you draw it if it's the first card you drew this turn.)”
// Scryfall rulings URL https://api.scryfall.com/cards/ff4411bc-ed4e-4d54-9e1b-21fc77b0e415/rulings
// returned 13 WotC rulings on 2026-12-25. Relevant rulings confirm individual
// draws, miracle cost ordering and that X=4 has mana value 11 because the
// printed mana cost has two X symbols. Official CR effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// read 107.3a-b, 111.3-4, 118.9a/d, 121.2, 601.2b/f-h, 608.2g, 702.94a-b.
// The miracle announcement sets one X used for its alternative cost and the
// resolving token amount; each token is a 4/4 white Angel with flying.
func TestAuthoredEntreatTheAngelsMiracleScenario(t *testing.T) {
	t.Run("Entreat the Angels", func(t *testing.T) {
		def := authoredParagraphCard(t, "b349f018-c20b-48b0-9e65-d5fd56b24b88", "Entreat the Angels")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		log := &TurnLog{}
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)
		card, _ := putMiracleOnStack(t, g, engine, def, log)

		miracleOffers, xChoices := 0, 0
		agents := [game.NumPlayers]PlayerAgent{}
		agents[game.Player1] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			switch {
			case strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost"):
				miracleOffers++
				return []int{1}
			case req.Kind == game.ChoiceNumber && req.Prompt == "Choose X.":
				xChoices++
				return []int{2}
			default:
				return req.DefaultSelection
			}
		})

		engine.resolveTopOfStackWithChoices(g, agents, log)
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
			spell.XValue != 2 || spell.ManaSpentToCast != 4 ||
			g.Players[game.Player1].ManaPool.Total() != 0 || miracleOffers != 1 || xChoices != 1 {
			t.Fatalf("Entreat the Angels miracle cast = %+v; offers=%d X choices=%d",
				spell, miracleOffers, xChoices)
		}
		engine.resolveTopOfStackWithChoices(g, agents, log)

		tokens := 0
		for _, permanent := range g.Battlefield {
			if permanent == nil || !permanent.Token {
				continue
			}
			tokens++
			tokenDef := permanent.TokenDef
			if tokenDef == nil {
				t.Fatal("Angel token has no card definition")
			}
			face := tokenDef.CardFace
			if face.Name != "Angel" || !face.Power.Exists || face.Power.Val.Value != 4 ||
				!face.Toughness.Exists || face.Toughness.Val.Value != 4 ||
				!slices.Contains(face.Colors, color.White) || !slices.Contains(face.Types, types.Creature) ||
				!slices.Contains(face.Subtypes, types.Angel) || permanent.Controller != game.Player1 ||
				!hasKeyword(g, permanent, game.Flying) {
				t.Fatalf("created token does not match the Oracle Angel: %+v / %+v", permanent, face)
			}
		}
		if tokens != 2 || !g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatalf("Entreat made %d Angel tokens and spell in graveyard=%t; want two and true",
				tokens, g.Players[game.Player1].Graveyard.Contains(card))
		}
	})
}
