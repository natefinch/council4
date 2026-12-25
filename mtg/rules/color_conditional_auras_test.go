package rules

import (
	"reflect"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestColorConditionalAuraBranches(t *testing.T) {
	t.Run("Serra's Boon", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Serra's Boon Oracle ID 1521f26b-9972-4e95-9e14-3ccbb078a1c8,
		// printing revision eca4d77a-0bb2-464c-a85f-a22b3d15d7cd. Its pinned
		// face is {2}{W}, “Enchant creature / Enchanted creature gets +1/+2
		// as long as it's white. Otherwise, it gets -2/-1.” The current
		// Scryfall printing record fetched 2026-12-25 matches; its rulings URI
		// https://api.scryfall.com/cards/eca4d77a-0bb2-464c-a85f-a22b3d15d7cd/rulings
		// returned no rulings (data: []) on 2026-12-25. Official Wizards
		// Comprehensive Rules effective 2026-11-06,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 105.2 and 202.2a-c (objects can have multiple colors, any of
		// which satisfies “white”), 303.4a-b and 702.5a (Enchant defines the
		// Aura target and attachment), 601.2c/f-h and 608.3b-c (target choice,
		// paying the casting cost, and attachment on resolution), 611.3a-b
		// (a static effect applies continuously while its source is on the
		// battlefield), and 613.1e, 613.4c, 613.5 (color is evaluated in layer
		// 5, P/T modifiers in layer 7c, and layers continuously update).
		// The scenario pays {2}{W} per Aura, attaches to one white multicolor
		// creature for +1/+2 and one colorless creature for -2/-1.
		runColorConditionalAuraScenario(
			t, "1521f26b-9972-4e95-9e14-3ccbb078a1c8", "Serra's Boon",
			cost.Mana{cost.O(2), cost.W}, mana.W, color.White, color.Blue,
			1, 2, -2, -1,
		)
	})

	t.Run("Phyrexian Boon", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Phyrexian Boon Oracle ID a18e6468-b8a2-4681-b8fa-223ab5f3061a,
		// printing revision 0dbf0ef0-3e16-4c32-9d51-33fe23bbdc94. Its pinned
		// face is {2}{B}, “Enchant creature / Enchanted creature gets +2/+1
		// as long as it's black. Otherwise, it gets -1/-2.” The current
		// Scryfall printing record fetched 2026-12-25 matches; its rulings URI
		// https://api.scryfall.com/cards/0dbf0ef0-3e16-4c32-9d51-33fe23bbdc94/rulings
		// returned no rulings (data: []) on 2026-12-25. Official Wizards
		// Comprehensive Rules effective 2026-11-06,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 105.2 and 202.2a-c (objects can have multiple colors, any of
		// which satisfies “black”), 303.4a-b and 702.5a (Enchant defines the
		// Aura target and attachment), 601.2c/f-h and 608.3b-c (target choice,
		// paying the casting cost, and attachment on resolution), 611.3a-b
		// (a static effect applies continuously while its source is on the
		// battlefield), and 613.1e, 613.4c, 613.5 (color is evaluated in layer
		// 5, P/T modifiers in layer 7c, and layers continuously update).
		// The scenario pays {2}{B} per Aura, attaches to one black multicolor
		// creature for +2/+1 and one colorless creature for -1/-2.
		runColorConditionalAuraScenario(
			t, "a18e6468-b8a2-4681-b8fa-223ab5f3061a", "Phyrexian Boon",
			cost.Mana{cost.O(2), cost.B}, mana.B, color.Black, color.Green,
			2, 1, -1, -2,
		)
	})
}

func runColorConditionalAuraScenario(
	t *testing.T,
	oracleID, name string,
	expectedCost cost.Mana,
	coloredMana mana.Color,
	matchingColor, secondMatchingColor color.Color,
	positivePower, positiveToughness, negativePower, negativeToughness int,
) {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default registry lookup for %s: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID lookup returned %q, want %q", def.Name, name)
	}
	if !reflect.DeepEqual(def.ManaCost.Val, expectedCost) {
		t.Fatalf("%s mana cost = %v, want %v", name, def.ManaCost.Val, expectedCost)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	targets := []*game.Permanent{
		addCombatPermanent(g, game.Player2, colorConditionalAuraTestCreature(
			name+" matching creature", matchingColor, secondMatchingColor,
		)),
		addCombatPermanent(g, game.Player2, colorConditionalAuraTestCreature(
			name+" other creature",
		)),
	}
	auraIDs := []id.ID{
		addCardToHand(g, game.Player1, def),
		addCardToHand(g, game.Player1, def),
	}
	g.Players[game.Player1].ManaPool.Add(coloredMana, 6)

	for i, target := range targets {
		setMainPhasePriority(g, game.Player1)
		cast := action.CastSpell(
			auraIDs[i], []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
		)
		if !containsAction(engine.legalActions(g, game.Player1), cast) ||
			!engine.applyAction(g, game.Player1, cast) {
			t.Fatalf("%s could not be cast for {2} plus its colored mana targeting creature %v", name, target.ObjectID)
		}
		if got, want := g.Players[game.Player1].ManaPool.Amount(coloredMana), 3*(1-i); got != want {
			t.Fatalf("%s left %d colored mana after cast, want %d", name, got, want)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		aura, ok := findPermanentByCardID(g, auraIDs[i])
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
			t.Fatalf("%s did not resolve attached to its chosen creature: %+v", name, aura)
		}

		powerDelta, toughnessDelta := positivePower, positiveToughness
		if i == 1 {
			powerDelta, toughnessDelta = negativePower, negativeToughness
		}
		if got, want := effectivePower(g, target), 5+powerDelta; got != want {
			t.Fatalf("%s gives creature %v power %d, want %d", name, target.ObjectID, got, want)
		}
		if got, ok := effectiveToughness(g, target); !ok || got != 5+toughnessDelta {
			t.Fatalf("%s gives creature %v toughness %d (exists %v), want %d", name, target.ObjectID, got, ok, 5+toughnessDelta)
		}
	}
}

func colorConditionalAuraTestCreature(name string, colors ...color.Color) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Colors:    colors,
		Power:     opt.Val(game.PT{Value: 5}),
		Toughness: opt.Val(game.PT{Value: 5}),
	}}
}
