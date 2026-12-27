package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Nature's Rhythm, Oracle ID 0259f063-3e3f-4e07-9066-f748d4819829,
// TDM 150, printing revision 1397d904-c51d-451e-8505-7f3118acc1f6; pinned corpus
// SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Current Scryfall card data retrieved 2026-12-26 from
// https://api.scryfall.com/cards/1397d904-c51d-451e-8505-7f3118acc1f6 matches
// the pinned face: {X}{G}{G}, Sorcery, search for a creature card with mana
// value X or less, put it onto the battlefield, then shuffle; Harmonize
// {X}{G}{G}{G}{G}. The printing's rulings URI
// https://api.scryfall.com/cards/1397d904-c51d-451e-8505-7f3118acc1f6/rulings
// returned HTTP 200 with an empty list on 2026-12-26.
// Official CR effective 2026-11-06, retrieved from the TXT linked at
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 107.3a,g and 202.3e: announce X for either cast cost, use that value
// while the spell resolves, and treat X in a creature card's mana cost in the
// library as zero. 110.2a puts the found card under the searcher's control;
// 601.2b,f-h and 702.180a govern the Harmonize alternative, its generic-only
// power reduction, tapping the chosen creature as payment, and exiling the
// spell on stack departure. 608.2c follows the spell's written order;
// 701.23a-b allows a hidden-library search and optional fail-to-find, while
// 701.24a requires randomizing the library afterward.
func TestNaturesRhythmBoundedTutor(t *testing.T) {
	const oracleID = "0259f063-3e3f-4e07-9066-f748d4819829"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Nature's Rhythm" {
		t.Fatalf("Oracle ID %s returned %q", oracleID, def.Name)
	}

	t.Run("Normal cast", func(t *testing.T) {
		playNaturesRhythmTutor(t, def, false)
	})
	t.Run("Harmonize cast", func(t *testing.T) {
		playNaturesRhythmTutor(t, def, true)
	})
}

func playNaturesRhythmTutor(t *testing.T, def *game.CardDef, harmonize bool) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)

	spellID := addCardToLibrary(g, game.Player1, def)
	if !g.Players[game.Player1].Library.Remove(spellID) {
		t.Fatal("could not move Nature's Rhythm from the fixture library")
	}
	sourceZone := zone.Hand
	if harmonize {
		sourceZone = zone.Graveyard
		g.Players[game.Player1].Graveyard.Add(spellID)
	} else {
		g.Players[game.Player1].Hand.Add(spellID)
	}

	belowBound := addCardToLibrary(g, game.Player1, naturesRhythmCreature("Seedling", 1))
	atBound := addCardToLibrary(g, game.Player1, naturesRhythmCreature("Boundary Bear", 2))
	aboveBound := addCardToLibrary(g, game.Player1, naturesRhythmCreature("Giant Bear", 3))
	noncreature := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:     "Small Relic",
		ManaCost: opt.Val(cost.Mana{cost.O(1)}),
		Types:    []types.Card{types.Artifact},
	}})
	var discountCreature *game.Permanent
	if harmonize {
		discountCreature = harmonizeCreature(g, "Power Two Creature", 2)
		g.Players[game.Player1].ManaPool.Add(mana.G, 4)
	} else {
		g.Players[game.Player1].ManaPool.Add(mana.G, 2)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	}

	beforeShuffle := g.Players[game.Player1].Library.ReorderVersion()
	cast := action.CastSpellFromZone(spellID, sourceZone, nil, 2, nil)
	if harmonize {
		if !engine.applyActionWithChoices(
			g, game.Player1, cast, harmonizeAgent(t, discountCreature, false), &TurnLog{},
		) {
			t.Fatal("Nature's Rhythm could not be cast from the graveyard using Harmonize")
		}
	} else if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Nature's Rhythm could not be cast from the hand for X=2")
	}

	spell, ok := g.Stack.Peek()
	if !ok || spell.XValue != 2 {
		t.Fatalf("Nature's Rhythm stack X = %+v, want 2", spell)
	}
	if harmonize {
		if spell.AlternativeCost != 1 || spell.HarmonizeCreature != opt.Val(discountCreature.ObjectID) ||
			spell.ManaSpentToCast != 4 || !discountCreature.Tapped {
			t.Fatalf("Harmonize cost/creature payment = %+v, want X=2, four green, and the power-two creature tapped", spell)
		}
	} else if spell.AlternativeCost != 0 || spell.ManaSpentToCast != 4 {
		t.Fatalf("normal X=2 cost = %+v, want four mana paid", spell)
	}

	searcher := &naturesRhythmSearchAgent{wanted: "Boundary Bear"}
	var agents [game.NumPlayers]PlayerAgent
	agents[game.Player1] = searcher
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

	found := permanentForCard(g, atBound)
	if found == nil || found.Controller != game.Player1 {
		t.Fatalf("creature with mana value exactly X did not enter under the searcher's control: %+v", found)
	}
	if !g.Players[game.Player1].Library.Contains(belowBound) ||
		!g.Players[game.Player1].Library.Contains(aboveBound) ||
		!g.Players[game.Player1].Library.Contains(noncreature) {
		t.Fatal("the search moved a creature above X, the noncreature, or a creature the chooser did not take")
	}
	for _, name := range []string{"Seedling", "Boundary Bear"} {
		if !slices.Contains(searcher.offered, name) {
			t.Fatalf("search did not offer eligible creature %q; options = %v", name, searcher.offered)
		}
	}
	for _, name := range []string{"Giant Bear", "Small Relic"} {
		if slices.Contains(searcher.offered, name) {
			t.Fatalf("search incorrectly offered ineligible card %q; options = %v", name, searcher.offered)
		}
	}
	if got := g.Players[game.Player1].Library.ReorderVersion(); got != beforeShuffle+1 {
		t.Fatalf("library shuffle version = %d, want exactly one shuffle after search (starting %d)", got, beforeShuffle)
	}
	if harmonize {
		if !g.Players[game.Player1].Exile.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Nature's Rhythm did not exile after resolving its Harmonize cast")
		}
	} else if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatal("normally cast Nature's Rhythm did not go to its graveyard after resolving")
	}
}

func naturesRhythmCreature(name string, manaValue int) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		ManaCost:  opt.Val(cost.Mana{cost.O(manaValue)}),
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
}

type naturesRhythmSearchAgent struct {
	wanted  string
	offered []string
}

func (*naturesRhythmSearchAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *naturesRhythmSearchAgent) ChooseChoice(
	obs PlayerObservation,
	request game.ChoiceRequest,
) []int {
	if request.Kind == game.ChoiceSearch {
		for _, option := range request.Options {
			a.offered = append(a.offered, option.Label)
		}
	}
	return (&searchByNameAgent{wanted: a.wanted}).ChooseChoice(obs, request)
}
