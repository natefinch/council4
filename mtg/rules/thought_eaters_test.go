package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestThoughtCardsEachReduceItsControllersMaximumHandSize(t *testing.T) {
	t.Run("ThoughtEater", func(t *testing.T) {
		// Source review: Thought Eater, printing 4e05f63c-f93d-44b9-98e9-c5e3e3aad6b9,
		// Oracle 88e18dc9-8b11-4369-9860-a687925cdcb4. The pinned corpus and live
		// Scryfall card response read 2026-12-24 agree: {1}{U}, Creature — Beast, 2/2,
		// “Flying\nYour maximum hand size is reduced by three.” Its rulings URI,
		// https://api.scryfall.com/cards/4e05f63c-f93d-44b9-98e9-c5e3e3aad6b9/rulings,
		// returned one WotC ruling dated 2009-10-01: “If multiple effects modify your
		// hand size, apply them in timestamp order. For example, if you are affected by
		// Cursed Rack (an artifact that sets a player's maximum hand size to four) and
		// then put Thought Eater onto the battlefield, your maximum hand size would be
		// one. However, if those permanents entered in the opposite order, your maximum
		// hand size would be four.” Read the official Wizards Comprehensive Rules,
		// effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
		// 302.1–.2 and 601.2 (cast/pay and creature resolution), 702.9b (flying),
		// 604.1–.2 and 611.3a–b (live static effects), 402.2 and 514.1 (cleanup hand
		// size), and 613.7a and 613.11 (timestamp ordering of game-rule effects).
		runThoughtBeastHandSizeScenario(t, authored.ThoughtEater, 1, 1, 4)
	})

	t.Run("ThoughtNibbler", func(t *testing.T) {
		// Source review: Thought Nibbler, printing 7284a7fd-cda8-43ac-b119-ad47b33c2ec4,
		// Oracle 9a640695-fc17-4ccc-ac88-ce48b6c6ad53. The pinned corpus and live
		// Scryfall card response read 2026-12-24 agree: {U}, Creature — Beast, 1/1,
		// “Flying\nYour maximum hand size is reduced by two.” Its rulings URI,
		// https://api.scryfall.com/cards/7284a7fd-cda8-43ac-b119-ad47b33c2ec4/rulings,
		// returned one WotC ruling dated 2009-10-01: “If multiple effects modify your
		// hand size, apply them in timestamp order. For example, if you are affected by
		// Cursed Rack (an artifact that sets a player's maximum hand size to four) and
		// then put Thought Nibbler onto the battlefield, your maximum hand size would be
		// two. However, if those permanents entered in the opposite order, your maximum
		// hand size would be four.” Read the official Wizards Comprehensive Rules,
		// effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
		// 302.1–.2 and 601.2 (cast/pay and creature resolution), 702.9b (flying),
		// 604.1–.2 and 611.3a–b (live static effects), 402.2 and 514.1 (cleanup hand
		// size), and 613.7a and 613.11 (timestamp ordering of game-rule effects).
		runThoughtBeastHandSizeScenario(t, authored.ThoughtNibbler, 0, 1, 5)
	})

	t.Run("ThoughtDevourer", func(t *testing.T) {
		// Source review: Thought Devourer, printing ba7a96ee-e2d1-4d76-a09e-d6868ddd9282,
		// Oracle e5106a2d-caca-4519-a1a1-eabaec4005df. The pinned corpus and live
		// Scryfall card response read 2026-12-24 agree: {2}{U}{U}, Creature — Beast, 4/4,
		// “Flying\nYour maximum hand size is reduced by four.” Its rulings URI,
		// https://api.scryfall.com/cards/ba7a96ee-e2d1-4d76-a09e-d6868ddd9282/rulings,
		// returned one WotC ruling dated 2009-10-01: “If multiple effects modify your
		// hand size, apply them in timestamp order. For example, if you are affected by
		// Cursed Rack (an artifact that sets a player's maximum hand size to four) and
		// then put Thought Devourer onto the battlefield, your maximum hand size would
		// be zero. However, if those permanents entered in the opposite order, your
		// maximum hand size would be four.” Read the official Wizards Comprehensive
		// Rules, effective 2026-11-06,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
		// 302.1–.2 and 601.2 (cast/pay and creature resolution), 702.9b (flying),
		// 604.1–.2 and 611.3a–b (live static effects), 402.2 and 514.1 (cleanup hand
		// size), and 613.7a and 613.11 (timestamp ordering of game-rule effects).
		runThoughtBeastHandSizeScenario(t, authored.ThoughtDevourer, 2, 2, 3)
	})
}

func runThoughtBeastHandSizeScenario(t *testing.T, entry cardset.Entry, generic, blue, wantHand int) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	fillHands(g, 9, game.Player2, game.Player3, game.Player4)
	cardID := addCardToHand(g, game.Player1, entry.New())

	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	g.Players[game.Player1].ManaPool.Add(mana.U, blue)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", entry.Name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("casting %s did not spend its exact mana pool", entry.Name)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not resolve onto the battlefield", entry.Name)
	}
	if !hasKeyword(g, permanent, game.Flying) {
		t.Fatalf("%s did not have flying after resolving", entry.Name)
	}

	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, nil)
	assertCleanupHandSize(t, g, 9, wantHand)
}
