package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestAuthoredMegamorphCards(t *testing.T) {
	// Source review: pinned Oracle corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID 05221ba6-53fd-4f45-b8b4-493724f75963, printing
	// dcdbe824-f9c7-4f4d-af92-438b16057d99, Segmented Krotiq:
	// "Megamorph {6}{G} (You may cast this card face down as a 2/2 creature
	// for {3}. Turn it face up any time for its megamorph cost and put a
	// +1/+1 counter on it.)". Current Scryfall rulings URL
	// https://api.scryfall.com/cards/dcdbe824-f9c7-4f4d-af92-438b16057d99/rulings
	// retrieved 2026-12-25 returned three WotC rulings dated 2015-02-25:
	// paying megamorph to turn face up is a special action that uses no stack;
	// a face-up by another method gets no counter; megamorph is a morph variant.
	// Official Wizards Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 601.2a/f, 702.37a-c/e, 708.2a, 708.4-8/11, and 613.4c.
	t.Run("Segmented Krotiq", func(t *testing.T) {
		g, engine, krotiq := castAuthoredMegamorphFaceDown(t,
			"05221ba6-53fd-4f45-b8b4-493724f75963", "Segmented Krotiq")

		g.Players[game.Player1].ManaPool.Add(mana.C, 6)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(krotiq.ObjectID)) {
			t.Fatal("could not pay Segmented Krotiq's {6}{G} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Segmented Krotiq face up = %d, want 0", got)
		}
		if krotiq.FaceDown || permanentEffectiveName(g, krotiq) != "Segmented Krotiq" {
			t.Fatalf("face-up Segmented Krotiq state = faceDown %t, name %q",
				krotiq.FaceDown, permanentEffectiveName(g, krotiq))
		}
		if got := krotiq.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("Segmented Krotiq +1/+1 counters = %d, want 1", got)
		}
		toughness, _ := effectiveToughness(g, krotiq)
		if power := effectivePower(g, krotiq); power != 7 || toughness != 6 {
			t.Fatalf("face-up Segmented Krotiq = %d/%d, want 7/6", power, toughness)
		}
	})

	// Source review: pinned Oracle corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID 0cfbbb26-9e1c-4b79-8b32-dcc05739f5ea, printing
	// 9497f7e6-2121-44a9-9bd6-258685636b1c, Marang River Skeleton:
	// "{B}: Regenerate this creature. / Megamorph {3}{B} (You may cast this
	// card face down as a 2/2 creature for {3}. Turn it face up any time for
	// its megamorph cost and put a +1/+1 counter on it.)". Current Scryfall
	// rulings URL
	// https://api.scryfall.com/cards/9497f7e6-2121-44a9-9bd6-258685636b1c/rulings
	// retrieved 2026-12-25 returned three WotC rulings dated 2015-02-25:
	// paying megamorph to turn face up is a special action that uses no stack;
	// a face-up by another method gets no counter; megamorph is a morph variant.
	// Official Wizards Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 601.2a/f, 602.2a, 701.19a/c, 702.37a-c/e, 708.2a,
	// 708.4-8/11.
	t.Run("Marang River Skeleton", func(t *testing.T) {
		g, engine, skeleton := castAuthoredMegamorphFaceDown(t,
			"0cfbbb26-9e1c-4b79-8b32-dcc05739f5ea", "Marang River Skeleton")

		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(skeleton.ObjectID)) {
			t.Fatal("could not pay Marang River Skeleton's {3}{B} megamorph cost")
		}
		if got := skeleton.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("Marang River Skeleton +1/+1 counters = %d, want 1", got)
		}

		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.activateAbility(skeleton.ObjectID, 0, nil, 0)) {
			t.Fatal("Marang River Skeleton could not activate {B}: Regenerate this creature")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after activating regeneration = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if skeleton.RegenerationShields != 1 {
			t.Fatalf("Marang River Skeleton regeneration shields = %d, want 1", skeleton.RegenerationShields)
		}
	})

	// Source review: pinned Oracle corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID 177c1f2d-abb9-40ea-afe4-141b08fdeabb, printing
	// b192067c-7cdb-4d3c-95b7-819733e44678, Atarka Efreet:
	// "Megamorph {2}{R} (You may cast this card face down as a 2/2 creature
	// for {3}. Turn it face up any time for its megamorph cost and put a
	// +1/+1 counter on it.) / When this creature is turned face up, it deals
	// 1 damage to any target." Current Scryfall rulings URL
	// https://api.scryfall.com/cards/b192067c-7cdb-4d3c-95b7-819733e44678/rulings
	// retrieved 2026-12-25 returned three WotC rulings dated 2015-02-25:
	// paying megamorph to turn face up is a special action that uses no stack;
	// a face-up by another method gets no counter; megamorph is a morph variant.
	// Official Wizards Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 601.2a/c/f, 603.2a/c, 603.3a/d, 115.1d/2/4, 120.1/3a,
	// 702.37a-c/e, 708.2a, 708.4-8/11.
	t.Run("Atarka Efreet", func(t *testing.T) {
		g, engine, efreet := castAuthoredMegamorphFaceDown(t,
			"177c1f2d-abb9-40ea-afe4-141b08fdeabb", "Atarka Efreet")

		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(efreet.ObjectID)) {
			t.Fatal("could not pay Atarka Efreet's {2}{R} megamorph cost")
		}
		if got := efreet.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("Atarka Efreet +1/+1 counters = %d, want 1", got)
		}

		policy := &atarkaEfreetTargetPolicy{}
		agents := simPassPolicies()
		agents[game.Player1] = policy
		resolveMegamorphTriggers(t, g, engine, agents)
		if !policy.chosePlayerTwo {
			t.Fatal("Atarka Efreet's trigger did not offer Player 2 as a target")
		}
		if got := g.Players[game.Player2].Life; got != 39 {
			t.Fatalf("Player 2 life after Atarka Efreet trigger = %d, want 39", got)
		}
		if got := g.Players[game.Player1].Life; got != 40 {
			t.Fatalf("Atarka Efreet trigger damaged its controller: life = %d, want 40", got)
		}
	})

	// Source review: pinned Oracle corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID 43ace4d5-9006-4bad-bd17-3d368c20564d, printing
	// a6db26b5-d28c-4524-9347-eec412d584bc, Aerie Bowmasters:
	// "Reach (This creature can block creatures with flying.) / Megamorph
	// {5}{G} (You may cast this card face down as a 2/2 creature for {3}.
	// Turn it face up any time for its megamorph cost and put a +1/+1 counter
	// on it.)". Current Scryfall rulings URL
	// https://api.scryfall.com/cards/a6db26b5-d28c-4524-9347-eec412d584bc/rulings
	// retrieved 2026-12-25 returned three WotC rulings dated 2015-02-25:
	// paying megamorph to turn face up is a special action that uses no stack;
	// a face-up by another method gets no counter; megamorph is a morph variant.
	// Official Wizards Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 601.2a/f, 509.1a-c, 702.17a-b, 702.37a-c/e, 708.2a,
	// 708.4-8/11, and 613.4c.
	t.Run("Aerie Bowmasters", func(t *testing.T) {
		g, engine, bowmasters := castAuthoredMegamorphFaceDown(t,
			"43ace4d5-9006-4bad-bd17-3d368c20564d", "Aerie Bowmasters")

		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(bowmasters.ObjectID)) {
			t.Fatal("could not pay Aerie Bowmasters' {5}{G} megamorph cost")
		}
		if got := bowmasters.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("Aerie Bowmasters +1/+1 counters = %d, want 1", got)
		}
		toughness, _ := effectiveToughness(g, bowmasters)
		if power := effectivePower(g, bowmasters); power != 4 || toughness != 5 {
			t.Fatalf("face-up Aerie Bowmasters = %d/%d, want 4/5", power, toughness)
		}

		flyer := addCombatCreaturePermanentWithPower(g, game.Player2, 2, game.Flying)
		g.Turn.ActivePlayer = game.Player2
		g.Turn.PriorityPlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: flyer.ObjectID,
			Target:   game.AttackTarget{Player: game.Player1},
		}}}
		block := actionBuild.declareBlockers([]game.BlockDeclaration{{
			Blocker:  bowmasters.ObjectID,
			Blocking: flyer.ObjectID,
		}})
		if !engine.applyAction(g, game.Player1, block) {
			t.Fatal("Aerie Bowmasters with reach could not block the flying attacker")
		}
		if len(g.Combat.Blockers) != 1 || g.Combat.Blockers[0].Blocker != bowmasters.ObjectID ||
			g.Combat.Blockers[0].Blocking != flyer.ObjectID {
			t.Fatalf("Aerie Bowmasters block declaration = %+v", g.Combat.Blockers)
		}
	})
}

