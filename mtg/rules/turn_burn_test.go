package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 41841bbf-1c51-494b-b299-c997cce88e44, printing revision
// 8d7fdd59-6d76-4a0c-ac75-816345ef4a39. Turn is {2}{U}, Instant; Burn is
// {1}{R}, Instant. The exact face texts are in the registered definition.
// The printing's rulings URL
// https://api.scryfall.com/cards/8d7fdd59-6d76-4a0c-ac75-816345ef4a39/rulings
// returned all 15 WotC rulings dated 2013-04-15 (retrieved 2026-12-26; full
// response retained at .cardwork/turn-burn-rulings.json). They specify that
// Turn replaces colors and creature types while retaining other card types;
// it sets base P/T while counters and modifiers still apply; abilities already
// triggered or activated aren't countered, and abilities gained later remain.
// Fuse is available from hand, requires paying both halves, combines their
// characteristics, allows the halves to target the same object when legal,
// and resolves Turn before Burn with ordinary multi-target legality.
//
// The official Comprehensive Rules effective November 6, 2026 were read from
// https://magic.wizards.com/en/rules and its linked
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (complete verified response retained at .cardwork/MagicCompRules-20261106.txt).
// Rules 105.3 and 113.10 govern replacing colors and removing abilities;
// 115.1a/4, 601.2c/f/h, and 608.2b govern the creature/any-target choices,
// paying the fused costs, and rechecking targets. Rule 205.1a changes only the
// creature-subtype family here, preserving the land type; 611.2a/c and 514.2
// require a fixed target set, an end-of-turn duration, and expiry in cleanup.
// Layers 613.1d-f and 613.4b apply type, color, ability, and base P/T changes;
// 120.1/3a apply Burn's damage to the player. Fuse rules 702.102a-d and split
// rules 709.3/4 require a fused hand cast paying both costs, combined
// characteristics, and left-half-first resolution.
func TestTurnBurnFusedSpell(t *testing.T) {
	t.Run("Turn_Burn", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("41841bbf-1c51-494b-b299-c997cce88e44")
		if err != nil {
			t.Fatalf("exact Turn // Burn lookup failed: %v", err)
		}
		if def.Name != "Turn" || def.Layout != game.LayoutSplit ||
			!def.Alternate.Exists || def.Alternate.Val.Name != "Burn" || !def.CanFuse() {
			t.Fatalf("definition = %q // %q (layout %v, fuse %v), want Turn // Burn split with fuse",
				def.Name, def.Alternate.Val.Name, def.Layout, def.CanFuse())
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		creature := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name:      "Forest Dryad",
			Colors:    []color.Color{color.Green},
			Types:     []types.Card{types.Land, types.Creature},
			Subtypes:  []types.Sub{types.Forest, types.Dryad},
			Power:     opt.Val(game.PT{Value: 3}),
			Toughness: opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
		}})
		creature.Counters.Add(counter.PlusOnePlusOne, 1)
		spellID := addCardToHand(g, game.Player1, def)
		for _, color := range []mana.Color{mana.C, mana.C, mana.C, mana.U, mana.R} {
			g.Players[game.Player1].ManaPool.Add(color, 1)
		}
		initialLife := g.Players[game.Player2].Life
		targets := []game.Target{
			game.PermanentTarget(creature.ObjectID),
			game.PlayerTarget(game.Player2),
		}
		cast := action.CastSpellFace(spellID, game.FaceFused, targets, 0, game.FusedModes())
		setMainPhasePriority(g, game.Player1)
		if !actionsContain(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("fused Turn // Burn with the creature and player targets was not legal")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("fused Turn // Burn cast failed")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after fused cast = %d, want all {2}{U} and {1}{R} paid", got)
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.Face != game.FaceFused ||
			!slices.Equal(spell.ChosenModes, game.FusedModes()) || g.Stack.Size() != 1 {
			t.Fatalf("stack after cast = %+v, want one fused spell with both halves", spell)
		}
		if !hasKeyword(g, creature, game.Flying) {
			t.Fatal("setup creature did not have flying before Turn resolved")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != initialLife-2 {
			t.Fatalf("Burn left the target player at %d life, want %d", got, initialLife-2)
		}
		changed := effectivePermanentValues(g, creature)
		if !slices.Contains(changed.types, types.Land) || !slices.Contains(changed.types, types.Creature) ||
			!slices.Contains(changed.subtypes, types.Forest) || !slices.Contains(changed.subtypes, types.Weird) ||
			slices.Contains(changed.subtypes, types.Dryad) {
			t.Fatalf("Turn changed land/creature types or subtypes incorrectly: types=%v subtypes=%v", changed.types, changed.subtypes)
		}
		if !slices.Equal(changed.colors, []color.Color{color.Red}) {
			t.Fatalf("Turn target colors = %v, want red only", changed.colors)
		}
		if !changed.powerOK || changed.power != 1 || !changed.toughnessOK || changed.toughness != 2 {
			t.Fatalf("Turn target P/T = %d/%d, want 1/2 from base 0/1 plus its +1/+1 counter", changed.power, changed.toughness)
		}
		if hasKeyword(g, creature, game.Flying) || len(changed.abilities) != 0 {
			t.Fatal("Turn target retained its flying ability")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Turn // Burn did not go to its owner's graveyard")
		}

		engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		restored := effectivePermanentValues(g, creature)
		if !slices.Equal(restored.colors, []color.Color{color.Green}) ||
			!slices.Contains(restored.subtypes, types.Forest) ||
			!slices.Contains(restored.subtypes, types.Dryad) ||
			slices.Contains(restored.subtypes, types.Weird) ||
			!restored.powerOK || restored.power != 4 || !restored.toughnessOK || restored.toughness != 4 ||
			!hasKeyword(g, creature, game.Flying) {
			t.Fatalf("Turn's until-end-of-turn effect did not expire: %+v", restored)
		}
		if got := g.Players[game.Player2].Life; got != initialLife-2 {
			t.Fatalf("Burn's damage disappeared in cleanup: life = %d, want %d", got, initialLife-2)
		}
	})
}
