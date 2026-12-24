package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle printings 309d95ad-e46c-4407-894d-d4cfdc7017f8
// (Mayael the Anima) and 6c5d3eba-e456-47c2-992b-a97ba66e9676 (Molimo,
// Maro-Sorcerer), verified against Scryfall 2026-12-24; neither has rulings.
// Mayael's {3}{R}{G}{W}, {T} ability looks at five and may put a creature
// with power at least 5 onto the battlefield. Molimo's P/T each count lands
// you control. WotC CR 2026-11-06 (MagicCompRules 20261106.txt), 108.4,
// 109.5, 208.2a and 604.3/604.3a: the ability defines P/T in the library,
// where “you” is Molimo's owner.
func TestMayaelChoosesMolimoByLibraryPower(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	mayael, err := registry.LookupChecked("Mayael the Anima")
	if err != nil {
		t.Fatal(err)
	}
	molimo, err := registry.LookupChecked("Molimo, Maro-Sorcerer")
	if err != nil {
		t.Fatal(err)
	}
	land := &game.CardDef{CardFace: game.CardFace{Name: "Test land", Types: []types.Card{types.Land}}}
	const owner = game.Player2
	for _, ownerLands := range []int{4, 5} {
		t.Run(fmt.Sprintf("owner_%d_lands", ownerLands), func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			source := addCombatPermanent(g, owner, mayael)
			for range ownerLands {
				addCombatPermanent(g, owner, land)
			}
			for range 9 - ownerLands {
				borrowedLand := addCombatPermanent(g, game.Player2, land)
				borrowedLand.Controller = game.Player1
			}
			for range 3 {
				addCardToLibrary(g, owner, land)
			}
			printedID := addCardToLibrary(g, owner, vanillaCreature("Printed 5/5", 5, 5))
			molimoID := addCardToLibrary(g, owner, molimo)
			setMainPhasePriority(g, owner)
			pool := &g.Players[owner].ManaPool
			pool.Add(mana.C, 3)
			pool.Add(mana.R, 1)
			pool.Add(mana.G, 1)
			pool.Add(mana.W, 1)
			if !engine.applyAction(g, owner, action.ActivateAbility(source.ObjectID, 0, nil, 0)) ||
				!source.Tapped || pool.Total() != 0 {
				t.Fatal("Mayael did not activate and pay its full mana and tap costs")
			}

			log := &TurnLog{}
			agents := [game.NumPlayers]PlayerAgent{owner: &choiceOnlyAgent{choices: [][]int{{0}}}}
			engine.resolveTopOfStackWithChoices(g, agents, log)
			want := printedID
			wantOptions := 1
			if ownerLands == 5 {
				want, wantOptions = molimoID, 2
			}
			for _, choice := range log.Choices {
				if choice.Request.Kind != game.ChoiceDig {
					continue
				}
				options := choice.Request.Options
				if choice.UsedFallback || len(options) != wantOptions ||
					!options[0].Card.Exists || options[0].Card.Val.CardID != want {
					t.Fatalf("Mayael's offered cards = %+v, want %d options starting with card %d", options, wantOptions, want)
				}
				if permanent := permanentForCard(g, want); permanent == nil || permanent.Controller != owner {
					t.Fatalf("Mayael did not put selected card %d onto the battlefield", want)
				}
				return
			}
			t.Fatal("Mayael never offered a library choice")
		})
	}
}

// Source review: the existing Thunderkin Awakener test shape follows its
// 2019-07-12 rulings for selecting a lesser-toughness Elemental in your
// graveyard and rechecking at resolution. Molimo is an Elemental with a
// land-count CDA. CR 2026-11-06: 122.1a (card counters add to P/T),
// 400.7 (new identity), 604.3 (CDA in all zones), 608.2b (target recheck).
func TestGraveyardCDAToughnessSelectionAndRecheck(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	molimo, err := registry.LookupChecked("Molimo, Maro-Sorcerer")
	if err != nil {
		t.Fatal(err)
	}
	land := &game.CardDef{CardFace: game.CardFace{Name: "Test land", Types: []types.Card{types.Land}}}
	for _, scenario := range []string{"returns at toughness one", "land count rises", "counter raises toughness", "new graveyard object"} {
		t.Run(scenario, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			source := addCombatPermanent(g, game.Player1, thunderkinShapeDef())
			addCombatPermanent(g, game.Player1, land)
			addCombatPermanent(g, game.Player2, land)
			molimoID := addCardToGraveyard(g, game.Player1, molimo)
			trigger := declareThunderkinAttack(t, g, engine, source)
			requireCardOnlyTarget(t, trigger, molimoID)
			switch scenario {
			case "land count rises":
				addCombatPermanent(g, game.Player1, land)
			case "counter raises toughness":
				var counters counter.Set
				counters.Add(counter.PlusOnePlusOne, 1)
				g.CardCounters[molimoID] = counters
			case "new graveyard object":
				if !moveCardBetweenZones(g, game.Player1, molimoID, zone.Graveyard, zone.Exile) ||
					!moveCardBetweenZones(g, game.Player1, molimoID, zone.Exile, zone.Graveyard) {
					t.Fatal("could not return Molimo to the graveyard as a new object")
				}
			}

			engine.resolveTopOfStack(g, &TurnLog{})
			if scenario == "returns at toughness one" {
				if permanent := permanentForCard(g, molimoID); permanent == nil || !permanent.Tapped {
					t.Fatal("the legal CDA creature did not return tapped")
				}
			} else if !g.Players[game.Player1].Graveyard.Contains(molimoID) || permanentForCard(g, molimoID) != nil {
				t.Fatal("the ability returned a card that was no longer a legal target")
			}
		})
	}
}
