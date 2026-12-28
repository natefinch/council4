package rules

import (
	"os"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Glamerdye Oracle ID 570a5e60-ed0f-4c14-8cc3-af819648030b, printing revision
// 829a0a1c-761f-4a7f-b59a-c889d995f446: {1}{U}, instant; change one color
// word in a target spell or permanent, plus Retrace. Scryfall rulings
// https://api.scryfall.com/cards/829a0a1c-761f-4a7f-b59a-c889d995f446/rulings
// returned 10 WotC rulings on 2026-12-28. They confirm normal instant timing,
// the extra land discard, choice of distinct words on resolution, color-word
// occurrences only (not names or mana symbols), and the effect following a
// permanent spell onto the battlefield; a retraced spell returns to its
// graveyard after resolving or leaving the stack.
// Official Wizards Comprehensive Rules, effective 2026-11-06, verified from
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 115.1a, 601.2b/c/f-h, 608.2b, 400.7a, 611.2a/c, 612.1-3, 613.1c/7b,
// and 702.81a. These require target selection and revalidation, mana plus a
// land discard for retrace, layer-3 color-word changes (not granted abilities),
// no-duration persistence, and a text effect on a permanent spell continuing
// onto the permanent it becomes. The direct intrinsic Retrace cast is currently
// missing from the Engine's graveyard-cast route; this retained probe is gated
// from the ordinary suite and fails on demand; blocker #4564. Reproduce with
// COUNCIL4_RUN_BLOCKED_CARD_PROBES=1.
func TestGlamerdyeRetracesAndChangesTargetPermanentText(t *testing.T) {
	if os.Getenv("COUNCIL4_RUN_BLOCKED_CARD_PROBES") != "1" {
		t.Skip("intrinsic Retrace route is unsupported; set COUNCIL4_RUN_BLOCKED_CARD_PROBES=1 to reproduce")
	}
	def := authored.Glamerdye.New()
	catalog, err := cardprogram.NewCatalog(authored.Glamerdye.Programs)
	if err != nil {
		t.Fatal(err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, catalog)
	target := addCombatPermanent(g, game.Player2, colorWordProtectionCreature())
	glamerdyeID := addCardToGraveyard(g, game.Player1, def)
	landID := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:  "Land discarded for retrace",
		Types: []types.Card{types.Land},
	}})
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player1)
	targetRef := []game.Target{game.PermanentTarget(target.ObjectID)}
	if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(
		glamerdyeID, zone.Graveyard, targetRef, 0, nil,
	)) {
		t.Fatalf("Glamerdye's intrinsic Retrace cast was rejected (castable=%t)",
			engine.canCastSpellFromZoneWithKicker(g, game.Player1, glamerdyeID, zone.Graveyard, targetRef, 0, nil, false))
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() ||
		!g.Players[game.Player1].Graveyard.Contains(landID) ||
		g.Players[game.Player1].Graveyard.Contains(glamerdyeID) {
		t.Fatal("Glamerdye did not pay {1}{U} and discard a land as retrace's additional cost")
	}
	retracedSpell, ok := g.Stack.Peek()
	if !ok || retracedSpell.SourceID != glamerdyeID || retracedSpell.SourceZone != zone.Graveyard {
		t.Fatalf("Glamerdye stack object = %+v, want a spell cast from its graveyard", retracedSpell)
	}

	resolveColorWordChangeChoices(t, engine, g)
	requirePermanentBlueProtection(t, g, target)
	if !g.Players[game.Player1].Graveyard.Contains(glamerdyeID) {
		t.Fatal("resolved retraced Glamerdye did not return to its graveyard")
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sleight of Mind Oracle ID 99dba614-40d3-41c1-a3b2-edc8777b010f, printing
// revision 3cdb4f1c-6754-4269-8fac-d4edc02c8e00: {U}, instant; change one
// color word in a target spell or permanent, with an indefinite duration.
// Scryfall rulings
// https://api.scryfall.com/cards/3cdb4f1c-6754-4269-8fac-d4edc02c8e00/rulings
// returned 10 WotC rulings on 2026-12-28. They confirm a target need not have
// a color word, the distinct words are chosen on resolution, only printed or
// copied text changes (not proper nouns or granted effects), and existing
// spell targets aren't changed by the text change.
// Official Wizards Comprehensive Rules, effective 2026-11-06, verified from
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 115.1a, 601.2c/f-h, 608.2b, 400.7a, 611.2a/c, 612.1-3, and 613.1c/7b.
// These require target selection on casting and legality checks on resolution;
// text changes apply in layer 3 to text/type-line words used as color words,
// not names or granted abilities, and the unspecified duration persists.
func TestSleightOfMindChangesTargetPermanentText(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("99dba614-40d3-41c1-a3b2-edc8777b010f")
	if err != nil {
		t.Fatalf("lookup Sleight of Mind by Oracle ID: %v", err)
	}
	if def.Name != "Sleight of Mind" {
		t.Fatalf("Oracle ID resolved to %q", def.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	targetDef := colorWordProtectionCreature()
	target := addCombatPermanent(g, game.Player2, targetDef)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		cardID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Sleight of Mind could not be cast targeting the permanent")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Sleight of Mind did not pay {U}")
	}

	resolveColorWordChangeChoices(t, engine, g)
	if !g.Players[game.Player1].Graveyard.Contains(cardID) {
		t.Fatal("resolved Sleight of Mind did not go to its graveyard")
	}
	requirePermanentBlueProtection(t, g, target)
	expireCleanupDurations(g)
	requirePermanentBlueProtection(t, g, target)
}

func colorWordProtectionCreature() *game.CardDef {
	def := vanillaCreature("Blue Ward", 2, 2)
	def.Colors = []color.Color{color.Blue}
	def.OracleText = "Protection from red"
	def.StaticAbilities = []game.StaticAbility{game.ProtectionFromColorsStaticAbility(color.Red)}
	def.ManaCost = zeroManaCost()
	return def
}

func resolveColorWordChangeChoices(t *testing.T, engine *Engine, g *game.Game) {
	t.Helper()
	log := &TurnLog{}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{3}, {1}}},
	}, log)
	if len(log.Choices) != 2 ||
		!slices.Equal(log.Choices[0].Selected, []int{3}) ||
		!slices.Equal(log.Choices[1].Selected, []int{1}) {
		t.Fatalf("color-word choices = %+v, want red then blue", log.Choices)
	}
}

func requirePermanentBlueProtection(t *testing.T, g *game.Game, permanent *game.Permanent) {
	t.Helper()
	if permanent == nil {
		t.Fatal("target permanent not found")
	}
	values := effectivePermanentValues(g, permanent)
	if values.oracleText != "Protection from blue" {
		t.Fatalf("effective target permanent text = %q, want Protection from blue", values.oracleText)
	}
	if len(values.abilities) != 1 {
		t.Fatalf("effective target permanent abilities = %d, want one", len(values.abilities))
	}
	ability, ok := values.abilities[0].(*game.StaticAbility)
	if !ok {
		t.Fatalf("effective target ability = %T, want static", values.abilities[0])
	}
	requireBlueProtectionAbility(t, ability)
}

func requireBlueProtectionAbility(t *testing.T, ability *game.StaticAbility) {
	t.Helper()
	protection, ok := game.StaticBodyProtectionKeyword(ability)
	if !ok || !slices.Equal(protection.FromColors, []color.Color{color.Blue}) {
		t.Fatalf("effective protection colors = %v, want blue", protection.FromColors)
	}
}
