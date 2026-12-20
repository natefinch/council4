package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	cardsw "github.com/natefinch/council4/mtg/cards/w"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Leyline of Lifeforce, Oracle ID 997478aa-b790-4269-a626-abf0cb30fea0,
// printing f7caffa7-29bd-455c-9770-94a0ad7ef5e3: “If this card is in your
// opening hand, you may begin the game with it on the battlefield. Creature
// spells can't be countered.” Scryfall rulings URI
// https://api.scryfall.com/cards/f7caffa7-29bd-455c-9770-94a0ad7ef5e3/rulings
// returned one WotC ruling (2021-03-19): “A player's ‘opening hand’ is the
// hand of cards the player has after all players have taken mulligans. If
// players have any cards in hand that allow actions to be taken with them from
// a player's opening hand, the starting player takes all such actions first
// in any order, followed by each other player in turn order. Then the first
// turn begins.”
// Root Sliver, Oracle ID cb752313-dc7f-47fc-9077-9e3298e8f5fb, printing
// fdf5a106-5fb7-40e4-82a7-db559302a923: “This spell can't be countered. Sliver
// spells can't be countered.” Scryfall rulings URI
// https://api.scryfall.com/cards/fdf5a106-5fb7-40e4-82a7-db559302a923/rulings
// returned three WotC rulings: 2013-07-01, “Abilities that Slivers grant, as
// well as power/toughness boosts, are cumulative. However, for some abilities,
// like flying, having more than one instance of the ability doesn't provide any
// additional benefit”; 2013-07-01, “If the creature type of a Sliver changes so
// it's no longer a Sliver, it will no longer be affected by its own ability.
// Its ability will continue to affect other Sliver creatures”; and 2004-10-04,
// “The first ability applies when this card is not on the battlefield. The
// second ability applies when this card is on the battlefield.”
// Gaea's Herald, Oracle ID f21c3d22-6149-475f-ae6e-37a25ef020e5, printing
// 89a60271-edfc-4bb1-83d5-4d6fa0403b19: “Creature spells can't be countered.”
// Scryfall rulings URI
// https://api.scryfall.com/cards/89a60271-edfc-4bb1-83d5-4d6fa0403b19/rulings
// returned one WotC ruling (2004-10-04): “The ability applies to your
// opponent's spells as well as your own.”
// Official Magic: The Gathering Comprehensive Rules, effective 2026-09-25
// (matching testdata/card-preservation/corpus.json rules_edition), retrieved
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// on 2026-12-20. Read CR 103.5, 103.6, 103.6a, 109.3, 112.1, 113.6/113.6g,
// 205.2a, 205.3a-c, 601.2/601.2a/601.2i and 701.6a: an opening hand is fixed
// after mulligans, the pregame action puts the chosen card onto the battlefield,
// a spell on the stack has its card's characteristics, card types and subtypes
// determine matching spells, a spell-specific can't-be-countered ability
// functions on the stack, and a countered spell leaves the stack without
// resolving and is put into its owner's graveyard.
func TestUncounterableTypeSpells(t *testing.T) {
	t.Run("Leyline of Lifeforce", testLeylineOfLifeforceOpeningHandAndCreatureSpell)
	t.Run("Root Sliver", testRootSliverSpellAndSliverSpells)
	t.Run("Gaea's Herald", testGaeasHeraldProtectsOpponentsCreatureSpells)
}

func testLeylineOfLifeforceOpeningHandAndCreatureSpell(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("997478aa-b790-4269-a626-abf0cb30fea0")
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	leylineID := addCardToHand(g, game.Player1, def)
	engine.performOpeningHandBattlefieldActions(g, agentsAll(&recordingChoiceAgent{answer: []int{1}}))
	if g.Players[game.Player1].Hand.Contains(leylineID) || permanentByCardID(g, leylineID) == nil {
		t.Fatal("accepted opening-hand Leyline did not begin on the battlefield")
	}

	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	creature := castUncounterableScenarioSpell(t, engine, g, game.Player1, greenCreature())
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("casting the creature spell did not pay its {G} cost")
	}
	if attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player2, creature) {
		t.Fatal("Leyline allowed a creature spell to be countered")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, creature.SourceID) == nil {
		t.Fatal("uncountered creature spell did not resolve")
	}

	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	instant := castUncounterableScenarioSpell(t, engine, g, game.Player1, greenInstant())
	if !attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player2, instant) {
		t.Fatal("Leyline also protected a noncreature spell")
	}
	if !g.Players[game.Player1].Graveyard.Contains(instant.SourceID) {
		t.Fatal("countered noncreature spell was not put into its owner's graveyard")
	}
}

