package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Alter Reality (Torment, 64cd68be-6e6a-4577-8465-a892463b6d6c)
// uses the unregistered fixture and Oracle/rulings reviewed in
// spell_text_effects_test.go. Its text change also targets a permanent already
// on the battlefield and chooses distinct color words on resolution.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 612.1–3, 613.1c/f, 613.7b: change printed or copiable text in layer 3,
// in timestamp order, without changing layer-6 grants. 702.11d and
// 702.16b/e use the new color for targeting and damage prevention. 707.2
// excludes the text effect itself from a subsequent copy.
func TestBattlefieldTextChangeSwitchesSilverKnightProtection(t *testing.T) {
	engine, alterReality := alterRealityTextFixture(t)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	registry := cards.NewDefaultRegistry()
	knight := addCombatPermanent(g, game.Player2, registry.Lookup("Silver Knight"))
	targets := []game.Target{game.PermanentTarget(knight.ObjectID)}
	alterID := addCardToHand(g, game.Player1, alterReality)
	unsummon := addCardToHand(g, game.Player1, registry.Lookup("Unsummon"))
	bolt := addCardToHand(g, game.Player1, registry.Lookup("Lightning Bolt"))
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.U, 1)
	pool.Add(mana.R, 1)
	setMainPhasePriority(g, game.Player1)
	checkTargeting := func(wantUnsummon, wantBolt bool) {
		t.Helper()
		if got := engine.canCastSpell(g, game.Player1, unsummon, targets, 0, nil); got != wantUnsummon {
			t.Errorf("Unsummon can target Silver Knight = %t, want %t", got, wantUnsummon)
		}
		if got := engine.canCastSpell(g, game.Player1, bolt, targets, 0, nil); got != wantBolt {
			t.Errorf("Lightning Bolt can target Silver Knight = %t, want %t", got, wantBolt)
		}
	}
	checkTargeting(true, false)
	if !engine.applyAction(g, game.Player1, action.CastSpell(alterID, targets, 0, nil)) || pool.Total() != 0 {
		t.Fatal("Alter Reality did not target Silver Knight and pay {1}{U}")
	}
	log := TurnLog{}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{3}, {1}}},
	}, &log)
	if len(log.Choices) != 2 || !slices.Equal(log.Choices[0].Selected, []int{3}) ||
		!slices.Equal(log.Choices[1].Selected, []int{1}) {
		t.Fatalf("resolution choices = %+v, want red then blue", log.Choices)
	}
	if got := strings.TrimSpace(effectivePermanentValues(g, knight).oracleText); got != "First strike, protection from blue" {
		t.Fatalf("effective Silver Knight text = %q, want first strike and protection from blue", got)
	}
	pool.Add(mana.U, 1)
	pool.Add(mana.R, 1)
	setMainPhasePriority(g, game.Player1)
	checkTargeting(false, true)
}

func TestBattlefieldTextChangeRewritesCopiedKeywordsNotGrants(t *testing.T) {
	engine := NewEngine(nil)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	def := vanillaCreature("Color-qualified abilities", 8, 8)
	const printedText = "Protection from red, hexproof from blue and from black"
	def.OracleText = printedText
	def.StaticAbilities = []game.StaticAbility{
		game.ProtectionFromColorsStaticAbility(color.Red),
		game.HexproofFromColorsStaticAbility(color.Blue, color.Black),
	}
	resolve := func(permanent *game.Permanent, effect game.ContinuousEffect, duration game.EffectDuration) {
		addEffectSpellToStack(g, game.Player1, game.ApplyContinuous{
			Object:            opt.Val(game.TargetObjectReference(0)),
			ContinuousEffects: []game.ContinuousEffect{effect},
			Duration:          duration,
		}, []game.Target{game.PermanentTarget(permanent.ObjectID)})
		engine.resolveTopOfStack(g, &TurnLog{})
	}
	checkHexproof := func(permanent *game.Permanent, want ...color.Color) {
		t.Helper()
		if got := permanentHexproofFromColors(g, permanent); !slices.Equal(got, want) {
			t.Errorf("effective hexproof colors = %v, want %v", got, want)
		}
	}
	blueToGreen := game.ContinuousEffect{Layer: game.LayerText, TextFrom: "blue", TextTo: "green"}
	original := addCombatPermanent(g, game.Player1, def)
	resolve(original, blueToGreen, game.DurationPermanent)
	checkHexproof(original, color.Green, color.Black)

	// A copy takes the original's printed hexproof, not the layer-3 change.
	copied := addCombatPermanent(g, game.Player1, vanillaCreature("Copy", 2, 2))
	replacement := game.EntersAsCopyReplacement("Enter as a copy", &game.Selection{RequiredTypes: []types.Card{types.Creature}},
		false, false, nil, false, nil, nil)
	applyEntersAsCopy(enterBattlefieldContext{}, g, copied, &replacement.Replacement)
	requirePermanentText(t, g, copied, printedText)
	checkHexproof(copied, color.Blue, color.Black)

	// The later red-to-blue effect is not subject to the earlier blue-to-green
	// effect. Both substitutions operate on the copied abilities.
	resolve(copied, blueToGreen, game.DurationPermanent)
	resolve(copied, game.ContinuousEffect{Layer: game.LayerText, TextFrom: "red", TextTo: "blue"}, game.DurationUntilEndOfTurn)
	checkHexproof(copied, color.Green, color.Black)
	checkDamage := func(permanent *game.Permanent, c color.Color, want int) {
		t.Helper()
		source := addColoredSourceCard(g, game.Player2, c)
		if got := dealPermanentDamage(g, source, 0, game.Player2, permanent, 1, false); got != want {
			t.Errorf("damage dealt by a %s source = %d, want %d", c, got, want)
		}
	}
	checkDamage(copied, color.Blue, 0)
	checkDamage(copied, color.Red, 1)
	checkDamage(original, color.Red, 0)
	checkDamage(original, color.Blue, 1)

	// A later ability grant retains its own red protection despite red→blue.
	grant := game.ProtectionFromColorsStaticAbility(color.Red)
	resolve(copied, game.ContinuousEffect{Layer: game.LayerAbility, AddAbilities: []game.Ability{&grant}}, game.DurationPermanent)
	checkDamage(copied, color.Red, 0)
	checkDamage(copied, color.Blue, 0)
	expireCleanupDurations(g)
	checkDamage(copied, color.Blue, 1)
	checkHexproof(copied, color.Green, color.Black)

	printedProtection, _ := game.StaticBodyProtectionKeyword(&def.StaticAbilities[0])
	printedHexproof, _ := game.StaticBodyHexproofFromKeyword(&def.StaticAbilities[1])
	if def.OracleText != printedText || !slices.Equal(printedProtection.FromColors, []color.Color{color.Red}) ||
		!slices.Equal(printedHexproof.FromColors, []color.Color{color.Blue, color.Black}) {
		t.Fatalf("backing definition changed: text %q, protection %v, hexproof %v",
			def.OracleText, printedProtection.FromColors, printedHexproof.FromColors)
	}
}
