package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Nature's Revolt Oracle ID 0df0503b-25e7-499b-a703-a867f2da790c, printing
// e0c9b948-63f9-458d-82ae-69ebe2ac9fe0, type line "Enchantment", mana cost
// "{3}{G}{G}", and Oracle text "All lands are 2/2 creatures that are still
// lands." Its rulings URI
// https://api.scryfall.com/cards/e0c9b948-63f9-458d-82ae-69ebe2ac9fe0/rulings
// returned one WotC ruling on 2026-12-24 (2008-08-01): a noncreature
// permanent that becomes a creature can attack or activate {T} abilities only
// if its controller has continuously controlled it since the beginning of
// their most recent turn; its time as a creature is immaterial.
// Living Plane Oracle ID 30e99293-3212-4e3f-b543-b1c7c416575d, printing
// 0b944310-3170-4b57-95e0-2b78a3b50f95, type line "World Enchantment", mana
// cost "{2}{G}{G}", and Oracle text "All lands are 1/1 creatures that are
// still lands." Its rulings URI
// https://api.scryfall.com/cards/0b944310-3170-4b57-95e0-2b78a3b50f95/rulings
// returned two WotC rulings on 2026-12-24: the 2009-10-01 ruling states the
// same summoning-sickness rule; the 2008-10-01 ruling states that its World
// supertype invokes the world rule: an entering World permanent puts existing
// World permanents into their owners' graveyards, and simultaneous ones all go
// to their owners' graveyards.
// Complete API responses are retained in .cardwork/source-review/.
// Official CR effective 2026-11-06, verified TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 205.1b (the exact land-animation wording preserves other card types,
// land types, and supertypes), 205.4f and 704.5k (World rule), 302.6
// (summoning sickness), 601.2 (casting and paying costs), 608.3a (a targetless
// permanent spell enters the battlefield on resolution), 611.3a-c (static
// continuous effects apply dynamically while their source is in its zone),
// 613.1/613.1d/613.1g and 613.4b (type changes precede setting base P/T),
// and 613.7/613.7a (timestamp ordering of static effects).
func TestLandAnimationEnchantments(t *testing.T) {
	tests := []struct {
		name     string
		oracleID string
		generic  int
		power    int
		subtype  types.Sub
		world    bool
	}{
		{name: "Nature's Revolt", oracleID: "0df0503b-25e7-499b-a703-a867f2da790c", generic: 3, power: 2, subtype: types.Plains},
		{name: "Living Plane", oracleID: "30e99293-3212-4e3f-b543-b1c7c416575d", generic: 2, power: 1, subtype: types.Plains, world: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(test.oracleID)
			if err != nil {
				t.Fatal(err)
			}
			if def.Name != test.name {
				t.Fatalf("Oracle ID lookup returned %q, want %q", def.Name, test.name)
			}

			g, _ := setupBestowMain(t)
			engine := NewEngineWithPrograms(nil, registry.Programs())
			land := addBasicLandWithManaPermanent(g, game.Player1, "Existing Plains", types.Plains, mana.W)
			nonland := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name: "Artifact control", Types: []types.Card{types.Artifact},
			}})
			spell := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.C, test.generic)
			g.Players[game.Player1].ManaPool.Add(mana.G, 2)
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 0, nil)) {
				t.Fatalf("%s could not be cast from hand", test.name)
			}
			if g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 ||
				g.Players[game.Player1].ManaPool.Amount(mana.G) != 0 {
				t.Fatalf("%s did not pay its printed mana cost", test.name)
			}
			engine.resolveTopOfStack(g, &TurnLog{})

			permanent := permanentByCardID(g, spell)
			if permanent == nil {
				t.Fatalf("%s did not resolve onto the battlefield", test.name)
			}
			if test.world && !slices.Contains(def.CardFace.Supertypes, types.World) {
				t.Fatal("Living Plane lost its World supertype")
			}
			assertLandAnimation(t, g, land, test.subtype, test.power)
			laterLand := addBasicLandWithManaPermanent(g, game.Player2, "Later Forest", types.Forest, mana.G)
			assertLandAnimation(t, g, laterLand, types.Forest, test.power)
			if permanentHasType(g, nonland, types.Creature) {
				t.Fatal("nonland permanent became a creature")
			}
		})
	}
}

func assertLandAnimation(t *testing.T, g *game.Game, land *game.Permanent, subtype types.Sub, power int) {
	t.Helper()
	values := effectivePermanentValues(g, land)
	if !slices.Contains(values.types, types.Land) || !slices.Contains(values.types, types.Creature) {
		t.Fatalf("%s effective types = %v, want both Land and Creature", values.name, values.types)
	}
	if !slices.Contains(values.subtypes, subtype) {
		t.Fatalf("%s effective subtypes = %v, want to retain %s", values.name, values.subtypes, subtype)
	}
	if !values.powerOK || !values.toughnessOK || values.power != power || values.toughness != power {
		t.Fatalf("%s effective P/T = %d/%d, want %d/%d",
			values.name, values.power, values.toughness, power, power)
	}
}
