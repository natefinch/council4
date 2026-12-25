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
// Night // Day Oracle ID cb32ab3e-ef76-4afb-959f-f8cc2d18416e, printing
// eccff9be-a18d-4fad-b23a-7f66ae9dbfed (Dominaria Remastered #214). The pinned
// exact printing data confirms Night, Instant {B},
// "Target creature gets -1/-1 until end of turn."; and Day, Instant {2}{W},
// "Creatures target player controls get +1/+1 until end of turn." Its exact-
// printing rulings response fetched 2026-12-25 from
// https://api.scryfall.com/cards/eccff9be-a18d-4fad-b23a-7f66ae9dbfed/rulings
// returned HTTP 200, has_more=false, seven WotC rulings dated 2022-12-08:
// cast one chosen half only; the uncast half is ignored on the stack; the
// physical split card remains one card; it has two names but a chosen name can
// be only one of them; its characteristics are combined off the stack; effects
// allowing a cast based on characteristics inspect the chosen half; and a copy
// of one half copies that same half. These rulings are split-card context; this
// test casts each face separately and does not use fuse.
// Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 115.1a/115.2 and 601.2c/f/h (target and chosen-face cost), 608.2b
// (target legality at resolution), 611.2a/c (until-end-of-turn duration and
// affected-set snapshot), 613.4c (layer 7c), 709.3a-b (the chosen half alone
// is evaluated and exists on the stack), and 709.4b-c (combined off-stack
// characteristics versus the cast half's spell characteristics).
func TestNightDayCastsAndResolvesOnlyChosenHalf(t *testing.T) {
	t.Run("Night", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(authored.NightDay.OracleID)
		if err != nil || def == nil || def.Name != authored.NightDay.Name {
			t.Fatalf("checked Night // Day identity lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)

		target := addCreatureWithPowerToughness(g, game.Player2, 2, 3)
		otherCreature := addCreatureWithPowerToughness(g, game.Player2, 3, 4)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		cast := action.CastSpellFace(cardID, game.FaceFront,
			[]game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Night was not offered for {B} targeting the creature")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast the Night half")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Face != game.FaceFront || len(spell.Targets) != 1 ||
			spell.Targets[0] != game.PermanentTarget(target.ObjectID) {
			t.Fatalf("Night stack object = %+v, want only its target creature", spell)
		}
		if remaining := g.Players[game.Player1].ManaPool.Total(); remaining != 0 {
			t.Fatalf("mana after casting Night = %d, want 0 after paying {B}", remaining)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, target); got != 1 {
			t.Fatalf("Night target power = %d, want 1", got)
		}
		if got, defined := effectiveToughness(g, target); !defined || got != 2 {
			t.Fatalf("Night target toughness = %d (defined=%t), want 2", got, defined)
		}
		if got := effectivePower(g, otherCreature); got != 3 {
			t.Fatalf("other Player2 creature power = %d, want unchanged 3", got)
		}
		expireCleanupDurations(g)
		if got := effectivePower(g, target); got != 2 {
			t.Fatalf("Night target power after cleanup = %d, want 2", got)
		}
	})

	t.Run("Day", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(authored.NightDay.OracleID)
		if err != nil || def == nil || def.Name != authored.NightDay.Name {
			t.Fatalf("checked Night // Day identity lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)

		firstTarget := addCreatureWithPowerToughness(g, game.Player2, 2, 3)
		secondTarget := addCreatureWithPowerToughness(g, game.Player2, 3, 4)
		untargetedCreature := addCreatureWithPowerToughness(g, game.Player1, 2, 2)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		cast := action.CastSpellFace(cardID, game.FaceAlternate,
			[]game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Day was not offered for {2}{W} targeting Player2")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast the Day half")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Face != game.FaceAlternate || len(spell.Targets) != 1 ||
			spell.Targets[0] != game.PlayerTarget(game.Player2) {
			t.Fatalf("Day stack object = %+v, want only its Player2 target", spell)
		}
		if remaining := g.Players[game.Player1].ManaPool.Total(); remaining != 0 {
			t.Fatalf("mana after casting Day = %d, want 0 after paying {2}{W}", remaining)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		for _, expected := range []struct {
			permanent        *game.Permanent
			power, toughness int
		}{
			{permanent: firstTarget, power: 3, toughness: 4},
			{permanent: secondTarget, power: 4, toughness: 5},
		} {
			if got := effectivePower(g, expected.permanent); got != expected.power {
				t.Fatalf("Day target power = %d, want %d", got, expected.power)
			}
			if got, defined := effectiveToughness(g, expected.permanent); !defined ||
				got != expected.toughness {
				t.Fatalf("Day target toughness = %d (defined=%t), want %d", got, defined, expected.toughness)
			}
		}
		if got := effectivePower(g, untargetedCreature); got != 2 {
			t.Fatalf("Player1 creature power = %d, want unchanged 2", got)
		}
		laterCreature := addCreatureWithPowerToughness(g, game.Player2, 3, 3)
		if got := effectivePower(g, laterCreature); got != 3 {
			t.Fatalf("later Player2 creature power = %d, want unchanged 3", got)
		}
		expireCleanupDurations(g)
		if got := effectivePower(g, firstTarget); got != 2 {
			t.Fatalf("Day target power after cleanup = %d, want 2", got)
		}
	})
}
