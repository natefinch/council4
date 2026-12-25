package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Flare of Malice, Oracle ID 4ce156f8-6b0b-41ce-9e8f-b2735c757406, printing
// revision 19efb9ce-62eb-4cbf-b01e-979f3fd09ba6: "You may sacrifice a nontoken
// black creature rather than pay this spell's mana cost. Each opponent
// sacrifices a creature or planeswalker with the greatest mana value among
// creatures and planeswalkers they control." Its current rulings endpoint,
// https://api.scryfall.com/cards/19efb9ce-62eb-4cbf-b01e-979f3fd09ba6/rulings,
// returned two 2024-06-07 rulings: each opponent chooses among their own tied
// greatest-mana-value creatures/planeswalkers; opponents choose in turn order,
// then the chosen permanents are sacrificed simultaneously.
// Official Wizards Comprehensive Rules, effective November 6, 2026:
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 101.4/101.4b (APNAP choices before simultaneous action and earlier
// choices known), 111.6 (tokens are permanents but not cards), 118.9 and
// 601.2b/f/g/h (choose the optional alternative, include its additional
// sacrifice in the locked total, then pay), 202.3 (mana value), 608.2c/d/h
// (apply resolving instructions and use current game information), and 701.21a
// (sacrifice). These require a cast-time sacrifice of one nontoken black
// creature, then each opponent's own greatest-mana-value creature/planeswalker
// to be chosen at resolution and sacrificed.
func TestFlareOfMaliceAlternativeCostAndGreatestManaValueEdict(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("4ce156f8-6b0b-41ce-9e8f-b2735c757406")
	if err != nil || def.Name != "Flare of Malice" {
		t.Fatalf("exact Flare of Malice lookup = %v, %v", def, err)
	}

	g := mainPhaseGame(game.Player1)
	engine := NewEngineWithPrograms(nil, registry.Programs())
	blackToken := addTokenCreaturePermanent(g, game.Player1, "Black token creature")
	blackToken.TokenDef.Colors = []color.Color{color.Black}
	paymentCreature := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Nontoken black creature", Types: []types.Card{types.Creature},
		Colors: []color.Color{color.Black},
	}})
	nonblackCreature := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Nontoken green creature", Types: []types.Card{types.Creature},
		Colors: []color.Color{color.Green},
	}})
	board := addGreatestManaValueEdictPermanents(g)
	spellID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 2)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	setMainPhasePriority(g, game.Player1)

	cast := action.CastSpell(spellID, nil, 0, nil)
	if !actionsContain(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Flare of Malice was not offered with both its mana and sacrifice costs payable")
	}
	agents := simPassPolicies()
	agents[game.Player1] = &choiceOnlyAgent{choices: [][]int{{1}}}
	if !engine.applyActionWithChoices(g, game.Player1, cast, agents, &TurnLog{}) {
		t.Fatal("Flare of Malice could not be cast using its sacrifice alternative")
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.AlternativeCost != 1 || spell.ManaSpentToCast != 0 ||
		g.Players[game.Player1].ManaPool.Total() != 4 {
		t.Fatalf("Flare of Malice paid-cost choice = %+v; mana pool = %d",
			spell, g.Players[game.Player1].ManaPool.Total())
	}
	if !g.Players[game.Player1].Graveyard.Contains(paymentCreature.CardInstanceID) ||
		!permanentStillPresent(g, blackToken.ObjectID) ||
		!permanentStillPresent(g, nonblackCreature.ObjectID) {
		t.Fatal("the alternative cost did not sacrifice exactly a nontoken black creature")
	}

	resolveGreatestManaValueEdictScenario(t, engine, g, board)
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Soul Shatter, Oracle ID 615927c2-3fb0-4e64-a1a7-55fb56de1423, printing
// revision 2c2fb07b-0f70-403b-be8b-b5217f12e671: "Each opponent sacrifices a
// creature or planeswalker with the greatest mana value among creatures and
// planeswalkers they control." Its current rulings endpoint,
// https://api.scryfall.com/cards/2c2fb07b-0f70-403b-be8b-b5217f12e671/rulings,
// returned one 2020-09-25 ruling: opponents choose the eligible permanent in
// turn order, knowing earlier choices, then all chosen permanents are
// sacrificed simultaneously.
// Official Wizards Comprehensive Rules, effective November 6, 2026:
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 101.4/101.4b (APNAP choices before simultaneous action and earlier
// choices known), 202.3 (mana value), 608.2c/d/h (apply resolving instructions,
// make effect choices, and use current game information), and 701.21a
// (sacrifice). These require each opponent to choose at resolution from their
// own creatures/planeswalkers tied for greatest mana value and then sacrifice
// the chosen permanent.
func TestSoulShatterGreatestManaValueEdict(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("615927c2-3fb0-4e64-a1a7-55fb56de1423")
	if err != nil || def.Name != "Soul Shatter" {
		t.Fatalf("exact Soul Shatter lookup = %v, %v", def, err)
	}

	g := mainPhaseGame(game.Player1)
	engine := NewEngineWithPrograms(nil, registry.Programs())
	board := addGreatestManaValueEdictPermanents(g)
	spellID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
		t.Fatal("Soul Shatter could not be cast for its printed mana cost")
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.ManaSpentToCast != 3 || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Soul Shatter paid-cost result = %+v; mana pool = %d",
			spell, g.Players[game.Player1].ManaPool.Total())
	}

	resolveGreatestManaValueEdictScenario(t, engine, g, board)
}

