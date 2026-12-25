package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sunset Revelry, Oracle ID 65779f3b-7fc5-4847-99d7-78f697d34c3d, printing
// 61b39ef1-29d4-4c8d-aece-a3f1ce008e2d, MID 38, {1}{W} Sorcery: “If an
// opponent has more life than you, you gain 4 life. If an opponent controls
// more creatures than you, create two 1/1 white Human creature tokens. If an
// opponent has more cards in hand than you, draw a card.” Its pinned printing's
// rulings URL https://api.scryfall.com/cards/61b39ef1-29d4-4c8d-aece-a3f1ce008e2d/rulings
// returned an empty list on 2026-12-25. Official Magic Comprehensive Rules,
// effective 2026-11-06, verified from https://magic.wizards.com/en/rules and
// read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 102.2-3 define opponents; 110.1-2, 402.3 and 403.1 define controlled
// permanents and public hand counts; 608.2c/h require instructions in order and
// current game information when each effect is applied; 119.3, 111.1-4 and
// 121.1 govern life gain, the specified Human tokens and drawing.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Timely Reinforcements, Oracle ID 64f4f0ed-e924-459e-86a4-8202fae6ef3e,
// printing 6ae4669c-e526-4c24-9c25-38cb5c5ef59b, M12 40, {2}{W} Sorcery:
// “If you have less life than an opponent, you gain 6 life. If you control
// fewer creatures than an opponent, create three 1/1 white Soldier creature
// tokens.” Its pinned printing's rulings URL
// https://api.scryfall.com/cards/6ae4669c-e526-4c24-9c25-38cb5c5ef59b/rulings
// returned three WotC rulings dated 2011-09-22: both comparisons occur on
// resolution; any opponent can qualify and different opponents can qualify for
// the two bonuses; the Two-Headed Giant ruling distinguishes team life from
// individual creature counts. Official CR 2026-11-06 at the URLs above: read
// 102.2-3, 110.1-2, 608.2c/h, 119.3, 111.1-4, and 810.5/810.9a. These require
// ordered resolution-time comparisons and the listed life/token effects; the
// 2HG passages define its separate shared-life variant.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Survival Cache, Oracle ID 5fb8be5a-3666-4680-84e2-341cb269df07, printing
// 2c7b8d1e-a144-432e-b3ac-63c37be55191, IMA 34, {2}{W} Sorcery: “You gain 2
// life. Then if you have more life than an opponent, draw a card. Rebound (If
// you cast this spell from your hand, exile it as it resolves. At the beginning
// of your next upkeep, you may cast this card from exile without paying its
// mana cost.)” Its pinned printing's rulings URL
// https://api.scryfall.com/cards/2c7b8d1e-a144-432e-b3ac-63c37be55191/rulings
// returned nine WotC rulings dated 2010-06-15, including the post-gain
// comparison, rebound's hand-cast/resolution condition and optional next-upkeep
// recast; one ruling specifies shared life in Two-Headed Giant. Official CR
// 2026-11-06 at the URLs above: 608.2c/h/n and 119.3 govern ordered resolution,
// live comparison and life gain; 702.88a-b and 603.7a-c/f govern rebound and
// its one delayed upkeep trigger; 601.2b/f/h govern casting and paying its
// alternative cost; 810.5/810.9a define the separately noted 2HG life rule.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Pulse of the Fields, Oracle ID fc401c08-514d-43ea-9f57-6c3afe7c2652,
// printing bdedff5d-4c5d-4120-9d9a-4bb5b0b2d2f2, DST 11, {1}{W}{W} Instant:
// “You gain 4 life. Then if an opponent has more life than you, return Pulse of
// the Fields to its owner's hand.” Its pinned printing's rulings URL
// https://api.scryfall.com/cards/bdedff5d-4c5d-4120-9d9a-4bb5b0b2d2f2/rulings
// returned an empty list on 2026-12-25. Official CR 2026-11-06 at the URLs
// above: 608.2c/h/m/n govern ordered resolution, current comparison and
// continuing resolution after the spell leaves the stack; 119.3 governs life
// gain and 400.7 the new object in its owner's hand.
func TestPlayerComparisonSpells(t *testing.T) {
	t.Run("Sunset Revelry", func(t *testing.T) {
		def := comparisonSpellRegistryDefinition(t, "65779f3b-7fc5-4847-99d7-78f697d34c3d", "Sunset Revelry")
		g := comparisonState([game.NumPlayers]int{20, 21, 19, 10})
		addCombatPermanent(g, game.Player1, vanillaCreature("Sunset controller creature", 1, 1))
		for i := range 2 {
			addCombatPermanent(g, game.Player3, vanillaCreature("Sunset opponent creature", i+1, i+1))
		}
		addCardToHand(g, game.Player3, &game.CardDef{CardFace: game.CardFace{Name: "Opponent hand card"}})
		stockLibrary(g, game.Player1, 1)

		engine := NewEngine(nil)
		cardID := comparisonCast(t, engine, g, def, 1, mana.W, 1)
		engine.resolveTopOfStack(g, &TurnLog{})

		if g.Players[game.Player1].Life != 24 ||
			comparisonCountTokens(g, game.Player1, types.Human) != 2 ||
			g.Players[game.Player1].Hand.Size() != 1 ||
			!g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatalf("Sunset Revelry result: life=%d Humans=%d hand=%d graveyard=%v",
				g.Players[game.Player1].Life,
				comparisonCountTokens(g, game.Player1, types.Human),
				g.Players[game.Player1].Hand.Size(),
				g.Players[game.Player1].Graveyard.Contains(cardID))
		}
	})

	t.Run("Timely Reinforcements", func(t *testing.T) {
		def := comparisonSpellRegistryDefinition(t, "64f4f0ed-e924-459e-86a4-8202fae6ef3e", "Timely Reinforcements")
		g := comparisonState([game.NumPlayers]int{20, 21, 19, 12})
		addCombatPermanent(g, game.Player1, vanillaCreature("Timely controller creature", 1, 1))
		for i := range 2 {
			addCombatPermanent(g, game.Player3, vanillaCreature("Timely opponent creature", i+1, i+1))
		}

		engine := NewEngine(nil)
		cardID := comparisonCast(t, engine, g, def, 2, mana.W, 1)
		engine.resolveTopOfStack(g, &TurnLog{})

		if g.Players[game.Player1].Life != 26 ||
			comparisonCountTokens(g, game.Player1, types.Soldier) != 3 ||
			!g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatalf("Timely Reinforcements result: life=%d Soldiers=%d graveyard=%v",
				g.Players[game.Player1].Life,
				comparisonCountTokens(g, game.Player1, types.Soldier),
				g.Players[game.Player1].Graveyard.Contains(cardID))
		}
	})

	t.Run("Survival Cache", func(t *testing.T) {
		def := comparisonSpellRegistryDefinition(t, "5fb8be5a-3666-4680-84e2-341cb269df07", "Survival Cache")
		g := comparisonState([game.NumPlayers]int{20, 21, 23, 25})
		stockLibrary(g, game.Player1, 2)

		engine := NewEngine(nil)
		cardID := comparisonCast(t, engine, g, def, 2, mana.W, 1)
		engine.resolveTopOfStack(g, &TurnLog{})
		if g.Players[game.Player1].Life != 22 ||
			g.Players[game.Player1].Hand.Size() != 1 ||
			!g.Players[game.Player1].Exile.Contains(cardID) ||
			!reboundTriggerPending(g, cardID) {
			t.Fatalf("first Survival Cache resolution: life=%d hand=%d exile=%v rebound=%v",
				g.Players[game.Player1].Life,
				g.Players[game.Player1].Hand.Size(),
				g.Players[game.Player1].Exile.Contains(cardID),
				reboundTriggerPending(g, cardID))
		}

		agent := &authoredCopyChoiceAgent{choose: func(request game.ChoiceRequest) []int {
			if request.Kind == game.ChoiceMay {
				if len(request.Options) < 2 {
					t.Fatalf("rebound cast choice has %d options, want yes/no", len(request.Options))
				}
				return []int{request.Options[1].Index}
			}
			return request.DefaultSelection
		}}
		var agents [game.NumPlayers]PlayerAgent
		agents[game.Player1] = agent
		runReboundUpkeep(engine, g, game.Player1, agents)
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != cardID || spell.SourceZone != zone.Exile ||
			g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("rebound cast = %+v; mana=%d, want the free spell from exile",
				spell, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if g.Players[game.Player1].Life != 24 ||
			g.Players[game.Player1].Hand.Size() != 2 ||
			!g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatalf("rebound Survival Cache result: life=%d hand=%d graveyard=%v",
				g.Players[game.Player1].Life,
				g.Players[game.Player1].Hand.Size(),
				g.Players[game.Player1].Graveyard.Contains(cardID))
		}
	})

	t.Run("Pulse of the Fields", func(t *testing.T) {
		def := comparisonSpellRegistryDefinition(t, "fc401c08-514d-43ea-9f57-6c3afe7c2652", "Pulse of the Fields")
		g := comparisonState([game.NumPlayers]int{20, 25, 30, 12})

		engine := NewEngine(nil)
		cardID := comparisonCast(t, engine, g, def, 1, mana.W, 2)
		engine.resolveTopOfStack(g, &TurnLog{})

		if g.Players[game.Player1].Life != 24 ||
			!g.Players[game.Player1].Hand.Contains(cardID) ||
			g.Players[game.Player1].Graveyard.Contains(cardID) ||
			g.Players[game.Player1].Exile.Contains(cardID) {
			t.Fatalf("Pulse of the Fields result: life=%d hand=%v graveyard=%v exile=%v",
				g.Players[game.Player1].Life,
				g.Players[game.Player1].Hand.Contains(cardID),
				g.Players[game.Player1].Graveyard.Contains(cardID),
				g.Players[game.Player1].Exile.Contains(cardID))
		}
	})
}

func comparisonSpellRegistryDefinition(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s default-registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact Oracle ID %s returned %q, want %q", oracleID, def.Name, name)
	}
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("registered %s definition is invalid: %+v", name, issues)
	}
	return def
}
