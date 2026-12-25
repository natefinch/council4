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
// Sheer Drop, Oracle ID 7c42123d-c8e2-4571-b07d-f782e9ad1f8b,
// printing revision 75c85fa4-862d-4f94-9531-b62775838ab9, exact text:
// "{2}{W} Sorcery. Destroy target tapped creature. Awaken 3—{5}{W}
// (If you cast this spell for {5}{W}, also put three +1/+1 counters on target
// land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"
// Its Scryfall rulings URI
// https://api.scryfall.com/cards/75c85fa4-862d-4f94-9531-b62775838ab9/rulings
// returned six WotC rulings dated 2015-08-25: Awaken is optional, adds its
// target only when paid, and grants both effects; the land keeps its prior
// types/subtypes/supertypes and mana abilities and remains colorless. The full
// response is retained at .cardwork/source-review/awaken/sheer-rulings.json.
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
// continuous layers and persistent haste). The target must be tapped both
// when announced and when rechecked on resolution.
func TestSheerDropScenario(t *testing.T) {
	t.Run("awaken_destroys_tapped_creature_and_animates_land", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("7c42123d-c8e2-4571-b07d-f782e9ad1f8b")
		if err != nil {
			t.Fatalf("lookup Sheer Drop by Oracle ID: %v", err)
		}
		if def.Name != "Sheer Drop" {
			t.Fatalf("Oracle ID resolved to %q, want Sheer Drop", def.Name)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

		spellID := addCardToHand(g, game.Player1, def)
		tapped := addCombatPermanent(g, game.Player2, vanillaCreature("Sheer Drop tapped target", 2, 2))
		tapped.Tapped = true
		untapped := addCombatPermanent(g, game.Player3, vanillaCreature("Sheer Drop untapped control", 2, 2))
		land := addBasicLandPermanent(g, game.Player1, types.Plains)
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setMainPhasePriority(g, game.Player1)

		untappedCast := action.CastSpell(spellID, []game.Target{
			game.PermanentTarget(untapped.ObjectID),
		}, 0, nil)
		tappedCast := action.CastSpell(spellID, []game.Target{
			game.PermanentTarget(tapped.ObjectID),
		}, 0, nil)
		legal := engine.legalActions(g, game.Player1)
		if !containsAction(legal, tappedCast) {
			t.Fatal("the ordinary-cost cast with the otherwise-identical tapped target is not legal")
		}
		if containsAction(legal, untappedCast) {
			t.Fatal("Sheer Drop was offered with an untapped creature target")
		}
		cast := action.CastSpell(spellID, []game.Target{
			game.PermanentTarget(tapped.ObjectID),
			game.PermanentTarget(land.ObjectID),
		}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Awaken cast with {5}{W}, a tapped creature, and a controlled Plains is not legal")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Sheer Drop failed to cast")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceID != spellID || spell.AlternativeCost != 1 ||
			spell.ManaSpentToCast != 6 || len(spell.Targets) != 2 ||
			spell.Targets[0].PermanentID != tapped.ObjectID ||
			spell.Targets[1].PermanentID != land.ObjectID {
			t.Fatalf("cast spell = %+v, want Awaken paid and tapped creature then land targets", spell)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if _, ok := permanentByObjectID(g, tapped.ObjectID); ok {
			t.Fatal("Sheer Drop's tapped creature target remained on the battlefield")
		}
		if !g.Players[game.Player2].Graveyard.Contains(tapped.CardInstanceID) {
			t.Fatal("Sheer Drop did not destroy the tapped creature")
		}
		if _, ok := permanentByObjectID(g, untapped.ObjectID); !ok {
			t.Fatal("Sheer Drop affected the untapped creature control")
		}
		if land.Counters.Get(counter.PlusOnePlusOne) != 3 ||
			!permanentHasType(g, land, types.Land) || !permanentHasType(g, land, types.Creature) ||
			!permanentHasSubtype(g, land, types.Plains) || !permanentHasSubtype(g, land, types.Elemental) {
			t.Fatal("Awakened Plains did not gain three counters and become a land Elemental creature")
		}
		if got := effectivePower(g, land); got != 3 {
			t.Fatalf("Awakened Plains power = %d, want 3", got)
		}
		if got := effectiveToughnessMust(t, g, land); got != 3 {
			t.Fatalf("Awakened Plains toughness = %d, want 3", got)
		}
		if !hasKeyword(g, land, game.Haste) {
			t.Fatal("Awakened Plains does not have haste")
		}
	})
}
