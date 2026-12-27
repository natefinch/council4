package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Hallowed Burial Oracle ID dcaaddee-00b1-495c-9161-40c91c900aac,
// printing 94389b94-1514-44d1-b19b-7be104db9bba; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Current Scryfall card record and rulings URIs
// https://api.scryfall.com/cards/94389b94-1514-44d1-b19b-7be104db9bba and
// https://api.scryfall.com/cards/94389b94-1514-44d1-b19b-7be104db9bba/rulings,
// retrieved 2026-12-27. The card record matches the pinned Oracle text: “Put
// all creatures on the bottom of their owners' libraries.” Both WotC rulings
// dated 2008-08-01 were returned: all creatures leave simultaneously (not
// destroyed; tokens cease to exist after resolution), and each owner privately
// orders their owned cards regardless of battlefield controller.
// Official Comprehensive Rules, effective November 6, 2026:
// https://magic.wizards.com/en/rules ->
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 108.3 (card owner), 401.4 (owners privately order cards placed together
// in a specific library position), and 608.2c/f (follow spell instructions;
// process actions on multiple objects simultaneously). The scenario verifies
// the registered spell's {3}{W}{W} cost, simultaneous all-creature move, and
// private owner order.

// Source review: Terminus Oracle ID 3dd196b6-a85a-4e3e-bb57-ec34241f8117, printing
// 4c53c684-37f9-4b95-88be-a42b9600c47c; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Current Scryfall card and rulings URIs
// https://api.scryfall.com/cards/4c53c684-37f9-4b95-88be-a42b9600c47c and
// https://api.scryfall.com/cards/4c53c684-37f9-4b95-88be-a42b9600c47c/rulings,
// retrieved 2026-12-27. The current Oracle text is “Put all creatures on the
// bottom of their owners' libraries. Miracle {W} (You may cast this card for
// its miracle cost when you draw it if it's the first card you drew this
// turn.)” and matches the pinned corpus. The rulings endpoint returned 12 WotC
// rulings dated 2017-03-14 and 2018-07-13;
// these clarify private owner ordering, first individual draw of any turn,
// optional reveal/cast during the linked trigger, type-timing exception, and
// Miracle's alternative-cost treatment.
// Official Comprehensive Rules, effective November 6, 2026:
// https://magic.wizards.com/en/rules ->
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 108.3, 118.9a-d, 121.2, 401.4, 601.2a/b/f/h/i, 603.11,
// 608.2c/f, and 702.94a-b. These require first draws to be individual,
// Miracle to reveal and optionally cast from the linked trigger for {W} as an
// alternative cost, and simultaneous library placements to be privately
// ordered by each card owner. The scenario draws and casts the registered card
// for its Miracle cost, then verifies resolution and private owner order.

func massCreatureLibraryBottomMode() game.Mode {
	return game.Mode{Sequence: []game.Instruction{{
		Primitive: game.MovePermanent{
			Group: game.BattlefieldGroup(game.Selection{
				RequiredTypesAny: []types.Card{types.Creature},
			}),
			Destination:   zone.Library,
			LibraryBottom: true,
		},
	}}}
}

type libraryBottomOrderProbeAgent struct {
	orderChoices []game.ChoiceRequest
}

func (*libraryBottomOrderProbeAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *libraryBottomOrderProbeAgent) ChooseChoice(_ PlayerObservation, req game.ChoiceRequest) []int {
	if req.Kind == game.ChoiceOrder {
		a.orderChoices = append(a.orderChoices, req)
		return []int{1, 0}
	}
	if strings.HasPrefix(req.Prompt, "Reveal the drawn card for miracle") ||
		strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost") {
		return []int{1}
	}
	return req.DefaultSelection
}

type massMoveCreatures struct {
	playerOne  *game.Permanent
	playerTwoA *game.Permanent
	playerTwoB *game.Permanent
	artifact   *game.Permanent
}

func addMassMoveCreatures(g *game.Game) massMoveCreatures {
	creature := func(name string) *game.CardDef {
		return &game.CardDef{CardFace: game.CardFace{
			Name:      name,
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
		}}
	}
	return massMoveCreatures{
		playerOne:  addCombatPermanent(g, game.Player1, creature("Player One Creature")),
		playerTwoA: addCombatPermanent(g, game.Player2, creature("Player Two Creature A")),
		playerTwoB: addCombatPermanent(g, game.Player2, creature("Player Two Creature B")),
		artifact: addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Untouched Artifact", Types: []types.Card{types.Artifact},
		}}),
	}
}

func runHallowedBurialScenario(t *testing.T) (*game.Game, id.ID, massMoveCreatures, *libraryBottomOrderProbeAgent) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addCardToLibraryNamed(g, game.Player1, "Player One Library Card")
	addCardToLibraryNamed(g, game.Player2, "Player Two Library Card")
	creatures := addMassMoveCreatures(g)
	spell := addCardToHand(g, game.Player1, authored.HallowedBurial.New())
	g.Players[game.Player1].ManaPool.Add(mana.W, 5)
	setMainPhasePriority(g, game.Player1)

	engine := NewEngine(nil)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 0, nil)) {
		t.Fatal("Hallowed Burial could not be cast for {3}{W}{W}")
	}
	cast, ok := g.Stack.Peek()
	if !ok || cast.SourceID != spell || cast.ManaSpentToCast != 5 ||
		g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Hallowed Burial cast = %+v; want its full {3}{W}{W} cost paid", cast)
	}
	agent := &libraryBottomOrderProbeAgent{}
	agents := [game.NumPlayers]PlayerAgent{game.Player1: agent, game.Player2: agent}
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	return g, spell, creatures, agent
}

