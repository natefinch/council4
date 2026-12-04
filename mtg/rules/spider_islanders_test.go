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
// Spider-Islanders Oracle ID 2d1a15dc-3123-4425-b036-a3b5a83fcdf8, printing
// revision c9132e45-4ddb-4565-ac45-86f1ecc6230d. Exact Scryfall card data
// retrieved 2026-12-04 from
// https://api.scryfall.com/cards/c9132e45-4ddb-4565-ac45-86f1ecc6230d
// confirms {3}{R} Creature — Spider Horror Citizen, 4/3, with "Mayhem {1}{R}
// (You may cast this card from your graveyard for {1}{R} if you discarded it
// this turn. Timing rules still apply.)". Its exact-printing rulings at
// https://api.scryfall.com/cards/c9132e45-4ddb-4565-ac45-86f1ecc6230d/rulings
// returned HTTP 200 with two WotC rulings dated 2025-09-19: ordinary timing
// rules still apply (including not casting a creature Mayhem spell during an
// opponent's turn merely because it was discarded then); Mayhem is an
// alternative cost for this card discarded this turn, and additional costs
// still apply. Raw card and full rulings responses are retained under
// .cardwork/sources/spider-islanders-{card,rulings}.json.
// Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 400.7; 601.2a-b/e-i and 601.3; 118.9/118.9a-d; 302.2; and
// 702.187a-c. They require a Mayhem permission for only the same card discarded
// this turn, use one alternative cost instead of the printed mana cost under
// ordinary cast/payment rules, and put a resolving creature spell onto the
// battlefield. The scenario below exercises that complete route.
func TestSpiderIslandersMayhemCastFromGraveyardEntersBattlefield(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("2d1a15dc-3123-4425-b036-a3b5a83fcdf8")
	if err != nil || def == nil || def.Name != "Spider-Islanders" {
		t.Fatalf("registered Spider-Islanders lookup = %v, %v", def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	if !discardCardFromHand(g, game.Player1, cardID) {
		t.Fatal("could not discard Spider-Islanders to establish Mayhem eligibility")
	}
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.R, 1)
	player.ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)

	cast := action.CastSpellFromZone(cardID, zone.Graveyard, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Spider-Islanders was not offered for its {1}{R} Mayhem cost after being discarded this turn")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Spider-Islanders from the graveyard for Mayhem")
	}
	spell, ok := g.Stack.Peek()
	if !ok || player.ManaPool.Total() != 0 || spell.SourceZone != zone.Graveyard ||
		spell.AlternativeCost != 1 || spellCastEvents(g, spell.ID) != 1 {
		t.Fatalf("wrong Mayhem payment, source, or cast event: spell=%+v remaining mana=%d", spell, player.ManaPool.Total())
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	var spiderIslanders *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			spiderIslanders = permanent
			break
		}
	}
	if spiderIslanders == nil {
		t.Fatal("Spider-Islanders did not enter the battlefield after the Mayhem spell resolved")
	}
	if spiderIslanders.Controller != game.Player1 || permanentEffectiveName(g, spiderIslanders) != "Spider-Islanders" ||
		effectivePower(g, spiderIslanders) != 4 {
		t.Fatalf("resolved Spider-Islanders permanent = %+v, name=%q power=%d; want the 4/3 under its caster's control",
			spiderIslanders, permanentEffectiveName(g, spiderIslanders), effectivePower(g, spiderIslanders))
	}
	if toughness, ok := effectiveToughness(g, spiderIslanders); !ok || toughness != 3 {
		t.Fatalf("resolved Spider-Islanders toughness = %d (defined=%t), want 3", toughness, ok)
	}
}
