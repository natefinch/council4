package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 records
// Natural Selection, Oracle ID 57f90b30-bcb0-447e-8788-5c5ded187207, printing
// 315a6bfb-5417-465f-97d9-e157f5c3cf79, {G} Instant: “Look at the top three
// cards of target player's library, then put them back in any order. You may
// have that player shuffle.” Scryfall rulings at
// https://api.scryfall.com/cards/315a6bfb-5417-465f-97d9-e157f5c3cf79/rulings,
// retrieved 2026-12-28, returned one WotC ruling (2007-07-15): “This is now
// targeted.” The current official Comprehensive Rules linked at
// https://magic.wizards.com/en/rules were read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective 2026-11-06. Read 115.1 and 601.2c (declare the player target),
// 401.2 (libraries cannot ordinarily be inspected or reordered), 601.2a,f-h
// (cast and pay {G}), 608.2b-d (recheck the target; the resolving controller
// follows the instructions and makes resolution choices), and 701.24a (a
// chosen shuffle randomizes the target player's library).
func TestNaturalSelectionReordersTargetLibrary(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("57f90b30-bcb0-447e-8788-5c5ded187207")
	if err != nil || def.Name != "Natural Selection" {
		t.Fatalf("lookup Natural Selection by Oracle ID: def=%v err=%v", def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	bottom := addCardToLibraryNamed(g, game.Player2, "Untouched bottom card")
	first := addCardToLibraryNamed(g, game.Player2, "First target card")
	second := addCardToLibraryNamed(g, game.Player2, "Second target card")
	third := addCardToLibraryNamed(g, game.Player2, "Third target card")
	controllerTop := addCardToLibraryNamed(g, game.Player1, "Controller's library card")
	spell := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)

	engine := NewEngine(nil)
	cast := action.CastSpell(spell, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
	if !engine.applyAction(g, game.Player1, cast) || !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("could not cast Natural Selection for {G} targeting Player2")
	}

	chooser := &libraryOrderChoiceAgent{
		order: []id.ID{third, first, second},
	}
	engine.resolveTopOfStackWithChoices(
		g,
		[game.NumPlayers]PlayerAgent{chooser},
		&TurnLog{},
	)

	if want := []id.ID{third, first, second, bottom}; !slices.Equal(g.Players[game.Player2].Library.All(), want) {
		t.Fatalf("target library = %v, want chosen top-three order and untouched remainder %v", g.Players[game.Player2].Library.All(), want)
	}
	if top, ok := g.Players[game.Player1].Library.Top(); !ok || top != controllerTop {
		t.Fatal("Natural Selection changed the spell controller's library")
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved instant did not go to its owner's graveyard")
	}
	if len(chooser.requests) != 2 ||
		chooser.requests[0].Kind != game.ChoiceOrder ||
		chooser.requests[1].Kind != game.ChoiceMay {
		t.Fatalf("Natural Selection choices = %+v, want order then declined optional shuffle", chooser.requests)
	}
}
