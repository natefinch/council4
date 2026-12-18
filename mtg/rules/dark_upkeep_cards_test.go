package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Dark Tutelage, Oracle 0c6ce7c9-316b-4171-a8fa-ca26af1eecb7, printing
// 9ec3dd9f-3969-4fd7-97f7-e9868eb19a64, {2}{B} Enchantment: "At the beginning
// of your upkeep, reveal the top card of your library and put that card into
// your hand. You lose life equal to its mana value." Scryfall rulings
// https://api.scryfall.com/cards/9ec3dd9f-3969-4fd7-97f7-e9868eb19a64/rulings
// returned three rulings on retrieval 2026-12-18 (2010-08-15): printed mana
// symbols determine mana value, X is zero, and no symbols means zero.
// Wizards Comprehensive Rules effective 2026-11-06, official TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/source-review/MagicCompRules-20261106.txt):
// read 119.3, 202.3d-e, 503.1a, 603.2b, 608.2c, 701.20a-b, and 709.4b.
// These require an upkeep trigger to resolve its instructions in order: reveal
// does not move the card, the instruction then puts it into hand, and life loss
// uses its library mana value, combining split-card halves and treating X as 0.
func TestDarkTutelageRevealsSplitCardAndLosesCombinedManaValue(t *testing.T) {
	engine, g := castDarkUpkeepCard(t, "0c6ce7c9-316b-4171-a8fa-ca26af1eecb7", 1, 2, false)
	source := darkUpkeepPermanent(g, "Dark Tutelage")
	if source == nil {
		t.Fatal("Dark Tutelage did not resolve onto the battlefield")
	}
	revealed := addAssaultToLibrary(t, g)
	lifeBefore := g.Players[game.Player1].Life
	beginUpkeep(engine, g, game.Player1, simPassPolicies())
	requireUpkeepTrigger(t, g, source.ObjectID)
	resolveStackWithTriggers(engine, g, simPassPolicies())
	assertCardsMovedToHand(t, g, revealed)
	if lost := lifeBefore - g.Players[game.Player1].Life; lost != 5 {
		t.Fatalf("Dark Tutelage life lost %d, want split-card mana value 5", lost)
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Dark Confidant, Oracle 2068185c-1b50-47d0-aa3f-bf505d199428, printing
// 2520ab23-a068-4462-b261-2754409b4108, {1}{B}, 2/1 Creature — Human Wizard:
// "At the beginning of your upkeep, reveal the top card of your library and
// put that card into your hand. You lose life equal to its mana value."
// Scryfall rulings
// https://api.scryfall.com/cards/2520ab23-a068-4462-b261-2754409b4108/rulings
// returned two rulings on retrieval 2026-12-18 (2020-08-07, 2025-06-06), both
// specifying that X in a library card's cost is zero. Wizards Comprehensive
// Rules effective 2026-11-06, official TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/source-review/MagicCompRules-20261106.txt):
// read 119.3, 202.3d-e, 503.1a, 603.2b, 608.2c, 701.20a-b, and 709.4b.
// These require the upkeep ability to resolve in text order, move the revealed
// card only after revealing it, and lose life using the card's library mana
// value, including the combined mana value of a split card.
func TestDarkConfidantRevealsSplitCardAndLosesCombinedManaValue(t *testing.T) {
	engine, g := castDarkUpkeepCard(t, "2068185c-1b50-47d0-aa3f-bf505d199428", 1, 1, false)
	source := darkUpkeepPermanent(g, "Dark Confidant")
	if source == nil {
		t.Fatal("Dark Confidant did not resolve onto the battlefield")
	}
	revealed := addAssaultToLibrary(t, g)
	lifeBefore := g.Players[game.Player1].Life
	beginUpkeep(engine, g, game.Player1, simPassPolicies())
	requireUpkeepTrigger(t, g, source.ObjectID)
	resolveStackWithTriggers(engine, g, simPassPolicies())
	assertCardsMovedToHand(t, g, revealed)
	if lost := lifeBefore - g.Players[game.Player1].Life; lost != 5 {
		t.Fatalf("Dark Confidant life lost %d, want split-card mana value 5", lost)
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Darkstar Augur, Oracle 67d2a021-a042-4e5f-b6e4-39cb35514794, printing
// 1c603751-1e2b-4c8e-a8d2-5c0876e7254f, {2}{B}, 2/3 Creature — Bat Warlock:
// "Offspring {B} (You may pay an additional {B} as you cast this spell. If you
// do, when this creature enters, create a 1/1 token copy of it.)"
// "Flying"
// "At the beginning of your upkeep, reveal the top card of your library and
// put that card into your hand. You lose life equal to its mana value."
// Scryfall rulings
// https://api.scryfall.com/cards/1c603751-1e2b-4c8e-a8d2-5c0876e7254f/rulings
// returned ten rulings on retrieval 2026-12-18 (2024-07-26), including X=0 in
// a library card's mana value and that the offspring token copies its abilities
// but isn't cast and doesn't recursively create a token. Wizards Comprehensive
// Rules effective 2026-11-06, official TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/source-review/MagicCompRules-20261106.txt):
// read 118.8, 119.3, 202.3d-e, 503.1a, 601.2b/f/h, 603.2b, 603.4, 608.2c,
// 701.20a-b, 702.9b, 702.175a, 707.2, and 709.4b. These require the optional
// offspring cost to be announced and paid with the spell, its intervening-if
// condition to hold when its copied trigger resolves, the 1/1 token copy to
// inherit the Augur's flying/upkeep ability, and each upkeep resolution to
// reveal, move to hand, then lose the combined split-card mana value.
func TestDarkstarAugurOffspringCopyTriggersUpkeep(t *testing.T) {
	engine, g := castDarkUpkeepCard(t, "67d2a021-a042-4e5f-b6e4-39cb35514794", 2, 2, true)
	permanents := darkUpkeepPermanents(g, "Darkstar Augur")
	if len(permanents) != 2 {
		t.Fatalf("Darkstar Augur permanents = %d, want original and offspring token", len(permanents))
	}
	var source, token *game.Permanent
	for _, permanent := range permanents {
		if permanent.Token {
			token = permanent
		} else {
			source = permanent
		}
	}
	if source == nil || token == nil {
		t.Fatal("offspring cast did not leave one original and one token copy")
	}
	if !hasKeyword(g, source, game.Flying) || !hasKeyword(g, token, game.Flying) {
		t.Fatal("Darkstar Augur and its offspring copy should both have flying")
	}
	tokenDef, ok := permanentCardDef(g, token)
	if !ok || tokenDef.Power.Val.Value != 1 || tokenDef.Toughness.Val.Value != 1 {
		t.Fatalf("offspring token definition = %#v, want a 1/1 copy", tokenDef)
	}

	revealed := []id.ID{addAssaultToLibrary(t, g), addAssaultToLibrary(t, g)}
	lifeBefore := g.Players[game.Player1].Life
	beginUpkeep(engine, g, game.Player1, simPassPolicies())
	resolveStackWithTriggers(engine, g, simPassPolicies())
	assertCardsMovedToHand(t, g, revealed...)
	if lost := lifeBefore - g.Players[game.Player1].Life; lost != 10 {
		t.Fatalf("Darkstar Augur and its offspring copy life lost %d, want 10 for two split cards", lost)
	}
}

func castDarkUpkeepCard(t *testing.T, oracleID string, blackMana, genericMana int, payOffspring bool) (*Engine, *game.Game) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	definition, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup Oracle ID %s: %v", oracleID, err)
	}
	programs, err := cards.DefaultPrograms()
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, programs)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	spellID := addCardToHand(g, game.Player1, definition)
	g.Players[game.Player1].ManaPool.Add(mana.B, blackMana)
	g.Players[game.Player1].ManaPool.Add(mana.C, genericMana)
	setMainPhasePriority(g, game.Player1)

	cast := action.CastSpell(spellID, nil, 0, nil)
	if payOffspring {
		cast = action.CastOffspringSpell(spellID, nil, 0, nil)
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("casting %s failed", definition.Name)
	}
	resolveStackWithTriggers(engine, g, simPassPolicies())
	return engine, g
}

func addAssaultToLibrary(t *testing.T, g *game.Game) id.ID {
	t.Helper()
	splitCard := cards.NewDefaultRegistry().Lookup("Assault")
	if splitCard == nil {
		t.Fatal("registered Assault // Battery definition is missing")
	}
	return addCardToLibrary(g, game.Player1, splitCard)
}

func darkUpkeepPermanents(g *game.Game, name string) []*game.Permanent {
	var matching []*game.Permanent
	for _, permanent := range g.Battlefield {
		if definition, ok := permanentCardDef(g, permanent); ok && definition.Name == name {
			matching = append(matching, permanent)
		}
	}
	return matching
}

func darkUpkeepPermanent(g *game.Game, name string) *game.Permanent {
	permanents := darkUpkeepPermanents(g, name)
	if len(permanents) != 1 {
		return nil
	}
	return permanents[0]
}

func requireUpkeepTrigger(t *testing.T, g *game.Game, sourceID id.ID) {
	t.Helper()
	trigger, ok := g.Stack.Peek()
	if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != sourceID {
		t.Fatalf("upkeep stack object = %#v, want trigger from permanent %v", trigger, sourceID)
	}
}

func assertCardsMovedToHand(t *testing.T, g *game.Game, cardIDs ...id.ID) {
	t.Helper()
	for _, cardID := range cardIDs {
		if !g.Players[game.Player1].Hand.Contains(cardID) || g.Players[game.Player1].Library.Contains(cardID) {
			t.Fatalf("revealed card %v was not moved from library to hand", cardID)
		}
	}
}
