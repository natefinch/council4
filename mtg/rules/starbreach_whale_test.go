package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 076865e9-ee10-4a87-9180-4274202d37c1, printing revision
// 8a1a0476-7145-4493-97e5-4fc05c85e476, Starbreach Whale, Edge of Eternities
// #77. https://api.scryfall.com/cards/8a1a0476-7145-4493-97e5-4fc05c85e476
// was retrieved 2026-12-25 and confirms {4}{U}, Creature — Whale, 3/5, and
// the exact Oracle text:
// "Flying
// When this creature enters, surveil 2. (Look at the top two cards of your
// library, then put any number of them into your graveyard and the rest on top
// of your library in any order.)
// Warp {1}{U} (You may cast this card from your hand for its warp cost. Exile
// this creature at the beginning of the next end step, then you may cast it
// from exile on a later turn.)"
// https://api.scryfall.com/cards/8a1a0476-7145-4493-97e5-4fc05c85e476/rulings
// was retrieved 2026-12-25 and returned an empty data list.
// The official Wizards Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// were read at 302.4, 401.2/401.4, 513.1, 601.2b/f-h, 603.2c/603.3/603.6a,
// 603.7a-d, 608.3g, 701.25a/d, 702.9a-b, and 702.185a. These require a 3/5
// creature with flying; an enters trigger that resolves after entry; surveil
// to move any subset of the looked-at cards to the graveyard and order the
// remainder on top; and Warp as a hand-only alternative cost that exiles the
// resulting permanent at the next end step and lets its owner cast it from
// exile after that turn while it remains there.
const starbreachWhaleTestOracleID = "076865e9-ee10-4a87-9180-4274202d37c1"