func testRootSliverSpellAndSliverSpells(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("cb752313-dc7f-47fc-9077-9e3298e8f5fb")
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	root := castUncounterableScenarioSpell(t, engine, g, game.Player1, def)
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("casting Root Sliver did not pay its {3}{G} cost")
	}
	if attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player2, root) {
		t.Fatal("Root Sliver's own spell was countered")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, root.SourceID) == nil {
		t.Fatal("Root Sliver did not resolve onto the battlefield")
	}

	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	watcher := castUncounterableScenarioSpell(t, engine, g, game.Player1, cardsw.WatcherSliver())
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("casting Watcher Sliver did not pay its {3}{W} cost")
	}
	if attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player2, watcher) {
		t.Fatal("Root Sliver did not protect a Sliver creature spell")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, watcher.SourceID) == nil {
		t.Fatal("uncountered Watcher Sliver did not resolve")
	}

	kindredSliverInstant := &game.CardDef{CardFace: game.CardFace{
		Name:     "Sliver Kindred Instant",
		ManaCost: opt.Val(cost.Mana{cost.G}),
		Types:    []types.Card{types.Kindred, types.Instant},
		Subtypes: []types.Sub{types.Sliver},
	}}
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	kindredSpell := castUncounterableScenarioSpell(t, engine, g, game.Player1, kindredSliverInstant)
	if attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player2, kindredSpell) {
		t.Fatal("Root Sliver did not protect a noncreature Sliver spell")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if _, remains := stackObjectByID(g, kindredSpell.ID); remains {
		t.Fatal("uncountered noncreature Sliver spell did not resolve")
	}

	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	nonSliver := castUncounterableScenarioSpell(t, engine, g, game.Player1, greenCreature())
	if !attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player2, nonSliver) {
		t.Fatal("Root Sliver also protected a non-Sliver creature spell")
	}
	if !g.Players[game.Player1].Graveyard.Contains(nonSliver.SourceID) {
		t.Fatal("countered non-Sliver creature spell was not put into its owner's graveyard")
	}
}

func testGaeasHeraldProtectsOpponentsCreatureSpells(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("f21c3d22-6149-475f-ae6e-37a25ef020e5")
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	firstHerald := castUncounterableScenarioSpell(t, engine, g, game.Player1, def)
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("casting Gaea's Herald did not pay its {1}{G} cost")
	}
	if !attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player2, firstHerald) {
		t.Fatal("Gaea's Herald protected its own spell before its static ability was on the battlefield")
	}
	if !g.Players[game.Player1].Graveyard.Contains(firstHerald.SourceID) {
		t.Fatal("countered Gaea's Herald was not put into its owner's graveyard")
	}

	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	secondHerald := castUncounterableScenarioSpell(t, engine, g, game.Player1, def)
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("casting the second Gaea's Herald did not pay its {1}{G} cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, secondHerald.SourceID) == nil {
		t.Fatal("Gaea's Herald did not resolve onto the battlefield")
	}

	g.Players[game.Player2].ManaPool.Add(mana.G, 1)
	opponentCreature := castUncounterableScenarioSpell(t, engine, g, game.Player2, greenCreature())
	if attemptCounterUncounterableScenarioSpell(t, engine, g, game.Player1, opponentCreature) {
		t.Fatal("Gaea's Herald allowed an opponent's creature spell to be countered")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, opponentCreature.SourceID) == nil {
		t.Fatal("opponent's uncountered creature spell did not resolve")
	}
}

func castUncounterableScenarioSpell(t *testing.T, engine *Engine, g *game.Game, player game.PlayerID, def *game.CardDef) *game.StackObject {
	t.Helper()
	cardID := addCardToHand(g, player, def)
	setMainPhasePriority(g, player)
	if !engine.applyAction(g, player, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s", def.Name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.SourceID != cardID || spell.Kind != game.StackSpell {
		t.Fatalf("%s spell missing from the stack", def.Name)
	}
	return spell
}

func attemptCounterUncounterableScenarioSpell(t *testing.T, engine *Engine, g *game.Game, counterController game.PlayerID, target *game.StackObject) bool {
	t.Helper()
	counterSourceID := addEffectSpellToStack(g, counterController, game.CounterObject{
		Object: game.TargetStackObjectReference(0),
	}, []game.Target{game.StackObjectTarget(target.ID)})
	counterSpell, ok := g.Stack.Peek()
	if !ok || counterSpell.SourceID != counterSourceID {
		t.Fatal("counter spell missing from the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if _, remains := stackObjectByID(g, counterSpell.ID); remains {
		t.Fatal("counter spell did not resolve")
	}
	_, remains := stackObjectByID(g, target.ID)
	return !remains
}
