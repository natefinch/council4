package rules

import (
	"math/rand/v2"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 records
// Portent, Oracle ID e744dbb6-2d56-462a-8d49-d79c73944048, printing
// 5b360632-9c81-4b9c-8b9f-ac0b51c974a0, {U} Sorcery: “Look at the top three
// cards of target player's library, then put them back in any order. You may
// have that player shuffle. Draw a card at the beginning of the next turn's
// upkeep.” Scryfall rulings at
// https://api.scryfall.com/cards/5b360632-9c81-4b9c-8b9f-ac0b51c974a0/rulings,
// retrieved 2026-12-28, returned one WotC ruling (2004-10-04): fewer than
// three library cards do not cause a loss; only remaining cards are looked at,
// reordered, or shuffled. The current official Comprehensive Rules linked at
// https://magic.wizards.com/en/rules were read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective 2026-11-06. Read 101.3 (ignore impossible portions), 115.1 and
// 601.2c (declare the target), 401.2 (library privacy), 601.2a,f-h (cast and
// pay {U}), 608.2b-d (target legality, resolving-controller instructions and
// choices), 701.24a (shuffle), 603.7a,d and 503.1 (the spell creates a delayed
// trigger controlled by its caster for the next upkeep), and 121.2 (draw one
// card).
func TestPortentTargetLibraryShuffleAndNextUpkeepDraw(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("e744dbb6-2d56-462a-8d49-d79c73944048")
	if err != nil || def.Name != "Portent" {
		t.Fatalf("lookup Portent by Oracle ID: def=%v err=%v", def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	first := addCardToLibraryNamed(g, game.Player2, "First remaining target card")
	second := addCardToLibraryNamed(g, game.Player2, "Second remaining target card")
	drawCard := addCardToLibraryNamed(g, game.Player1, "Portent controller's next-upkeep draw")
	spell := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)

	engine := NewEngine(rand.New(rand.NewPCG(1, 2)))
	cast := action.CastSpell(spell, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
	if !engine.applyAction(g, game.Player1, cast) || !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("could not cast Portent for {U} targeting Player2")
	}

	chooser := &libraryOrderChoiceAgent{
		order:   []id.ID{second, first},
		shuffle: true,
	}
	engine.resolveTopOfStackWithChoices(
		g,
		[game.NumPlayers]PlayerAgent{chooser},
		&TurnLog{},
	)

	if len(chooser.requests) != 2 ||
		chooser.requests[0].Kind != game.ChoiceOrder ||
		chooser.requests[1].Kind != game.ChoiceMay {
		t.Fatalf("Portent choices = %+v, want short-library order then accepted optional shuffle", chooser.requests)
	}
	if g.Players[game.Player2].Library.Size() != 2 ||
		!g.Players[game.Player2].Library.Contains(first) ||
		!g.Players[game.Player2].Library.Contains(second) ||
		g.FailedDraws[game.Player2] {
		t.Fatal("Portent's short target library did not retain its two cards")
	}
	if !g.Players[game.Player1].Library.Contains(drawCard) ||
		g.Players[game.Player1].Hand.Contains(drawCard) ||
		g.Players[game.Player2].Hand.Size() != 0 ||
		len(g.DelayedTriggers) != 1 {
		t.Fatal("Portent should schedule, not make, the caster's draw during resolution")
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved sorcery did not go to its owner's graveyard")
	}

	engine.runEndingPhase(g, allPassAgents())
	engine.advanceToNextTurn(g)
	if g.Turn.ActivePlayer != game.Player2 || g.Players[game.Player1].Hand.Contains(drawCard) {
		t.Fatal("Portent should wait through the end of the casting turn")
	}
	engine.runUpkeepStep(g, allPassAgents(), &TurnLog{})
	if !g.Players[game.Player1].Hand.Contains(drawCard) ||
		g.Players[game.Player2].Hand.Contains(drawCard) ||
		len(g.DelayedTriggers) != 0 {
		t.Fatal("Portent did not draw one card for its controller at the next upkeep")
	}
}
