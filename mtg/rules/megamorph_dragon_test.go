package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestAuthoredMegamorphDragons(t *testing.T) {
	t.Run("Stormwing Dragon", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Oracle ID 10796fe6-edf8-427b-986c-e7666a72ec8d, printing
		// 6da2b004-97e5-41ab-98b0-3637cb32a35a, Stormwing Dragon:
		// "Flying, first strike / Megamorph {5}{R}{R} (You may cast this card
		// face down as a 2/2 creature for {3}. Turn it face up any time for
		// its megamorph cost and put a +1/+1 counter on it.) / When this
		// creature is turned face up, put a +1/+1 counter on each other
		// Dragon creature you control." Its current Scryfall rulings URL
		// https://api.scryfall.com/cards/6da2b004-97e5-41ab-98b0-3637cb32a35a/rulings
		// returned three WotC rulings dated 2015-02-25: paying the megamorph
		// cost to turn face up is a special action with no stack; another
		// method of turning it face up adds no counter; megamorph is a morph
		// variant. Official Wizards Comprehensive Rules effective November 6,
		// 2026, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 116.2b, 117.1c, 601.2, 603.2, 603.3a, 702.7a-d,
		// 702.9a-c, 702.37a-g, 708.2-11, and 122.6: cast face down as a
		// 2/2 for {3}; turn face up by special action paying its megamorph
		// cost; add the keyword's +1/+1 counter while turning face up, then
		// trigger and counter each other controlled Dragon creature.
		runMegamorphDragonScenario(t, "10796fe6-edf8-427b-986c-e7666a72ec8d", "Stormwing Dragon",
			mana.R, cost.Mana{cost.O(5), cost.R, cost.R}, game.FirstStrike)
	})

	t.Run("Shieldhide Dragon", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Oracle ID 4f5fee21-bf29-4873-baf4-04911c309d81, printing
		// fcfd0af4-44e1-424b-8e55-87f84a42d40a, Shieldhide Dragon:
		// "Flying, lifelink / Megamorph {5}{W}{W} (You may cast this card
		// face down as a 2/2 creature for {3}. Turn it face up any time for
		// its megamorph cost and put a +1/+1 counter on it.) / When this
		// creature is turned face up, put a +1/+1 counter on each other
		// Dragon creature you control." Its current Scryfall rulings URL
		// https://api.scryfall.com/cards/fcfd0af4-44e1-424b-8e55-87f84a42d40a/rulings
		// returned three WotC rulings dated 2015-02-25: paying the megamorph
		// cost to turn face up is a special action with no stack; another
		// method of turning it face up adds no counter; megamorph is a morph
		// variant. Official Wizards Comprehensive Rules effective November 6,
		// 2026, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 116.2b, 117.1c, 601.2, 603.2, 603.3a, 702.9a-c,
		// 702.15a-f, 702.37a-g, 708.2-11, and 122.6: cast face down as a
		// 2/2 for {3}; turn face up by special action paying its megamorph
		// cost; add the keyword's +1/+1 counter while turning face up, then
		// trigger and counter each other controlled Dragon creature.
		runMegamorphDragonScenario(t, "4f5fee21-bf29-4873-baf4-04911c309d81", "Shieldhide Dragon",
			mana.W, cost.Mana{cost.O(5), cost.W, cost.W}, game.Lifelink)
	})

	t.Run("Herdchaser Dragon", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Oracle ID 9c7073e9-c676-4629-814c-a96e7af905cf, printing
		// 5fb84323-b6f7-43ea-baf1-3e29b33b680d, Herdchaser Dragon:
		// "Flying, trample / Megamorph {5}{G}{G} (You may cast this card face
		// down as a 2/2 creature for {3}. Turn it face up any time for its
		// megamorph cost and put a +1/+1 counter on it.) / When this creature
		// is turned face up, put a +1/+1 counter on each other Dragon
		// creature you control." Its current Scryfall rulings URL
		// https://api.scryfall.com/cards/5fb84323-b6f7-43ea-baf1-3e29b33b680d/rulings
		// returned three WotC rulings dated 2015-02-25: paying the megamorph
		// cost to turn face up is a special action with no stack; another
		// method of turning it face up adds no counter; megamorph is a morph
		// variant. Official Wizards Comprehensive Rules effective November 6,
		// 2026, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 116.2b, 117.1c, 601.2, 603.2, 603.3a, 702.9a-c,
		// 702.19a-g, 702.37a-g, 708.2-11, and 122.6: cast face down as a
		// 2/2 for {3}; turn face up by special action paying its megamorph
		// cost; add the keyword's +1/+1 counter while turning face up, then
		// trigger and counter each other controlled Dragon creature.
		runMegamorphDragonScenario(t, "9c7073e9-c676-4629-814c-a96e7af905cf", "Herdchaser Dragon",
			mana.G, cost.Mana{cost.O(5), cost.G, cost.G}, game.Trample)
	})

	t.Run("Acid-Spewer Dragon", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Oracle ID f4378682-359f-48b0-adb7-b996b8d972db, printing
		// aa8f58f1-4843-4926-b3c4-98898201c216, Acid-Spewer Dragon:
		// "Flying, deathtouch / Megamorph {5}{B}{B} (You may cast this card
		// face down as a 2/2 creature for {3}. Turn it face up any time for
		// its megamorph cost and put a +1/+1 counter on it.) / When this
		// creature is turned face up, put a +1/+1 counter on each other
		// Dragon creature you control." Its current Scryfall rulings URL
		// https://api.scryfall.com/cards/aa8f58f1-4843-4926-b3c4-98898201c216/rulings
		// returned three WotC rulings dated 2015-02-25: paying the megamorph
		// cost to turn face up is a special action with no stack; another
		// method of turning it face up adds no counter; megamorph is a morph
		// variant. Official Wizards Comprehensive Rules effective November 6,
		// 2026, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 116.2b, 117.1c, 601.2, 603.2, 603.3a, 702.2a-f,
		// 702.9a-c, 702.37a-g, 708.2-11, and 122.6: cast face down as a
		// 2/2 for {3}; turn face up by special action paying its megamorph
		// cost; add the keyword's +1/+1 counter while turning face up, then
		// trigger and counter each other controlled Dragon creature.
		runMegamorphDragonScenario(t, "f4378682-359f-48b0-adb7-b996b8d972db", "Acid-Spewer Dragon",
			mana.B, cost.Mana{cost.O(5), cost.B, cost.B}, game.Deathtouch)
	})
}

