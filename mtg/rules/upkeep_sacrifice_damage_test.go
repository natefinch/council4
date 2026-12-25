package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Lord of the Pit Oracle ID ea152809-85a2-4fde-8251-3b1f267e4443, printing/revision
// 5b626ab2-4cf6-42e8-a7e2-9c9f310d2f00, text: "Flying, trample / At the beginning of your upkeep,
// sacrifice a creature other than this creature. If you can't, this creature deals 7 damage to you."
// Its rulings URI (https://api.scryfall.com/cards/5b626ab2-4cf6-42e8-a7e2-9c9f310d2f00/rulings)
// returned three WotC rulings on 2026-12-25; they confirm mandatory sacrifice when another creature
// is available and that two Lords may sacrifice each other. Read official WotC Comprehensive Rules
// TXT effective 2026-11-06 (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// 503.1/1a, 603.2b/3a (upkeep timing and trigger controller), 608.2c/d, 609.3, 701.21a
// (ordered resolving choices, impossible actions, and sacrifice), 120.1/2b/3a (the creature deals
// the fallback damage and a non-infect source makes its recipient lose that much life), and
// 702.9a-b/19a-b (flying and trample).
func TestLordOfThePitUpkeepSacrificeOrDamage(t *testing.T) {
	t.Run("LordOfThePit", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		lord := castPitCard(t, g, engine, authored.LordOfThePit.New(), 4, mana.B, mana.B, mana.B)
		if !hasKeyword(g, lord, game.Flying) || !hasKeyword(g, lord, game.Trample) {
			t.Fatal("Lord of the Pit does not have flying and trample")
		}

		first := addEdictCreature(g, game.Player1, "First other creature")
		second := addEdictCreature(g, game.Player1, "Second other creature")
		startingLife := g.Players[game.Player1].Life

		agents := simPassPolicies()
		agents[game.Player1] = &choiceOnlyAgent{choices: [][]int{{0}}}
		resolveUpkeepSacrificeTrigger(t, g, engine, game.Player1, agents)
		if !containsEdictPermanent(g, lord) {
			t.Fatal("Lord of the Pit sacrificed itself despite two eligible other creatures")
		}
		if containsEdictPermanent(g, first) || !containsEdictPermanent(g, second) {
			t.Fatal("Lord of the Pit did not sacrifice the creature chosen from the eligible others")
		}
		if g.Players[game.Player1].Life != startingLife {
			t.Fatal("Lord of the Pit dealt damage despite available creatures to sacrifice")
		}
	})
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Liege of the Pit Oracle ID fd775874-0182-46b1-8624-267bdc4e8075, printing/revision
// 52e7c608-d224-472b-8736-273874211f24, text: "Flying, trample / At the beginning of your upkeep,
// sacrifice a creature other than this creature. If you can't, this creature deals 7 damage to you. /
// Morph {B}{B}{B}{B} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any
// time for its morph cost.)" Its rulings URI (https://api.scryfall.com/cards/52e7c608-d224-472b-8736-273874211f24/rulings)
// returned two WotC rulings on 2026-12-25; they confirm it cannot sacrifice itself, may be sacrificed to
// another Liege, and requires another creature's sacrifice when one is available. Read official WotC
// Comprehensive Rules TXT effective 2026-11-06
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt): 503.1/1a, 603.2b/3a,
// 608.2c/d, 609.3, 701.21a, 120.1/2b/3a, 702.9a-b/19a-b, 702.37a/c/e (Morph's {3} face-down cast and
// {B}{B}{B}{B} face-up special action), and 708.2/2a/4 (face-down characteristics and casting).
func TestLiegeOfThePitMorphAndUpkeepSacrificeOrDamage(t *testing.T) {
	t.Run("LiegeOfThePit", func(t *testing.T) {
		g, engine, liege := castLiegeOfThePitFaceDownAndTurnUp(t)
		if !hasKeyword(g, liege, game.Flying) || !hasKeyword(g, liege, game.Trample) {
			t.Fatal("Liege of the Pit does not have flying and trample after turning face up")
		}

		first := addEdictCreature(g, game.Player1, "First other creature")
		second := addEdictCreature(g, game.Player1, "Second other creature")
		startingLife := g.Players[game.Player1].Life

		agents := simPassPolicies()
		agents[game.Player1] = &choiceOnlyAgent{choices: [][]int{{0}}}
		resolveUpkeepSacrificeTrigger(t, g, engine, game.Player1, agents)
		if !containsEdictPermanent(g, liege) {
			t.Fatal("Liege of the Pit sacrificed itself despite two eligible other creatures")
		}
		if containsEdictPermanent(g, first) || !containsEdictPermanent(g, second) {
			t.Fatal("Liege of the Pit did not sacrifice the creature chosen from the eligible others")
		}
		if g.Players[game.Player1].Life != startingLife {
			t.Fatal("Liege of the Pit dealt damage despite available creatures to sacrifice")
		}
	})
}

