package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

const bygoneColossusOracleID = "1bd584d5-4e11-428c-b51e-462e4292b07f"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Bygone Colossus Oracle ID 1bd584d5-4e11-428c-b51e-462e4292b07f, printing
// revision 4bb8f2ef-4398-4a07-9130-5005356a3b4a (EOE #235, released 2025-08-01):
// {9}, Artifact Creature — Robot Giant, 9/9. “Warp {3} (You may cast this card
// from your hand for its warp cost. Exile this creature at the beginning of
// the next end step, then you may cast it from exile on a later turn.)”
// Scryfall rulings URI
// https://api.scryfall.com/cards/4bb8f2ef-4398-4a07-9130-5005356a3b4a/rulings
// returned {"object":"list","has_more":false,"data":[]} on 2026-12-16.
// Official Wizards Comprehensive Rules, effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 702.185a (Warp's hand-only alternative cost, next-end-step exile, and later
// cast permission); 601.2b/f-h and 601.3 (selecting and paying an alternative
// cost and needing permission to cast); 117.1a (ordinary noninstant timing);
// 603.7a-c (creation, one-shot timing, and the expected-zone condition for a
// delayed trigger). The scenario pays {3} for Warp, exiles the resulting
// permanent at the next end step, then casts it from exile on a later turn for
// its normal {9} cost.
func TestBygoneColossusWarpThenLaterCast(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(bygoneColossusOracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Bygone Colossus" {
		t.Fatalf("Oracle ID lookup returned %q, want Bygone Colossus", def.Name)
	}

	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	card := addCardToHand(g, game.Player1, def)
	fuseAddMana(g, game.Player1, mana.C, mana.C, mana.C)
	agents := warpAgents("Warp")

	if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), agents, &TurnLog{}) {
		t.Fatal("Bygone Colossus could not be cast from hand for Warp")
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Warp cast = %+v, mana = %d; want {3} paid",
			spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, agents)

	colossus := permanentForCard(g, card)
	if colossus == nil || effectivePower(g, colossus) != 9 {
		t.Fatal("Warped Bygone Colossus did not resolve as a 9-power permanent")
	}
	if toughness, ok := effectiveToughness(g, colossus); !ok || toughness != 9 {
		t.Fatalf("Bygone Colossus toughness = %d, want 9", toughness)
	}

	blitzEndStep(engine, g)
	if g.Stack.Size() != 1 || permanentForCard(g, card) != colossus {
		t.Fatal("Warp did not trigger at the next end step while the permanent remained")
	}
	resolveStackWithTriggers(engine, g, agents)
	if permanentForCard(g, card) != nil ||
		!g.Players[game.Player1].Exile.Contains(card) ||
		g.Players[game.Player1].Exile.IsFaceDown(card) {
		t.Fatal("Warp did not exile Bygone Colossus face up")
	}

	g.Turn.TurnNumber++
	setSorceryTiming(g, game.Player1)
	fuseAddMana(g, game.Player1,
		mana.C, mana.C, mana.C, mana.C, mana.C, mana.C, mana.C, mana.C, mana.C)
	recast := action.CastSpellFromZone(card, zone.Exile, nil, 0, nil)
	if !engine.applyActionWithChoices(g, game.Player1, recast, agents, &TurnLog{}) {
		t.Fatal("Bygone Colossus could not be cast from exile on a later turn")
	}
	spell, ok = g.Stack.Peek()
	if !ok || spell.Warped || spell.AlternativeCost != 0 ||
		g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("later cast = %+v, mana = %d; want normal {9} cost",
			spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, agents)

	colossus = permanentForCard(g, card)
	if colossus == nil || effectivePower(g, colossus) != 9 {
		t.Fatal("normal later cast did not return Bygone Colossus to the battlefield")
	}
	blitzEndStep(engine, g)
	if g.Stack.Size() != 0 || permanentForCard(g, card) != colossus {
		t.Fatal("the normal later cast incorrectly scheduled another Warp exile")
	}
}