type greatestManaValueEdictBoard struct {
	player2Creature     *game.Permanent
	player2Planeswalker *game.Permanent
	player2Lesser       *game.Permanent
	player2Artifact     *game.Permanent
	player3Planeswalker *game.Permanent
	player3Lesser       *game.Permanent
	player3Artifact     *game.Permanent
	player4Artifact     *game.Permanent
}

func addGreatestManaValueEdictPermanents(g *game.Game) greatestManaValueEdictBoard {
	return greatestManaValueEdictBoard{
		player2Creature:     addManaValueEdictPermanent(g, game.Player2, "P2 greatest creature", 5, types.Creature),
		player2Planeswalker: addManaValueEdictPermanent(g, game.Player2, "P2 greatest planeswalker", 5, types.Planeswalker),
		player2Lesser:       addManaValueEdictPermanent(g, game.Player2, "P2 lesser creature", 2, types.Creature),
		player2Artifact:     addManaValueEdictPermanent(g, game.Player2, "P2 excluded artifact", 9, types.Artifact),
		player3Planeswalker: addManaValueEdictPermanent(g, game.Player3, "P3 greatest planeswalker", 6, types.Planeswalker),
		player3Lesser:       addManaValueEdictPermanent(g, game.Player3, "P3 lesser creature", 4, types.Creature),
		player3Artifact:     addManaValueEdictPermanent(g, game.Player3, "P3 excluded artifact", 10, types.Artifact),
		player4Artifact:     addManaValueEdictPermanent(g, game.Player4, "P4 only artifact", 12, types.Artifact),
	}
}

func addManaValueEdictPermanent(g *game.Game, controller game.PlayerID, name string, manaValue int, typ types.Card) *game.Permanent {
	face := game.CardFace{
		Name:     name,
		ManaCost: opt.Val(cost.Mana{cost.O(manaValue)}),
		Types:    []types.Card{typ},
	}
	if typ == types.Planeswalker {
		face.Loyalty = opt.Val(4)
	}
	return addCombatPermanent(g, controller, &game.CardDef{CardFace: face})
}

func resolveGreatestManaValueEdictScenario(
	t *testing.T,
	engine *Engine,
	g *game.Game,
	board greatestManaValueEdictBoard,
) {
	t.Helper()
	player2 := &edictChoiceRecorder{g: g, t: t, choice: []int{1}}
	agents := simPassPolicies()
	agents[game.Player2] = player2
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

	if len(player2.requests) != 1 || len(player2.requests[0].Options) != 2 {
		t.Fatalf("Player 2 choice = %#v, want a choice between their tied greatest-mana-value permanent types", player2.requests)
	}
	if permanentStillPresent(g, board.player2Planeswalker.ObjectID) ||
		!permanentStillPresent(g, board.player2Creature.ObjectID) ||
		!permanentStillPresent(g, board.player2Lesser.ObjectID) ||
		!permanentStillPresent(g, board.player2Artifact.ObjectID) {
		t.Fatal("Player 2 did not sacrifice only the chosen tied greatest-mana-value creature/planeswalker")
	}
	if permanentStillPresent(g, board.player3Planeswalker.ObjectID) ||
		!permanentStillPresent(g, board.player3Lesser.ObjectID) ||
		!permanentStillPresent(g, board.player3Artifact.ObjectID) ||
		!permanentStillPresent(g, board.player4Artifact.ObjectID) {
		t.Fatal("the edict did not sacrifice only each opponent's greatest eligible permanent")
	}
}
