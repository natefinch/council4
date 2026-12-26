package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Grounded Oracle ID cca3557c-c911-494e-95e7-cebec3442d63, printing revision
// dc4982f0-0ede-4846-82c8-bcf7ad63d099: {1}{G}, Enchantment — Aura,
// “Enchant creature / Enchanted creature loses flying.” Exact-printing rulings
// https://api.scryfall.com/cards/dc4982f0-0ede-4846-82c8-bcf7ad63d099/rulings
// returned the WotC ruling dated 2012-05-01 on 2026-12-25: the creature can
// later gain flying from another effect, which overrides Grounded's effect.
// Official CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 303.4a-b and 702.5a (Enchant defines the Aura spell's creature target
// and what is enchanted), 601.2c/f-h (choose the target and pay {1}{G}),
// 608.2b and 608.3b-c (recheck the target and attach the resolving Aura),
// 611.3a-b (the Aura's static effect continuously applies while it is on the
// battlefield), 113.10 and 113.10b-c (losing flying removes every instance,
// subject to the most recent effect), 613.1f, 613.3 and 613.7a (ability edits
// apply in layer 6 and a later timestamped grant can restore flying), and
// 702.9a-b (flying's evasion behavior). Grounded resolves attached to the
// chosen creature and removes its flying while the Aura remains on the
// battlefield.
func TestGroundedEnchantsFlyingCreatureAndRemovesFlying(t *testing.T) {
	t.Run("Grounded", func(t *testing.T) {
		def := evasionAuraCard(t, "cca3557c-c911-494e-95e7-cebec3442d63", "Grounded")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCombatPermanent(g, game.Player2, evasionTestCreature("Flying creature", game.FlyingStaticBody))

		if !hasKeyword(g, target, game.Flying) {
			t.Fatal("test creature must begin with flying")
		}
		resolveEvasionAura(t, g, engine, def, "Grounded", game.Player1, target, mana.C, mana.G)

		if hasKeyword(g, target, game.Flying) {
			t.Fatal("Grounded left flying on the enchanted creature")
		}
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Sky Tether Oracle ID 06548af1-4fda-435c-ac32-bbf7afafb34e, printing revision
// ec7b4430-95c0-424b-a365-4ae467bb303d: {W}, Enchantment — Aura,
// “Enchant creature / Enchanted creature has defender and loses flying.”
// Exact-printing rulings
// https://api.scryfall.com/cards/ec7b4430-95c0-424b-a365-4ae467bb303d/rulings
// returned two WotC rulings on 2026-12-25 (2019-01-25): it can enchant a
// creature that never had flying, and the enchanted creature can later gain
// flying from another effect. Official CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 303.4a-b and 702.5a (Enchant defines the Aura spell's creature target
// and what is enchanted), 601.2c/f-h (choose the target and pay {W}),
// 608.2b and 608.3b-c (recheck the target and attach the resolving Aura),
// 611.3a-b (the Aura's static effect continuously applies while it is on the
// battlefield), 113.10 and 113.10b-c (losing flying removes every instance,
// subject to the most recent effect), 613.1f, 613.3 and 613.7a (defender is
// added and flying removed in layer 6; later effects can restore flying), and
// 702.3a-b/702.9a-b (defender prevents attacking; flying is an evasion ability).
// Sky Tether resolves attached to the chosen creature, removes flying, and
// adds defender, making the creature unable to attack.
func TestSkyTetherEnchantsCreatureAndRemovesFlyingAndAddsDefender(t *testing.T) {
	t.Run("Sky Tether", func(t *testing.T) {
		def := evasionAuraCard(t, "06548af1-4fda-435c-ac32-bbf7afafb34e", "Sky Tether")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCombatPermanent(g, game.Player2, evasionTestCreature("Flying creature", game.FlyingStaticBody))

		if !hasKeyword(g, target, game.Flying) || !canAttackWith(g, target, game.Player2) {
			t.Fatal("test creature must start with flying and be able to attack")
		}
		resolveEvasionAura(t, g, engine, def, "Sky Tether", game.Player1, target, mana.W)

		if hasKeyword(g, target, game.Flying) {
			t.Fatal("Sky Tether left flying on the enchanted creature")
		}
		if !hasKeyword(g, target, game.Defender) {
			t.Fatal("Sky Tether did not give the enchanted creature defender")
		}
		if canAttackWith(g, target, game.Player2) {
			t.Fatal("the creature could still attack after gaining defender")
		}
	})
}

func evasionAuraCard(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default registry lookup for %s: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("default registry Oracle ID %s returned %q, want %q", oracleID, def.Name, name)
	}
	return def
}

func resolveEvasionAura(
	t *testing.T,
	g *game.Game,
	engine *Engine,
	def *game.CardDef,
	name string,
	caster game.PlayerID,
	target *game.Permanent,
	payWith ...mana.Color,
) {
	t.Helper()
	auraID := addCardToHand(g, caster, def)
	for _, color := range payWith {
		g.Players[caster].ManaPool.Add(color, 1)
	}
	setMainPhasePriority(g, caster)
	if !engine.applyAction(g, caster, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatalf("%s could not be cast targeting creature %v", name, target.ObjectID)
	}
	if got := g.Players[caster].ManaPool.Spent(); got != len(payWith) {
		t.Fatalf("%s spent %d mana, want %d", name, got, len(payWith))
	}
	if got := g.Players[caster].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana after paying its cost, want 0", name, got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok {
		t.Fatalf("%s did not enter the battlefield", name)
	}
	if !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatalf("%s attached to %v, want creature %v", name, aura.AttachedTo, target.ObjectID)
	}
}
