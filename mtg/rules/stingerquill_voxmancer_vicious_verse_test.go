package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Stingerquill Voxmancer // Vicious Verse, Oracle ID
// e8f755f7-ec93-4d2e-bffc-c719984fa13d, printing revision
// 84b1c268-3b8a-41b6-92e3-a2ce0cc3d738, released 2026-10-02. The front reads
// “At the beginning of your upkeep, if this creature isn't prepared, it becomes
// prepared. (While it's prepared, you may cast a copy of its spell. Doing so
// unprepares it.)”; Vicious Verse reads “Vicious Verse deals 1 damage to target
// opponent.” Current Scryfall card and rulings responses retrieved 2026-12-16
// matched the pinned identity/text; its rulings endpoint
// https://api.scryfall.com/cards/84b1c268-3b8a-41b6-92e3-a2ce0cc3d738/rulings
// returned 15 WotC rulings, all dated 2026-08-21. Relevant rulings confirm
// that the current controller casts the exiled spell copy, doing so unprepares
// the creature, and that an all-illegal-target copy still leaves it unprepared.
// The run's rules pin (docs/perf/mixed-production.md) is CR 2026-09-25; the
// official document at https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// was verified effective that date (retained at
// .cardwork/sources/MagicCompRules-2026-09-25.docx). The official Wizards page
// https://magic.wizards.com/en/rules currently lists CR 2026-11-06; its official
// document was verified effective that date and retained at
// .cardwork/sources/MagicCompRules-2026-11-06.docx. Read 2026-09-25 rules
// 115.1a, 120.3a, 202.2d, 503.1a, 601.2b-i, 603.4, 608.2b, 722.1-3c;
// read current 2026-11-06 rules 115.1a, 120.3a, 202.2d, 503.1a, 601.2b-i,
// 603.4, 608.2b, and 723.1-3c (preparation was renumbered). They
// require hybrid-color identity, upkeep/intervening-if handling, an exiled
// spell copy that its current controller may cast and which unprepares the
// source as casting completes, target revalidation, and one life lost to damage.
func TestStingerquillVoxmancerViciousVerseScenario(t *testing.T) {
	const oracleID = "e8f755f7-ec93-4d2e-bffc-c719984fa13d"
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact Stingerquill registry lookup failed: %v", err)
	}
	if def.Name != "Stingerquill Voxmancer" || !def.Alternate.Exists || def.Alternate.Val.Name != "Vicious Verse" {
		t.Fatalf("Oracle ID resolved to %q // %q", def.Name, def.Alternate.Val.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("could not pay for and cast Stingerquill Voxmancer")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("casting Stingerquill Voxmancer did not pay its {B/R} cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil || source.Prepared {
		t.Fatalf("Stingerquill Voxmancer = %+v, want an unprepared permanent before upkeep", source)
	}

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("unprepared Stingerquill Voxmancer did not trigger at upkeep")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !source.Prepared {
		t.Fatal("upkeep trigger did not prepare Stingerquill Voxmancer")
	}

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	life := g.Players[game.Player2].Life
	castCopy := action.CastSpellFaceFromZone(
		cardID, zone.Battlefield, game.FaceAlternate,
		[]game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
	)
	if !engine.applyAction(g, game.Player1, castCopy) {
		t.Fatal("could not pay for and cast the prepared Vicious Verse copy targeting an opponent")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("casting Vicious Verse did not pay its {B/R} cost")
	}
	stacked, ok := g.Stack.Peek()
	if !ok || !stacked.CastCopy || stacked.SourceZone != zone.Exile || stacked.SourceCardID != cardID ||
		stacked.Face != game.FaceAlternate {
		t.Fatalf("prepared Vicious Verse stack object = %+v, want an alternate-face copy cast from exile", stacked)
	}
	if source.Prepared || permanentForCard(g, cardID) != source {
		t.Fatal("casting Vicious Verse did not unprepare the creature while leaving it on the battlefield")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if g.Players[game.Player2].Life != life-1 {
		t.Fatalf("opponent life = %d, want %d after Vicious Verse resolves", g.Players[game.Player2].Life, life-1)
	}
	if permanentForCard(g, cardID) != source {
		t.Fatal("resolving Vicious Verse moved Stingerquill Voxmancer")
	}
}
