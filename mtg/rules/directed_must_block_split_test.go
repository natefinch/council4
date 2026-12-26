package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

func TestDestinedLead(t *testing.T) {
	t.Run("Destined_Lead", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Destined // Lead Oracle 7ebde396-6672-491a-a6ce-1de49b12379b,
		// printing 5cf5c549-1e2a-4c47-baf7-e608661b3088: Destined costs
		// {1}{B} and gives target creature +1/+0 and indestructible until end
		// of turn; Lead costs {3}{G}, has Aftermath, and makes all creatures
		// able to block its target do so. Scryfall rulings at
		// https://api.scryfall.com/cards/5cf5c549-1e2a-4c47-baf7-e608661b3088/rulings
		// returned 12 WotC rulings on 2026-12-26. Relevant rulings say Lead
		// does not grant blocking abilities; tapped creatures, creatures
		// prohibited from blocking, and creatures whose blocking costs are
		// unpaid do not block; an aftermath cast from a graveyard is exiled
		// whenever it leaves the stack.
		// Official Wizards Comprehensive Rules effective November 6, 2026,
		// verified at https://magic.wizards.com/en/rules and read from
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 509.1a-c/g, 601.2a-c/f-h, 608.2c, 611.2a, 613.1f/613.4c, 702.12a,
		// 702.127a, 709.3a-b/709.4b-d. These require the chosen face's own
		// targeting and cost, an until-end-of-turn +1/+0 and keyword grant,
		// a block requirement subject to blockers' restrictions, and graveyard
		// casting followed by exile for Lead.
		engine, g, spellID := aftermathSplitSetup(t,
			"7ebde396-6672-491a-a6ce-1de49b12379b", "Destined")
		attacker := addCombatPermanent(g, game.Player1, vanillaCreature("Destined attacker", 2, 2))

		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		destined := action.CastSpellFace(spellID, game.FaceFront,
			[]game.Target{game.PermanentTarget(attacker.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), destined) ||
			!engine.applyAction(g, game.Player1, destined) {
			t.Fatal("Destined could not be cast from hand for {1}{B} targeting the creature")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Destined did not spend its exact {1}{B} cost")
		}
		if obj, ok := g.Stack.Peek(); !ok || obj.Face != game.FaceFront || obj.SourceZone != zone.Hand {
			t.Fatalf("Destined stack object = %+v; want its front face from hand", obj)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, attacker); got != 3 {
			t.Fatalf("Destined target power = %d, want 3", got)
		}
		if got, defined := effectiveToughness(g, attacker); !defined || got != 2 {
			t.Fatalf("Destined target toughness = %d (defined %t), want unchanged 2", got, defined)
		}
		if !hasKeyword(g, attacker, game.Indestructible) {
			t.Fatal("Destined target did not gain indestructible")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Destined did not put the split card into its owner's graveyard")
		}

		blockers := []*game.Permanent{
			addCombatPermanent(g, game.Player2, vanillaCreature("Lead blocker one", 2, 2)),
			addCombatPermanent(g, game.Player2, vanillaCreature("Lead blocker two", 2, 2)),
		}
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		lead := castAftermathSplitFace(t, engine, g, spellID, zone.Graveyard,
			game.FaceAlternate, []game.Target{game.PermanentTarget(attacker.ObjectID)}, 0)
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Lead did not spend its exact {3}{G} cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Exile.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Lead cast from the graveyard did not exile the split card after resolving")
		}
		if lead.Face != game.FaceAlternate || lead.SourceZone != zone.Graveyard {
			t.Fatalf("Lead stack object = %+v; want its aftermath face cast from the graveyard", lead)
		}
		resolveDirectedSplitBlockCombat(t, engine, g, attacker, blockers...)
	})
}

