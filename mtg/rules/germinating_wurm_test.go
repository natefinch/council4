package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Germinating Wurm Oracle ID 8735c62d-1508-4bdc-a5d0-f7c68d892a5e, printing
// revision fcde173a-6314-4904-bddd-68b2ab1e4867 (EOE #187, released 2025-08-01):
// {4}{G}, Creature — Plant Wurm, 5/5. Oracle text: “When this creature enters,
// you gain 2 life. Warp {1}{G} (You may cast this card from your hand for its
// warp cost. Exile this creature at the beginning of the next end step, then
// you may cast it from exile on a later turn.)”
// Scryfall rulings URI
// https://api.scryfall.com/cards/fcde173a-6314-4904-bddd-68b2ab1e4867/rulings
// returned {"object":"list","has_more":false,"data":[]} on 2026-12-18.
// Official Wizards Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and read in the official document at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/source-review/MagicCompRules-20261106.txt):
// 702.185a gives Warp its hand-only alternative cost and, if paid, the next-end-
// step exile and later-turn cast permission; 601.2b/f-h govern choosing and
// paying that alternative cost. 603.1-2 define the triggered ability and make it
// trigger on entry, while 119.3 adjusts life when the effect grants it; 603.7a-c
// govern the delayed trigger's creation, one-shot timing and expected-zone
// check. 117.1a supplies ordinary noninstant casting timing. The scenario pays
// {1}{G} for Warp, gains 2 life on entry, exiles at the end step, then recasts
// for {4}{G} on a later turn and gains 2 life again.
const germinatingWurmTestOracleID = "8735c62d-1508-4bdc-a5d0-f7c68d892a5e"

func TestGerminatingWurm(t *testing.T) {
	t.Run("WarpAndLifeGain", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(germinatingWurmTestOracleID)
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Germinating Wurm" {
			t.Fatalf("Oracle ID lookup returned %q, want Germinating Wurm", def.Name)
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)
		startingLife := g.Players[game.Player1].Life

		card := addCardToHand(g, game.Player1, def)
		fuseAddMana(g, game.Player1, mana.C, mana.G)
		agents := warpAgents("Warp")
		if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), agents, &TurnLog{}) {
			t.Fatal("Germinating Wurm could not be cast from hand for Warp")
		}
		spell, ok := g.Stack.Peek()
		if !ok || !spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Warp cast = %+v, mana = %d; want {1}{G} paid",
				spell, g.Players[game.Player1].ManaPool.Total())
		}
		if g.Players[game.Player1].Life != startingLife {
			t.Fatal("Germinating Wurm gained life before it entered")
		}

		resolveStackWithTriggers(engine, g, agents)
		permanent := permanentForCard(g, card)
		if permanent == nil {
			t.Fatal("Germinating Wurm did not enter the battlefield")
		}
		if got := g.Players[game.Player1].Life; got != startingLife+2 {
			t.Fatalf("life after Warp entry = %d, want %d", got, startingLife+2)
		}

		blitzEndStep(engine, g)
		if g.Stack.Size() != 1 {
			t.Fatal("Warp did not trigger at the next end step")
		}
		resolveStackWithTriggers(engine, g, agents)
		if permanentForCard(g, card) != nil || !g.Players[game.Player1].Exile.Contains(card) {
			t.Fatal("Warp did not exile Germinating Wurm at the end step")
		}

		g.Turn.TurnNumber++
		setSorceryTiming(g, game.Player1)
		fuseAddMana(g, game.Player1, mana.C, mana.C, mana.C, mana.C, mana.G)
		recast := action.CastSpellFromZone(card, zone.Exile, nil, 0, nil)
		if !engine.applyActionWithChoices(g, game.Player1, recast, agents, &TurnLog{}) {
			t.Fatal("Germinating Wurm could not be cast from exile on a later turn")
		}
		spell, ok = g.Stack.Peek()
		if !ok || spell.Warped || spell.AlternativeCost != 0 ||
			g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("later cast = %+v, mana = %d; want normal {4}{G} cost",
				spell, g.Players[game.Player1].ManaPool.Total())
		}
		resolveStackWithTriggers(engine, g, agents)
		if permanentForCard(g, card) == nil {
			t.Fatal("Germinating Wurm did not return to the battlefield")
		}
		if got := g.Players[game.Player1].Life; got != startingLife+4 {
			t.Fatalf("life after later entry = %d, want %d", got, startingLife+4)
		}
	})
}
