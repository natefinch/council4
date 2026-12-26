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

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Part the Waterveil (Oracle ID 54dd35ee-6f89-460d-9370-72bc3fa6840a,
// printing 83fe992f-0441-42be-89f9-2387b4bc24ce) was checked against its
// current Scryfall record on 2026-12-26 at
// https://api.scryfall.com/cards/83fe992f-0441-42be-89f9-2387b4bc24ce.
// Its rulings URI
// https://api.scryfall.com/cards/83fe992f-0441-42be-89f9-2387b4bc24ce/rulings
// returned seven WotC rulings dated 2015-08-25: Awaken is optional, adds a
// target only when its alternative cost is paid, and that land retains its
// prior types/subtypes and mana abilities; if the sole target is illegal the
// spell does not resolve and its own exile effect does not occur. Official
// Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and verified at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// read 118.9a-d, 122.1a, 500.7, 601.2b/c/e/f/h/i, 608.2b/c/m/n,
// 611.2a/c, 613.1d/f/g, 613.4b-c, and 702.113a-b. These require the
// alternative cost and its target to be chosen together, the extra turn to be
// added after this turn, all instructions to finish resolving even when the
// spell's final destination is exile, and the target land to receive six
// counters and the stated type, ability, and base power/toughness effects.
const partTheWaterveilScenarioOracleID = "54dd35ee-6f89-460d-9370-72bc3fa6840a"

func partTheWaterveilScenario(t *testing.T) (*game.CardDef, *Engine) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(partTheWaterveilScenarioOracleID)
	if err != nil {
		t.Fatalf("exact Part the Waterveil registry lookup failed: %v", err)
	}
	if def.Name != "Part the Waterveil" {
		t.Fatalf("exact registry lookup returned %q, want Part the Waterveil", def.Name)
	}
	return def, NewEngineWithPrograms(nil, registry.Programs())
}

func TestPartTheWaterveilAwaken(t *testing.T) {
	t.Run("Part the Waterveil Awaken", func(t *testing.T) {
		def, engine := partTheWaterveilScenario(t)
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		card := addCardToHand(g, game.Player1, def)
		forest := addBasicLandPermanent(g, game.Player1, types.Forest)
		g.Players[game.Player1].ManaPool.Add(mana.C, 6)
		g.Players[game.Player1].ManaPool.Add(mana.U, 3)
		setMainPhasePriority(g, game.Player1)

		cast := action.CastSpell(card, []game.Target{game.PermanentTarget(forest.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Awaken cast with {6}{U}{U}{U} and a controlled Forest is not legal")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Awaken cast failed")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceID != card || spell.AlternativeCost != 1 ||
			spell.ManaSpentToCast != 9 || len(spell.Targets) != 1 {
			t.Fatalf("cast spell = %+v, want Awaken alternative, nine mana spent, one target", spell)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after Awaken cast = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		if !g.Players[game.Player1].Exile.Contains(card) ||
			g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatal("Part the Waterveil did not exile itself after resolving")
		}
		if forest.Counters.Get(counter.PlusOnePlusOne) != 6 {
			t.Fatalf("Forest +1/+1 counters = %d, want 6", forest.Counters.Get(counter.PlusOnePlusOne))
		}
		if !permanentHasType(g, forest, types.Land) || !permanentHasType(g, forest, types.Creature) ||
			!permanentHasSubtype(g, forest, types.Forest) || !permanentHasSubtype(g, forest, types.Elemental) {
			t.Fatal("Awakened Forest did not retain its land/subtype and become an Elemental creature")
		}
		if got := effectivePower(g, forest); got != 6 {
			t.Fatalf("Awakened Forest power = %d, want 6 from 0 base plus six counters", got)
		}
		if got := effectiveToughnessMust(t, g, forest); got != 6 {
			t.Fatalf("Awakened Forest toughness = %d, want 6 from 0 base plus six counters", got)
		}
		if !hasKeyword(g, forest, game.Haste) {
			t.Fatal("Awakened Forest does not have haste")
		}
		assertExtraTurnSpellResult(t, engine, g, "Part the Waterveil")
	})
}

func TestPartTheWaterveilBaseCost(t *testing.T) {
	t.Run("Part the Waterveil Base Cost", func(t *testing.T) {
		def, engine := partTheWaterveilScenario(t)
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		card := addCardToHand(g, game.Player1, def)
		forest := addBasicLandPermanent(g, game.Player1, types.Forest)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)
		setMainPhasePriority(g, game.Player1)

		cast := action.CastSpell(card, nil, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("base-cost cast without targets is not legal")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("base-cost cast failed")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceID != card || spell.AlternativeCost != 0 ||
			spell.ManaSpentToCast != 6 || len(spell.Targets) != 0 {
			t.Fatalf("cast spell = %+v, want base cost, six mana spent, no targets", spell)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		if !g.Players[game.Player1].Exile.Contains(card) ||
			g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatal("Part the Waterveil did not exile itself after resolving")
		}
		if permanentHasType(g, forest, types.Creature) ||
			forest.Counters.Get(counter.PlusOnePlusOne) != 0 {
			t.Fatal("base-cost Part the Waterveil applied its Awaken effect")
		}
		assertExtraTurnSpellResult(t, engine, g, "Part the Waterveil")
	})
}