func TestArmedDangerous(t *testing.T) {
	t.Run("Armed_Dangerous", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Armed // Dangerous Oracle a0593a5b-6f76-4eb3-a1b1-9794d2d36c92,
		// printing ff7f4fc2-6f76-44e7-a30b-7166a0d10d2a: Armed costs {1}{R}
		// and gives target creature +1/+1 and double strike until end of turn;
		// Dangerous costs {3}{G} and makes all creatures able to block its
		// target do so. Both faces have Fuse. Scryfall rulings at
		// https://api.scryfall.com/cards/ff7f4fc2-6f76-44e7-a30b-7166a0d10d2a/rulings
		// returned 11 WotC rulings on 2026-12-26. Relevant rulings require both
		// costs for a fused hand cast, allow the two halves to share a target,
		// and resolve the left half before the right; Dangerous does not grant
		// blocking abilities, and unable/tapped/cost-restricted creatures do
		// not block.
		// Official Wizards Comprehensive Rules effective November 6, 2026,
		// verified at https://magic.wizards.com/en/rules and read from
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 509.1a-c/g, 601.2a-c/f-h, 608.2c, 611.2a, 613.1f/613.4c, 702.4a,
		// 702.102a-d, 709.3a-b/709.4b-d. These require choosing the fused cast
		// from hand, paying both costs, using separate target slots, resolving
		// the +1/+1/double-strike grant before the directed block requirements,
		// and observing blockers' restrictions.
		engine, g, spellID := aftermathSplitSetup(t,
			"a0593a5b-6f76-4eb3-a1b1-9794d2d36c92", "Armed")
		attacker := addCombatPermanent(g, game.Player1, vanillaCreature("Armed attacker", 2, 2))
		blockers := []*game.Permanent{
			addCombatPermanent(g, game.Player2, vanillaCreature("Dangerous blocker one", 2, 2)),
			addCombatPermanent(g, game.Player2, vanillaCreature("Dangerous blocker two", 2, 2)),
		}

		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		fused := action.CastSpellFace(spellID, game.FaceFused,
			[]game.Target{
				game.PermanentTarget(attacker.ObjectID),
				game.PermanentTarget(attacker.ObjectID),
			}, 0, game.FusedModes())
		if !containsAction(engine.legalActions(g, game.Player1), fused) ||
			!engine.applyAction(g, game.Player1, fused) {
			t.Fatal("fused Armed // Dangerous could not be cast from hand for both costs")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("fused Armed // Dangerous did not spend the combined {4}{R}{G} cost")
		}
		obj, ok := g.Stack.Peek()
		if !ok || obj.Face != game.FaceFused || obj.SourceZone != zone.Hand ||
			!slices.Equal(obj.ChosenModes, game.FusedModes()) ||
			len(obj.Targets) != 2 || obj.Targets[0].PermanentID != attacker.ObjectID ||
			obj.Targets[1].PermanentID != attacker.ObjectID {
			t.Fatalf("fused spell stack object = %+v; want both modes and target slots", obj)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, attacker); got != 3 {
			t.Fatalf("Armed target power = %d, want 3", got)
		}
		if got, defined := effectiveToughness(g, attacker); !defined || got != 3 {
			t.Fatalf("Armed target toughness = %d (defined %t), want 3", got, defined)
		}
		if !hasKeyword(g, attacker, game.DoubleStrike) {
			t.Fatal("Armed target did not gain double strike")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("fused Armed // Dangerous did not put its card into its owner's graveyard")
		}
		resolveDirectedSplitBlockCombat(t, engine, g, attacker, blockers...)
	})
}

func resolveDirectedSplitBlockCombat(
	t *testing.T,
	engine *Engine,
	g *game.Game,
	attacker *game.Permanent,
	blockers ...*game.Permanent,
) {
	t.Helper()
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}

	blocks := make([]game.BlockDeclaration, 0, len(blockers))
	for _, blocker := range blockers {
		blocks = append(blocks, game.BlockDeclaration{
			Blocker: blocker.ObjectID, Blocking: attacker.ObjectID,
		})
	}
	policies := simPassPolicies()
	policies[game.Player2] = &bandBlockingAgent{blocks: blocks}
	after, ok := engine.Simulator().ResolveCombatWithAttackers(
		g, game.Player1, attackPlayer2(attacker), policies,
	)
	if !ok {
		t.Fatal("combat with the target creature and able blockers was rejected")
	}
	declared := blockEvents(after.Events, game.EventBlockerDeclared)
	for _, blocker := range blockers {
		if _, ok := declared[[2]id.ID{blocker.ObjectID, attacker.ObjectID}]; !ok {
			t.Errorf("creature %v did not block the targeted attacker", blocker.CardInstanceID)
		}
	}
}