func runMegamorphDragonScenario(t *testing.T, oracleID, name string, color mana.Color, megamorphCost cost.Mana, keyword game.Keyword) {
	t.Helper()

	g, engine, source := castAuthoredMegamorphFaceDown(t, oracleID, name)
	allyDragonA := addCombatPermanent(g, game.Player1, megamorphDragonTestCreature("Ally Dragon A", types.Dragon))
	allyDragonB := addCombatPermanent(g, game.Player1, megamorphDragonTestCreature("Ally Dragon B", types.Dragon))
	allyNonDragon := addCombatPermanent(g, game.Player1, megamorphDragonTestCreature("Ally Bear", types.Sub("Bear")))
	opposingDragon := addCombatPermanent(g, game.Player2, megamorphDragonTestCreature("Opposing Dragon", types.Dragon))

	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	g.Players[game.Player1].ManaPool.Add(color, 2)
	if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(source.ObjectID)) {
		t.Fatalf("could not pay %s's %s megamorph cost", name, megamorphCost)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana after turning %s face up = %d, want 0", name, got)
	}
	if source.FaceDown || permanentEffectiveName(g, source) != name {
		t.Fatalf("%s face-up state = faceDown %t, name %q", name, source.FaceDown, permanentEffectiveName(g, source))
	}
	if got := source.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("%s +1/+1 counters after its megamorph cost = %d, want 1", name, got)
	}
	if !hasKeyword(g, source, game.Flying) || !hasKeyword(g, source, keyword) {
		t.Fatalf("%s is missing its printed flying or second keyword", name)
	}
	toughness, _ := effectiveToughness(g, source)
	if power := effectivePower(g, source); power != 4 || toughness != 4 {
		t.Fatalf("face-up %s = %d/%d, want 4/4", name, power, toughness)
	}
	for _, permanent := range []*game.Permanent{allyDragonA, allyDragonB, allyNonDragon, opposingDragon} {
		if got := permanent.Counters.Get(counter.PlusOnePlusOne); got != 0 {
			t.Fatalf("%s received a +1/+1 counter before %s's trigger resolved", permanentEffectiveName(g, permanent), name)
		}
	}

	resolveMegamorphTriggers(t, g, engine, simPassPolicies())
	for _, permanent := range []*game.Permanent{allyDragonA, allyDragonB} {
		if got := permanent.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("%s +1/+1 counters after %s's trigger = %d, want 1", permanentEffectiveName(g, permanent), name, got)
		}
	}
	for _, permanent := range []*game.Permanent{source, allyNonDragon, opposingDragon} {
		want := 0
		if permanent == source {
			want = 1
		}
		if got := permanent.Counters.Get(counter.PlusOnePlusOne); got != want {
			t.Fatalf("%s +1/+1 counters after %s's trigger = %d, want %d",
				permanentEffectiveName(g, permanent), name, got, want)
		}
	}
}

func megamorphDragonTestCreature(name string, subtype types.Sub) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{subtype},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
}
