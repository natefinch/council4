package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Loxodon Smiter Oracle ID 18ac2282-83af-4acc-b20b-6a95771da688, printing
// 69247168-2bfb-4cce-a2a6-61459a0fbce4, Oracle text: “This spell can't be
// countered. If a spell or ability an opponent controls causes you to discard
// this card, put it onto the battlefield instead of putting it into your
// graveyard.” Scryfall rulings URI
// https://api.scryfall.com/cards/69247168-2bfb-4cce-a2a6-61459a0fbce4/rulings
// returned one WotC ruling (2012-10-01): a Smiter put onto the battlefield by
// its replacement was still discarded, so discard-triggered abilities trigger.
// Official CR effective 2026-09-25 (the pinned rules edition), retrieved from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx on
// 2026-12-20. Read 113.6g/m, 601.2f/h, 614.1a/5/6, 616.1, 701.6a and 701.9a:
// the spell's counter protection functions on the stack; its hand replacement
// applies only to a qualifying opponent-caused discard and moves the card
// directly to the battlefield; the player affected by competing replacements
// chooses which applies.
// Source review: Wilt-Leaf Liege Oracle ID
// 2441696b-a9ba-4813-ba2e-e71f85281d05, printing
// 4d383bbf-6bb1-4c2c-899b-65d8df9d0889, Oracle text: “({G/W} can be paid with
// either {G} or {W}.) Other green creatures you control get +1/+1. Other white
// creatures you control get +1/+1. If a spell or ability an opponent controls
// causes you to discard this card, put it onto the battlefield instead of
// putting it into your graveyard.” Scryfall rulings URI
// https://api.scryfall.com/cards/4d383bbf-6bb1-4c2c-899b-65d8df9d0889/rulings
// returned three WotC rulings (2024-11-08): its two anthems are separate and
// cumulative (+2/+2 for another green-white creature); when its replacement
// competes with another, the affected player chooses; it was still discarded.
// The same official CR edition was retrieved/read above; sections 107.4e,
// 113.6m, 601.2f/h, 613.4c/5, 614.1a/5/6, 616.1 and 701.9a require hybrid
// symbols to be paid with either component color, continuous +1/+1 effects to
// apply in layer 7c to other matching creatures, and the hand replacement to
// redirect only an opponent-caused discard.
// Source review: Obstinate Baloth Oracle ID
// ee2ab1ab-be1e-4e56-99f2-7784f7350b41, printing
// e1b7809f-f3a3-439e-8bae-c083842de1bf, Oracle text: “When this creature
// enters, you gain 4 life. If a spell or ability an opponent controls causes
// you to discard this card, put it onto the battlefield instead of putting it
// into your graveyard.” Scryfall rulings URI
// https://api.scryfall.com/cards/e1b7809f-f3a3-439e-8bae-c083842de1bf/rulings
// returned four WotC rulings: two dated 2022-10-14 and two dated 2017-11-17;
// they confirm that competing replacement effects are chosen by the affected
// player and that Baloth was still discarded, so discard triggers still fire.
// The same official CR edition was retrieved/read above; sections 113.6m,
// 601.2f/h, 603.2, 614.1a/5/6, 616.1 and 701.9a require Baloth's ETB ability
// to trigger whenever it enters (including via its hand replacement), and the
// discard replacement to apply from hand to an opponent-caused discard.

func TestDiscardToBattlefieldCards(t *testing.T) {
	t.Run("Loxodon Smiter", testLoxodonSmiterPaidCastCannotBeCounteredAndOpponentDiscard)
	t.Run("Wilt-Leaf Liege", testWiltLeafLiegeHybridCastAnthemAndOpponentDiscard)
	t.Run("Obstinate Baloth", testObstinateBalothPaidCastAndOpponentDiscardLifeTrigger)
}

func testLoxodonSmiterPaidCastCannotBeCounteredAndOpponentDiscard(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("18ac2282-83af-4acc-b20b-6a95771da688")
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	castCard := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(castCard, nil, 0, nil)) {
		t.Fatal("could not cast Loxodon Smiter for {1}{G}{W}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Smiter = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.SourceID != castCard {
		t.Fatal("cast Smiter missing from stack")
	}
	addEffectSpellToStack(g, game.Player2, game.CounterObject{
		Object: game.TargetStackObjectReference(0),
	}, []game.Target{game.StackObjectTarget(spell.ID)})
	engine.resolveTopOfStack(g, &TurnLog{})
	if _, remains := stackObjectByID(g, spell.ID); !remains {
		t.Fatal("opponent's counter spell countered Loxodon Smiter")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, castCard) == nil {
		t.Fatal("cast Smiter did not resolve onto the battlefield")
	}

	discardedCard := addCardToHand(g, game.Player1, def)
	addEffectSpellToStack(g, game.Player2, game.Discard{
		Amount: game.Fixed(1),
		Player: game.TargetPlayerReference(0),
	}, []game.Target{game.PlayerTarget(game.Player1)})
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, discardedCard) == nil || g.Players[game.Player1].Hand.Contains(discardedCard) || g.Players[game.Player1].Graveyard.Contains(discardedCard) {
		t.Fatal("opponent-caused discard did not put the second Smiter directly onto the battlefield")
	}
}

