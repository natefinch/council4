package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func castWebSlingingCard(t *testing.T, name, oracleID string, manaPool []mana.Color, expectedManaLeft int) (*game.Game, *Engine, id.ID) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("exact %s default-registry lookup = %v, %v", name, def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	cardID := addCardToHand(g, game.Player1, def)
	returned := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Web-slinging return creature",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	}})
	returned.Tapped = true
	for _, manaColor := range manaPool {
		g.Players[game.Player1].ManaPool.Add(manaColor, 1)
	}
	setMainPhasePriority(g, game.Player1)

	engine := NewEngine(nil)
	agents := [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
	}
	if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(cardID, nil, 0, nil), agents, &TurnLog{}) {
		t.Fatalf("%s could not be cast using its web-slinging alternative", name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.SourceID != cardID || spell.AlternativeCost != 1 {
		t.Fatalf("%s stack object = %+v; want this card cast using alternative cost 1", name, spell)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != expectedManaLeft {
		t.Fatalf("%s left %d mana after web-slinging, want %d", name, got, expectedManaLeft)
	}
	if !g.Players[game.Player1].Hand.Contains(returned.CardInstanceID) {
		t.Fatalf("%s did not return the tapped creature to its owner's hand", name)
	}
	return g, engine, cardID
}

func findWebSlingingPermanent(g *game.Game, cardID id.ID) *game.Permanent {
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	return nil
}

type webSlingingSearchAgent struct {
	simPassPolicy
	requests []game.ChoiceRequest
}

func (a *webSlingingSearchAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceSearch {
		a.requests = append(a.requests, request)
		if len(request.Options) > 0 {
			return []int{request.Options[0].Index}
		}
	}
	return request.DefaultSelection
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Spider-Man, Brooklyn Visionary: Oracle 2ca85872-9436-4515-af50-c13e59605627,
// printing e19929bc-cbe1-4970-952d-8e9d0193ddce. Current Scryfall card and rulings
// retrieved 2026-12-23: HTTP 200, four WotC rulings (alternative costs cannot be
// combined; ordinary timing applies; return creature must be tapped at payment,
// with mana-ability tapping allowed). Sources: https://api.scryfall.com/cards/e19929bc-cbe1-4970-952d-8e9d0193ddce
// and https://api.scryfall.com/cards/e19929bc-cbe1-4970-952d-8e9d0193ddce/rulings.
// Complete responses retained under .cardwork/sources/web-slinging/e19929bc-cbe1-4970-952d-8e9d0193ddce-{card,rulings}.json.
// Official WotC CR effective 2026-09-25 (the pinned edition),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt,
// SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca.
// Read 118.9a-d, 601.2b/f-h, 205.3i/205.4a, 302.2, 603.2/603.6a,
// 701.23a-b/e, 701.24a, and 702.188a: one alternative cost pays {2}{G} plus
// returning a tapped creature you control; its ETB trigger may fail to find a
// basic land, does not reveal it, puts it onto the battlefield tapped, then shuffles.
func TestSpiderManBrooklynVisionaryWebSlingingAndSearch(t *testing.T) {
	g, engine, cardID := castWebSlingingCard(t, "Spider-Man, Brooklyn Visionary", "2ca85872-9436-4515-af50-c13e59605627", []mana.Color{mana.C, mana.C, mana.C, mana.C, mana.G}, 2)
	basicForest := &game.CardDef{CardFace: game.CardFace{
		Name:       "Basic Forest",
		Types:      []types.Card{types.Land},
		Supertypes: []types.Super{types.Basic},
		Subtypes:   []types.Sub{types.Forest},
	}}
	nonbasicForest := &game.CardDef{CardFace: game.CardFace{
		Name:     "Nonbasic Forest",
		Types:    []types.Card{types.Land},
		Subtypes: []types.Sub{types.Forest},
	}}
	basicID := addCardToLibrary(g, game.Player1, basicForest)
	nonbasicID := addCardToLibrary(g, game.Player1, nonbasicForest)

	engine.resolveTopOfStack(g, &TurnLog{})
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Spider-Man entering did not trigger its basic-land search")
	}
	spiderMan := findWebSlingingPermanent(g, cardID)
	if spiderMan == nil || effectivePower(g, spiderMan) != 4 {
		t.Fatalf("Spider-Man after resolving = %v, want its 4/3 permanent", spiderMan)
	}
	if toughness, ok := effectiveToughness(g, spiderMan); !ok || toughness != 3 {
		t.Fatalf("Spider-Man toughness = %d (defined=%t), want 3", toughness, ok)
	}
	if _, ok := g.Stack.Peek(); !ok {
		t.Fatal("Spider-Man entering did not put its basic-land search trigger on the stack")
	}
	searchAgent := &webSlingingSearchAgent{}
	engine.resolveTopOfStackWithChoices(g, suspendAgents(searchAgent), &TurnLog{})
	if len(searchAgent.requests) != 1 || len(searchAgent.requests[0].Options) != 1 {
		t.Fatalf("Spider-Man basic-land search requests = %+v, want the one eligible basic land", searchAgent.requests)
	}
	land := findWebSlingingPermanent(g, basicID)
	if land == nil || !land.Tapped || land.Controller != game.Player1 {
		t.Fatalf("searched basic land permanent = %+v; want it under Spider-Man's controller tapped", land)
	}
	if g.Players[game.Player1].Library.Contains(basicID) || !g.Players[game.Player1].Library.Contains(nonbasicID) {
		t.Fatal("Spider-Man did not move only the basic land from the library")
	}
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Spider-Man, Web-Slinger: Oracle 505231d8-714f-4c5b-a635-d1662bd18a78,
// printing b93628ad-5fdf-4f8f-982b-51921113d09d. Current Scryfall card and rulings
// retrieved 2026-12-23: HTTP 200, four WotC rulings (alternative costs cannot be
// combined; ordinary timing applies; return creature must be tapped at payment,
// with mana-ability tapping allowed). Sources: https://api.scryfall.com/cards/b93628ad-5fdf-4f8f-982b-51921113d09d
// and https://api.scryfall.com/cards/b93628ad-5fdf-4f8f-982b-51921113d09d/rulings.
// Complete responses retained under .cardwork/sources/web-slinging/b93628ad-5fdf-4f8f-982b-51921113d09d-{card,rulings}.json.
// Official WotC CR effective 2026-09-25 (the pinned edition),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt,
// SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca.
// Read 118.9a-d, 601.2b/f-h, 302.2, and 702.188a: its {W} web-slinging
// alternative replaces the printed mana cost and also returns one tapped
// creature you control; ordinary creature timing applies and the spell resolves.
func TestSpiderManWebSlingerWebSlingingCast(t *testing.T) {
	g, engine, cardID := castWebSlingingCard(t, "Spider-Man, Web-Slinger", "505231d8-714f-4c5b-a635-d1662bd18a78", []mana.Color{mana.C, mana.C, mana.W}, 2)
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := findWebSlingingPermanent(g, cardID)
	if permanent == nil {
		t.Fatal("Spider-Man, Web-Slinger did not enter the battlefield")
	}
	if permanent.Controller != game.Player1 || effectivePower(g, permanent) != 3 {
		t.Fatalf("Spider-Man, Web-Slinger permanent = %+v power=%d; want its 3/3 under the caster's control", permanent, effectivePower(g, permanent))
	}
	if toughness, ok := effectiveToughness(g, permanent); !ok || toughness != 3 {
		t.Fatalf("Spider-Man, Web-Slinger toughness = %d (defined=%t), want 3", toughness, ok)
	}
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Amazing Spider-Girl: Oracle 7a6c4216-7aff-41d4-8d79-bd1ac0b263ae,
// printing 794dda34-8bc5-4cb9-8460-07f93426dd34. Current Scryfall card and rulings
// retrieved 2026-12-23: HTTP 200, rulings returned an empty list. Sources:
// https://api.scryfall.com/cards/794dda34-8bc5-4cb9-8460-07f93426dd34 and
// https://api.scryfall.com/cards/794dda34-8bc5-4cb9-8460-07f93426dd34/rulings.
// Complete responses retained under .cardwork/sources/web-slinging/794dda34-8bc5-4cb9-8460-07f93426dd34-{card,rulings}.json.
// Official WotC CR effective 2026-09-25 (the pinned edition),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt,
// SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca.
// Read 118.9a-d, 601.2b/f-h, 302.2, 508.1f, 702.17b, 702.20a-b,
// and 702.188a: the spell may pay {2}{W} and return a tapped creature you
// control; flying excludes ground-only blockers and vigilance keeps her untapped.
func TestAmazingSpiderGirlWebSlingingFlyingVigilance(t *testing.T) {
	groundBlockerDef := suspendFamilyCreatureDef("Ground Blocker", 2, 2, []types.Card{types.Creature}, []color.Color{color.Green})
	suspendFamilyBlockControl(t,
		suspendFamilyCreatureDef("Ground Control Attacker", 3, 3, []types.Card{types.Creature}, []color.Color{color.Blue}),
		groundBlockerDef,
	)

	g, engine, cardID := castWebSlingingCard(t, "Amazing Spider-Girl", "7a6c4216-7aff-41d4-8d79-bd1ac0b263ae", []mana.Color{mana.C, mana.C, mana.C, mana.W, mana.W}, 2)
	engine.resolveTopOfStack(g, &TurnLog{})
	spiderGirl := findWebSlingingPermanent(g, cardID)
	if spiderGirl == nil || effectivePower(g, spiderGirl) != 5 {
		t.Fatalf("Amazing Spider-Girl after resolving = %v, want its 5/4 permanent", spiderGirl)
	}
	if toughness, ok := effectiveToughness(g, spiderGirl); !ok || toughness != 4 {
		t.Fatalf("Amazing Spider-Girl toughness = %d (defined=%t), want 4", toughness, ok)
	}
	spiderGirl.SummoningSick = false
	suspendFamilyDeclareAttacks(t, g, engine, game.Player1, game.Player2, spiderGirl)
	if spiderGirl.Tapped {
		t.Fatal("Amazing Spider-Girl was tapped after attacking despite vigilance")
	}
	blocker := addCombatPermanent(g, game.Player2, groundBlockerDef)
	if suspendFamilyDeclareBlocks(g, engine, game.Player2, game.BlockDeclaration{
		Blocker: blocker.ObjectID, Blocking: spiderGirl.ObjectID,
	}) {
		t.Fatal("a ground creature blocked Amazing Spider-Girl despite flying")
	}
}
