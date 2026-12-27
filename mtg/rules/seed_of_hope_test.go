package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Seed of Hope, Oracle ID 863d6607-912b-4186-9874-87d5473ec481,
// pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing/revision 084a8b94-0c5d-41e0-88e4-fe91ab92c09d; Scryfall record
// https://api.scryfall.com/cards/084a8b94-0c5d-41e0-88e4-fe91ab92c09d, retrieved
// 2026-12-27, confirms the same text. Its rulings URL
// https://api.scryfall.com/cards/084a8b94-0c5d-41e0-88e4-fe91ab92c09d/rulings
// returned an empty data list on 2026-12-27. Official Comprehensive Rules,
// effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 601.2f-i (pay {G} when casting), 110.4a (permanent-card types), 701.17a-c
// (mill from the top, mill as many as possible, and find publicly moved milled
// cards), 608.2c-d (follow effect order and make resolution choices), 119.3
// (+2 life), and 121.5 (putting a card into hand is not drawing).
func TestAuthoredSeedOfHopeScenario(t *testing.T) {
	t.Run("Seed of Hope", func(t *testing.T) {
		runMillRecoverPermanentAndGainLife(t, "Seed of Hope", authored.SeedOfHope.Programs, authored.SeedOfHope.New())
	})
}

func runMillRecoverPermanentAndGainLife(t *testing.T, cardName string, programs []cardprogram.Program, spellDef *game.CardDef) {
	t.Helper()
	catalog, err := cardprogram.NewCatalog(programs)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, catalog)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	spellID := addCardToHand(g, game.Player1, spellDef)
	milledInstant := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Milled instant", Types: []types.Card{types.Instant},
	}})
	milledEnchantment := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Milled enchantment", Types: []types.Card{types.Enchantment},
	}})
	priorGraveyardPermanent := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Not milled", Types: []types.Card{types.Creature},
	}})
	beforeLife := g.Players[game.Player1].Life
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for {G}", cardName)
	}
	stackedSpell, ok := g.Stack.Peek()
	if !ok || stackedSpell.ManaSpentToCast != 1 {
		t.Fatalf("%s was not cast with its {G} cost paid: spell=%+v", cardName, stackedSpell)
	}

	agents := [game.NumPlayers]PlayerAgent{
		game.Player1: scriptedChoiceAgent{answer: []int{0}},
	}
	log := &TurnLog{}
	engine.resolveTopOfStackWithChoices(g, agents, log)

	if len(log.Choices) != 1 {
		t.Fatalf("resolution choices = %d, want one optional permanent-card choice", len(log.Choices))
	}
	choice := log.Choices[0]
	if choice.Request.Player != game.Player1 || choice.Request.Kind != game.ChoiceResolution ||
		choice.Request.MinChoices != 0 || choice.Request.MaxChoices != 1 ||
		len(choice.Request.Options) != 1 || len(choice.Selected) != 1 {
		t.Fatalf("permanent choice = %+v, want one option from only the milled permanent cards", choice)
	}
	if !g.Players[game.Player1].Hand.Contains(milledEnchantment) {
		t.Fatal("the milled permanent was not put into hand")
	}
	if !g.Players[game.Player1].Graveyard.Contains(milledInstant) ||
		!g.Players[game.Player1].Graveyard.Contains(priorGraveyardPermanent) {
		t.Fatal("the nonpermanent milled card or unrelated graveyard permanent moved")
	}
	if g.Players[game.Player1].Library.Size() != 0 {
		t.Fatal("the top two library cards were not milled")
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatal("the resolving instant was not put into its graveyard")
	}
	if got := g.Players[game.Player1].Life; got != beforeLife+2 {
		t.Fatalf("life total = %d, want %d", got, beforeLife+2)
	}
}
