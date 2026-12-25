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
// Ruinous Path, Oracle ID 7b4aa101-3c8a-44b3-9d87-91a4fe4fbae4,
// printing revision 771305ca-f33d-4498-8e21-152ced7317ef, exact text:
// "{1}{B}{B} Sorcery. Destroy target creature or planeswalker. Awaken 4—{5}{B}{B}
// (If you cast this spell for {5}{B}{B}, also put four +1/+1 counters on target
// land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"
// Its Scryfall rulings URI
// https://api.scryfall.com/cards/771305ca-f33d-4498-8e21-152ced7317ef/rulings
// returned six WotC rulings dated 2015-08-25: Awaken is optional, adds its
// target only when paid, and grants both effects; the land keeps its prior
// types/subtypes/supertypes and mana abilities and remains colorless. The full
// response is retained at .cardwork/source-review/awaken/ruinous-rulings.json.
// Read the official Wizards CR 2026-11-06 edition at
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (SHA-256 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b;
// local copy .cardwork/source-review/awaken/MagicCompRules-20261106.pdf).
// Read 601.2b-c/f-h (alternative-cost and conditional target announcement and
// payment), 608.2b-c (target revalidation and instruction order), 701.8a-c
// (destroying a permanent moves it to its owner's graveyard), 702.113a-b
// (Awaken's cost, conditional land target, counters, retained land type,
// Elemental creature type and haste), 115.3, 122.1a, 205.1b, 613.1d/f/g,
// 613.4b, 611.2a and 702.10b (target instances, counter-adjusted 0/0 base,
// continuous layers and persistent haste). These require destroying a legal
// creature-or-planeswalker target and applying the paid Awaken land effect.
func TestRuinousPathScenario(t *testing.T) {
	t.Run("awaken_destroys_target_planeswalker", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("7b4aa101-3c8a-44b3-9d87-91a4fe4fbae4")
		if err != nil {
			t.Fatalf("lookup Ruinous Path by Oracle ID: %v", err)
		}
		if def.Name != "Ruinous Path" {
			t.Fatalf("Oracle ID resolved to %q, want Ruinous Path", def.Name)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

		spellID := addCardToHand(g, game.Player1, def)
		target := addLoyaltyPlaneswalker(g, game.Player2, 5)
		land := addBasicLandPermanent(g, game.Player1, types.Swamp)
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.B, 2)
		setMainPhasePriority(g, game.Player1)

		cast := action.CastSpell(spellID, []game.Target{
			game.PermanentTarget(target.ObjectID),
			game.PermanentTarget(land.ObjectID),
		}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Awaken cast with {5}{B}{B}, a planeswalker, and a controlled Swamp is not legal")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Ruinous Path failed to cast")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceID != spellID || spell.AlternativeCost != 1 ||
			spell.ManaSpentToCast != 7 || len(spell.Targets) != 2 ||
			spell.Targets[0].PermanentID != target.ObjectID ||
			spell.Targets[1].PermanentID != land.ObjectID {
			t.Fatalf("cast spell = %+v, want Awaken paid and planeswalker then land targets", spell)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if _, ok := permanentByObjectID(g, target.ObjectID); ok {
			t.Fatal("target planeswalker remained on the battlefield")
		}
		if !g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) {
			t.Fatal("Ruinous Path did not destroy the target planeswalker")
		}
		if land.Counters.Get(counter.PlusOnePlusOne) != 4 ||
			!permanentHasType(g, land, types.Land) || !permanentHasType(g, land, types.Creature) ||
			!permanentHasSubtype(g, land, types.Swamp) || !permanentHasSubtype(g, land, types.Elemental) {
			t.Fatal("Awakened Swamp did not gain four counters and become a land Elemental creature")
		}
		if got := effectivePower(g, land); got != 4 {
			t.Fatalf("Awakened Swamp power = %d, want 4", got)
		}
		if got := effectiveToughnessMust(t, g, land); got != 4 {
			t.Fatalf("Awakened Swamp toughness = %d, want 4", got)
		}
		if !hasKeyword(g, land, game.Haste) {
			t.Fatal("Awakened Swamp does not have haste")
		}
	})
}
