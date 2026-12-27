package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Firestorm Oracle ID 157813c8-af83-41b5-9ffb-4abd167c1bfc, printing
// e674aa8a-668a-4345-95ee-73a0b87bbcb1 (Weatherlight #101), {R}, Instant.
// Exact Oracle text: "As an additional cost to cast this spell, discard X
// cards. Firestorm deals X damage to each of X targets." Its current Scryfall
// rulings endpoint
// https://api.scryfall.com/cards/e674aa8a-668a-4345-95ee-73a0b87bbcb1/rulings
// retrieved 2026-12-26 and returned all three WotC rulings (2008-04-01):
// discarding four requires four different creature/player targets and each gets
// four damage; X cannot exceed cards in hand or available legal targets, and
// can be zero; and the same permanent or player cannot be targeted more than
// once.
//
// The official rules page https://magic.wizards.com/en/rules links the
// Comprehensive Rules TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective November 6, 2026 (verified local copy:
// .cardwork/MagicCompRules-20261106.txt). Read 107.3a, 118.8, and 601.2b/c/e/f/h/i:
// announce X and the target count while casting, then pay the mandatory X-card
// discard with the mana cost. Rules 115.1, 115.3, and 115.4 require targets to
// be chosen on the stack, forbid duplicate targets for this one target clause,
// and limit “any target” to creatures, players, planeswalkers, and battles.
// Rules 608.2b/c and 120.1-4d govern target legality on resolution and damage
// processing. The named scenario checks the actual X=2 cast, cost, targets,
// and damage through the Engine.
func TestFirestormDiscardsXAndDamagesEachOfXTargets(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	card, err := registry.LookupOracleID("157813c8-af83-41b5-9ffb-4abd167c1bfc")
	if err != nil {
		t.Fatalf("lookup Firestorm by Oracle ID: %v", err)
	}
	if card.Name != "Firestorm" {
		t.Fatalf("Oracle ID resolved to %q", card.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	engine := NewEngine(nil)
	spell := addCardToHand(g, game.Player1, card)
	discardOne := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Firestorm discard one"}})
	discardTwo := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Firestorm discard two"}})
	creature := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Firestorm damage target", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 3}), Toughness: opt.Val(game.PT{Value: 3}),
	}})
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	startingLife := g.Players[game.Player2].Life

	targets := []game.Target{
		game.PlayerTarget(game.Player2),
		game.PermanentTarget(creature.ObjectID),
	}
	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, targets, 2, nil)) {
		t.Fatal("Firestorm could not pay its X=2 discard cost and target two different recipients")
	}
	if !g.Players[game.Player1].Graveyard.Contains(discardOne) ||
		!g.Players[game.Player1].Graveyard.Contains(discardTwo) {
		t.Fatal("Firestorm did not discard exactly two cards as its additional cost")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("Firestorm left %d mana in the pool after paying {R}", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	if got := g.Players[game.Player2].Life; got != startingLife-2 {
		t.Fatalf("target player life = %d, want %d after 2 damage", got, startingLife-2)
	}
	damagedCreature, ok := permanentByObjectID(g, creature.ObjectID)
	if !ok {
		t.Fatal("target creature left the battlefield")
	}
	if damagedCreature.MarkedDamage != 2 {
		t.Fatalf("target creature marked damage = %d, want 2", damagedCreature.MarkedDamage)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("Firestorm did not finish in its owner's graveyard")
	}
}
