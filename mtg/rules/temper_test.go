package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Temper, Oracle ID 9cefff18-96b1-4090-93cc-1ca981a58fbd, printing revision
// e4bff910-24ab-45a0-b014-30bef6263c38, "{X}{1}{W}" Instant. Exact Oracle text:
// "Prevent the next X damage that would be dealt to target creature this turn.
// For each 1 damage prevented this way, put a +1/+1 counter on that creature."
// The matching printing at
// https://api.scryfall.com/cards/e4bff910-24ab-45a0-b014-30bef6263c38 was
// retrieved 2026-12-27. Its rulings response at
// https://api.scryfall.com/cards/e4bff910-24ab-45a0-b014-30bef6263c38/rulings
// returned has_more=false and two WotC rulings dated 2004-10-04: "You can make
// X be larger than the amount of damage, but you only get one counter for each
// actual point of damage prevented."; and "The +1/+1 counters do show up at the
// same time as any unprevented damage, which means they are there before you
// check for lethal damage."
//
// Read the official Wizards Comprehensive Rules effective November 6, 2026,
// linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829;
// complete retrieved text retained under .cardwork/MagicCompRules-20261106.txt).
// Read 107.3a/i, 601.2b-c/f-h and 608.2b-c for announced X, paying {X}{1}{W},
// target selection/revalidation and resolution; 615.1, 615.3, 615.5-7 and
// 120.4b-d for the finite shield's actual prevented amount and its additional
// effect in the damage event; 514.2 for its "this turn" expiry; and 120.5-6,
// 122.1a and 122.6 for lethal damage and the toughness gained from counters.
func TestTemperCardPreventsXDamageAndAddsEqualCounters(t *testing.T) {
	t.Run("Temper", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("9cefff18-96b1-4090-93cc-1ca981a58fbd")
		if err != nil {
			t.Fatal(err)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		target := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		damageSource := addColoredSourceCard(g, game.Player3, color.Red)
		if dealt := dealPermanentDamage(g, damageSource, 0, game.Player3, target, 1, false); dealt != 1 {
			t.Fatalf("setup damage dealt = %d, want 1 marked on the 2/2", dealt)
		}

		cardID := addCardToHand(g, game.Player1, def)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		engine := NewEngineWithPrograms(nil, registry.Programs())

		cast := action.CastSpell(cardID, []game.Target{game.PermanentTarget(target.ObjectID)}, 2, nil)
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Temper did not cast with X=2 and its creature target")
		}
		stackObject, ok := g.Stack.Peek()
		if !ok || stackObject.XValue != 2 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("cast state = stack %#v, mana %d; want X=2 and {2}{1}{W} paid",
				stackObject, g.Players[game.Player1].ManaPool.Total())
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if len(g.PreventionShields) != 1 || g.PreventionShields[0].Amount != 2 ||
			g.PreventionShields[0].PermanentID != target.ObjectID {
			t.Fatalf("Temper shield = %+v; want 2 damage to the chosen creature through this turn",
				g.PreventionShields)
		}

		dealt := dealPermanentDamage(g, damageSource, 0, game.Player3, target, 3, false)
		counters := target.Counters.Get(counter.PlusOnePlusOne)
		engine.applyStateBasedActions(g)
		_, stillOnBattlefield := permanentByObjectID(g, target.ObjectID)
		if dealt != 1 || counters != 2 || target.MarkedDamage != 2 || !stillOnBattlefield {
			t.Fatalf("damage dealt=%d, +1/+1 counters=%d, marked damage=%d, target remains=%t; want 1, 2, 2, true",
				dealt, counters, target.MarkedDamage, stillOnBattlefield)
		}
		if len(g.PreventionShields) != 0 {
			t.Fatalf("Temper shield after preventing 2 of 3 damage = %+v; want exhausted", g.PreventionShields)
		}
	})
}
