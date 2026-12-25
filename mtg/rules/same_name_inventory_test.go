package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

const (
	takeInventoryOracleID    = "925b3d1b-98cd-44f5-8aa0-e2b17df2808a"
	franticInventoryOracleID = "a7865331-4c53-46db-b2d7-7e5cb21b6b9d"
)

// Source review: Eldritch Moon #76, printing a3584150-4f09-4c15-b13e-707bd91b3004,
// Oracle 925b3d1b-98cd-44f5-8aa0-e2b17df2808a in pinned corpus SHA
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// "Draw a card, then draw cards equal to the number of cards named Take Inventory in your graveyard."
// Its Scryfall rulings URI
// https://api.scryfall.com/cards/a3584150-4f09-4c15-b13e-707bd91b3004/rulings
// returned one WotC ruling (has_more=false), published 2016-07-13: "Because
// Take Inventory is still on the stack as it’s resolving, that spell card isn’t
// in your graveyard and won’t affect the number of cards you draw."
// I read Wizards' official Comprehensive Rules effective 2026-09-25 (matching
// the corpus rules_edition), PDF https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf,
// SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659.
// CR 121.1-2 requires individual card draws, 201.2a defines same-name matching,
// and 307.1 plus 601.2a/f-h govern casting this sorcery and paying its cost.
// CR 608.2c requires following the printed instructions in order, 608.2h
// determines game information as each effect is applied, and 608.2m/n leave the
// resolving spell on the stack until its instructions finish and put it into its
// owner's graveyard only as the final part of resolution. Thus the spell itself
// is not counted by its graveyard-name instruction.
func TestTakeInventoryDrawsOneThenSameNameGraveyardCount(t *testing.T) {
	runSameNameInventoryScenario(t, takeInventoryOracleID, "Take Inventory", franticInventoryOracleID)
}

// Source review: Core Set 2021 #50, printing 8f14abb0-0e9f-448e-85d7-6cb71f756c56,
// Oracle a7865331-4c53-46db-b2d7-7e5cb21b6b9d in pinned corpus SHA
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// "Draw a card, then draw cards equal to the number of cards named Frantic Inventory in your graveyard."
// Its Scryfall rulings URI
// https://api.scryfall.com/cards/8f14abb0-0e9f-448e-85d7-6cb71f756c56/rulings
// returned one WotC ruling (has_more=false), published 2020-06-23: "Because
// Frantic Inventory is still on the stack while it's resolving, it doesn't count
// towards the number of cards you draw."
// I read Wizards' official Comprehensive Rules effective 2026-09-25 (matching
// the corpus rules_edition), PDF https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf,
// SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659.
// CR 121.1-2 requires individual card draws, 201.2a defines same-name matching,
// and 304.1 plus 601.2a/f-h govern casting this instant and paying its cost.
// CR 608.2c requires following the printed instructions in order, 608.2h
// determines game information as each effect is applied, and 608.2m/n leave the
// resolving spell on the stack until its instructions finish and put it into its
// owner's graveyard only as the final part of resolution. Thus the spell itself
// is not counted by its graveyard-name instruction.
func TestFranticInventoryDrawsOneThenSameNameGraveyardCount(t *testing.T) {
	runSameNameInventoryScenario(t, franticInventoryOracleID, "Frantic Inventory", takeInventoryOracleID)
}

func runSameNameInventoryScenario(t *testing.T, oracleID, name, otherInventoryOracleID string) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact Oracle ID lookup returned %q, want %q", def.Name, name)
	}
	otherInventory, err := registry.LookupOracleID(otherInventoryOracleID)
	if err != nil {
		t.Fatalf("other inventory exact registry lookup failed: %v", err)
	}
	if otherInventory.Name == name {
		t.Fatalf("other inventory lookup unexpectedly returned %q", name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	for range 2 {
		addCardToGraveyard(g, game.Player1, def)
	}
	addCardToGraveyard(g, game.Player1, otherInventory)
	addCardToGraveyard(g, game.Player2, def)
	spellID := addCardToHand(g, game.Player1, def)
	for i := range 8 {
		addCardToLibrary(g, game.Player1, &game.CardDef{
			CardFace: game.CardFace{Name: fmt.Sprintf("Inventory library card %d", i)},
		})
	}

	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player1)
	engine := NewEngine(nil)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
		t.Fatalf("%s failed to cast for its printed {1}{U} cost", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana after paying its {1}{U} cost, want 0", name, got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if got := g.Players[game.Player1].Hand.Size(); got != 3 {
		t.Fatalf("%s hand size after resolving with two prior same-name cards = %d, want 3 draws", name, got)
	}
	if got := g.Players[game.Player1].Library.Size(); got != 5 {
		t.Fatalf("%s library size after resolution = %d, want 5", name, got)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not enter its owner's graveyard after resolution", name)
	}
}
