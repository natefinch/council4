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
	"github.com/natefinch/council4/opt"
)

func TestColorChangingCantripWisps(t *testing.T) {
	t.Run("Cerulean Wisps", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Cerulean Wisps Oracle ID a6605c50-558e-417c-8c75-6c45b06d6e13,
		// printing revision 0dca4f46-0aad-484f-b4ea-ed61a4fc1a89, {U} Instant:
		// “Target creature becomes blue until end of turn. Untap that creature.
		// / Draw a card.” Its Scryfall rulings endpoint
		// https://api.scryfall.com/cards/0dca4f46-0aad-484f-b4ea-ed61a4fc1a89/rulings
		// was retrieved 2026-12-25 and returned three WotC rulings dated
		// 2008-05-01: changing a permanent's color replaces its old colors
		// unless “in addition” is stated, changing its color does not change its
		// text, and colorless is not a color. The official Comprehensive Rules
		// effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (linked from https://magic.wizards.com/en/rules), were read at 105.3
		// (color changes replace the old colors), 115.1a and 601.2c/f/h (choose
		// the creature target and pay {U}), 608.2b/c (recheck targets and follow
		// the instructions in order), 611.2a/c, 613.1e, and 514.2 (the color
		// effect is locked to the resolving target, applies in layer 5, and
		// ends in cleanup), 701.26a/b (untap a tapped permanent), and 121.1/2
		// (draw the top card).
		runColorChangingCantripWisp(t, colorChangingWispScenario{
			oracleID:       "a6605c50-558e-417c-8c75-6c45b06d6e13",
			name:           "Cerulean Wisps",
			payment:        mana.U,
			targetColor:    color.Blue,
			startTapped:    true,
			shouldBeTapped: false,
			powerAfter:     2,
		})
	})
	t.Run("Niveous Wisps", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Niveous Wisps Oracle ID e4ecd56c-216d-4c3a-9dfa-09ae1be03e4f,
		// printing revision bea1e2c4-1671-4322-b8ba-e4e1a879cf37, {W} Instant:
		// “Target creature becomes white until end of turn. Tap that creature.
		// / Draw a card.” Its Scryfall rulings endpoint
		// https://api.scryfall.com/cards/bea1e2c4-1671-4322-b8ba-e4e1a879cf37/rulings
		// was retrieved 2026-12-25 and returned three WotC rulings dated
		// 2008-05-01: changing a permanent's color replaces its old colors
		// unless “in addition” is stated, changing its color does not change its
		// text, and colorless is not a color. The official Comprehensive Rules
		// effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (linked from https://magic.wizards.com/en/rules), were read at 105.3
		// (color changes replace the old colors), 115.1a and 601.2c/f/h (choose
		// the creature target and pay {W}), 608.2b/c (recheck targets and follow
		// the instructions in order), 611.2a/c, 613.1e, and 514.2 (the color
		// effect is locked to the resolving target, applies in layer 5, and
		// ends in cleanup), 701.26a/b (tap an untapped permanent), and 121.1/2
		// (draw the top card).
		runColorChangingCantripWisp(t, colorChangingWispScenario{
			oracleID:       "e4ecd56c-216d-4c3a-9dfa-09ae1be03e4f",
			name:           "Niveous Wisps",
			payment:        mana.W,
			targetColor:    color.White,
			shouldBeTapped: true,
			powerAfter:     2,
		})
	})
	t.Run("Viridescent Wisps", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Viridescent Wisps Oracle ID 3003e19e-ae60-4e10-b688-d0cac2a63cb2,
		// printing revision 6c33871f-0e6a-4616-b484-e79b1945255f, {G} Instant:
		// “Target creature becomes green and gets +1/+0 until end of turn. /
		// Draw a card.” Its Scryfall rulings endpoint
		// https://api.scryfall.com/cards/6c33871f-0e6a-4616-b484-e79b1945255f/rulings
		// was retrieved 2026-12-25 and returned three WotC rulings dated
		// 2008-05-01: changing a permanent's color replaces its old colors
		// unless “in addition” is stated, changing its color does not change its
		// text, and colorless is not a color. The official Comprehensive Rules
		// effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (linked from https://magic.wizards.com/en/rules), were read at 105.3
		// (color changes replace the old colors), 115.1a and 601.2c/f/h (choose
		// the creature target and pay {G}), 608.2b/c (recheck targets and follow
		// the instructions in order), 611.2a/c, 613.1e, 613.1g, 613.4c, and
		// 514.2 (both color and +1/+0 effects are locked to the resolving
		// target, apply in their respective layers, and end in cleanup), and
		// 121.1/2 (draw the top card).
		runColorChangingCantripWisp(t, colorChangingWispScenario{
			oracleID:       "3003e19e-ae60-4e10-b688-d0cac2a63cb2",
			name:           "Viridescent Wisps",
			payment:        mana.G,
			targetColor:    color.Green,
			shouldBeTapped: false,
			powerAfter:     3,
		})
	})
}

