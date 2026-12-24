package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Malicious Malfunction, Oracle ID c7ecaa1a-fbf7-436b-a1c9-d7810b0dc5dc,
// printing 56e7415f-f014-4ece-81db-d8271444d9e9; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4. Exact
// current Oracle text: “All creatures get -2/-2 until end of turn. If a creature
// would die this turn, exile it instead.” Confirmed against Scryfall's printing
// endpoint https://api.scryfall.com/cards/56e7415f-f014-4ece-81db-d8271444d9e9.
// The two rulings retrieved on 2026-12-24 from
// https://api.scryfall.com/cards/56e7415f-f014-4ece-81db-d8271444d9e9/rulings
// are dated 2022-02-18: “Creatures that would die for any reason this turn are
// exiled instead, not just creatures that would die after getting -2/-2.” And:
// “While the -2/-2 applies only to creatures that are on the battlefield as
// Malicious Malfunction resolves, the replacement effect applies to all
// creatures that turn, including ones that enter the battlefield after
// Malicious Malfunction resolves or noncreatures that become creatures after
// Malicious Malfunction resolves.”
// WotC Comprehensive Rules effective 2026-09-25 (the pinned edition),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659).
// Read 611.2a/c, 613.4c, 614.1a/4, 616.1, 700.4, and 704.5f: the P/T effect
// lasts to end of turn and locks its affected creatures as it resolves; “die”
// is battlefield-to-graveyard, whose event the new replacement redirects.
func TestMaliciousMalfunctionScenario(t *testing.T) {
	t.Run("mass_debuff_and_later_creature_exile", func(t *testing.T) {
		massCreatureDebuffExileScenario(t, authored.MaliciousMalfunction.OracleID, "Malicious Malfunction", false)
	})
}

// Source review: Flaying Tendrils, Oracle ID cc2d016a-af44-427b-a25a-593274369449,
// printing 77899cb2-4d87-4c2d-99ae-1ae75bc5dc86; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4. Exact
// current Oracle text is in two paragraphs: “Devoid (This card has no color.)”
// and “All creatures get -2/-2 until end of turn. If a creature would die this
// turn, exile it instead.” Confirmed against Scryfall's printing endpoint
// https://api.scryfall.com/cards/77899cb2-4d87-4c2d-99ae-1ae75bc5dc86.
// The two rulings retrieved on 2026-12-24 from
// https://api.scryfall.com/cards/77899cb2-4d87-4c2d-99ae-1ae75bc5dc86/rulings
// are dated 2016-01-22: “Only creatures that are on the battlefield as Flaying
// Tendrils resolves will get -2/-2. However, any creature that would die that
// turn will be exiled, even if it wasn’t on the battlefield or wasn’t a
// creature as Flaying Tendrils resolved.” And: “Creatures that Flaying
// Tendrils would cause to die will be exiled instead. The game doesn’t check
// to see which creatures die until after Flaying Tendrils has finished
// resolving.”
// WotC Comprehensive Rules effective 2026-09-25 (the pinned edition),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659).
// Read 611.2a/c, 613.4c, 614.1a/4, 616.1, 700.4, 704.5f, and 702.114a: the
// P/T effect lasts to end of turn and locks its affected creatures as it
// resolves; “die” is battlefield-to-graveyard, replaced with exile; Devoid
// makes this object colorless everywhere.
func TestFlayingTendrilsScenario(t *testing.T) {
	t.Run("devoid_mass_debuff_and_later_creature_exile", func(t *testing.T) {
		massCreatureDebuffExileScenario(t, authored.FlayingTendrils.OracleID, "Flaying Tendrils", true)
	})
}

func massCreatureDebuffExileScenario(t *testing.T, oracleID, name string, devoid bool) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def.Name != name {
		t.Fatalf("exact %s registry lookup = %v, %v", name, def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)

	fragile := addCombatPermanent(g, game.Player2, vanillaCreature("Fragile creature", 1, 1))
	survivor := addCombatPermanent(g, game.Player3, vanillaCreature("Surviving creature", 4, 4))
	spellID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 2)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
		t.Fatalf("%s did not cast for {1}{B}{B}", name)
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("%s did not pay {1}{B}{B}", name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell {
		t.Fatalf("%s was not put on the stack: %+v", name, spell)
	}
	if devoid {
		requireSpellColors(t, g, spell)
	} else {
		requireSpellColors(t, g, spell, color.Black)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	engine.applyStateBasedActions(g)
	if !g.Players[game.Player2].Exile.Contains(fragile.CardInstanceID) ||
		g.Players[game.Player2].Graveyard.Contains(fragile.CardInstanceID) {
		t.Fatalf("%s did not exile the 1/1 that died from its -2/-2: exile=%t graveyard=%t",
			name,
			g.Players[game.Player2].Exile.Contains(fragile.CardInstanceID),
			g.Players[game.Player2].Graveyard.Contains(fragile.CardInstanceID))
	}
	if got := effectivePower(g, survivor); got != 2 {
		t.Fatalf("%s left surviving creature power at %d, want 2", name, got)
	}
	if got, valid := effectiveToughness(g, survivor); !valid || got != 2 {
		t.Fatalf("%s left surviving creature toughness at %d (valid=%t), want 2", name, got, valid)
	}

	late := addCombatPermanent(g, game.Player4, vanillaCreature("Later creature", 2, 2))
	if got := effectivePower(g, late); got != 2 {
		t.Fatalf("%s reduced a creature that entered after resolution to power %d", name, got)
	}
	if got, valid := effectiveToughness(g, late); !valid || got != 2 {
		t.Fatalf("%s reduced a creature that entered after resolution to toughness %d (valid=%t)", name, got, valid)
	}
	addEffectSpellToStack(g, game.Player1, game.Destroy{
		Object: game.TargetPermanentReference(0),
	}, []game.Target{game.PermanentTarget(late.ObjectID)})
	engine.resolveTopOfStack(g, &TurnLog{})
	engine.applyStateBasedActions(g)
	if !g.Players[game.Player4].Exile.Contains(late.CardInstanceID) ||
		g.Players[game.Player4].Graveyard.Contains(late.CardInstanceID) {
		t.Fatalf("%s did not exile the later creature killed by a different effect: exile=%t graveyard=%t",
			name,
			g.Players[game.Player4].Exile.Contains(late.CardInstanceID),
			g.Players[game.Player4].Graveyard.Contains(late.CardInstanceID))
	}
}
