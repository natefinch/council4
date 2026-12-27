package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Balustrade Wurm, Oracle ID 2dd32fec-5bc3-4cc0-a9b4-814229a64914,
// printing 76610e6e-b60f-494f-bb11-68371eb494f2, Oracle text (three
// paragraphs): “This spell can't be countered.”; “Trample, haste”; and
// “Delirium — {2}{G}{G}: Return this card from your graveyard to the
// battlefield with a finality counter on it. Activate only if there are four
// or more card types among cards in your graveyard and only as a sorcery.”
// Scryfall rulings URL
// https://api.scryfall.com/cards/76610e6e-b60f-494f-bb11-68371eb494f2/rulings
// returned four WotC rulings dated 2024-09-20. They explain that a finality
// counter exiles a permanent instead of putting it into a graveyard from the
// battlefield (but doesn't replace other destinations), grants no abilities,
// still works if the permanent loses abilities, and is redundant in multiples.
// Official Comprehensive Rules effective November 6, 2026, verified via
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 113.6g (spell-specific can't-be-countered functions on the stack), 113.6m
// (an activated ability that moves its source out of a zone functions only
// there), 113.7a and 602.2/2a-b (the activated ability is independent on the
// stack and its cost is paid during activation), 117.1a and 602.5d (sorcery
// timing), 118.3 (a cost must be paid fully), 205.2a (card types), 400.2/400.7
// (graveyards are public and zone changes create new objects), 702.10a and
// 702.19a (haste and trample), 122.1/122.1h and 122.6/122.6a (finality's
// graveyard replacement and counters given as a permanent enters), and 122.2
// (counters do not persist across zone changes). These require the sorcery-
// speed graveyard activation to pay {2}{G}{G}, test four distinct graveyard
// card types, return the source creature with one finality counter, and keep
// Balustrade Wurm's spell-only uncounterability and creature keywords.
//
// Resurrected Cultist, Oracle ID 8b6d37a7-a88e-45dd-b45e-642a44caaf05,
// printing e41bd259-e81f-432a-bebf-4c6534f23db7: “Delirium — {2}{B}{B}:
// Return this card from your graveyard to the battlefield with a finality
// counter on it. Activate only if there are four or more card types among
// cards in your graveyard and only as a sorcery. (If a creature with a
// finality counter on it would die, exile it instead.)” Scryfall rulings URL
// https://api.scryfall.com/cards/e41bd259-e81f-432a-bebf-4c6534f23db7/rulings
// returned four WotC rulings dated 2024-09-20, with the same finality
// clarifications above; they establish that the counter applies to any
// permanent, not only creatures. The same official rules passages above
// govern this activation and entry: it pays {2}{B}{B}, requires four distinct
// card types in its controller's graveyard, and returns with one finality
// counter.

func TestBalustradeWurmDeliriumReturnsWithFinality(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("2dd32fec-5bc3-4cc0-a9b4-814229a64914")
	if err != nil {
		t.Fatalf("exact Balustrade Wurm lookup failed: %v", err)
	}
	if def.Name != "Balustrade Wurm" {
		t.Fatalf("Oracle ID lookup returned %q, want Balustrade Wurm", def.Name)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	spell := castUncounterableScenarioSpell(t, engine, g, game.Player1, def)
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Balustrade Wurm did not pay {3}{G}{G}")
	}
	if attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player2, spell) {
		t.Fatal("Balustrade Wurm's creature spell was countered")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	wurm, ok := findPermanentByCardID(g, spell.SourceID)
	if !ok {
		t.Fatal("Balustrade Wurm did not resolve")
	}
	if !hasKeyword(g, wurm, game.Trample) || !hasKeyword(g, wurm, game.Haste) {
		t.Fatal("Balustrade Wurm did not have trample and haste")
	}
	if !movePermanentToZone(g, wurm, zone.Graveyard) {
		t.Fatal("Balustrade Wurm could not be moved to its graveyard")
	}

	addDeliriumTypeCard(g, game.Player1, "Delirium artifact", types.Artifact)
	addDeliriumTypeCard(g, game.Player1, "Delirium enchantment", types.Enchantment)
	setMainPhasePriority(g, game.Player1)
	activation := action.ActivateAbility(spell.SourceID, 0, nil, 0)
	if containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("Balustrade Wurm's ability was legal with only three graveyard card types")
	}
	addDeliriumTypeCard(g, game.Player1, "Delirium instant", types.Instant)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("Balustrade Wurm's ability was not legal with four card types and {2}{G}{G}")
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatal("Balustrade Wurm's delirium ability did not activate")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Balustrade Wurm's ability did not pay {2}{G}{G}")
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell.SourceID) {
		t.Fatal("Balustrade Wurm left the graveyard before its ability resolved")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	returned, ok := findPermanentByCardID(g, spell.SourceID)
	if !ok || returned.Controller != game.Player1 {
		t.Fatal("Balustrade Wurm's ability did not return it under its controller's control")
	}
	if returned.Counters.Get(counter.Finality) != 1 {
		t.Fatalf("Balustrade Wurm entered with %d finality counters, want 1", returned.Counters.Get(counter.Finality))
	}
	if !hasKeyword(g, returned, game.Trample) || !hasKeyword(g, returned, game.Haste) {
		t.Fatal("returned Balustrade Wurm did not have trample and haste")
	}
}

func TestResurrectedCultistDeliriumReturnsWithFinality(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("8b6d37a7-a88e-45dd-b45e-642a44caaf05")
	if err != nil {
		t.Fatalf("exact Resurrected Cultist lookup failed: %v", err)
	}
	if def.Name != "Resurrected Cultist" {
		t.Fatalf("Oracle ID lookup returned %q, want Resurrected Cultist", def.Name)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	cultistID := addCardToGraveyard(g, game.Player1, def)
	addDeliriumTypeCard(g, game.Player1, "Delirium artifact", types.Artifact)
	addDeliriumTypeCard(g, game.Player1, "Delirium enchantment", types.Enchantment)
	setMainPhasePriority(g, game.Player1)
	activation := action.ActivateAbility(cultistID, 0, nil, 0)
	if containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("Resurrected Cultist's ability was legal with only three graveyard card types")
	}
	addDeliriumTypeCard(g, game.Player1, "Delirium instant", types.Instant)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.B, 2)
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("Resurrected Cultist's ability was not legal with four card types and {2}{B}{B}")
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatal("Resurrected Cultist's delirium ability did not activate")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Resurrected Cultist's ability did not pay {2}{B}{B}")
	}
	if !g.Players[game.Player1].Graveyard.Contains(cultistID) {
		t.Fatal("Resurrected Cultist left the graveyard before its ability resolved")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	returned, ok := findPermanentByCardID(g, cultistID)
	if !ok || returned.Controller != game.Player1 {
		t.Fatal("Resurrected Cultist's ability did not return it under its controller's control")
	}
	if returned.Counters.Get(counter.Finality) != 1 {
		t.Fatalf("Resurrected Cultist entered with %d finality counters, want 1", returned.Counters.Get(counter.Finality))
	}
}

func addDeliriumTypeCard(g *game.Game, player game.PlayerID, name string, cardType types.Card) {
	addCardToGraveyard(g, player, &game.CardDef{CardFace: game.CardFace{
		Name:  name,
		Types: []types.Card{cardType},
	}})
}
