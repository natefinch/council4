package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// Gallowbraid (WTH #70, printing 8df86192-6374-4027-aa09-4ca789be15ba, Oracle ID
// 4a4418fa-7574-4027-aa09-4ca789be15ba), {3}{B}{B}, Legendary Creature —
// Phyrexian Horror 5/5, “Trample / Cumulative upkeep—Pay 1 life. (At the
// beginning of your upkeep, put an age counter on this permanent, then sacrifice
// it unless you pay its upkeep cost for each age counter on it.)”; and Morinfen
// (WTH #75, printing b5006ad3-16ca-4be3-8d56-d4fe4e9e0a44, Oracle ID
// d69f3aaf-8462-432d-afaf-4176ac04962b), {3}{B}{B}, Legendary Creature —
// Phyrexian Horror 5/4, “Flying / Cumulative upkeep—Pay 1 life. (At the beginning
// of your upkeep, put an age counter on this permanent, then sacrifice it unless
// you pay its upkeep cost for each age counter on it.)”. Scryfall rulings at
// https://api.scryfall.com/cards/8df86192-6374-42ac-94bc-95e2e8284bd6/rulings and
// https://api.scryfall.com/cards/b5006ad3-16ca-4be3-8d56-d4fe4e9e0a44/rulings,
// retrieved 2026-12-25, each returned one WotC ruling dated 2008-10-01: payment
// is optional, unpaid upkeep sacrifices the permanent, partial payment is
// prohibited, and the new age counter is included before the cost is paid.
// The official Wizards rules page https://magic.wizards.com/en/rules was checked
// 2026-12-25 and linked the Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt. Read
// 603.3a, 118.12a, 119.4, and 702.24a-b: the trigger belongs to the source's
// controller when it triggers; upkeep adds age before the optional full payment,
// and life may be paid only up to the payer's life total.
func TestGallowbraidPaysLifeForEachAgeCounter(t *testing.T) {
	t.Run("Gallowbraid", func(t *testing.T) {
		g, engine, cardID, source := castLifeUpkeepPermanent(t,
			"4a4418fa-7574-4027-aa09-4ca789be15ba", "Gallowbraid")
		for _, keyword := range []game.Keyword{game.Trample, game.CumulativeUpkeep} {
			if !hasKeyword(g, source, keyword) {
				t.Fatalf("Gallowbraid did not have keyword %v after resolving", keyword)
			}
		}
		g.Players[game.Player1].Life = 40

		agent := &lifeUpkeepChoiceAgent{declineAt: 3}
		resolveLifeUpkeepStep(t, g, engine, agent)
		if got := source.Counters.Get(counter.Age); got != 1 {
			t.Fatalf("first age counter = %d, want 1", got)
		}
		if got := g.Players[game.Player1].Life; got != 39 {
			t.Fatalf("life after paying first upkeep = %d, want 39", got)
		}

		resolveLifeUpkeepStep(t, g, engine, agent)
		if got := source.Counters.Get(counter.Age); got != 2 {
			t.Fatalf("second age counter = %d, want 2", got)
		}
		if got := g.Players[game.Player1].Life; got != 37 {
			t.Fatalf("life after paying second upkeep = %d, want 37", got)
		}
		if _, remains := g.PermanentByID(source.ObjectID); !remains {
			t.Fatal("Gallowbraid was sacrificed despite paying both full life costs")
		}
		resolveLifeUpkeepStep(t, g, engine, agent)
		if got := source.Counters.Get(counter.Age); got != 3 {
			t.Fatalf("age after declining third upkeep = %d, want 3", got)
		}
		if got := g.Players[game.Player1].Life; got != 37 {
			t.Fatalf("life after declining third upkeep = %d, want 37", got)
		}
		if _, remains := g.PermanentByID(source.ObjectID); remains {
			t.Fatal("Gallowbraid remained after its controller declined the payable upkeep")
		}
		if !g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("declined Gallowbraid was not sacrificed to its owner's graveyard")
		}
		if len(agent.prompts) != 3 || agent.prompts[0] != "Pay 1 life?" ||
			agent.prompts[1] != "Pay 2 life?" || agent.prompts[2] != "Pay 3 life?" {
			t.Fatalf("upkeep payment prompts = %v, want 1, 2, then 3 life", agent.prompts)
		}
	})
}

func TestMorinfenFlyingAndUnpayableCumulativeUpkeep(t *testing.T) {
	t.Run("Morinfen", func(t *testing.T) {
		g, engine, cardID, source := castLifeUpkeepPermanent(t,
			"d69f3aaf-8462-432d-afaf-4176ac04962b", "Morinfen")
		for _, keyword := range []game.Keyword{game.Flying, game.CumulativeUpkeep} {
			if !hasKeyword(g, source, keyword) {
				t.Fatalf("Morinfen did not have keyword %v after resolving", keyword)
			}
		}
		g.Players[game.Player1].Life = 5
		agent := &lifeUpkeepChoiceAgent{}

		for _, upkeep := range []struct {
			age  int
			life int
		}{{age: 1, life: 4}, {age: 2, life: 2}} {
			resolveLifeUpkeepStep(t, g, engine, agent)
			if got := source.Counters.Get(counter.Age); got != upkeep.age {
				t.Fatalf("age after paid upkeep = %d, want %d", got, upkeep.age)
			}
			if got := g.Players[game.Player1].Life; got != upkeep.life {
				t.Fatalf("life after paid upkeep %d = %d, want %d", upkeep.age, got, upkeep.life)
			}
		}

		resolveLifeUpkeepStep(t, g, engine, agent)
		if got := source.Counters.Get(counter.Age); got != 3 {
			t.Fatalf("age after unaffordable upkeep = %d, want 3", got)
		}
		if got := g.Players[game.Player1].Life; got != 2 {
			t.Fatalf("life after unaffordable upkeep = %d, want 2", got)
		}
		if _, remains := g.PermanentByID(source.ObjectID); remains {
			t.Fatal("Morinfen remained after its controller could not pay 3 life")
		}
		if !g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("unpaid Morinfen was not sacrificed to its owner's graveyard")
		}
		if len(agent.prompts) != 2 || agent.prompts[0] != "Pay 1 life?" || agent.prompts[1] != "Pay 2 life?" {
			t.Fatalf("upkeep payment prompts = %v, want only payable 1- and 2-life offers", agent.prompts)
		}
		if got := countEventsOfKind(g.Events, game.EventPermanentSacrificed); got != 1 {
			t.Fatalf("permanent-sacrificed events = %d, want exactly one", got)
		}
	})
}

func castLifeUpkeepPermanent(t *testing.T, oracleID, name string) (*game.Game, *Engine, game.ObjectID, *game.Permanent) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("exact %s lookup = %v, %v", name, def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.B, 2)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast for {3}{B}{B}", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not use exactly {3}{B}{B}", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source, ok := findPermanentByCardID(g, cardID)
	if !ok {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}
	return g, engine, cardID, source
}

func resolveLifeUpkeepStep(t *testing.T, g *game.Game, engine *Engine, agent *lifeUpkeepChoiceAgent) {
	t.Helper()
	g.Turn.ActivePlayer = game.Player1
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("life-paid cumulative upkeep did not trigger")
	}
	agents := simPassPolicies()
	agents[game.Player1] = agent
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
}

type lifeUpkeepChoiceAgent struct {
	simPassPolicy
	prompts   []string
	declineAt int
}

func (a *lifeUpkeepChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceMay {
		a.prompts = append(a.prompts, request.Prompt)
		if len(a.prompts) == a.declineAt {
			return []int{0}
		}
		return []int{1}
	}
	return request.DefaultSelection
}