func runTerminusMiracleScenario(t *testing.T) (*game.Game, id.ID, massMoveCreatures, *libraryBottomOrderProbeAgent) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addCardToLibraryNamed(g, game.Player2, "Player Two Library Card")
	creatures := addMassMoveCreatures(g)
	spell := addCardToLibrary(g, game.Player1, authored.Terminus.New())
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)

	engine := NewEngine(nil)
	log := &TurnLog{}
	agent := &libraryBottomOrderProbeAgent{}
	agents := [game.NumPlayers]PlayerAgent{game.Player1: agent, game.Player2: agent}
	if !engine.drawCardWithReplacements(g, game.Player1, agents, log, false) ||
		!g.Players[game.Player1].Hand.Contains(spell) {
		t.Fatal("Terminus was not drawn into its owner's hand")
	}
	addCardToLibraryNamed(g, game.Player1, "Player One Library Card")
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
		t.Fatal("Terminus did not put its Miracle trigger on the stack")
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	cast, ok := g.Stack.Peek()
	if !ok || cast.Kind != game.StackSpell || cast.SourceID != spell ||
		cast.ManaSpentToCast != 1 || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Miracle did not cast Terminus for {W}: spell=%+v, mana=%v",
			cast, g.Players[game.Player1].ManaPool.Total())
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	return g, spell, creatures, agent
}

func assertMassCreatureBottomResult(t *testing.T, g *game.Game, spell id.ID, creatures massMoveCreatures) {
	t.Helper()
	for _, permanent := range []*game.Permanent{creatures.playerOne, creatures.playerTwoA, creatures.playerTwoB} {
		if _, ok := permanentByObjectID(g, permanent.ObjectID); ok {
			t.Fatalf("creature %q remained on the battlefield", g.CardInstances[permanent.CardInstanceID].Def.Name)
		}
	}
	if _, ok := permanentByObjectID(g, creatures.artifact.ObjectID); !ok {
		t.Fatal("noncreature artifact was moved")
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("sorcery did not finish in its owner's graveyard")
	}
	assertLibraryBottomSet(t, g, game.Player1, creatures.playerOne.CardInstanceID)
	assertLibraryBottomSet(t, g, game.Player2, creatures.playerTwoA.CardInstanceID, creatures.playerTwoB.CardInstanceID)

	var moved []game.Event
	for _, event := range g.Events {
		if event.Kind == game.EventZoneChanged && event.FromZone == zone.Battlefield &&
			event.ToZone == zone.Library {
			moved = append(moved, event)
		}
	}
	if len(moved) != 3 || moved[0].SimultaneousID == 0 {
		t.Fatalf("creature departures = %d, want three in one simultaneous batch", len(moved))
	}
	batch := moved[0].SimultaneousID
	for _, event := range moved[1:] {
		if event.SimultaneousID != batch {
			t.Fatalf("creature departures used simultaneous IDs %v and %v", batch, event.SimultaneousID)
		}
	}
}

func TestHallowedBurialLibraryBottomOwnerOrder(t *testing.T) {
	t.Run("Hallowed_Burial", func(t *testing.T) {
		g, spell, creatures, agent := runHallowedBurialScenario(t)
		assertMassCreatureBottomResult(t, g, spell, creatures)
		assertMassCreatureBottomOrder(t, g, creatures, agent.orderChoices)
	})
}

func TestTerminusLibraryBottomOwnerOrder(t *testing.T) {
	t.Run("Terminus", func(t *testing.T) {
		g, spell, creatures, agent := runTerminusMiracleScenario(t)
		assertMassCreatureBottomResult(t, g, spell, creatures)
		assertMassCreatureBottomOrder(t, g, creatures, agent.orderChoices)
	})
}

func assertMassCreatureBottomOrder(t *testing.T, g *game.Game, creatures massMoveCreatures, choices []game.ChoiceRequest) {
	t.Helper()
	if len(choices) != 1 {
		t.Fatalf("library-order choices = %d, want one for Player Two", len(choices))
	}
	choice := choices[0]
	if choice.Player != game.Player2 || !choice.Private || len(choice.Options) != 2 ||
		!choice.Options[0].Card.Exists || choice.Options[0].Card.Val.CardID != creatures.playerTwoA.CardInstanceID ||
		!choice.Options[1].Card.Exists || choice.Options[1].Card.Val.CardID != creatures.playerTwoB.CardInstanceID {
		t.Fatalf("library-order choice = %+v, want private two-card order for owner Player Two", choice)
	}
	want := []id.ID{creatures.playerTwoB.CardInstanceID, creatures.playerTwoA.CardInstanceID}
	if got := g.Players[game.Player2].Library.All()[1:]; !slices.Equal(got, want) {
		t.Fatalf("Player Two's library bottom = %v, want their chosen order %v", got, want)
	}
}
