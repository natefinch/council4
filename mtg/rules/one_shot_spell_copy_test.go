package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// Pigment Wrangler // Striking Palette (Oracle c008d60a-ee06-4411-b8e7-c2df13616105,
// printing c2faf4cf-c4b6-4721-ac06-0e045dd9704a) is a 4R 4/4 Orc Sorcerer
// with Oracle text "Flying\nThis creature enters prepared. (While it's
// prepared, you may cast a copy of its spell. Doing so unprepares it.)"; its R
// sorcery face reads "When you next cast an instant or sorcery spell this turn,
// copy that spell. You may choose new targets for the copy." Galvanic Iteration (Oracle
// c51ed6e3-813b-49c4-b1de-7f92a77f8f6e, printing
// 4e148c83-09d1-4055-b1a6-5c624c67810d) has Oracle text "When you next cast an
// instant or sorcery spell this turn, copy that spell. You may choose new
// targets for the copy.\nFlashback {1}{U}{R} (You may cast this card from your
// graveyard for its flashback cost. Then exile it.)" and costs {U}{R}. Teach by
// Example (Oracle
// d85ba214-fa05-44ca-a7f9-ab2c5dc07962, printing
// 516baae5-f7bf-4a90-a80d-192ff19dbae5) has Oracle text "({U/R} can be paid
// with either {U} or {R}.)\nWhen you next cast an instant or sorcery spell this
// turn, copy that spell. You may choose new targets for the copy." and costs
// {U/R}{U/R}. Live Scryfall rulings were retrieved from
// https://api.scryfall.com/cards/c2faf4cf-c4b6-4721-ac06-0e045dd9704a/rulings
// (24 entries),
// https://api.scryfall.com/cards/4e148c83-09d1-4055-b1a6-5c624c67810d/rulings
// (14 entries), and
// https://api.scryfall.com/cards/516baae5-f7bf-4a90-a80d-192ff19dbae5/rulings
// (7 entries). Relevant rulings state that the next spell is copied even if it
// has no targets, the copy is not cast, modes and cast choices are retained,
// and new targets must be legal. Pigment Wrangler rulings also confirm that
// preparing creates a castable copy in exile which becomes unprepared when cast.
// Full responses are retained under .cardwork/sources/.
//
// Official Comprehensive Rules effective 2026-11-06, verified official
// document https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.docx:
// read 601.2a-i, 603.2-4 and 603.7a-b, 608.2b, 702.34a, 707.10/.10c,
// 115.7a-f, and 723.1-5. These require costs and cast events to finish before
// a spell counts as cast; a resolving spell creates a delayed trigger that
// waits for the next matching cast and fires once within the turn; copying
// puts a non-cast spell copy on the stack with the original choices; new targets
// may be chosen legally; flashback exiles its card when it leaves the stack;
// and a prepared permanent supplies a copy of its prepare spell in exile until
// it is cast or the permanent is no longer prepared.

const (
	pigmentWranglerStrikingPaletteTestOracleID = "c008d60a-ee06-4411-b8e7-c2df13616105"
	galvanicIterationTestOracleID              = "c51ed6e3-813b-49c4-b1de-7f92a77f8f6e"
	teachByExampleTestOracleID                 = "d85ba214-fa05-44ca-a7f9-ab2c5dc07962"
)

