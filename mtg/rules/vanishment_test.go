package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Vanishment, Oracle a2ae1a1b-5c4f-46ed-90da-bd50ca914e7c,
// printing dece40c1-790c-4471-a790-1d356b345603; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Oracle: {4}{U} Instant; “Put target nonland permanent on top of its owner's
// library. Miracle {U} (You may cast this card for its miracle cost when you
// draw it if it's the first card you drew this turn.)”
// Scryfall rulings URL https://api.scryfall.com/cards/dece40c1-790c-4471-a790-1d356b345603/rulings
// returned an empty data list on 2026-12-25. Official CR effective November 6,
// 2026: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// read 115.1a, 118.9a/d, 400.7, 601.2b/c/f-i, 608.2b/g, 702.94a-b. These require
// selecting a nonland target at cast time, rechecking it on resolution, moving
// that exact permanent card into its owner's library, and casting the miracle
// only while its linked trigger resolves.
func TestAuthoredVanishmentMiracleScenario(t *testing.T) {
	t.Run("Vanishment", func(t *testing.T) {
		def := authoredParagraphCard(t, "a2ae1a1b-5c4f-46ed-90da-bd50ca914e7c", "Vanishment")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		log := &TurnLog{}
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)

		nonland := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Target nonland creature", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		landCreature := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Untargetable land creature", Types: []types.Card{types.Creature, types.Land},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Existing library card"}})
		card, _ := putMiracleOnStack(t, g, engine, def, log)
		target := game.PermanentTarget(nonland.ObjectID)
		landTarget := game.PermanentTarget(landCreature.ObjectID)
		miracleOffers, targetChoices := 0, 0
		agents := [game.NumPlayers]PlayerAgent{}
		agents[game.Player1] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			switch {
			case strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost"):
				miracleOffers++
				return []int{1}
			case req.Kind == game.ChoiceTarget:
				targetChoices++
				selected := -1
				for _, option := range req.Options {
					if slices.Equal(option.Targets, []game.Target{target}) {
						selected = option.Index
					}
					if slices.Equal(option.Targets, []game.Target{landTarget}) {
						t.Fatal("a land creature was offered for Vanishment's nonland target")
					}
				}
				if selected < 0 {
					t.Fatal("Vanishment did not offer the legal nonland creature")
				}
				return []int{selected}
			default:
				return req.DefaultSelection
			}
		})

		engine.resolveTopOfStackWithChoices(g, agents, log)
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
			!slices.Equal(spell.Targets, []game.Target{target}) || spell.ManaSpentToCast != 1 ||
			miracleOffers != 1 || targetChoices != 1 {
			t.Fatalf("Vanishment miracle cast = %+v; offers=%d targets=%d", spell, miracleOffers, targetChoices)
		}
		engine.resolveTopOfStackWithChoices(g, agents, log)
		if permanentForCard(g, nonland.CardInstanceID) != nil ||
			!g.Players[game.Player2].Library.Contains(nonland.CardInstanceID) {
			t.Fatal("Vanishment did not move the target out of the battlefield into its owner's library")
		}
		if !engine.drawCardWithReplacements(g, game.Player2, agents, log, false) ||
			!g.Players[game.Player2].Hand.Contains(nonland.CardInstanceID) {
			t.Fatal("the targeted permanent was not on top of its owner's library")
		}
		if !g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatal("resolved Vanishment did not go to its owner's graveyard")
		}
	})
}
