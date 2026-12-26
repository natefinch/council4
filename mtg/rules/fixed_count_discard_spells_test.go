package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

type fixedCountDiscardChoiceAgent struct {
	simPassPolicy

	picks      map[game.PlayerID]map[string]bool
	calls      map[game.PlayerID]int
	unexpected []string
}

func (a *fixedCountDiscardChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind != game.ChoiceResolution || request.Prompt != "Choose cards to discard" {
		a.unexpected = append(a.unexpected, request.Prompt)
		return request.DefaultSelection
	}
	a.calls[request.Player]++
	var selected []int
	for _, option := range request.Options {
		if option.Card.Exists && a.picks[request.Player][option.Card.Val.Name] {
			selected = append(selected, option.Index)
		}
	}
	return selected
}

func fixedCountDiscardSetup(t *testing.T, oracleID, expectedName string) (*game.Game, *Engine, id.ID) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact Oracle-ID lookup for %s failed: %v", expectedName, err)
	}
	if def.Name != expectedName {
		t.Fatalf("Oracle ID %s returned %q, want %q", oracleID, def.Name, expectedName)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	spellID := addCardToHand(g, game.Player1, def)
	return g, NewEngineWithPrograms(nil, registry.Programs()), spellID
}

func fixedDiscardTestCard(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{Name: name}}
}

func assertDiscardChoiceCalls(t *testing.T, agent *fixedCountDiscardChoiceAgent, want map[game.PlayerID]int) {
	t.Helper()
	if len(agent.unexpected) != 0 {
		t.Fatalf("unexpected choices: %v", agent.unexpected)
	}
	for player, count := range want {
		if got := agent.calls[player]; got != count {
			t.Errorf("discard choices requested from player %v = %d, want %d", player, got, count)
		}
	}
}

