package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Oracle ID 78260893-c443-44c8-ab45-ce86ef347d98, printing
// 804458a2-5376-462d-a2cd-fa596750c0aa; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Scryfall record fetched 2026-12-24 from
// https://api.scryfall.com/cards/804458a2-5376-462d-a2cd-fa596750c0aa:
// {4}{R}{R} Instant; “Thunderous Wrath deals 5 damage to any target. Miracle
// {R} (You may cast this card for its miracle cost when you draw it if it's
// the first card you drew this turn.)”. The matching rulings endpoint,
// https://api.scryfall.com/cards/804458a2-5376-462d-a2cd-fa596750c0aa/rulings,
// returned an empty data list on 2026-12-24.
// Official Wizards Comprehensive Rules effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 117.1, 118.9a-d, 121.2, 601.2a-b/f-i, 603.11, 608.2g, 701.20a,
// and 702.94a-b. Miracle offers the reveal only for the first individual
// draw of the turn; revealing links this card to a trigger and keeps it
// revealed until it leaves hand or that trigger resolves/leaves the stack.
// During trigger resolution its controller may cast this card for {R}, using
// the ordinary target and cost steps without receiving priority; the spell
// then deals five damage to its legal target.
func TestThunderousWrathScenario(t *testing.T) {
	t.Run("Thunderous Wrath", func(t *testing.T) {
		const oracleID = "78260893-c443-44c8-ab45-ce86ef347d98"
		def := authoredParagraphCard(t, oracleID, "Thunderous Wrath")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		log := &TurnLog{}
		card := addCardToLibrary(g, game.Player1, def)
		target := game.PlayerTarget(game.Player2)
		targetLifeBefore := g.Players[game.Player2].Life
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)

		reveals, miracleCasts, targetChoices := 0, 0, 0
		var agents [game.NumPlayers]PlayerAgent
		agents[game.Player1] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			switch {
			case strings.HasPrefix(req.Prompt, "Reveal the drawn card for miracle"):
				reveals++
				return []int{1}
			case strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost"):
				miracleCasts++
				return []int{1}
			case req.Kind == game.ChoiceTarget:
				targetChoices++
				for _, option := range req.Options {
					if slices.Equal(option.Targets, []game.Target{target}) {
						return []int{option.Index}
					}
				}
				t.Fatalf("Thunderous Wrath did not offer the chosen player as a legal target: %+v", req)
			}
			return req.DefaultSelection
		})

		if !engine.drawCardWithReplacements(g, game.Player1, agents, log, false) ||
			!g.Players[game.Player1].Hand.Contains(card) || reveals != 1 {
			t.Fatal("the first draw did not offer and reveal Thunderous Wrath for Miracle")
		}
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
			t.Fatal("revealing Thunderous Wrath did not create its Miracle trigger")
		}
		engine.resolveTopOfStackWithChoices(g, agents, log)
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
			!slices.Equal(spell.Targets, []game.Target{target}) ||
			spell.ManaSpentToCast != 1 || g.Players[game.Player1].ManaPool.Total() != 0 ||
			g.Players[game.Player1].Hand.Contains(card) ||
			miracleCasts != 1 || targetChoices != 1 {
			t.Fatalf("Miracle cast = %+v; reveal offers=%d, cast offers=%d, target choices=%d",
				spell, reveals, miracleCasts, targetChoices)
		}

		engine.resolveTopOfStackWithChoices(g, agents, log)
		if g.Players[game.Player2].Life != targetLifeBefore-5 ||
			!g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatalf("Thunderous Wrath result: target life=%d from %d, in graveyard=%t; want five damage and true",
				g.Players[game.Player2].Life, targetLifeBefore, g.Players[game.Player1].Graveyard.Contains(card))
		}
	})
}