type colorChangingWispScenario struct {
	oracleID       string
	name           string
	payment        mana.Color
	targetColor    color.Color
	startTapped    bool
	shouldBeTapped bool
	powerAfter     int
}

func runColorChangingCantripWisp(t *testing.T, scenario colorChangingWispScenario) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(scenario.oracleID)
	if err != nil {
		t.Fatalf("exact card lookup failed: %v", err)
	}
	if def.Name != scenario.name {
		t.Fatalf("exact card lookup returned %q, want %q", def.Name, scenario.name)
	}

	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:      "Wisps target",
		Colors:    []color.Color{color.Red, color.Green},
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	target.Tapped = scenario.startTapped
	spellID := addCardToHand(g, game.Player1, def)
	drawID := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Wisps draw marker"}})
	g.Players[game.Player1].ManaPool.Add(scenario.payment, 1)
	setMainPhasePriority(g, game.Player1)

	cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s could not be cast for its printed cost targeting a creature", scenario.name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || spell.SourceID != spellID ||
		spell.ManaSpentToCast != 1 || len(spell.Targets) != 1 ||
		spell.Targets[0].PermanentID != target.ObjectID {
		t.Fatalf("%s stack object = %+v, want one paid spell with its chosen creature target", scenario.name, spell)
	}
	if got := g.Players[game.Player1].ManaPool.Amount(scenario.payment); got != 0 {
		t.Fatalf("%s left %d of its sole colored mana unpaid", scenario.name, got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	assertWispsColors(t, g, target, scenario.targetColor)
	if target.Tapped != scenario.shouldBeTapped {
		t.Fatalf("%s left its target tapped = %t, want %t", scenario.name, target.Tapped, scenario.shouldBeTapped)
	}
	if got := effectivePower(g, target); got != scenario.powerAfter {
		t.Fatalf("%s target power = %d, want %d", scenario.name, got, scenario.powerAfter)
	}
	if got, available := effectiveToughness(g, target); !available || got != 2 {
		t.Fatalf("%s target toughness = %d (available %t), want 2", scenario.name, got, available)
	}
	if !g.Players[game.Player1].Hand.Contains(drawID) {
		t.Fatalf("%s did not draw its controller's top library card", scenario.name)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not finish resolving to its owner's graveyard", scenario.name)
	}

	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	assertWispsColors(t, g, target, color.Red, color.Green)
	if got := effectivePower(g, target); got != 2 {
		t.Fatalf("%s target power after cleanup = %d, want 2", scenario.name, got)
	}
	if target.Tapped != scenario.shouldBeTapped {
		t.Fatalf("%s target tapped state changed during cleanup: got %t", scenario.name, target.Tapped)
	}
}

func assertWispsColors(t *testing.T, g *game.Game, permanent *game.Permanent, want ...color.Color) {
	t.Helper()
	got := permanentEffectiveColors(g, permanent)
	if len(got) != len(want) {
		t.Fatalf("permanent %d colors = %v, want %v", permanent.ObjectID, got, want)
	}
	for _, color := range want {
		if !slices.Contains(got, color) {
			t.Fatalf("permanent %d colors = %v, want %v", permanent.ObjectID, got, want)
		}
	}
}