func castLiegeOfThePitFaceDownAndTurnUp(t *testing.T) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)

	def := authored.LiegeOfThePit.New()
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	if !engine.applyAction(g, game.Player1, actionBuild.castFaceDown(cardID, game.FaceFront, game.FaceDownMorph)) {
		t.Fatal("Liege of the Pit could not be cast face down for {3}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after face-down cast = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var liege *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			liege = permanent
			break
		}
	}
	if liege == nil || !liege.FaceDown || effectivePower(g, liege) != 2 {
		t.Fatalf("face-down Liege of the Pit = %+v, want a 2/2 morph permanent", liege)
	}
	if toughness, ok := effectiveToughness(g, liege); !ok || toughness != 2 {
		t.Fatalf("face-down Liege toughness = %d (available %t), want 2", toughness, ok)
	}

	g.Players[game.Player1].ManaPool.Add(mana.B, 4)
	g.Turn.PriorityPlayer = game.Player1
	if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(liege.ObjectID)) {
		t.Fatal("Liege of the Pit could not be turned face up for {B}{B}{B}{B}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after turning Liege of the Pit face up = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	if liege.FaceDown || permanentEffectiveName(g, liege) != "Liege of the Pit" || effectivePower(g, liege) != 7 {
		t.Fatalf("face-up Liege characteristics = down:%t name:%q power:%d", liege.FaceDown, permanentEffectiveName(g, liege), effectivePower(g, liege))
	}
	if toughness, ok := effectiveToughness(g, liege); !ok || toughness != 7 {
		t.Fatalf("face-up Liege toughness = %d (available %t), want 7", toughness, ok)
	}
	return g, engine, liege
}

func castPitCard(t *testing.T, g *game.Game, engine *Engine, def *game.CardDef, generic int, colors ...mana.Color) *game.Permanent {
	t.Helper()
	cardID := addCardToHand(g, game.Player1, def)
	if generic > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	}
	for _, color := range colors {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting %s failed", def.Name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("casting %s left %d mana, want exact payment", def.Name, got)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	t.Fatalf("%s did not enter the battlefield", def.Name)
	return nil
}

func TestPitHandoffDamageOnlyWithoutAnotherCreature(t *testing.T) {
	t.Run("LordOfThePit", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		lord := castPitCard(t, g, engine, authored.LordOfThePit.New(), 4, mana.B, mana.B, mana.B)
		assertPitUpkeepDamage(t, g, engine, lord)
	})

	t.Run("LiegeOfThePit", func(t *testing.T) {
		g, engine, liege := castLiegeOfThePitFaceDownAndTurnUp(t)
		assertPitUpkeepDamage(t, g, engine, liege)
	})
}

func assertPitUpkeepDamage(t *testing.T, g *game.Game, engine *Engine, source *game.Permanent) {
	t.Helper()
	startingLife := g.Players[game.Player1].Life
	resolveUpkeepSacrificeTrigger(t, g, engine, game.Player1, simPassPolicies())
	if !containsEdictPermanent(g, source) {
		t.Fatal("source creature left the battlefield instead of dealing damage")
	}
	if got := g.Players[game.Player1].Life; got != startingLife-7 {
		t.Fatalf("life after the upkeep trigger = %d, want %d after 7 damage", got, startingLife-7)
	}

	damageEvents := 0
	for _, event := range g.Events {
		if event.Kind == game.EventDamageDealt &&
			event.SourceID == source.CardInstanceID &&
			event.SourceObjectID == source.ObjectID &&
			event.Player == game.Player1 &&
			event.DamageRecipient == game.DamageRecipientPlayer &&
			event.Amount == 7 {
			damageEvents++
		}
	}
	if damageEvents != 1 {
		t.Fatalf("got %d seven-damage events from the source, want one", damageEvents)
	}
}