func TestFixedCountDiscardSpells(t *testing.T) {
	t.Run("Mires_Malice", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Mire's Malice oracle 1e7b18a3-43eb-4491-bb19-99f261a94719, BFZ 117,
		// printing c2d737fb-fd09-4483-8128-8897cbcdc4f5: "{3}{B} Sorcery.
		// Target opponent discards two cards. Awaken 3—{5}{B} ...". Its current
		// Scryfall rulings response (retrieved 2026-12-26) returned six WotC
		// rulings dated 2015-08-25: paying Awaken grants both effects and makes
		// its land target conditional; the land keeps its prior types and mana
		// abilities and remains colorless.
		// https://api.scryfall.com/cards/c2d737fb-fd09-4483-8128-8897cbcdc4f5/rulings
		// Official WotC Comprehensive Rules, current on magic.wizards.com/en/rules,
		// effective 2026-11-06:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
		// Read 601.2b-c/f-h, 608.2b-c, 115.1a/115.2, 701.9a-b, 702.113a-b,
		// 122.1a, 205.1b, 611.2a, 613.1d/f/g, 613.4b, and 702.10b: the selected
		// alternative pays {5}{B}, targets an opponent and a controlled land,
		// then discards two cards and makes the land a 3/3 hasty Elemental land.
		g, engine, spellID := fixedCountDiscardSetup(t, "1e7b18a3-43eb-4491-bb19-99f261a94719", "Mire's Malice")
		var opponentHand []id.ID
		names := []string{"Malice discard A", "Malice discard B", "Malice discard C"}
		for _, name := range names {
			opponentHand = append(opponentHand,
				addCardToHand(g, game.Player2, fixedDiscardTestCard(name)))
		}
		land := addBasicLandPermanent(g, game.Player1, types.Island)
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)

		cast := action.CastSpell(spellID, []game.Target{
			game.PlayerTarget(game.Player2),
			game.PermanentTarget(land.ObjectID),
		}, 0, nil)
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Mire's Malice could not be cast for its Awaken cost with legal targets")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.AlternativeCost != 1 || spell.ManaSpentToCast != 6 ||
			len(spell.Targets) != 2 ||
			spell.Targets[0] != game.PlayerTarget(game.Player2) ||
			spell.Targets[1] != game.PermanentTarget(land.ObjectID) {
			t.Fatalf("Awaken spell = %+v, want {5}{B} and opponent then land targets", spell)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("Mire's Malice left %d mana, want 0", got)
		}

		agent := &fixedCountDiscardChoiceAgent{
			picks: map[game.PlayerID]map[string]bool{
				game.Player2: {"Malice discard A": true, "Malice discard B": true},
			},
			calls: make(map[game.PlayerID]int),
		}
		agents := simPassPolicies()
		agents[game.Player2] = agent
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		if !g.Players[game.Player2].Graveyard.Contains(opponentHand[0]) ||
			!g.Players[game.Player2].Graveyard.Contains(opponentHand[1]) ||
			!g.Players[game.Player2].Hand.Contains(opponentHand[2]) ||
			g.Players[game.Player2].Hand.Size() != 1 {
			t.Fatal("Mire's Malice did not discard the opponent's two chosen cards")
		}
		assertDiscardChoiceCalls(t, agent, map[game.PlayerID]int{game.Player2: 1})
		if land.Counters.Get(counter.PlusOnePlusOne) != 3 ||
			!permanentHasType(g, land, types.Land) ||
			!permanentHasType(g, land, types.Creature) ||
			!permanentHasSubtype(g, land, types.Elemental) ||
			effectivePower(g, land) != 3 ||
			effectiveToughnessMust(t, g, land) != 3 ||
			!hasKeyword(g, land, game.Haste) {
			t.Fatal("Mire's Malice did not awaken the targeted land into a 3/3 Elemental with haste")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Mire's Malice did not go to its owner's graveyard")
		}
	})

	t.Run("Consign_Oblivion", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Consign // Oblivion oracle 8fe7436b-2467-486e-8a2d-7cbf21a65da9,
		// HOU 149, printing 1c1ead90-10d8-4217-80e4-6f40320c5569. Consign is
		// "{1}{U} Instant: Return target nonland permanent to its owner's hand.";
		// Oblivion is "{4}{B} Sorcery: Aftermath ... Target opponent discards
		// two cards." The current Scryfall response (retrieved 2026-12-26)
		// returned ten WotC rulings, including graveyard-only casting and exile
		// whenever an aftermath spell leaves the stack, resolved or not.
		// https://api.scryfall.com/cards/1c1ead90-10d8-4217-80e4-6f40320c5569/rulings
		// Official WotC Comprehensive Rules, current on magic.wizards.com/en/rules,
		// effective 2026-11-06:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
		// Read 115.1a/115.2, 601.2a-c/f-i, 608.2b-c, 701.9a-b, 702.127a, and
		// 709.2-4c: a split card is one card, only the cast face is on the stack,
		// and its aftermath face is graveyard-cast and exiled after it leaves.
		g, engine, spellID := fixedCountDiscardSetup(t, "8fe7436b-2467-486e-8a2d-7cbf21a65da9", "Consign")
		target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Consign target", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		var opponentHand []id.ID
		names := []string{"Oblivion discard A", "Oblivion discard B", "Oblivion discard C"}
		for _, name := range names {
			opponentHand = append(opponentHand,
				addCardToHand(g, game.Player2, fixedDiscardTestCard(name)))
		}
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		g.Players[game.Player1].ManaPool.Add(mana.B, 2)

		consignCast := action.CastSpellFace(spellID, game.FaceFront,
			[]game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
		if !engine.applyAction(g, game.Player1, consignCast) {
			t.Fatal("Consign could not be cast from hand targeting a nonland permanent")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player2].Hand.Contains(target.CardInstanceID) ||
			!g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Consign did not return the target to its owner's hand and put itself in the graveyard")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 5 {
			t.Fatalf("mana after Consign = %d, want five for Oblivion", got)
		}

		setMainPhasePriority(g, game.Player1)
		oblivionCast := action.CastSpellFaceFromZone(spellID, zone.Graveyard, game.FaceAlternate,
			[]game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
		if !engine.applyAction(g, game.Player1, oblivionCast) {
			t.Fatalf("Oblivion could not be cast for its cost from the graveyard; legal actions=%v, mana=%v",
				summarizeLegalActions(g, engine.legalActions(g, game.Player1)),
				g.Players[game.Player1].ManaPool)
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Face != game.FaceAlternate || spell.SourceZone != zone.Graveyard ||
			len(spell.Targets) != 1 || spell.Targets[0] != game.PlayerTarget(game.Player2) {
			t.Fatalf("Oblivion stack object = %+v, want its graveyard-cast face targeting Player2", spell)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("Oblivion left %d mana, want 0 after {4}{B}", got)
		}
		agent := &fixedCountDiscardChoiceAgent{
			picks: map[game.PlayerID]map[string]bool{
				game.Player2: {"Oblivion discard A": true, "Oblivion discard B": true},
			},
			calls: make(map[game.PlayerID]int),
		}
		agents := simPassPolicies()
		agents[game.Player2] = agent
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if !g.Players[game.Player2].Graveyard.Contains(opponentHand[0]) ||
			!g.Players[game.Player2].Graveyard.Contains(opponentHand[1]) ||
			!g.Players[game.Player2].Hand.Contains(opponentHand[2]) ||
			!g.Players[game.Player2].Hand.Contains(target.CardInstanceID) ||
			g.Players[game.Player2].Hand.Size() != 2 {
			t.Fatal("Oblivion did not discard two chosen cards while preserving the unchosen card and Consign target")
		}
		assertDiscardChoiceCalls(t, agent, map[game.PlayerID]int{game.Player2: 1})
		if !g.Players[game.Player1].Exile.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Oblivion cast from the graveyard did not exile the split card")
		}
	})

	t.Run("Mind_Rake", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Mind Rake oracle 1d8e0d40-ab2c-46e2-80c2-69dfdd47aefc, MH1 96,
		// printing 682ccb0a-5e73-462e-a035-87d4dac59779: "{2}{B} Sorcery.
		// Target player discards two cards. Overload {1}{B} ... change
		// 'target' to 'each.'" Current Scryfall rulings (retrieved 2026-12-26)
		// returned five WotC rulings; the card's overload affects all players,
		// including its caster, and has no targets.
		// https://api.scryfall.com/cards/682ccb0a-5e73-462e-a035-87d4dac59779/rulings
		// Official WotC Comprehensive Rules, current on magic.wizards.com/en/rules,
		// effective 2026-11-06:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
		// Read 101.4a-b, 115.1a/115.2, 601.2b-c/f-i, 608.2b-c, 701.9a-b,
		// and 702.96a-c: the overload cost replaces {2}{B}, removes the target,
		// and makes every player choose and discard two cards.
		g, engine, spellID := fixedCountDiscardSetup(t, "1d8e0d40-ab2c-46e2-80c2-69dfdd47aefc", "Mind Rake")
		players := []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4}
		handCards := make(map[game.PlayerID][]id.ID, len(players))
		picks := make(map[game.PlayerID]map[string]bool, len(players))
		for _, player := range players {
			picks[player] = make(map[string]bool)
			for i := 0; i < 3; i++ {
				name := fmt.Sprintf("Rake player %d card %d", player, i)
				cardID := addCardToHand(g, player, fixedDiscardTestCard(name))
				handCards[player] = append(handCards[player], cardID)
				if i != 1 {
					picks[player][name] = true
				}
			}
		}
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)

		cast := action.CastOverloadedSpellFaceFromZone(spellID, zone.Hand, game.FaceFront, nil)
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Mind Rake could not be cast for its {1}{B} overload cost")
		}
		spell, ok := g.Stack.Peek()
		if !ok || !spell.Overloaded || spell.ManaSpentToCast != 2 || len(spell.Targets) != 0 {
			t.Fatalf("overloaded Mind Rake = %+v, want two mana spent and no targets", spell)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("overloaded Mind Rake left %d mana, want 0", got)
		}
		agent := &fixedCountDiscardChoiceAgent{picks: picks, calls: make(map[game.PlayerID]int)}
		var agents [game.NumPlayers]PlayerAgent
		for i := range agents {
			agents[i] = agent
		}
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		wantCalls := make(map[game.PlayerID]int, len(players))
		for _, player := range players {
			wantCalls[player] = 1
			if !g.Players[player].Graveyard.Contains(handCards[player][0]) ||
				!g.Players[player].Graveyard.Contains(handCards[player][2]) ||
				!g.Players[player].Hand.Contains(handCards[player][1]) ||
				g.Players[player].Hand.Size() != 1 {
				t.Errorf("overloaded Mind Rake did not discard the two chosen cards from player %v", player)
			}
		}
		assertDiscardChoiceCalls(t, agent, wantCalls)
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Mind Rake did not go to its owner's graveyard")
		}
	})

	t.Run("Mindstab_Suspend", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Mindstab oracle 338c06ec-47b5-47e7-9fe1-39ff381b36a5, TSR 123,
		// printing 542f97fa-6295-4c87-86a8-7ff2bc8b5e81: "{5}{B} Sorcery.
		// Target player discards three cards. Suspend 4—{B} ...". The current
		// Scryfall rulings response (retrieved 2026-12-26) returned 13 WotC
		// rulings dated 2024-02-02: suspend is a no-stack hand action, target
		// choices wait until cast, and the last-counter trigger may cast the
		// spell without paying its mana cost.
		// https://api.scryfall.com/cards/542f97fa-6295-4c87-86a8-7ff2bc8b5e81/rulings
		// Official WotC Comprehensive Rules, current on magic.wizards.com/en/rules,
		// effective 2026-11-06:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
		// Read 115.1a/115.2, 116.2f, 601.2b-c/f-i, 608.2b-c, 701.9a-b, and
		// 702.62a-d: pay {B} to exile the card with four time counters, remove
		// one on each upkeep, then cast it from exile for free and target a player.
		var opponentHand []id.ID
		names := []string{"Mindstab discard A", "Mindstab discard B", "Mindstab discard C", "Mindstab keep"}
		agent := &suspendTargetAgent{target: game.PlayerTarget(game.Player2)}
		g, engine, spellID, spell := suspendFamilyCastWithSetup(
			t, "Mindstab", "338c06ec-47b5-47e7-9fe1-39ff381b36a5", 4,
			[]mana.Color{mana.B}, agent,
			func(g *game.Game) {
				for _, name := range names {
					opponentHand = append(opponentHand,
						addCardToHand(g, game.Player2, fixedDiscardTestCard(name)))
				}
			},
		)
		if spell.SourceZone != zone.Exile || spell.ManaSpentToCast != 0 ||
			len(spell.Targets) != 1 || spell.Targets[0] != game.PlayerTarget(game.Player2) {
			t.Fatalf("Mindstab suspend cast = %+v, want free cast from exile targeting Player2", spell)
		}
		discardAgent := &fixedCountDiscardChoiceAgent{
			picks: map[game.PlayerID]map[string]bool{
				game.Player2: {
					"Mindstab discard A": true,
					"Mindstab discard B": true,
					"Mindstab discard C": true,
				},
			},
			calls: make(map[game.PlayerID]int),
		}
		agents := simPassPolicies()
		agents[game.Player2] = discardAgent
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if !g.Players[game.Player2].Graveyard.Contains(opponentHand[0]) ||
			!g.Players[game.Player2].Graveyard.Contains(opponentHand[1]) ||
			!g.Players[game.Player2].Graveyard.Contains(opponentHand[2]) ||
			!g.Players[game.Player2].Hand.Contains(opponentHand[3]) ||
			g.Players[game.Player2].Hand.Size() != 1 {
			t.Fatal("Mindstab did not discard the target player's three chosen cards")
		}
		assertDiscardChoiceCalls(t, discardAgent, map[game.PlayerID]int{game.Player2: 1})
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Mindstab did not go to its owner's graveyard")
		}
	})
}