func TestNextSpellCopyScenarios(t *testing.T) {
	t.Run("PigmentWranglerStrikingPalette", func(t *testing.T) {
		def := authoredParagraphCard(t, pigmentWranglerStrikingPaletteTestOracleID, "Pigment Wrangler")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Pigment Wrangler did not cast for {4}{R}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Pigment Wrangler did not pay {4}{R}")
		}
		if engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Pigment Wrangler unexpectedly created a cast trigger")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		permanent := permanentForCard(g, cardID)
		if permanent == nil || !permanent.Prepared || !hasKeyword(g, permanent, game.Flying) {
			t.Fatalf("Pigment Wrangler = %+v; want a flying prepared permanent", permanent)
		}

		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		preparedCast := action.CastSpellFaceFromZone(
			cardID, zone.Battlefield, game.FaceAlternate, nil, 0, nil,
		)
		if !engine.applyAction(g, game.Player1, preparedCast) {
			t.Fatal("Striking Palette's prepared copy did not cast for {R}")
		}
		if engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Striking Palette unexpectedly created a cast trigger")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 || permanent.Prepared {
			t.Fatal("casting Striking Palette failed to pay {R} or unprepare Pigment Wrangler")
		}
		stacked, ok := g.Stack.Peek()
		if !ok || !stacked.Copy || stacked.SourceZone != zone.Exile || stacked.SourceCardID != cardID {
			t.Fatalf("Striking Palette stack object = %+v; want its prepared copy cast from exile", stacked)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if len(g.DelayedTriggers) != 1 {
			t.Fatalf("Striking Palette scheduled %d delayed triggers, want one", len(g.DelayedTriggers))
		}

		resolveNextSpellCopyProbe(t, g, engine, game.Player2)
		if g.Players[game.Player2].Life != 38 || g.Players[game.Player3].Life != 38 {
			t.Fatalf("Striking Palette copy life: player2=%d player3=%d, want 38/38 after retarget",
				g.Players[game.Player2].Life, g.Players[game.Player3].Life)
		}
	})

	t.Run("GalvanicIteration", func(t *testing.T) {
		def := authoredParagraphCard(t, galvanicIterationTestOracleID, "Galvanic Iteration")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		cardID := addCardToHand(g, game.Player1, def)
		if !moveCardBetweenZones(g, game.Player1, cardID, zone.Hand, zone.Graveyard) {
			t.Fatal("could not put Galvanic Iteration into the graveyard")
		}
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(cardID, zone.Graveyard, nil, 0, nil)) {
			t.Fatal("Galvanic Iteration did not flash back for {1}{U}{R}")
		}
		if engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Galvanic Iteration unexpectedly created a cast trigger")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Galvanic Iteration did not pay its flashback cost")
		}
		stacked, ok := g.Stack.Peek()
		if !ok || !stacked.Flashback || stacked.SourceZone != zone.Graveyard {
			t.Fatalf("Galvanic Iteration stack object = %+v; want a flashback cast", stacked)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Exile.Contains(cardID) || g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("Galvanic Iteration was not exiled after its flashback resolution")
		}
		if len(g.DelayedTriggers) != 1 {
			t.Fatalf("Galvanic Iteration scheduled %d delayed triggers, want one", len(g.DelayedTriggers))
		}

		resolveNextSpellCopyProbe(t, g, engine, 0)
		if g.Players[game.Player3].Life != 36 {
			t.Fatalf("Galvanic Iteration copied spell life total = %d, want 36", g.Players[game.Player3].Life)
		}
	})

	t.Run("TeachByExample", func(t *testing.T) {
		def := authoredParagraphCard(t, teachByExampleTestOracleID, "Teach by Example")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Teach by Example did not cast by paying {U/R}{U/R}")
		}
		if engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Teach by Example unexpectedly created a cast trigger")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Teach by Example did not pay both hybrid symbols")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if len(g.DelayedTriggers) != 1 {
			t.Fatalf("Teach by Example scheduled %d delayed triggers, want one", len(g.DelayedTriggers))
		}

		creatureID := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Nonmatching creature", ManaCost: zeroManaCost(), Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
		}})
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(creatureID, nil, 0, nil)) {
			t.Fatal("nonmatching creature spell did not cast")
		}
		if engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Teach by Example triggered from casting a creature")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if engine.putTriggeredAbilitiesOnStack(g) || len(g.DelayedTriggers) != 1 {
			t.Fatal("Teach by Example was consumed by a creature entering the battlefield")
		}

		resolveNextSpellCopyProbe(t, g, engine, 0)
		if g.Players[game.Player3].Life != 36 {
			t.Fatalf("Teach by Example copied spell life total = %d, want 36", g.Players[game.Player3].Life)
		}
	})
}

func resolveNextSpellCopyProbe(t *testing.T, g *game.Game, engine *Engine, newTarget game.PlayerID) {
	t.Helper()
	spellText := "Target player loses 2 life."
	spell := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Next spell copy probe", ManaCost: zeroManaCost(), Types: []types.Card{types.Instant}, OracleText: spellText,
		SpellAbility: opt.Val(game.Mode{
			Text: spellText,
			Targets: []game.TargetSpec{{
				MinTargets: 1, MaxTargets: 1, Constraint: "target player", Allow: game.TargetAllowPlayer,
			}},
			Sequence: []game.Instruction{{Primitive: game.LoseLife{
				Player: game.TargetPlayerReference(0), Amount: game.Fixed(2),
			}}},
		}.Ability()),
	}})
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		spell, []game.Target{game.PlayerTarget(game.Player3)}, 0, nil,
	)) {
		t.Fatal("targeted instant did not cast")
	}

	agents := [game.NumPlayers]PlayerAgent{}
	agents[game.Player1] = &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
		if newTarget != 0 && req.Prompt == "Choose new targets" {
			for _, option := range req.Options {
				if len(option.Targets) == 1 && option.Targets[0] == game.PlayerTarget(newTarget) {
					return []int{option.Index}
				}
			}
			t.Fatalf("new target player%d was not offered", newTarget)
		}
		return req.DefaultSelection
	}}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
		t.Fatal("the next instant did not trigger its delayed copy")
	}
	if len(g.DelayedTriggers) != 0 {
		t.Fatal("the one-shot delayed trigger remained after firing")
	}
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	copy, ok := g.Stack.Peek()
	wantTarget := newTarget
	if wantTarget == 0 {
		wantTarget = game.Player3
	}
	if !ok || !copy.Copy || copy.Kind != game.StackSpell || len(copy.Targets) != 1 ||
		copy.Targets[0] != game.PlayerTarget(wantTarget) {
		t.Fatalf("copied spell = %+v; want a copy targeting player%d", copy, wantTarget)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	engine.resolveTopOfStack(g, &TurnLog{})
}
