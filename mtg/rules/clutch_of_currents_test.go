package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Clutch of Currents, Oracle ID 2c6658c3-8c0e-46c9-8127-bc5b77eb0dab,
// printing revision 3d20f482-e0b2-4e4a-be32-347ab112912c, exact text:
// "{U} Sorcery. Return target creature to its owner's hand. Awaken 3—{4}{U}
// (If you cast this spell for {4}{U}, also put three +1/+1 counters on target
// land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"
// Its Scryfall rulings URI
// https://api.scryfall.com/cards/3d20f482-e0b2-4e4a-be32-347ab112912c/rulings
// returned six WotC rulings dated 2015-08-25: Awaken is optional, adds its
// target only when paid, and grants both effects; the land keeps its prior
// types/subtypes/supertypes and mana abilities and remains colorless. The full
// response is retained at .cardwork/source-review/awaken/clutch-rulings.json.
// Read the official Wizards CR 2026-11-06 edition at
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (SHA-256 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b;
// local copy .cardwork/source-review/awaken/MagicCompRules-20261106.pdf).
// Read 108.3 and 400.7 (owner and new-object identity across a zone change),
// 601.2b-c/f-h (alternative-cost and conditional target announcement and payment),
// 608.2b-c (target revalidation and instruction order), 702.113a-b (Awaken's
// cost, conditional land target, counters, retained land type, Elemental creature
// type and haste), 115.3, 122.1a, 205.1b, 613.1d/f/g, 613.4b, 611.2a and
// 702.10b (target instances, counter-adjusted 0/0 base, continuous layers and
// persistent haste). These require returning the creature to its owner's hand,
// then applying Awaken's land effect.
func TestClutchOfCurrentsScenario(t *testing.T) {
	t.Run("awaken_returns_creature_to_its_owners_hand", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("2c6658c3-8c0e-46c9-8127-bc5b77eb0dab")
		if err != nil {
			t.Fatalf("lookup Clutch of Currents by Oracle ID: %v", err)
		}
		if def.Name != "Clutch of Currents" {
			t.Fatalf("Oracle ID resolved to %q, want Clutch of Currents", def.Name)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

		spellID := addCardToHand(g, game.Player1, def)
		target := addCombatPermanent(g, game.Player2, vanillaCreature("Clutch target", 2, 2))
		target.Owner = game.Player3
		g.CardInstances[target.CardInstanceID].Owner = game.Player3
		land := addBasicLandPermanent(g, game.Player1, types.Forest)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		setMainPhasePriority(g, game.Player1)

		cast := action.CastSpell(spellID, []game.Target{
			game.PermanentTarget(target.ObjectID),
			game.PermanentTarget(land.ObjectID),
		}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Awaken cast with {4}{U}, a creature, and a controlled Forest is not legal")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Clutch of Currents failed to cast")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceID != spellID || spell.AlternativeCost != 1 ||
			spell.ManaSpentToCast != 5 || len(spell.Targets) != 2 ||
			spell.Targets[0].PermanentID != target.ObjectID ||
			spell.Targets[1].PermanentID != land.ObjectID {
			t.Fatalf("cast spell = %+v, want Awaken paid and creature then land targets", spell)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if _, ok := permanentByObjectID(g, target.ObjectID); ok {
			t.Fatal("target creature remained on the battlefield")
		}
		if !g.Players[game.Player3].Hand.Contains(target.CardInstanceID) ||
			g.Players[game.Player2].Hand.Contains(target.CardInstanceID) {
			t.Fatal("target creature did not return to its owner's hand")
		}
		if land.Counters.Get(counter.PlusOnePlusOne) != 3 ||
			!permanentHasType(g, land, types.Land) || !permanentHasType(g, land, types.Creature) ||
			!permanentHasSubtype(g, land, types.Forest) || !permanentHasSubtype(g, land, types.Elemental) {
			t.Fatal("Awakened Forest did not gain three counters and become a land Elemental creature")
		}
		if got := effectivePower(g, land); got != 3 {
			t.Fatalf("Awakened Forest power = %d, want 3", got)
		}
		if got := effectiveToughnessMust(t, g, land); got != 3 {
			t.Fatalf("Awakened Forest toughness = %d, want 3", got)
		}
		if !hasKeyword(g, land, game.Haste) {
			t.Fatal("Awakened Forest does not have haste")
		}
	})
}
