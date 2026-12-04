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
// Electro's Bolt Oracle ID e9222f89-e495-4502-bb0c-f5e802686b01, printing
// revision 25fe063f-35e4-4fca-9889-06834a8ef9b9. Exact Scryfall card data
// retrieved 2026-12-03 from
// https://api.scryfall.com/cards/25fe063f-35e4-4fca-9889-06834a8ef9b9
// confirms Sorcery {2}{R}: "Electro's Bolt deals 4 damage to target creature.
// Mayhem {1}{R} (You may cast this card from your graveyard for {1}{R} if you
// discarded it this turn. Timing rules still apply.)". Its exact-printing
// rulings at
// https://api.scryfall.com/cards/25fe063f-35e4-4fca-9889-06834a8ef9b9/rulings
// returned HTTP 200 with two rulings: Mayhem is an alternative cost for a
// card discarded that turn and additional costs still apply; normal timing
// rules still apply to Mayhem casts.
// Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 702.187a-c, 118.9/118.9a-d, 601.2b/c/f-h, 601.3, 307.1, 115.1a,
// 608.2b and 120.2b: Mayhem permits casting this discarded graveyard object
// for its alternative cost while ordinary sorcery timing still applies;
// announce its creature target and pay the selected total cost, then deal
// four damage to that creature if it remains legal on resolution.
func TestElectroSBoltMayhemCastFromGraveyardDealsFourDamage(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def, err := cards.NewDefaultRegistry().LookupOracleID("e9222f89-e495-4502-bb0c-f5e802686b01")
	if err != nil || def == nil || def.Name != "Electro's Bolt" {
		t.Fatalf("registered Electro's Bolt lookup = %v, %v", def, err)
	}
	cardID := addCardToHand(g, game.Player1, def)
	if !discardCardFromHand(g, game.Player1, cardID) {
		t.Fatal("could not discard Electro's Bolt to establish Mayhem eligibility")
	}
	target := addCreatureWithPowerToughness(g, game.Player2, 5, 5)
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.R, 1)
	player.ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)

	cast := action.CastSpellFromZone(cardID, zone.Graveyard,
		[]game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Electro's Bolt was not offered for its {1}{R} Mayhem cost after being discarded this turn")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Electro's Bolt from the graveyard for Mayhem")
	}
	spell, ok := g.Stack.Peek()
	if !ok {
		t.Fatal("Electro's Bolt was not put on the stack")
	}
	if player.ManaPool.Total() != 0 || spell.SourceZone != zone.Graveyard ||
		spell.AlternativeCost != 1 {
		t.Fatalf("wrong Mayhem payment or source: spell=%+v remaining mana=%d",
			spell, player.ManaPool.Total())
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if target.MarkedDamage != 4 {
		t.Fatalf("target creature has %d marked damage, want 4", target.MarkedDamage)
	}
	if !player.Graveyard.Contains(cardID) || player.Exile.Contains(cardID) {
		t.Fatal("Electro's Bolt did not return to the graveyard on resolution")
	}
}
