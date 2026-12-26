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

	// Source review: pinned corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID 60b0fd7c-a4cc-4a41-8455-debcfeccff81, printing
	// 4a54b36b-5a8d-41a1-9371-1a59d81c2733, Aven Sunstriker:
	// "Flying / Double strike (This creature deals both first-strike and
	// regular combat damage.) / Megamorph {4}{W} (You may cast this card face
	// down as a 2/2 creature for {3}. Turn it face up any time for its
	// megamorph cost and put a +1/+1 counter on it.)". Current Scryfall
	// rulings URL https://api.scryfall.com/cards/4a54b36b-5a8d-41a1-9371-1a59d81c2733/rulings
	// retrieved 2026-12-26 returned three WotC rulings dated 2015-02-25:
	// megamorph turn-up is a no-stack special action; other turn-up methods
	// don't add its counter; megamorph is a morph variant. Official Wizards
	// Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 117.1, 118.3/9, 601.2a/b/f-h, 122.1, 702.4a-b, 702.9a-b,
	// 702.37a-g, 708.2-9, 708.11: cast face down as a colorless 2/2 for {3}, and
	// pay the megamorph cost as a special action to turn up; 708.11 applies
	// its counter during turn-up. Flying restricts blockers and double strike
	// deals combat damage twice.
	t.Run("Aven Sunstriker", func(t *testing.T) {
		g, engine, aven := castAuthoredMegamorphFaceDown(t,
			"60b0fd7c-a4cc-4a41-8455-debcfeccff81", "Aven Sunstriker")
		groundBlocker := addCombatCreaturePermanent(g, game.Player2, game.Defender)

		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(aven.ObjectID)) {
			t.Fatal("could not pay Aven Sunstriker's {4}{W} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Aven Sunstriker face up = %d, want 0", got)
		}
		if aven.FaceDown || permanentEffectiveName(g, aven) != "Aven Sunstriker" ||
			aven.Counters.Get(counter.PlusOnePlusOne) != 1 {
			t.Fatalf("face-up Aven Sunstriker = faceDown %t name %q counters %d",
				aven.FaceDown, permanentEffectiveName(g, aven), aven.Counters.Get(counter.PlusOnePlusOne))
		}
		toughness, _ := effectiveToughness(g, aven)
		if power := effectivePower(g, aven); power != 2 || toughness != 2 {
			t.Fatalf("face-up Aven Sunstriker = %d/%d, want 2/2", power, toughness)
		}
		if !hasKeyword(g, aven, game.Flying) || !hasKeyword(g, aven, game.DoubleStrike) {
			t.Fatal("face-up Aven Sunstriker lacks flying or double strike")
		}

		// This combat fixture models a later turn. The defender can't block a
		// flyer; double strike lets the 2/2 deal 2 damage in each damage step.
		aven.SummoningSick = false
		combatLog := TurnLog{}
		engine.runCombatPhase(g, allFirstLegalAgents(), &combatLog)
		if got := g.Players[game.Player2].Life; got != 36 {
			t.Fatalf("Player 2 life after Aven's double-strike attack = %d, want 36", got)
		}
		if len(combatLog.CombatDamage) != 2 ||
			combatLog.CombatDamage[0].Damage != 2 || combatLog.CombatDamage[1].Damage != 2 {
			t.Fatalf("Aven Sunstriker combat damage = %+v, want two 2-damage steps", combatLog.CombatDamage)
		}
		if !aven.Tapped {
			t.Fatal("Aven Sunstriker did not tap to attack")
		}
		if _, ok := permanentByObjectID(g, groundBlocker.ObjectID); !ok {
			t.Fatal("ground defender unexpectedly blocked or left the battlefield")
		}
	})

	// Source review: pinned corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID 678eee7a-549d-4f40-a81c-70d036fc299d, printing
	// ccef8595-96e8-4df3-aa5a-9fc8c5fa9a3d, Misthoof Kirin:
	// "Flying, vigilance / Megamorph {1}{W} (You may cast this card face down
	// as a 2/2 creature for {3}. Turn it face up any time for its megamorph
	// cost and put a +1/+1 counter on it.)". Current Scryfall rulings URL
	// https://api.scryfall.com/cards/ccef8595-96e8-4df3-aa5a-9fc8c5fa9a3d/rulings
	// retrieved 2026-12-26 returned three WotC rulings dated 2015-02-25:
	// megamorph turn-up is a no-stack special action; other turn-up methods
	// don't add its counter; megamorph is a morph variant. Official Wizards
	// Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 117.1, 118.3/9, 601.2a/b/f-h, 122.1, 702.9a-b, 702.20a-b,
	// 702.37a-g, 708.2-9, 708.11: pay the megamorph cost to turn up; 708.11 applies
	// its counter during turn-up. Flying restricts blockers and vigilance means
	// attacking doesn't tap the creature.
	t.Run("Misthoof Kirin", func(t *testing.T) {
		g, engine, kirin := castAuthoredMegamorphFaceDown(t,
			"678eee7a-549d-4f40-a81c-70d036fc299d", "Misthoof Kirin")
		groundBlocker := addCombatCreaturePermanent(g, game.Player2, game.Defender)

		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(kirin.ObjectID)) {
			t.Fatal("could not pay Misthoof Kirin's {1}{W} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Misthoof Kirin face up = %d, want 0", got)
		}
		if kirin.FaceDown || permanentEffectiveName(g, kirin) != "Misthoof Kirin" ||
			kirin.Counters.Get(counter.PlusOnePlusOne) != 1 {
			t.Fatalf("face-up Misthoof Kirin = faceDown %t name %q counters %d",
				kirin.FaceDown, permanentEffectiveName(g, kirin), kirin.Counters.Get(counter.PlusOnePlusOne))
		}
		toughness, _ := effectiveToughness(g, kirin)
		if power := effectivePower(g, kirin); power != 3 || toughness != 2 {
			t.Fatalf("face-up Misthoof Kirin = %d/%d, want 3/2", power, toughness)
		}
		if !hasKeyword(g, kirin, game.Flying) || !hasKeyword(g, kirin, game.Vigilance) {
			t.Fatal("face-up Misthoof Kirin lacks flying or vigilance")
		}

		kirin.SummoningSick = false // This combat begins on a later turn.
		engine.runCombatPhase(g, allFirstLegalAgents(), &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 37 {
			t.Fatalf("Player 2 life after Misthoof Kirin's unblocked attack = %d, want 37", got)
		}
		if kirin.Tapped {
			t.Fatal("Misthoof Kirin with vigilance tapped to attack")
		}
		if _, ok := permanentByObjectID(g, groundBlocker.ObjectID); !ok {
			t.Fatal("ground defender unexpectedly blocked or left the battlefield")
		}
	})

	// Source review: pinned corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID 979a581b-22a0-4461-8638-d219587323d7, printing
	// ff347b25-7ce9-42c4-811d-86f3e9c55d75, Marsh Hulk:
	// "Megamorph {6}{B} (You may cast this card face down as a 2/2 creature
	// for {3}. Turn it face up any time for its megamorph cost and put a
	// +1/+1 counter on it.)". Current Scryfall rulings URL
	// https://api.scryfall.com/cards/ff347b25-7ce9-42c4-811d-86f3e9c55d75/rulings
	// retrieved 2026-12-26 returned three WotC rulings dated 2015-02-25:
	// megamorph turn-up is a no-stack special action; other turn-up methods
	// don't add its counter; megamorph is a morph variant. Official Wizards
	// Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 117.1, 118.3/9, 601.2a/b/f-h, 122.1, 702.37a-g, 708.2-9, 708.11:
	// cast face down as a 2/2 for {3}; pay {6}{B} as a special action to turn
	// up, with 708.11 applying the +1/+1 counter during turn-up.
	t.Run("Marsh Hulk", func(t *testing.T) {
		g, engine, hulk := castAuthoredMegamorphFaceDown(t,
			"979a581b-22a0-4461-8638-d219587323d7", "Marsh Hulk")

		g.Players[game.Player1].ManaPool.Add(mana.C, 6)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(hulk.ObjectID)) {
			t.Fatal("could not pay Marsh Hulk's {6}{B} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Marsh Hulk face up = %d, want 0", got)
		}
		if hulk.FaceDown || permanentEffectiveName(g, hulk) != "Marsh Hulk" ||
			hulk.Counters.Get(counter.PlusOnePlusOne) != 1 {
			t.Fatalf("face-up Marsh Hulk = faceDown %t name %q counters %d",
				hulk.FaceDown, permanentEffectiveName(g, hulk), hulk.Counters.Get(counter.PlusOnePlusOne))
		}
		toughness, _ := effectiveToughness(g, hulk)
		if power := effectivePower(g, hulk); power != 5 || toughness != 7 {
			t.Fatalf("face-up Marsh Hulk = %d/%d, want 5/7", power, toughness)
		}
	})

	// Source review: pinned corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID aa7a9689-e79a-4562-a621-eadc45966ce8, printing
	// 9757be26-4480-43b7-a38a-8e4bde4e2d50, Sandstorm Charger:
	// "Megamorph {4}{W} (You may cast this card face down as a 2/2 creature
	// for {3}. Turn it face up any time for its megamorph cost and put a
	// +1/+1 counter on it.)". Current Scryfall rulings URL
	// https://api.scryfall.com/cards/9757be26-4480-43b7-a38a-8e4bde4e2d50/rulings
	// retrieved 2026-12-26 returned three WotC rulings dated 2015-02-25:
	// megamorph turn-up is a no-stack special action; other turn-up methods
	// don't add its counter; megamorph is a morph variant. Official Wizards
	// Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 117.1, 118.3/9, 601.2a/b/f-h, 122.1, 702.37a-g, 708.2-9, 708.11:
	// cast face down as a 2/2 for {3}; pay {4}{W} as a special action to turn
	// up, with 708.11 applying the +1/+1 counter during turn-up.
	t.Run("Sandstorm Charger", func(t *testing.T) {
		g, engine, charger := castAuthoredMegamorphFaceDown(t,
			"aa7a9689-e79a-4562-a621-eadc45966ce8", "Sandstorm Charger")

		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(charger.ObjectID)) {
			t.Fatal("could not pay Sandstorm Charger's {4}{W} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Sandstorm Charger face up = %d, want 0", got)
		}
		if charger.FaceDown || permanentEffectiveName(g, charger) != "Sandstorm Charger" ||
			charger.Counters.Get(counter.PlusOnePlusOne) != 1 {
			t.Fatalf("face-up Sandstorm Charger = faceDown %t name %q counters %d",
				charger.FaceDown, permanentEffectiveName(g, charger), charger.Counters.Get(counter.PlusOnePlusOne))
		}
		toughness, _ := effectiveToughness(g, charger)
		if power := effectivePower(g, charger); power != 4 || toughness != 5 {
			t.Fatalf("face-up Sandstorm Charger = %d/%d, want 4/5", power, toughness)
		}
	})

	// Source review: pinned corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID bde976c6-afed-44bb-8e3d-4103289dff5e, printing
	// c84d5344-2d15-43da-b536-27e0d308606b, Gudul Lurker:
	// "This creature can't be blocked. / Megamorph {U} (You may cast this
	// card face down as a 2/2 creature for {3}. Turn it face up any time for
	// its megamorph cost and put a +1/+1 counter on it.)". Current Scryfall
	// rulings URL https://api.scryfall.com/cards/c84d5344-2d15-43da-b536-27e0d308606b/rulings,
	// retrieved 2026-12-26, returned four WotC rulings dated 2015-02-25:
	// a blocked face-down Gudul Lurker remains blocked after turning face up;
	// megamorph turn-up is a no-stack special action; other turn-up methods
	// add no counter; megamorph is a morph variant. Official Wizards CR
	// effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 117.1, 601.2b/f/h, 122.1a, 509.1b, 510.1a-c, 702.37a-g,
	// 708.2a/4/7-9/11, 613.4c: cast face down for {3} as a no-text 2/2;
	// megamorph cost turns it face up and adds its counter during turn-up;
	// an already-declared block is not undone.
	t.Run("Gudul Lurker", func(t *testing.T) {
		g, engine, lurker := castAuthoredMegamorphFaceDown(t,
			"bde976c6-afed-44bb-8e3d-4103289dff5e", "Gudul Lurker")
		blocker := addCombatCreaturePermanent(g, game.Player2)
		g.Turn.ActivePlayer = game.Player1
		g.Turn.PriorityPlayer = game.Player2
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		g.Combat = &game.CombatState{
			Attackers: []game.AttackDeclaration{{
				Attacker: lurker.ObjectID,
				Target:   game.AttackTarget{Player: game.Player2},
			}},
		}
		block := actionBuild.declareBlockers([]game.BlockDeclaration{{
			Blocker: blocker.ObjectID, Blocking: lurker.ObjectID,
		}})
		if !engine.applyAction(g, game.Player2, block) {
			t.Fatal("face-down Gudul Lurker was not legally blocked as a 2/2 with no text")
		}

		g.Turn.PriorityPlayer = game.Player1
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(lurker.ObjectID)) {
			t.Fatal("could not pay Gudul Lurker's {U} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Gudul Lurker face up = %d, want 0", got)
		}
		lurkerToughness, _ := effectiveToughness(g, lurker)
		if lurker.FaceDown || lurker.Counters.Get(counter.PlusOnePlusOne) != 1 ||
			effectivePower(g, lurker) != 2 || lurkerToughness != 2 {
			t.Fatalf("turned-up Gudul Lurker faceDown=%t counters=%d power=%d toughness=%d",
				lurker.FaceDown, lurker.Counters.Get(counter.PlusOnePlusOne),
				effectivePower(g, lurker), lurkerToughness)
		}
		if len(g.Combat.Blockers) != 1 || g.Combat.Blockers[0].Blocking != lurker.ObjectID {
			t.Fatalf("Gudul Lurker blocks after turning face up = %+v, want it to remain blocked", g.Combat.Blockers)
		}

		g.Turn.Step = game.StepCombatDamage
		engine.resolveCombatDamage(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 40 {
			t.Fatalf("Player 2 life after blocked Gudul Lurker combat = %d, want 40", got)
		}

		if _, ok := permanentByObjectID(g, lurker.ObjectID); !ok {
			t.Fatal("Gudul Lurker did not survive its first combat")
		}
		lurker.Tapped = false
		lurker.SummoningSick = false
		nextBlocker := addCombatCreaturePermanent(g, game.Player2)
		g.Turn.ActivePlayer = game.Player1
		g.Turn.PriorityPlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		attack := actionBuild.declareAttackers([]game.AttackDeclaration{{
			Attacker: lurker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}})
		if !engine.applyAction(g, game.Player1, attack) {
			t.Fatal("face-up Gudul Lurker could not attack")
		}
		g.Turn.PriorityPlayer = game.Player2
		g.Turn.Step = game.StepDeclareBlockers
		block = actionBuild.declareBlockers([]game.BlockDeclaration{{
			Blocker: nextBlocker.ObjectID, Blocking: lurker.ObjectID,
		}})
		if engine.applyAction(g, game.Player2, block) {
			t.Fatal("ground creature illegally blocked face-up Gudul Lurker")
		}
		if len(g.Combat.Blockers) != 0 {
			t.Fatalf("face-up Gudul Lurker blockers = %+v, want none", g.Combat.Blockers)
		}
		g.Turn.Step = game.StepCombatDamage
		engine.resolveCombatDamage(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 38 {
			t.Fatalf("Player 2 life after Gudul Lurker's unblocked attack = %d, want 38", got)
		}
	})

	// Source review: pinned corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID c08b444b-6617-4199-b9da-5d4e81cd7597, printing
	// 54c388de-c2c9-4975-9eac-86a8030a9884, Dirgur Nemesis:
	// "Defender / Megamorph {6}{U} (You may cast this card face down as a 2/2
	// creature for {3}. Turn it face up any time for its megamorph cost and
	// put a +1/+1 counter on it.)". Current Scryfall rulings URL
	// https://api.scryfall.com/cards/54c388de-c2c9-4975-9eac-86a8030a9884/rulings,
	// retrieved 2026-12-26, returned four WotC rulings dated 2015-02-25:
	// an attacking face-down Dirgur Nemesis remains attacking when turned up
	// and gaining defender; megamorph turn-up is a no-stack special action;
	// other turn-up methods add no counter; megamorph is a morph variant.
	// Official Wizards CR effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 117.1, 601.2b/f/h, 122.1a, 510.1a-b, 702.3a-b,
	// 702.37a-g, 708.2a/4/7-9/11, 613.4c: face-down Dirgur can attack as a
	// 2/2; the megamorph special action turns it up, adds a counter, and
	// doesn't remove an attack already declared.
	t.Run("Dirgur Nemesis", func(t *testing.T) {
		g, engine, nemesis := castAuthoredMegamorphFaceDown(t,
			"c08b444b-6617-4199-b9da-5d4e81cd7597", "Dirgur Nemesis")
		nemesis.SummoningSick = false
		g.Turn.ActivePlayer = game.Player1
		g.Turn.PriorityPlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		attack := actionBuild.declareAttackers([]game.AttackDeclaration{{
			Attacker: nemesis.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}})
		if !engine.applyAction(g, game.Player1, attack) {
			t.Fatal("face-down Dirgur Nemesis could not attack as a 2/2")
		}

		g.Turn.PriorityPlayer = game.Player1
		g.Turn.Step = game.StepDeclareBlockers
		g.Players[game.Player1].ManaPool.Add(mana.C, 6)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(nemesis.ObjectID)) {
			t.Fatal("could not pay Dirgur Nemesis's {6}{U} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Dirgur Nemesis face up = %d, want 0", got)
		}
		nemesisToughness, _ := effectiveToughness(g, nemesis)
		if nemesis.FaceDown || nemesis.Counters.Get(counter.PlusOnePlusOne) != 1 ||
			effectivePower(g, nemesis) != 7 || nemesisToughness != 6 || !hasKeyword(g, nemesis, game.Defender) {
			t.Fatalf("turned-up Dirgur Nemesis faceDown=%t counters=%d power=%d toughness=%d defender=%t",
				nemesis.FaceDown, nemesis.Counters.Get(counter.PlusOnePlusOne),
				effectivePower(g, nemesis), nemesisToughness, hasKeyword(g, nemesis, game.Defender))
		}
		if len(g.Combat.Attackers) != 1 || g.Combat.Attackers[0].Attacker != nemesis.ObjectID {
			t.Fatalf("Dirgur Nemesis attack after gaining defender = %+v, want it to remain attacking", g.Combat.Attackers)
		}

		g.Turn.Step = game.StepCombatDamage
		engine.resolveCombatDamage(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 33 {
			t.Fatalf("Player 2 life after Dirgur Nemesis's attack = %d, want 33", got)
		}
	})

	// Source review: pinned corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID ecc42076-5cce-4e00-a21b-34846ea41df2, printing
	// 59a84666-ad2b-494c-b52b-ecee14788ef2, Ojutai Interceptor:
	// "Flying / Megamorph {3}{U} (You may cast this card face down as a 2/2
	// creature for {3}. Turn it face up any time for its megamorph cost and
	// put a +1/+1 counter on it.)". Current Scryfall rulings URL
	// https://api.scryfall.com/cards/59a84666-ad2b-494c-b52b-ecee14788ef2/rulings,
	// retrieved 2026-12-26, returned three WotC rulings dated 2015-02-25:
	// megamorph turn-up is a no-stack special action; other turn-up methods
	// add no counter; megamorph is a morph variant. Official Wizards CR
	// effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 117.1, 601.2b/f/h, 122.1a, 509.1b, 510.1a-b, 702.9a-b,
	// 702.37a-g, 708.2a/4/7-9/11, 613.4c: face-down casting uses a
	// colorless 2/2; paying {3}{U} turns it up and adds a +1/+1 counter;
	// flying restricts ground-only blockers.
	t.Run("Ojutai Interceptor", func(t *testing.T) {
		g, engine, interceptor := castAuthoredMegamorphFaceDown(t,
			"ecc42076-5cce-4e00-a21b-34846ea41df2", "Ojutai Interceptor")
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(interceptor.ObjectID)) {
			t.Fatal("could not pay Ojutai Interceptor's {3}{U} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Ojutai Interceptor face up = %d, want 0", got)
		}
		interceptorToughness, _ := effectiveToughness(g, interceptor)
		if interceptor.FaceDown || interceptor.Counters.Get(counter.PlusOnePlusOne) != 1 ||
			effectivePower(g, interceptor) != 4 || interceptorToughness != 2 ||
			!hasKeyword(g, interceptor, game.Flying) {
			t.Fatalf("turned-up Ojutai Interceptor faceDown=%t counters=%d power=%d toughness=%d flying=%t",
				interceptor.FaceDown, interceptor.Counters.Get(counter.PlusOnePlusOne),
				effectivePower(g, interceptor), interceptorToughness, hasKeyword(g, interceptor, game.Flying))
		}

		blocker := addCombatCreaturePermanent(g, game.Player2)
		ordinaryAttacker := addCombatCreaturePermanent(g, game.Player1)
		g.Turn.ActivePlayer = game.Player1
		g.Turn.PriorityPlayer = game.Player2
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		block := actionBuild.declareBlockers([]game.BlockDeclaration{{
			Blocker: blocker.ObjectID, Blocking: ordinaryAttacker.ObjectID,
		}})
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: ordinaryAttacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		if !engine.applyAction(g, game.Player2, block) {
			t.Fatal("ground blocker could not block an ordinary attacker in the control case")
		}

		g.Turn.PriorityPlayer = game.Player2
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: interceptor.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		block = actionBuild.declareBlockers([]game.BlockDeclaration{{
			Blocker: blocker.ObjectID, Blocking: interceptor.ObjectID,
		}})
		if engine.applyAction(g, game.Player2, block) {
			t.Fatal("ground creature illegally blocked flying Ojutai Interceptor")
		}
		if len(g.Combat.Blockers) != 0 {
			t.Fatalf("Ojutai Interceptor blockers = %+v, want none", g.Combat.Blockers)
		}

		g.Turn.Step = game.StepCombatDamage
		engine.resolveCombatDamage(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 36 {
			t.Fatalf("Player 2 life after Ojutai Interceptor's unblocked attack = %d, want 36", got)
		}
	})

	// Source review: pinned corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID f28c18a1-13f8-4360-adc7-9d828ab1e933, printing
	// a906f718-635b-4d51-8896-530c52b260f7, Stormcrag Elemental:
	// "Trample / Megamorph {4}{R}{R} (You may cast this card face down as a
	// 2/2 creature for {3}. Turn it face up any time for its megamorph cost
	// and put a +1/+1 counter on it.)". Current Scryfall rulings URL
	// https://api.scryfall.com/cards/a906f718-635b-4d51-8896-530c52b260f7/rulings,
	// retrieved 2026-12-26, returned three WotC rulings dated 2015-02-25:
	// megamorph turn-up is a no-stack special action; other turn-up methods
	// add no counter; megamorph is a morph variant. Official Wizards CR
	// effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 116.2b, 117.1, 601.2b/f/h, 122.1a, 510.1a-c, 702.19a-b,
	// 702.37a-g, 708.2a/4/7-9/11, 613.4c: pay {3} to cast a face-down 2/2,
	// then pay {4}{R}{R} as a special action to turn it up and add +1/+1;
	// trample assigns lethal to its blocker before excess combat damage
	// reaches the defending player.
	t.Run("Stormcrag Elemental", func(t *testing.T) {
		g, engine, elemental := castAuthoredMegamorphFaceDown(t,
			"f28c18a1-13f8-4360-adc7-9d828ab1e933", "Stormcrag Elemental")
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.R, 2)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(elemental.ObjectID)) {
			t.Fatal("could not pay Stormcrag Elemental's {4}{R}{R} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Stormcrag Elemental face up = %d, want 0", got)
		}
		elementalToughness, _ := effectiveToughness(g, elemental)
		if elemental.FaceDown || elemental.Counters.Get(counter.PlusOnePlusOne) != 1 ||
			effectivePower(g, elemental) != 6 || elementalToughness != 6 ||
			!hasKeyword(g, elemental, game.Trample) {
			t.Fatalf("turned-up Stormcrag Elemental faceDown=%t counters=%d power=%d toughness=%d trample=%t",
				elemental.FaceDown, elemental.Counters.Get(counter.PlusOnePlusOne),
				effectivePower(g, elemental), elementalToughness, hasKeyword(g, elemental, game.Trample))
		}

		elemental.SummoningSick = false
		blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		resolveSelfShuffleCombat(t, g, engine, elemental, blocker, 4)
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
