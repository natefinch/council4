package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Zephyrim, Oracle d29551ab-e314-4872-9fc5-fe9a442dc8a9,
// printing f78f5b9a-bd80-41e9-873e-826628dc44a7; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Oracle: {3}{W} 3/3 Human Warrior; “Squad {2} (As an additional cost to cast
// this spell, you may pay {2} any number of times. When this creature enters,
// create that many tokens that are copies of it.) Flying, vigilance. Miracle
// {1}{W} (You may cast this card for its miracle cost when you draw it if it's
// the first card you drew this turn.)”
// Scryfall rulings URL https://api.scryfall.com/cards/f78f5b9a-bd80-41e9-873e-826628dc44a7/rulings
// returned 17 WotC rulings on 2026-12-25; they specifically confirm that a
// miracle cast may also pay Squad, that the paid count determines copied tokens,
// and that countered spells do not trigger Squad. Official CR effective
// November 6, 2026: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// read 107.3a, 111.3-4, 118.9a/d, 400.7d, 601.2b/f-h, 603.6a, 608.2g,
// 702.94a-b, 702.157a-b and 707.2/2a. They require the optional Squad cost to
// be paid in addition to Miracle and the resulting entry trigger to create the
// paid number of creature copies with the original copiable characteristics.
func TestAuthoredZephyrimMiracleSquadScenario(t *testing.T) {
	t.Run("Zephyrim", func(t *testing.T) {
		def := authoredParagraphCard(t, "d29551ab-e314-4872-9fc5-fe9a442dc8a9", "Zephyrim")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		log := &TurnLog{}
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		card, _ := putMiracleOnStack(t, g, engine, def, log)

		miracleOffers, squadChoices := 0, 0
		agents := [game.NumPlayers]PlayerAgent{}
		agents[game.Player1] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			switch {
			case strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost"):
				miracleOffers++
				return []int{1}
			case req.Kind == game.ChoiceNumber && strings.HasPrefix(req.Prompt, "Choose how many times to pay squad"):
				squadChoices++
				return []int{1}
			default:
				return req.DefaultSelection
			}
		})

		engine.resolveTopOfStackWithChoices(g, agents, log)
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
			spell.ManaSpentToCast != 4 || len(spell.SquadCounts) != 1 || spell.SquadCounts[0] != 1 ||
			g.Players[game.Player1].ManaPool.Total() != 0 || miracleOffers != 1 || squadChoices != 1 {
			t.Fatalf("Zephyrim miracle/Squad cast = %+v; offers=%d Squad choices=%d",
				spell, miracleOffers, squadChoices)
		}
		engine.resolveTopOfStackWithChoices(g, agents, log)
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
			t.Fatal("the entering Zephyrim did not produce exactly one Squad trigger")
		}
		engine.resolveTopOfStackWithChoices(g, agents, log)

		originals, tokens := 0, 0
		for _, permanent := range g.Battlefield {
			if permanent == nil {
				continue
			}
			if permanent.CardInstanceID == card {
				originals++
			} else if permanent.Token {
				tokens++
			}
			cardDef := permanent.TokenDef
			if cardDef == nil {
				instance, exists := g.GetCardInstance(permanent.CardInstanceID)
				if !exists || instance.Def == nil {
					t.Fatal("Zephyrim permanent has no card definition")
				}
				cardDef = instance.Def
			}
			if !cardDef.CardFace.Power.Exists || cardDef.CardFace.Power.Val.Value != 3 ||
				!cardDef.CardFace.Toughness.Exists || cardDef.CardFace.Toughness.Val.Value != 3 ||
				!hasKeyword(g, permanent, game.Flying) || !hasKeyword(g, permanent, game.Vigilance) {
				t.Fatalf("Zephyrim or its Squad copy lost its 3/3, flying, or vigilance: %+v", permanent)
			}
			if permanent.Controller != game.Player1 || !slices.Contains(cardDef.CardFace.Types, types.Creature) ||
				!slices.Contains(cardDef.CardFace.Subtypes, types.Human) ||
				!slices.Contains(cardDef.CardFace.Subtypes, types.Warrior) {
				t.Fatalf("Zephyrim copy does not retain the creature's characteristics: %+v", permanent)
			}
		}
		if originals != 1 || tokens != 1 || !g.Stack.IsEmpty() {
			t.Fatalf("Zephyrim battlefield has %d originals, %d Squad copies, stack empty=%t; want 1, 1, true",
				originals, tokens, g.Stack.IsEmpty())
		}
	})
}
