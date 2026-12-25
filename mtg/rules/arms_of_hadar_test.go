package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Arms of Hadar Oracle ID c15e5cb8-b94c-4157-9327-410e66606b82, printing
// db1fd431-8f6d-4ca5-bc0c-53881c500da1 (Commander Legends: Battle for
// Baldur's Gate #113). The pinned exact printing record confirms Sorcery
// {3}{B}: "Creatures target player controls get -2/-2 until end of turn." Its
// exact-printing rulings response fetched 2026-12-25 from
// https://api.scryfall.com/cards/db1fd431-8f6d-4ca5-bc0c-53881c500da1/rulings
// returned HTTP 200 with {"object":"list","has_more":false,"data":[]}.
// Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 115.1a/115.2 and 601.2c/f/h (the spell targets one chosen player and
// pays its printed cost), 608.2b (target legality is checked on resolution),
// 611.2a/c (the effect lasts through end of turn and fixes its affected set
// when it begins), and 613.4c (the -2/-2 applies in layer 7c).
func TestArmsOfHadarTargetedPlayerCreaturesAreReducedUntilEndOfTurn(t *testing.T) {
	t.Run("Arms of Hadar", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(authored.ArmsOfHadar.OracleID)
		if err != nil || def == nil || def.Name != authored.ArmsOfHadar.Name {
			t.Fatalf("checked Arms of Hadar identity lookup = %v, %v", def, err)
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)

		firstTargetCreature := addCreatureWithPowerToughness(g, game.Player2, 3, 4)
		secondTargetCreature := addCreatureWithPowerToughness(g, game.Player2, 4, 5)
		untargetedCreature := addCreatureWithPowerToughness(g, game.Player1, 2, 2)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)

		cast := action.CastSpell(cardID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Arms of Hadar was not offered targeting Player2")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast Arms of Hadar targeting Player2")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Face != game.FaceFront ||
			len(spell.Targets) != 1 || spell.Targets[0] != game.PlayerTarget(game.Player2) {
			t.Fatalf("stack spell = %+v, want one Player2 target on Arms of Hadar", spell)
		}
		if remaining := g.Players[game.Player1].ManaPool.Total(); remaining != 0 {
			t.Fatalf("mana remaining after Arms of Hadar = %d, want 0 after paying {3}{B}", remaining)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, firstTargetCreature); got != 1 {
			t.Fatalf("first Player2 creature power = %d, want 1", got)
		}
		if got, defined := effectiveToughness(g, firstTargetCreature); !defined || got != 2 {
			t.Fatalf("first Player2 creature toughness = %d (defined=%t), want 2", got, defined)
		}
		if got := effectivePower(g, secondTargetCreature); got != 2 {
			t.Fatalf("second Player2 creature power = %d, want 2", got)
		}
		if got, defined := effectiveToughness(g, secondTargetCreature); !defined || got != 3 {
			t.Fatalf("second Player2 creature toughness = %d (defined=%t), want 3", got, defined)
		}
		if got := effectivePower(g, untargetedCreature); got != 2 {
			t.Fatalf("Player1 creature power = %d, want unchanged 2", got)
		}

		laterCreature := addCreatureWithPowerToughness(g, game.Player2, 3, 3)
		if got := effectivePower(g, laterCreature); got != 3 {
			t.Fatalf("later Player2 creature power = %d, want unchanged 3", got)
		}
		expireCleanupDurations(g)
		if got := effectivePower(g, firstTargetCreature); got != 3 {
			t.Fatalf("first Player2 creature power after cleanup = %d, want 3", got)
		}
		if got, defined := effectiveToughness(g, secondTargetCreature); !defined || got != 5 {
			t.Fatalf("second Player2 creature toughness after cleanup = %d (defined=%t), want 5", got, defined)
		}
	})
}
