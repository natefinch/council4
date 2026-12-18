package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestSpellSupportScenarios(t *testing.T) {
	t.Run("Shoulder_to_Shoulder", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle
		// ID 4ffa7cc8-4774-430d-b898-5bd26366e124, printing f18c12df-cbd4-41c3-9b0f-bd8dcdfea490.
		// Oracle text: “Support 2.
		// (Put a +1/+1 counter on each of up to two target creatures.) Draw a card.”
		// The Scryfall card and rulings endpoints were retrieved 2026-12-18; the
		// rulings endpoint returned three rulings dated 2016-01-22: Support puts at
		// most one counter on each support target, can target creatures you don't
		// control, and may overlap another creature target. Full responses are
		// retained in .cardwork/source-review/shoulder-to-shoulder-{card,rulings}.json.
		// The official Wizards rules page (https://magic.wizards.com/en/rules)
		// linked the Comprehensive Rules effective 2026-11-06 at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829),
		// retained at .cardwork/source-review/MagicCompRules-20261106.txt. Read
		// 307.1, 601.2c/f/h, 608.2b/c, 701.41a, 121.1/121.2, and 122.1. They
		// require a sorcery cast at sorcery timing, up to two target creatures each
		// receiving one +1/+1 counter, followed by one card drawn by its controller.
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("4ffa7cc8-4774-430d-b898-5bd26366e124")
		if err != nil {
			t.Fatal(err)
		}
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, registry.Programs())
		ownTarget := addCombatPermanent(g, game.Player1, spellSupportCreature("Own target"))
		opponentTarget := addCombatPermanent(g, game.Player2, spellSupportCreature("Opponent target"))
		bystander := addCombatPermanent(g, game.Player3, spellSupportCreature("Bystander"))
		drawn := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Drawn card"}})
		spell := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{
			game.PermanentTarget(ownTarget.ObjectID),
			game.PermanentTarget(opponentTarget.ObjectID),
		}, 0, nil)) {
			t.Fatal("Shoulder to Shoulder did not cast with two creatures targeted")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("Shoulder to Shoulder left %d mana, want its {2}{W} cost paid", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		for i, target := range []*game.Permanent{ownTarget, opponentTarget} {
			if got := target.Counters.Get(counter.PlusOnePlusOne); got != 1 {
				t.Errorf("target %d has %d +1/+1 counters, want 1", i, got)
			}
		}
		if got := bystander.Counters.Get(counter.PlusOnePlusOne); got != 0 {
			t.Fatalf("untargeted creature has %d +1/+1 counters, want 0", got)
		}
		if !g.Players[game.Player1].Hand.Contains(drawn) {
			t.Fatal("Shoulder to Shoulder did not draw the top card of its controller's library")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spell) {
			t.Fatal("resolved Shoulder to Shoulder did not go to its owner's graveyard")
		}
	})

	t.Run("Lead_by_Example", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle
		// ID 9a50418c-3cdc-4e3e-b02c-6da646093120, printing 3525b8f3-8b5b-4f1e-9b18-8e925cf45413.
		// Oracle text: “Support 2.
		// (Put a +1/+1 counter on each of up to two target creatures.)”
		// The Scryfall card and rulings endpoints were retrieved 2026-12-18; the
		// rulings endpoint returned three rulings dated 2016-01-22: Support puts at
		// most one counter on each support target, can target creatures you don't
		// control, and may overlap another creature target. Full responses are
		// retained in .cardwork/source-review/lead-by-example-{card,rulings}.json.
		// The official Wizards rules page (https://magic.wizards.com/en/rules)
		// linked the Comprehensive Rules effective 2026-11-06 at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// retained at .cardwork/source-review/
		// MagicCompRules-20261106.txt (SHA-256
		// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
		// Read 304.1, 601.2c/f/h, 608.2b/c, 701.41a, and 122.1: an instant may be
		// cast with zero to two target creatures, and each chosen creature receives
		// one +1/+1 counter if it remains legal on resolution.
		for _, scenario := range []struct {
			name           string
			supportTargets int
		}{
			{name: "one_target", supportTargets: 1},
			{name: "no_targets", supportTargets: 0},
		} {
			t.Run(scenario.name, func(t *testing.T) {
				registry := cards.NewDefaultRegistry()
				def, err := registry.LookupOracleID("9a50418c-3cdc-4e3e-b02c-6da646093120")
				if err != nil {
					t.Fatal(err)
				}
				g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
				engine := NewEngineWithPrograms(nil, registry.Programs())
				first := addCombatPermanent(g, game.Player1, spellSupportCreature("First target"))
				second := addCombatPermanent(g, game.Player2, spellSupportCreature("Second target"))
				spell := addCardToHand(g, game.Player1, def)
				g.Players[game.Player1].ManaPool.Add(mana.C, 1)
				g.Players[game.Player1].ManaPool.Add(mana.G, 1)
				setMainPhasePriority(g, game.Player1)

				var targets []game.Target
				if scenario.supportTargets == 1 {
					targets = append(targets, game.PermanentTarget(first.ObjectID))
				}
				if !engine.applyAction(g, game.Player1, action.CastSpell(spell, targets, 0, nil)) {
					t.Fatalf("Lead by Example did not cast with %d Support targets", scenario.supportTargets)
				}
				if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
					t.Fatalf("Lead by Example left %d mana, want its {1}{G} cost paid", got)
				}
				engine.resolveTopOfStack(g, &TurnLog{})

				if got := first.Counters.Get(counter.PlusOnePlusOne); got != scenario.supportTargets {
					t.Fatalf("first creature has %d +1/+1 counters, want %d", got, scenario.supportTargets)
				}
				if got := second.Counters.Get(counter.PlusOnePlusOne); got != 0 {
					t.Fatalf("untargeted creature has %d +1/+1 counters, want 0", got)
				}
				if !g.Players[game.Player1].Graveyard.Contains(spell) {
					t.Fatal("resolved Lead by Example did not go to its owner's graveyard")
				}
			})
		}
	})

	t.Run("Press_into_Service", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle
		// ID a729a684-9171-4ca9-83ad-1d199afad7bb, printing 69b9eb4b-3ab8-4506-baa4-3a818e7677a3.
		// Oracle text: “Support 2.
		// (Put a +1/+1 counter on each of up to two target creatures.) Gain control
		// of target creature until end of turn. Untap that creature. It gains haste
		// until end of turn.” The Scryfall card and rulings endpoints were retrieved
		// 2026-12-18; six rulings dated 2016-01-22 include that the control target
		// may also be a Support target, may already be untapped or controlled by
		// you, and that gaining control doesn't transfer Auras or Equipment. The
		// complete response is retained in .cardwork/source-review/
		// press-into-service-{card,rulings}.json.
		// The official Wizards rules page (https://magic.wizards.com/en/rules)
		// linked the Comprehensive Rules effective 2026-11-06 at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// retained at .cardwork/source-review/
		// MagicCompRules-20261106.txt (SHA-256
		// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
		// Read 307.1, 601.2c/f/h, 608.2b/c, 701.41a, 701.26b, 611.2a/c,
		// 613.1b/f, 702.10a-c, 514.2, and 122.1. They require the separate
		// Support and control target instances to allow overlap, add one counter
		// per support target, apply the control and haste effects through cleanup,
		// and untap the controlled creature during resolution.
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("a729a684-9171-4ca9-83ad-1d199afad7bb")
		if err != nil {
			t.Fatal(err)
		}
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, registry.Programs())
		target := addCombatPermanent(g, game.Player2, spellSupportCreature("Press target"))
		target.Tapped = true
		spell := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{
			game.PermanentTarget(target.ObjectID),
			game.PermanentTarget(target.ObjectID),
		}, 0, nil)) {
			t.Fatal("Press into Service did not cast with its Support and control targets overlapping")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("Press into Service left %d mana, want its {4}{R} cost paid", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		if got := target.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("target has %d +1/+1 counters, want 1", got)
		}
		if got := effectiveController(g, target); got != game.Player1 {
			t.Fatalf("target controller = %v, want the spell's controller Player1", got)
		}
		if target.Tapped {
			t.Fatal("Press into Service did not untap the target")
		}
		if !hasKeyword(g, target, game.Haste) {
			t.Fatal("Press into Service did not grant haste until end of turn")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spell) {
			t.Fatal("resolved Press into Service did not go to its owner's graveyard")
		}

		engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		if got := effectiveController(g, target); got != game.Player2 {
			t.Fatalf("target controller after cleanup = %v, want its original controller Player2", got)
		}
		if hasKeyword(g, target, game.Haste) {
			t.Fatal("Press into Service's haste effect remained after cleanup")
		}
	})
}

func spellSupportCreature(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
}
