package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// (retrieved 2026-10-13; rules pin 2026-09-25). Live Scryfall printing response
// retrieved 2026-12-03 at .cardwork/source-review/about-face-card.json matched About
// Face, Oracle ID 8a810017-06ac-4824-bc2f-a7d303d58ad7, printing revision
// 85e71828-095b-4729-ab11-c6c39ba29aab, {R} Instant, and the exact switch text.
// Its rulings URI https://api.scryfall.com/cards/85e71828-095b-4729-ab11-c6c39ba29aab/rulings
// returned 4 entries: three 2021-03-19 rulings state that switching follows other
// P/T effects, can make marked damage lethal, and two switches cancel; a 2005-11-01
// entry notes the prior “alter” wording was removed. Full response is retained in
// .cardwork/source-review/about-face-rulings.json.
// Read the official Wizards Comprehensive Rules effective 2026-09-25 (the corpus
// pin), https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx;
// verified local extraction .cardwork/source-review/MagicCompRules-20260925.txt
// (SHA-256 6b93d3f8c647dd480ecf82c2405f06a48f78b9c3bb82f59aa7c774b9ca9e44c8).
// Sections 115.1a, 601.2a-i, 608.2b-c, 611.2a/c, 613.1g, 613.4a-d and 613.5
// require the target at casting, target revalidation, and an until-end-of-turn
// effect in layer 7d after other P/T effects.
func TestAboutFaceSwitchesTargetCreaturePowerAndToughness(t *testing.T) {
	runSwitchPowerToughnessScenario(t, "8a810017-06ac-4824-bc2f-a7d303d58ad7", "About Face", 1, false, mana.R)
}

// Source review: Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// (retrieved 2026-10-13; rules pin 2026-09-25). Live Scryfall printing response
// retrieved 2026-12-03 at .cardwork/source-review/inside-out-card.json matched Inside
// Out, Oracle ID 623d9db1-a3af-4a1c-9643-975de364e073, printing revision
// a51180ee-8677-4d5a-9685-3861c67a1d1f, {1}{U/R} Instant, and the exact switch-then-draw
// text. Its rulings URI https://api.scryfall.com/cards/a51180ee-8677-4d5a-9685-3861c67a1d1f/rulings
// returned 3 entries (2021-03-19): switching follows other P/T effects, can make
// marked damage lethal, and two switches cancel. Full response is retained in
// .cardwork/source-review/inside-out-rulings.json.
// Read the official Wizards Comprehensive Rules effective 2026-09-25 (the corpus
// pin), https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx;
// verified local extraction .cardwork/source-review/MagicCompRules-20260925.txt
// (SHA-256 6b93d3f8c647dd480ecf82c2405f06a48f78b9c3bb82f59aa7c774b9ca9e44c8).
// Sections 115.1a, 202.2d, 601.2a-i, 608.2b-c, 611.2a/c, 613.1g, 613.4a-d,
// 613.5 and 121.1-2 require a cast-time creature target, the hybrid {U/R} choice,
// switch layer 7d, and a card draw after the switch effect.
func TestInsideOutSwitchesAndDraws(t *testing.T) {
	runSwitchPowerToughnessScenario(t, "623d9db1-a3af-4a1c-9643-975de364e073", "Inside Out", 2, true, mana.C, mana.R)
}