func TestStarbreachWhaleScenario(t *testing.T) {
	t.Run("Starbreach Whale", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		whaleDef, err := registry.LookupOracleID(starbreachWhaleTestOracleID)
		if err != nil {
			t.Fatalf("exact Starbreach Whale registry lookup failed: %v", err)
		}
		if whaleDef.Name != "Starbreach Whale" || !whaleDef.CardFace.HasKeyword(game.Flying) {
			t.Fatalf("registered Whale = %q, flying = %t", whaleDef.Name, whaleDef.CardFace.HasKeyword(game.Flying))
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())

		// A normal cast pays {4}{U}; surveil chooses one card for the graveyard.
		normalGame := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		normalWhale := addCardToHand(normalGame, game.Player1, whaleDef)
		normalFirst := addCardToLibrary(normalGame, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Normal surveil first"}})
		normalSecond := addCardToLibrary(normalGame, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Normal surveil second"}})
		setMainPhasePriority(normalGame, game.Player1)
		normalGame.Players[game.Player1].ManaPool.Add(mana.C, 4)
		normalGame.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyActionWithChoices(normalGame, game.Player1, action.CastSpell(normalWhale, nil, 0, nil), warpAgents("Normal cost"), &TurnLog{}) {
			t.Fatal("Starbreach Whale could not be cast for {4}{U}")
		}
		normalSpell, ok := normalGame.Stack.Peek()
		if !ok || normalSpell.SourceID != normalWhale || normalSpell.ManaSpentToCast != 5 || normalGame.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("normal Whale spell = %+v; mana remaining %d", normalSpell, normalGame.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(normalGame, &TurnLog{})
		normalPermanent := permanentForCard(normalGame, normalWhale)
		if normalPermanent == nil || !engine.putTriggeredAbilitiesOnStack(normalGame) {
			t.Fatal("normal Starbreach Whale entry did not put its surveil ability on the stack")
		}
		var normalLooked [2]id.ID
		normalChoice := &controlScript{choice: func(_ PlayerObservation, request game.ChoiceRequest) []int {
			if request.Kind != game.ChoiceSurveil || len(request.Options) != len(normalLooked) {
				t.Fatalf("normal Whale surveil request = %+v", request)
			}
			for i, option := range request.Options {
				if !option.Card.Exists {
					t.Fatalf("normal Whale surveil option %d has no card identity: %+v", i, option)
				}
				normalLooked[i] = option.Card.Val.CardID
			}
			return []int{request.Options[0].Index}
		}}
		engine.resolveTopOfStackWithChoices(normalGame, [game.NumPlayers]PlayerAgent{game.Player1: normalChoice}, &TurnLog{})
		normalLibrary := normalGame.Players[game.Player1].Library.All()
		normalGraveyard := normalGame.Players[game.Player1].Graveyard.All()
		if len(normalChoice.choices) != 1 || len(normalLibrary) != 1 || len(normalGraveyard) != 1 ||
			normalGraveyard[0] != normalLooked[0] || normalLibrary[0] != normalLooked[1] ||
			!slices.Contains(normalLooked[:], normalFirst) || !slices.Contains(normalLooked[:], normalSecond) {
			t.Fatalf("normal surveil choices=%d looked=%v library=%v graveyard=%v",
				len(normalChoice.choices), normalLooked, normalLibrary, normalGraveyard)
		}

		// Warp pays {1}{U}, keeps both surveilled cards in a chosen order, then
		// permits the owner to cast the exiled Whale on a later turn.
		warpGame := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		warpWhale := addCardToHand(warpGame, game.Player1, whaleDef)
		warpSecond := addCardToLibrary(warpGame, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Warp surveil second"}})
		warpFirst := addCardToLibrary(warpGame, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Warp surveil first"}})
		setMainPhasePriority(warpGame, game.Player1)
		warpGame.Players[game.Player1].ManaPool.Add(mana.C, 1)
		warpGame.Players[game.Player1].ManaPool.Add(mana.U, 1)
		warpAgent := warpAgents("Warp")
		if !engine.applyActionWithChoices(warpGame, game.Player1, action.CastSpell(warpWhale, nil, 0, nil), warpAgent, &TurnLog{}) {
			t.Fatal("Starbreach Whale could not be cast for Warp {1}{U}")
		}
		warpSpell, ok := warpGame.Stack.Peek()
		if !ok || warpSpell.SourceID != warpWhale || !warpSpell.Warped || warpSpell.ManaSpentToCast != 2 ||
			warpGame.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Warped Whale spell = %+v; mana remaining %d", warpSpell, warpGame.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(warpGame, &TurnLog{})
		warpPermanent := permanentForCard(warpGame, warpWhale)
		if warpPermanent == nil || !engine.putTriggeredAbilitiesOnStack(warpGame) {
			t.Fatal("Warped Whale entry did not put its surveil ability on the stack")
		}
		warpChoice := &choiceOnlyAgent{choices: [][]int{nil, {1, 0}}}
		engine.resolveTopOfStackWithChoices(warpGame, [game.NumPlayers]PlayerAgent{game.Player1: warpChoice}, &TurnLog{})
		if warpChoice.next != 2 || !slices.Equal(warpGame.Players[game.Player1].Library.All(), []id.ID{warpSecond, warpFirst}) {
			t.Fatalf("Warp surveil choices=%d library=%v; want both cards retained in chosen order",
				warpChoice.next, warpGame.Players[game.Player1].Library.All())
		}

		blitzEndStep(engine, warpGame)
		warpTrigger, ok := warpGame.Stack.Peek()
		if !ok || warpTrigger.Kind != game.StackTriggeredAbility {
			t.Fatalf("Warp did not schedule its next-end-step exile trigger: ok=%t trigger=%+v", ok, warpTrigger)
		}
		engine.resolveTopOfStack(warpGame, &TurnLog{})
		if permanentForCard(warpGame, warpWhale) != nil || !warpGame.Players[game.Player1].Exile.Contains(warpWhale) {
			t.Fatal("Warp did not exile Starbreach Whale at the next end step")
		}

		warpGame.Turn.TurnNumber++
		setSorceryTiming(warpGame, game.Player1)
		afterSecond := addCardToLibrary(warpGame, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Later-turn surveil second"}})
		afterFirst := addCardToLibrary(warpGame, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Later-turn surveil first"}})
		warpGame.Players[game.Player1].ManaPool.Add(mana.C, 4)
		warpGame.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyActionWithChoices(warpGame, game.Player1, action.CastSpellFromZone(warpWhale, zone.Exile, nil, 0, nil), warpAgents("Normal cost"), &TurnLog{}) {
			t.Fatal("Starbreach Whale's owner could not cast it from exile on a later turn")
		}
		recast, ok := warpGame.Stack.Peek()
		if !ok || recast.SourceID != warpWhale || recast.Warped || recast.ManaSpentToCast != 5 ||
			warpGame.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("later-turn Whale cast = %+v; mana remaining %d", recast, warpGame.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(warpGame, &TurnLog{})
		if permanentForCard(warpGame, warpWhale) == nil || !engine.putTriggeredAbilitiesOnStack(warpGame) {
			t.Fatal("later-turn Whale cast did not enter and trigger surveil")
		}
		recastChoice := &choiceOnlyAgent{choices: [][]int{nil, {1, 0}}}
		engine.resolveTopOfStackWithChoices(warpGame, [game.NumPlayers]PlayerAgent{game.Player1: recastChoice}, &TurnLog{})
		if recastChoice.next != 2 ||
			!slices.Equal(warpGame.Players[game.Player1].Library.All(), []id.ID{afterSecond, afterFirst, warpSecond, warpFirst}) {
			t.Fatalf("later-turn surveil choices=%d library=%v", recastChoice.next, warpGame.Players[game.Player1].Library.All())
		}
		blitzEndStep(engine, warpGame)
		if _, ok := warpGame.Stack.Peek(); ok || permanentForCard(warpGame, warpWhale) == nil {
			t.Fatal("a normal later-turn cast incorrectly retained Warp's exile trigger")
		}
	})
}
