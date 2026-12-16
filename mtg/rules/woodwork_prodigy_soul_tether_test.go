package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Woodwork Prodigy // Soul Tether, Oracle ID
// f3ed157f-a09b-405f-aec4-0e7a81d80fc8, printing revision
// 7d17f7e3-7b63-4674-9024-4fd1827f40ec, released 2026-10-02. The front reads
// “At the beginning of your upkeep, if this creature isn't prepared, it becomes
// prepared. (While it's prepared, you may cast a copy of its spell. Doing so
// unprepares it.)”; Soul Tether reads “Create a Heartwood token. (It's a red
// and green artifact with \"{T}: Add {R} or {G}.\")” Current Scryfall card and
// rulings responses retrieved 2026-12-16 matched the pinned identity/text; its
// rulings endpoint
// https://api.scryfall.com/cards/7d17f7e3-7b63-4674-9024-4fd1827f40ec/rulings
// returned 16 WotC rulings, all dated 2026-08-21. Relevant rulings confirm
// that the prepared copy is cast from exile and unprepares the source, and that
// Heartwood is a red-green artifact with the Heartwood subtype and its mana
// ability. The run's rules pin (docs/perf/mixed-production.md) is CR 2026-09-25;
// the official document at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx was
// verified effective that date (retained at
// .cardwork/sources/MagicCompRules-2026-09-25.docx). The official Wizards page
// https://magic.wizards.com/en/rules currently lists CR 2026-11-06; its official
// document was verified effective that date and retained at
// .cardwork/sources/MagicCompRules-2026-11-06.docx. Read 2026-09-25 rules
// 111.10x, 202.2d, 503.1a, 601.2b-i, 603.4, 722.1-3c; read current
// 2026-11-06 rules 111.10x, 202.2d, 503.1a, 601.2b-i, 603.4, and 723.1-3c
// (preparation was renumbered). They define the
// Heartwood token and require the upkeep/intervening-if handling, hybrid-cost
// payment, and an exiled spell copy that its current controller may cast and
// which unprepares the source as casting completes.
func TestWoodworkProdigySoulTetherScenario(t *testing.T) {
	const oracleID = "f3ed157f-a09b-405f-aec4-0e7a81d80fc8"
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact Woodwork Prodigy registry lookup failed: %v", err)
	}
	if def.Name != "Woodwork Prodigy" || !def.Alternate.Exists || def.Alternate.Val.Name != "Soul Tether" {
		t.Fatalf("Oracle ID resolved to %q // %q", def.Name, def.Alternate.Val.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.R, 3)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("could not pay for and cast Woodwork Prodigy")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("casting Woodwork Prodigy did not pay its {2}{R/G} cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil || source.Prepared {
		t.Fatalf("Woodwork Prodigy = %+v, want an unprepared permanent before upkeep", source)
	}

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("unprepared Woodwork Prodigy did not trigger at upkeep")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !source.Prepared {
		t.Fatal("upkeep trigger did not prepare Woodwork Prodigy")
	}

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 3)
	castCopy := action.CastSpellFaceFromZone(
		cardID, zone.Battlefield, game.FaceAlternate, nil, 0, nil,
	)
	if !engine.applyAction(g, game.Player1, castCopy) {
		t.Fatal("could not pay for and cast the prepared Soul Tether copy")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("casting Soul Tether did not pay its {2}{R/G} cost")
	}
	stacked, ok := g.Stack.Peek()
	if !ok || !stacked.CastCopy || stacked.SourceZone != zone.Exile || stacked.SourceCardID != cardID ||
		stacked.Face != game.FaceAlternate {
		t.Fatalf("prepared Soul Tether stack object = %+v, want an alternate-face copy cast from exile", stacked)
	}
	if source.Prepared || permanentForCard(g, cardID) != source {
		t.Fatal("casting Soul Tether did not unprepare the creature while leaving it on the battlefield")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	var heartwood *game.Permanent
	count := 0
	for _, permanent := range g.Battlefield {
		if permanent.TokenDef != nil && permanent.TokenDef.CardFace.Name == "Heartwood" {
			count++
			heartwood = permanent
		}
	}
	if count != 1 || heartwood == nil || heartwood.Controller != game.Player1 {
		t.Fatalf("Soul Tether Heartwood tokens = %d, last token = %+v; want one controlled by its caster", count, heartwood)
	}
	face := heartwood.TokenDef.CardFace
	if !slices.Contains(face.Types, types.Artifact) ||
		!slices.Contains(face.Subtypes, types.Sub("Heartwood")) ||
		!slices.Contains(face.Colors, color.Red) ||
		!slices.Contains(face.Colors, color.Green) || len(face.ManaAbilities) != 1 {
		t.Fatalf("Soul Tether created token = %+v, want a red-green Heartwood artifact with its mana ability", face)
	}
	if permanentForCard(g, cardID) != source {
		t.Fatal("resolving Soul Tether moved Woodwork Prodigy")
	}
}