func castAuthoredMegamorphFaceDown(t *testing.T, oracleID, name string) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup (%s) failed: %v", name, oracleID, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved as %q, want %q", oracleID, def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	if !engine.applyAction(g, game.Player1, actionBuild.castFaceDown(cardID, game.FaceFront, game.FaceDownMorph)) {
		t.Fatalf("%s could not be cast face down for {3}", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana after casting %s face down = %d, want 0", name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var permanent *game.Permanent
	for _, candidate := range g.Battlefield {
		if candidate.CardInstanceID == cardID {
			permanent = candidate
			break
		}
	}
	if permanent == nil || !permanent.FaceDown || permanent.FaceDownKind != game.FaceDownMorph ||
		effectivePower(g, permanent) != 2 {
		t.Fatalf("face-down %s permanent = %+v, want a face-down morph 2/2", name, permanent)
	}
	toughness, _ := effectiveToughness(g, permanent)
	if toughness != 2 {
		t.Fatalf("face-down %s toughness = %d, want 2", name, toughness)
	}
	return g, engine, permanent
}

type atarkaEfreetTargetPolicy struct {
	megamorphMayPolicy
	chosePlayerTwo bool
}

func (p *atarkaEfreetTargetPolicy) ChooseChoice(observation PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceTarget {
		for i, option := range request.Options {
			for _, target := range option.Targets {
				if target.Kind == game.TargetPlayer && target.PlayerID == game.Player2 {
					p.chosePlayerTwo = true
					return []int{i}
				}
			}
		}
	}
	return p.megamorphMayPolicy.ChooseChoice(observation, request)
}

var _ PlayerAgent = (*atarkaEfreetTargetPolicy)(nil)