func testWiltLeafLiegeHybridCastAnthemAndOpponentDiscard(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("2441696b-a9ba-4813-ba2e-e71f85281d05")
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	green := addCombatPermanent(g, game.Player1, vanillaColoredCreature("Green creature", []color.Color{color.Green}, 2, 2))
	white := addCombatPermanent(g, game.Player1, vanillaColoredCreature("White creature", []color.Color{color.White}, 2, 2))
	greenWhite := addCombatPermanent(g, game.Player1, vanillaColoredCreature("Green-white creature", []color.Color{color.Green, color.White}, 2, 2))
	opponentGreen := addCombatPermanent(g, game.Player2, vanillaColoredCreature("Opponent green creature", []color.Color{color.Green}, 2, 2))

	castCard := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(castCard, nil, 0, nil)) {
		t.Fatal("could not cast Wilt-Leaf Liege for {1}{G/W}{G/W}{G/W} using {1}{G}{G}{W}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Wilt-Leaf Liege = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	firstLiege := permanentByCardID(g, castCard)
	if firstLiege == nil {
		t.Fatal("cast Wilt-Leaf Liege did not resolve onto the battlefield")
	}
	assertDiscardLiegeStats(t, g, firstLiege, 4)
	assertDiscardLiegeStats(t, g, green, 3)
	assertDiscardLiegeStats(t, g, white, 3)
	assertDiscardLiegeStats(t, g, greenWhite, 4)
	assertDiscardLiegeStats(t, g, opponentGreen, 2)

	discardedCard := addCardToHand(g, game.Player1, def)
	addEffectSpellToStack(g, game.Player2, game.Discard{
		Amount: game.Fixed(1),
		Player: game.TargetPlayerReference(0),
	}, []game.Target{game.PlayerTarget(game.Player1)})
	engine.resolveTopOfStack(g, &TurnLog{})
	secondLiege := permanentByCardID(g, discardedCard)
	if secondLiege == nil || g.Players[game.Player1].Hand.Contains(discardedCard) || g.Players[game.Player1].Graveyard.Contains(discardedCard) {
		t.Fatal("opponent-caused discard did not put the second Liege directly onto the battlefield")
	}
	assertDiscardLiegeStats(t, g, firstLiege, 6)
	assertDiscardLiegeStats(t, g, secondLiege, 6)
	assertDiscardLiegeStats(t, g, green, 4)
	assertDiscardLiegeStats(t, g, white, 4)
	assertDiscardLiegeStats(t, g, greenWhite, 6)
	assertDiscardLiegeStats(t, g, opponentGreen, 2)
}

func testObstinateBalothPaidCastAndOpponentDiscardLifeTrigger(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("ee2ab1ab-be1e-4e56-99f2-7784f7350b41")
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Players[game.Player1].Life = 20

	castCard := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(castCard, nil, 0, nil)) {
		t.Fatal("could not cast Obstinate Baloth for {2}{G}{G}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Baloth = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, castCard) == nil {
		t.Fatal("cast Baloth did not resolve onto the battlefield")
	}
	resolveOneBalothEntryTrigger(t, engine, g)
	if got := g.Players[game.Player1].Life; got != 24 {
		t.Fatalf("life after cast Baloth entered = %d, want 24", got)
	}

	discardedCard := addCardToHand(g, game.Player1, def)
	addEffectSpellToStack(g, game.Player2, game.Discard{
		Amount: game.Fixed(1),
		Player: game.TargetPlayerReference(0),
	}, []game.Target{game.PlayerTarget(game.Player1)})
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, discardedCard) == nil || g.Players[game.Player1].Hand.Contains(discardedCard) || g.Players[game.Player1].Graveyard.Contains(discardedCard) {
		t.Fatal("opponent-caused discard did not put the second Baloth directly onto the battlefield")
	}
	resolveOneBalothEntryTrigger(t, engine, g)
	if got := g.Players[game.Player1].Life; got != 28 {
		t.Fatalf("life after discarded Baloth entered = %d, want 28", got)
	}
}

func resolveOneBalothEntryTrigger(t *testing.T, engine *Engine, g *game.Game) {
	t.Helper()
	agents := simPassPolicies()
	log := &TurnLog{}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
		t.Fatalf("Baloth entry trigger stack size = %d, want exactly one", g.Stack.Size())
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
}

func vanillaColoredCreature(name string, colors []color.Color, power, toughness int) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Colors:    colors,
		Power:     opt.Val(game.PT{Value: power}),
		Toughness: opt.Val(game.PT{Value: toughness}),
	}}
}

func assertDiscardLiegeStats(t *testing.T, g *game.Game, permanent *game.Permanent, want int) {
	t.Helper()
	if power := effectivePower(g, permanent); power != want {
		t.Fatalf("%s power = %d, want %d", g.CardInstances[permanent.CardInstanceID].Def.Name, power, want)
	}
	if toughness, ok := effectiveToughness(g, permanent); !ok || toughness != want {
		t.Fatalf("%s toughness = %d (defined=%v), want %d", g.CardInstances[permanent.CardInstanceID].Def.Name, toughness, ok, want)
	}
}
