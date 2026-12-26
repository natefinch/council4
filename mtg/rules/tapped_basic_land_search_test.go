package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

func TestTappedBasicLandSearchFamily(t *testing.T) {
	t.Run("Thunderherd_Migration", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// printing revision 5b71c6bd-db67-46ca-9c96-119e89f8ef69, Oracle ID
		// 006bbd8b-2007-419d-8b84-9ff73f2f95b7: {1}{G}, sorcery,
		// "As an additional cost to cast this spell, reveal a Dinosaur card from
		// your hand or pay {1}. Search your library for a basic land card, put
		// it onto the battlefield tapped, then shuffle." Its Scryfall rulings
		// URI https://api.scryfall.com/cards/5b71c6bd-db67-46ca-9c96-119e89f8ef69/rulings
		// returned one WotC ruling dated 2018-01-19 (retrieved 2026-12-26): a
		// "[subtype] card" has that subtype; the complete response is retained in
		// .cardwork/thunderherd-migration-rulings.json. Official Wizards
		// Comprehensive Rules, effective 2026-11-06, verified from
		// https://magic.wizards.com/en/rules and read at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 118.8/8a-d, 205.3f/m, 205.4a/c, 307.1, 601.2a-b/f-h,
		// 608.2c, 701.20a-b, 701.23a-b/e, 701.24a and 110.5b require an
		// added reveal-or-{1} cost, the revealed Dinosaur remaining in hand
		// through casting, a basic-supertype land search that may fail to find,
		// the found land entering tapped, and the subsequent shuffle.
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("006bbd8b-2007-419d-8b84-9ff73f2f95b7")
		if err != nil || def == nil || def.Name != "Thunderherd Migration" {
			t.Fatalf("exact registry lookup returned %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())

		for _, tc := range []struct {
			name       string
			costLabel  string
			wantReveal bool
			wantMana   int
		}{
			{name: "Reveal_Dinosaur", costLabel: "Reveal a Dinosaur card from your hand", wantReveal: true, wantMana: 1},
			{name: "Pay_One", costLabel: "Pay {1}", wantMana: 0},
		} {
			t.Run(tc.name, func(t *testing.T) {
				g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
				spellID := addCardToHand(g, game.Player1, def)
				dinosaurID := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
					Name: "Dinosaur card", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Dinosaur},
				}})
				unrelatedID := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
					Name: "Unrelated hand card", Types: []types.Card{types.Sorcery},
				}})
				forestID := addCardToLibrary(g, game.Player1, tappedSearchFixtureLand("Forest", types.Forest, true))
				nonbasicIslandID := addCardToLibrary(g, game.Player1, tappedSearchFixtureLand("Nonbasic Island", types.Island, false))
				g.Players[game.Player1].ManaPool.Add(mana.G, 1)
				g.Players[game.Player1].ManaPool.Add(mana.C, 2)
				setMainPhasePriority(g, game.Player1)

				costAgent := &revealOrPayCostAgent{costLabel: tc.costLabel}
				castPolicies := simPassPolicies()
				castPolicies[game.Player1] = costAgent
				if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(spellID, nil, 0, nil), castPolicies, &TurnLog{}) {
					t.Fatalf("could not cast Thunderherd Migration choosing %q", tc.costLabel)
				}
				if !costAgent.chosen {
					t.Fatalf("casting did not offer the selected cost branch %q", tc.costLabel)
				}
				if got := g.Players[game.Player1].ManaPool.Amount(mana.C); got != tc.wantMana ||
					g.Players[game.Player1].ManaPool.Amount(mana.G) != 0 {
					t.Fatalf("remaining mana = %d generic / %d green, want %d / 0", got,
						g.Players[game.Player1].ManaPool.Amount(mana.G), tc.wantMana)
				}
				reveals := 0
				for _, event := range g.Events {
					if event.Kind != game.EventCardRevealed || event.SourceID != spellID {
						continue
					}
					reveals++
					if event.CardID != dinosaurID || event.Player != game.Player1 || event.FromZone != zone.Hand {
						t.Fatalf("unexpected additional-cost reveal: %+v", event)
					}
				}
				wantReveals := 0
				if tc.wantReveal {
					wantReveals = 1
				}
				if reveals != wantReveals || !g.Players[game.Player1].Hand.Contains(dinosaurID) ||
					!g.Players[game.Player1].Hand.Contains(unrelatedID) {
					t.Fatalf("reveal count=%d, Dinosaur in hand=%t, unrelated card in hand=%t",
						reveals, g.Players[game.Player1].Hand.Contains(dinosaurID),
						g.Players[game.Player1].Hand.Contains(unrelatedID))
				}

				shuffleVersion := g.Players[game.Player1].Library.ReorderVersion()
				searchPolicies := simPassPolicies()
				searchPolicies[game.Player1] = &searchByNameAgent{wanted: "Forest"}
				engine.resolveTopOfStackWithChoices(g, searchPolicies, &TurnLog{})
				forest := tappedLandSearchPermanent(g, forestID)
				if forest == nil || !forest.Tapped || forest.Controller != game.Player1 ||
					g.Players[game.Player1].Library.Contains(forestID) ||
					!g.Players[game.Player1].Library.Contains(nonbasicIslandID) ||
					g.Players[game.Player1].Library.ReorderVersion() != shuffleVersion+1 ||
					!g.Players[game.Player1].Graveyard.Contains(spellID) {
					t.Fatalf("search result: Forest=%+v, library=%v, reorder=%d (was %d), spell in graveyard=%t",
						forest, g.Players[game.Player1].Library.All(),
						g.Players[game.Player1].Library.ReorderVersion(), shuffleVersion,
						g.Players[game.Player1].Graveyard.Contains(spellID))
				}
			})
		}
	})

	t.Run("Spring_Mind", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// printing revision 6431d464-1f2b-42c4-ad38-67b7d0984080, Oracle ID
		// 6dd7e861-7ae2-49e6-a9ab-8fd761939e22: Spring {2}{G}, sorcery,
		// "Search your library for a basic land card, put it onto the battlefield
		// tapped, then shuffle."; Mind {4}{U}{U}, instant, "Aftermath (Cast this
		// spell only from your graveyard. Then exile it.) Draw two cards." Its
		// rulings URI https://api.scryfall.com/cards/6431d464-1f2b-42c4-ad38-67b7d0984080/rulings
		// returned 10 WotC rulings (retrieved 2026-12-26); rulings state that
		// only the cast half's characteristics exist on the stack and an aftermath
		// spell cast from a graveyard is exiled whenever it leaves the stack. The
		// full response is retained in
		// .cardwork/spring-mind-rulings.json. Official Wizards Comprehensive
		// Rules, effective 2026-11-06, verified at
		// https://magic.wizards.com/en/rules and read at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 110.5b, 121.1-2, 205.4a/c, 307.1, 601.2a-b/f-h, 608.2c/n,
		// 701.23a-b/e, 701.24a, 702.127a and 709.3a-b/4b-c require the basic
		// search and tapped entry, Mind's two separate draws, half-specific
		// casting, and exile after Mind resolves from the graveyard.
		engine, g, spellID := aftermathSplitSetup(t,
			"6dd7e861-7ae2-49e6-a9ab-8fd761939e22", "Spring")
		forestID := addCardToLibrary(g, game.Player1, tappedSearchFixtureLand("Forest", types.Forest, true))
		islandID := addCardToLibrary(g, game.Player1, tappedSearchFixtureLand("Island", types.Island, true))
		nonbasicIslandID := addCardToLibrary(g, game.Player1, tappedSearchFixtureLand("Nonbasic Island", types.Island, false))
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		spring := castAftermathSplitFace(t, engine, g, spellID, zone.Hand, game.FaceFront, nil, 0)
		if spring.Face != game.FaceFront || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Spring face/payment = %v/%d, want front face and exact {2}{G}", spring.Face,
				g.Players[game.Player1].ManaPool.Total())
		}
		shuffleVersion := g.Players[game.Player1].Library.ReorderVersion()
		searchPolicies := simPassPolicies()
		searchPolicies[game.Player1] = &searchByNameAgent{wanted: "Island"}
		engine.resolveTopOfStackWithChoices(g, searchPolicies, &TurnLog{})
		island := tappedLandSearchPermanent(g, islandID)
		if island == nil || !island.Tapped || g.Players[game.Player1].Library.Contains(islandID) ||
			!g.Players[game.Player1].Library.Contains(forestID) ||
			!g.Players[game.Player1].Library.Contains(nonbasicIslandID) ||
			g.Players[game.Player1].Library.ReorderVersion() != shuffleVersion+1 ||
			!g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatalf("Spring search result: Island=%+v, library=%v, reorder=%d (was %d)",
				island, g.Players[game.Player1].Library.All(),
				g.Players[game.Player1].Library.ReorderVersion(), shuffleVersion)
		}

		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)
		mind := castAftermathSplitFace(t, engine, g, spellID, zone.Graveyard, game.FaceAlternate, nil, 0)
		if mind.Face != game.FaceAlternate || mind.SourceZone != zone.Graveyard ||
			g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Mind face/source/payment = %v/%v/%d, want aftermath face from graveyard and exact {4}{U}{U}",
				mind.Face, mind.SourceZone, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if !g.Players[game.Player1].Hand.Contains(forestID) ||
			!g.Players[game.Player1].Hand.Contains(nonbasicIslandID) ||
			g.Players[game.Player1].Library.Size() != 0 ||
			!g.Players[game.Player1].Exile.Contains(spellID) {
			t.Fatalf("Mind result: Forest=%t, nonbasic=%t, library=%d, card exiled=%t",
				g.Players[game.Player1].Hand.Contains(forestID),
				g.Players[game.Player1].Hand.Contains(nonbasicIslandID),
				g.Players[game.Player1].Library.Size(),
				g.Players[game.Player1].Exile.Contains(spellID))
		}
	})

	t.Run("Road_Ruin", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// printing revision f336b4d4-9a84-4a87-a8ea-a83a842890ee, Oracle ID
		// f18d8939-7ee8-4a44-a1c8-6ae3a08f52fd: Road {2}{G}, instant,
		// "Search your library for a basic land card, put it onto the battlefield
		// tapped, then shuffle."; Ruin {1}{R}{R}, sorcery, "Aftermath (Cast this
		// spell only from your graveyard. Then exile it.) Ruin deals damage to
		// target creature equal to the number of lands you control." Its rulings
		// URI https://api.scryfall.com/cards/f336b4d4-9a84-4a87-a8ea-a83a842890ee/rulings
		// returned nine WotC rulings (retrieved 2026-12-26); rulings state that
		// only the cast half's characteristics exist on the stack and an aftermath
		// spell cast from a graveyard is exiled whenever it leaves the stack. The
		// full response is retained in
		// .cardwork/road-ruin-rulings.json. Official Wizards Comprehensive Rules,
		// effective 2026-11-06, verified at https://magic.wizards.com/en/rules
		// and read at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 110.5b, 120.1-3e, 205.4a/c, 304.1, 307.1, 601.2a-b/f-h,
		// 608.2b-c/h/n, 701.23a-b/e, 701.24a, 702.127a and 709.3a-b/4b-c
		// require Road's instant casting, tapped basic search and shuffle,
		// Ruin's legal creature target, resolution-time land count, and
		// graveyard-cast exile.
		engine, g, spellID := aftermathSplitSetup(t,
			"f18d8939-7ee8-4a44-a1c8-6ae3a08f52fd", "Road")
		addBasicLandPermanent(g, game.Player1, types.Mountain)
		forestID := addCardToLibrary(g, game.Player1, tappedSearchFixtureLand("Forest", types.Forest, true))
		islandID := addCardToLibrary(g, game.Player1, tappedSearchFixtureLand("Island", types.Island, true))
		nonbasicIslandID := addCardToLibrary(g, game.Player1, tappedSearchFixtureLand("Nonbasic Island", types.Island, false))
		target := addCreatureWithPowerToughness(g, game.Player2, 5, 5)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		setMainPhasePriority(g, game.Player1)
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		road := castAftermathSplitFace(t, engine, g, spellID, zone.Hand, game.FaceFront, nil, 0)
		if road.Face != game.FaceFront || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Road face/payment = %v/%d, want front face cast as instant and exact {2}{G}",
				road.Face, g.Players[game.Player1].ManaPool.Total())
		}
		shuffleVersion := g.Players[game.Player1].Library.ReorderVersion()
		searchPolicies := simPassPolicies()
		searchPolicies[game.Player1] = &searchByNameAgent{wanted: "Island"}
		engine.resolveTopOfStackWithChoices(g, searchPolicies, &TurnLog{})
		island := tappedLandSearchPermanent(g, islandID)
		if island == nil || !island.Tapped || g.Players[game.Player1].Library.Contains(islandID) ||
			!g.Players[game.Player1].Library.Contains(forestID) ||
			!g.Players[game.Player1].Library.Contains(nonbasicIslandID) ||
			g.Players[game.Player1].Library.ReorderVersion() != shuffleVersion+1 ||
			!g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatalf("Road search result: Island=%+v, library=%v, reorder=%d (was %d)",
				island, g.Players[game.Player1].Library.All(),
				g.Players[game.Player1].Library.ReorderVersion(), shuffleVersion)
		}

		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 2)
		ruin := castAftermathSplitFace(t, engine, g, spellID, zone.Graveyard, game.FaceAlternate,
			[]game.Target{game.PermanentTarget(target.ObjectID)}, 0)
		if ruin.Face != game.FaceAlternate || ruin.SourceZone != zone.Graveyard ||
			g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Ruin face/source/payment = %v/%v/%d, want aftermath face from graveyard and exact {1}{R}{R}",
				ruin.Face, ruin.SourceZone, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if target.MarkedDamage != 2 || !g.Players[game.Player1].Exile.Contains(spellID) {
			t.Fatalf("Ruin result: damage=%d, aftermath card exiled=%t; want 2 damage and exile",
				target.MarkedDamage, g.Players[game.Player1].Exile.Contains(spellID))
		}
	})
}

func tappedSearchFixtureLand(name string, subtype types.Sub, basic bool) *game.CardDef {
	face := game.CardFace{
		Name:     name,
		Types:    []types.Card{types.Land},
		Subtypes: []types.Sub{subtype},
	}
	if basic {
		face.Supertypes = []types.Super{types.Basic}
	}
	return &game.CardDef{CardFace: face}
}

func tappedLandSearchPermanent(g *game.Game, cardID id.ID) *game.Permanent {
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	return nil
}