// Source review: Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// (retrieved 2026-10-13; rules pin 2026-09-25). Live Scryfall printing response
// retrieved 2026-12-03 at .cardwork/source-review/transmutation-card.json matched
// Transmutation, Oracle ID 72a75113-4ddf-460d-8d9b-03931c2788da, printing revision
// e2d90519-68f8-43ab-902a-0fed0f526488, {1}{B} Instant, and the exact switch text.
// Its rulings URI https://api.scryfall.com/cards/e2d90519-68f8-43ab-902a-0fed0f526488/rulings
// returned 4 entries: three 2021-03-19 rulings state that switching follows other
// P/T effects, can make marked damage lethal, and two switches cancel; a 2005-11-01
// entry notes the prior “alter” wording was removed. Full response is retained in
// .cardwork/source-review/transmutation-rulings.json.
// Read the official Wizards Comprehensive Rules effective 2026-09-25 (the corpus
// pin), https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx;
// verified local extraction .cardwork/source-review/MagicCompRules-20260925.txt
// (SHA-256 6b93d3f8c647dd480ecf82c2405f06a48f78b9c3bb82f59aa7c774b9ca9e44c8).
// Sections 115.1a, 601.2a-i, 608.2b-c, 611.2a/c, 613.1g, 613.4a-d and 613.5
// require the target at casting, target revalidation, and an until-end-of-turn
// effect in layer 7d after other P/T effects.
func TestTransmutationSwitchesTargetCreaturePowerAndToughness(t *testing.T) {
	runSwitchPowerToughnessScenario(t, "72a75113-4ddf-460d-8d9b-03931c2788da", "Transmutation", 2, false, mana.C, mana.B)
}

// Source review: Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// (retrieved 2026-10-13; rules pin 2026-09-25). Live Scryfall printing response
// retrieved 2026-12-03 at .cardwork/source-review/twisted-image-card.json matched
// Twisted Image, Oracle ID 4a40cee1-fc09-4f97-aef8-440778d8c0ca, printing revision
// 60c38f83-32af-4819-b259-a986860f484a, {U} Instant, and the exact switch-then-draw
// text. Its rulings URI https://api.scryfall.com/cards/60c38f83-32af-4819-b259-a986860f484a/rulings
// returned 3 entries (2021-03-19): switching follows other P/T effects, can make
// marked damage lethal, and two switches cancel. Full response is retained in
// .cardwork/source-review/twisted-image-rulings.json.
// Read the official Wizards Comprehensive Rules effective 2026-09-25 (the corpus
// pin), https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx;
// verified local extraction .cardwork/source-review/MagicCompRules-20260925.txt
// (SHA-256 6b93d3f8c647dd480ecf82c2405f06a48f78b9c3bb82f59aa7c774b9ca9e44c8).
// Sections 115.1a, 601.2a-i, 608.2b-c, 611.2a/c, 613.1g, 613.4a-d, 613.5 and
// 121.1-2 require the creature target, switch layer 7d and a card draw after the
// switch effect.
func TestTwistedImageSwitchesAndDraws(t *testing.T) {
	runSwitchPowerToughnessScenario(t, "4a40cee1-fc09-4f97-aef8-440778d8c0ca", "Twisted Image", 1, true, mana.U)
}

func runSwitchPowerToughnessScenario(t *testing.T, oracleID, name string, manaSpent int, draw bool, manaColors ...mana.Color) {
	t.Helper()

	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCreatureWithPowerToughness(g, game.Player2, 1, 3)
	spellID := addCardToHand(g, game.Player1, def)
	var drawID id.ID
	if draw {
		drawID = addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Scenario draw"}})
	}
	for _, color := range manaColors {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1,
		action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil),
	) {
		t.Fatalf("could not cast %s targeting a creature", name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.ManaSpentToCast != manaSpent || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("%s did not pay its printed mana cost: spell=%+v mana=%d", name, spell, g.Players[game.Player1].ManaPool.Total())
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if got := effectivePower(g, target); got != 3 {
		t.Fatalf("target power after %s = %d, want 3", name, got)
	}
	if got, available := effectiveToughness(g, target); !available || got != 1 {
		t.Fatalf("target toughness after %s = %d (available %t), want 1", name, got, available)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("resolved %s did not finish in its owner's graveyard", name)
	}
	if draw && !g.Players[game.Player1].Hand.Contains(drawID) {
		t.Fatalf("%s did not draw the top card of its controller's library", name)
	}

	engine.runEndingPhase(g, [game.NumPlayers]PlayerAgent{})
	if got := effectivePower(g, target); got != 1 {
		t.Fatalf("target power after the end of the turn = %d, want 1", got)
	}
	if got, available := effectiveToughness(g, target); !available || got != 3 {
		t.Fatalf("target toughness after the end of the turn = %d (available %t), want 3", got, available)
	}
}
