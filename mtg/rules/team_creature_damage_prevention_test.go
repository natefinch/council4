package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Divine Light (Oracle 924bf3bb-9f06-4a2c-a17f-3fe11551bcf2, printing
// 8f596ce1-b754-4e34-98e3-e1ddda2fd9b0): {W} Sorcery, "Prevent all damage
// that would be dealt this turn to creatures you control." The current Scryfall
// printing record https://api.scryfall.com/cards/8f596ce1-b754-4e34-98e3-e1ddda2fd9b0
// confirmed this identity/text on 2026-12-27; its rulings URI
// https://api.scryfall.com/cards/8f596ce1-b754-4e34-98e3-e1ddda2fd9b0/rulings
// returned an empty list on that date. The Wizards rules index
// https://magic.wizards.com/en/rules linked the official Comprehensive Rules,
// effective November 6, 2026: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 120.1-4, 307.1-2, 601.2f-h, 611.1-2a/c, 615.1-4, 615.6, and 514.2:
// damage to creatures is prevented before its results, the resolving sorcery
// creates a rules effect lasting through this turn (including later creatures),
// and that effect ends at cleanup.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sivvi's Ruse (Oracle c5edfaae-3ecd-41ad-970f-8cecb09bf1e4, printing
// 132112a0-0fb0-4a80-927d-39d34cf10159): {2}{W}{W} Instant, "If an opponent
// controls a Mountain and you control a Plains, you may cast this spell without
// paying its mana cost. Prevent all damage that would be dealt this turn to
// creatures you control." The current Scryfall printing record
// https://api.scryfall.com/cards/132112a0-0fb0-4a80-927d-39d34cf10159 confirmed
// this identity/text on 2026-12-27; its rulings URI
// https://api.scryfall.com/cards/132112a0-0fb0-4a80-927d-39d34cf10159/rulings
// returned an empty list on that date. The official Wizards rules index
// https://magic.wizards.com/en/rules linked the Comprehensive Rules effective
// November 6, 2026, read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 118.9-9d, 117.1a, 120.1-4, 202.3, 205.3i, 304.1-2, 305.6,
// 601.2a-b/f-h, 611.1-2a/c, 615.1-4, 615.6, and 514.2:
// the alternative is optional, uses current caster/opponent land subtypes at
// casting, preserves mana value 4, resolves the same turn-long prevention, and
// does not prevent damage to creatures opponents control.
func TestTeamCreatureDamagePrevention(t *testing.T) {
	t.Run("Divine Light", func(t *testing.T) {
		g, engine, def := authoredSpellFixture(t, "924bf3bb-9f06-4a2c-a17f-3fe11551bcf2", "Divine Light")
		spellID := addCardToHand(g, game.Player1, def)
		own, opponent, source := addPreventionScenarioCreatures(g)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
			t.Fatal("Divine Light could not be cast for {W}")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after Divine Light = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Divine Light did not resolve to its owner's graveyard")
		}
		assertTeamCreatureDamagePrevention(t, g, source, own, opponent)
	})

	t.Run("Sivvi's Ruse", func(t *testing.T) {
		if sivvisRuseFreeCastAvailable(t, true, false) {
			t.Fatal("Sivvi's Ruse was castable with only your Plains")
		}
		if sivvisRuseFreeCastAvailable(t, false, true) {
			t.Fatal("Sivvi's Ruse was castable with only an opponent's Mountain")
		}

		g, engine, def := authoredSpellFixture(t, "c5edfaae-3ecd-41ad-970f-8cecb09bf1e4", "Sivvi's Ruse")
		spellID := addCardToHand(g, game.Player1, def)
		own, opponent, source := addPreventionScenarioCreatures(g)
		addBasicLandPermanent(g, game.Player1, types.Plains).Tapped = true
		addBasicLandPermanent(g, game.Player2, types.Mountain).Tapped = true
		setMainPhasePriority(g, game.Player1)

		cast := action.CastSpell(spellID, nil, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Sivvi's Ruse was not offered with your Plains and an opponent's Mountain")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Sivvi's Ruse could not be cast using its free alternative")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.ManaSpentToCast != 0 || spell.AlternativeCost != cost.AlternativeIndex(1) {
			t.Fatalf("cast route = %+v, want the first alternative paid for zero mana", spell)
		}
		if value, ok := stackObjectManaValue(g, spell); !ok || value != 4 {
			t.Fatalf("Sivvi's Ruse mana value = %d (%t), want 4", value, ok)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Sivvi's Ruse did not resolve to its owner's graveyard")
		}
		assertTeamCreatureDamagePrevention(t, g, source, own, opponent)
	})
}

func authoredSpellFixture(t *testing.T, oracleID, name string) (*game.Game, *Engine, *game.CardDef) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup authored spell %s: %v", oracleID, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	return game.NewGame([game.NumPlayers]game.PlayerConfig{}), engine, def
}

func addPreventionScenarioCreatures(g *game.Game) (own, opponent, source *game.Permanent) {
	own = addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	opponent = addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	source = addCombatCreaturePermanentWithPower(g, game.Player3, 2)
	return own, opponent, source
}

func assertTeamCreatureDamagePrevention(
	t *testing.T,
	g *game.Game,
	source, own, opponent *game.Permanent,
) {
	t.Helper()
	if dealt := dealPermanentDamage(
		g, source.CardInstanceID, source.ObjectID, game.Player3, own, 2, false,
	); dealt != 0 {
		t.Fatalf("damage dealt to your creature = %d, want 0", dealt)
	}
	if own.MarkedDamage != 0 {
		t.Fatalf("damage marked on your creature = %d, want 0", own.MarkedDamage)
	}
	if dealt := dealPermanentDamage(
		g, source.CardInstanceID, source.ObjectID, game.Player3, opponent, 2, false,
	); dealt != 2 {
		t.Fatalf("damage dealt to an opponent's creature = %d, want 2", dealt)
	}
	if opponent.MarkedDamage != 2 {
		t.Fatalf("damage marked on opponent's creature = %d, want 2", opponent.MarkedDamage)
	}
}

func sivvisRuseFreeCastAvailable(t *testing.T, plains, mountain bool) bool {
	t.Helper()
	g, engine, def := authoredSpellFixture(t, "c5edfaae-3ecd-41ad-970f-8cecb09bf1e4", "Sivvi's Ruse")
	spellID := addCardToHand(g, game.Player1, def)
	if plains {
		addBasicLandPermanent(g, game.Player1, types.Plains).Tapped = true
	}
	if mountain {
		addBasicLandPermanent(g, game.Player2, types.Mountain).Tapped = true
	}
	setMainPhasePriority(g, game.Player1)
	return containsAction(engine.legalActions(g, game.Player1), action.CastSpell(spellID, nil, 0, nil))
}
