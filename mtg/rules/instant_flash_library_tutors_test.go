package rules

// Source review: Mystical Teachings, pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 81d72511-88b4-45ec-a5a9-e722caf55577, printing
// 3f88eacf-5c7b-4a35-86f0-af3b0516d4c2: {3}{U}, Instant; exact Oracle text
// "Search your library for an instant card or a card with flash, reveal it,
// put it into your hand, then shuffle.\nFlashback {5}{B} (You may cast this
// card from your graveyard for its flashback cost. Then exile it.)" Scryfall
// rulings at https://api.scryfall.com/cards/3f88eacf-5c7b-4a35-86f0-af3b0516d4c2/rulings
// were retrieved 2026-12-27; all six WotC rulings were read. They define
// flashback as a graveyard alternative-cost permission and an exile replacement
// whenever the spell leaves the stack; require ordinary instant timing and
// normal cost-increase/reduction order; retain printed mana value; and confirm
// the exile result regardless of resolution, countering, or another stack exit.
// They also allow a card put into the graveyard without being cast, and note
// that a card entering the graveyard during its controller's turn can be cast
// before another player acts.
// Official Wizards Comprehensive Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 304.1, 401.2, 601.2a-b,f-h, 608.2, 701.20a-b, 701.23a-b,e, 701.24a,
// 702.8a, 702.34a, and 712.6a. They require searching the hidden library for
// matching instant/flash cards (a qualified search may find none), showing the
// chosen card to all players without moving it, moving it to hand before
// randomizing the library, and using only an MDFC's front-face characteristics
// while it is in a library.

// Source review: Waterlogged Teachings // Inundated Archive, pinned Oracle
// corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID e6ad1be9-f13d-4590-b3db-e2d0fff46f03, printing
// 060f9675-4921-4cbb-bae2-54c85c679fd4: front {3}{U/B} Instant with exact
// Oracle text "Search your library for an instant card or a card with flash,
// reveal it, put it into your hand, then shuffle."; back Inundated Archive,
// Land, with "This land enters tapped.\n{T}: Add {U} or {B}." Scryfall
// rulings at https://api.scryfall.com/cards/060f9675-4921-4cbb-bae2-54c85c679fd4/rulings
// were retrieved 2026-12-27; all six WotC rulings were read. They specify
// face-specific legality, that a permission to play a particular modal DFC
// can permit either its spell or land face, and that a play/cast-from-a-group
// effect may use any qualifying face. They also establish front-face-only
// characteristics outside the battlefield/stack, face-specific mana value,
// and that modal DFCs cannot transform.
// Official Wizards Comprehensive Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 107.4e, 106.12, 305.1-3, 502.3, 601.2b,f-h, 605.1a, 605.3a-c,
// 614.1c-d, 614.12, 701.20a-b, 701.23a-b,e, 701.24a, 702.8a, 712.6a,e,
// and 712.9. These require either blue or black to pay the hybrid symbol;
// search for matching instant/flash cards; the land face is chosen before a
// land play and enters with that face up; its entry-tapped text is a replacement
// effect; its tap ability is a mana ability that resolves immediately and can
// add the chosen color; and it untaps in its controller's untap step.

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func TestMysticalTeachings(t *testing.T) {
	t.Run("Mystical_Teachings", func(t *testing.T) {
		def, programs := registeredTutor(t, "81d72511-88b4-45ec-a5a9-e722caf55577", "Mystical Teachings")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, programs)
		setMainPhasePriority(g, game.Player1)

		instant := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Instant find", Types: []types.Card{types.Instant},
		}})
		flash := addCardToLibrary(g, game.Player1, tutorFlashCard("Flash find"))
		sorcery := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Sorcery without flash", Types: []types.Card{types.Sorcery},
		}})
		backFaceFlash := addCardToLibrary(g, game.Player1, tutorBackFaceFlashCard())
		spell := addCardToHand(g, game.Player1, def)

		normalChoice := &tutorChoiceAgent{find: "Instant find"}
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 0, nil)) {
			t.Fatal("could not cast Mystical Teachings for {3}{U}")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("normal cast did not pay {3}{U}")
		}
		stack, ok := g.Stack.Peek()
		if !ok || stack.SourceID != spell || stack.Flashback {
			t.Fatalf("normal cast stack object = %+v, want ordinary Mystical Teachings spell", stack)
		}
		libraryVersion := g.Players[game.Player1].Library.ReorderVersion()
		agents := simPassPolicies()
		agents[game.Player1] = normalChoice
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		assertTutorSearchOptions(t, normalChoice, []string{"Flash find", "Instant find"})
		if !g.Players[game.Player1].Hand.Contains(instant) ||
			g.Players[game.Player1].Library.Contains(instant) ||
			!g.Players[game.Player1].Library.Contains(flash) ||
			!g.Players[game.Player1].Library.Contains(sorcery) ||
			!g.Players[game.Player1].Library.Contains(backFaceFlash) {
			t.Fatal("normal tutor did not move only the chosen instant to hand")
		}
		if !tutorCardRevealed(g, instant) {
			t.Fatal("the chosen instant was not revealed")
		}
		if got := g.Players[game.Player1].Library.ReorderVersion(); got != libraryVersion+1 {
			t.Fatalf("normal tutor shuffle version = %d, want %d", got, libraryVersion+1)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spell) {
			t.Fatal("normally cast Mystical Teachings did not go to its owner's graveyard")
		}

		setMainPhasePriority(g, game.Player1)
		flashbackChoice := &tutorChoiceAgent{find: "Flash find"}
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(spell, zone.Graveyard, nil, 0, nil)) {
			t.Fatal("could not cast Mystical Teachings from its graveyard for {5}{B}")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("flashback cast did not pay {5}{B}")
		}
		stack, ok = g.Stack.Peek()
		if !ok || stack.SourceID != spell || !stack.Flashback {
			t.Fatalf("flashback stack object = %+v, want flashback Mystical Teachings spell", stack)
		}
		libraryVersion = g.Players[game.Player1].Library.ReorderVersion()
		agents = simPassPolicies()
		agents[game.Player1] = flashbackChoice
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		assertTutorSearchOptions(t, flashbackChoice, []string{"Flash find"})
		if !g.Players[game.Player1].Hand.Contains(flash) ||
			g.Players[game.Player1].Library.Contains(flash) ||
			!tutorCardRevealed(g, flash) {
			t.Fatal("flashback tutor did not reveal and move the flash card to hand")
		}
		if got := g.Players[game.Player1].Library.ReorderVersion(); got != libraryVersion+1 {
			t.Fatalf("flashback tutor shuffle version = %d, want %d", got, libraryVersion+1)
		}
		if !g.Players[game.Player1].Exile.Contains(spell) ||
			g.Players[game.Player1].Graveyard.Contains(spell) {
			t.Fatal("resolved flashback Mystical Teachings was not exiled")
		}
	})
}

func TestWaterloggedTeachings(t *testing.T) {
	t.Run("Waterlogged_Teachings", func(t *testing.T) {
		def, programs := registeredTutor(
			t, "e6ad1be9-f13d-4590-b3db-e2d0fff46f03",
			"Waterlogged Teachings",
		)
		if def.CardFace.Name != "Waterlogged Teachings" ||
			def.Back.Val.Name != "Inundated Archive" {
			t.Fatalf("modal DFC faces = %q // %q, want Waterlogged Teachings // Inundated Archive",
				def.CardFace.Name, def.Back.Val.Name)
		}
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, programs)
		setMainPhasePriority(g, game.Player1)

		instant := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Instant find", Types: []types.Card{types.Instant},
		}})
		flash := addCardToLibrary(g, game.Player1, tutorFlashCard("Flash find"))
		spell := addCardToHand(g, game.Player1, def)
		spellChoice := &tutorChoiceAgent{find: "Flash find"}

		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpellFace(spell, game.FaceFront, nil, 0, nil)) {
			t.Fatal("could not cast Waterlogged Teachings front face paying the {U/B} half with black mana")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("front-face cast did not pay {3}{B}")
		}
		stack, ok := g.Stack.Peek()
		if !ok || stack.SourceID != spell || stack.Face != game.FaceFront {
			t.Fatalf("front spell stack object = %+v, want Waterlogged Teachings", stack)
		}
		libraryVersion := g.Players[game.Player1].Library.ReorderVersion()
		agents := simPassPolicies()
		agents[game.Player1] = spellChoice
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		assertTutorSearchOptions(t, spellChoice, []string{"Flash find", "Instant find"})
		if !g.Players[game.Player1].Hand.Contains(flash) ||
			g.Players[game.Player1].Library.Contains(flash) ||
			!g.Players[game.Player1].Library.Contains(instant) ||
			!tutorCardRevealed(g, flash) {
			t.Fatal("Waterlogged Teachings did not reveal and move the chosen flash card to hand")
		}
		if got := g.Players[game.Player1].Library.ReorderVersion(); got != libraryVersion+1 {
			t.Fatalf("front-face tutor shuffle version = %d, want %d", got, libraryVersion+1)
		}

		landCard := addCardToHand(g, game.Player1, def)
		if !engine.applyAction(g, game.Player1, action.PlayLandFace(landCard, game.FaceBack)) {
			t.Fatal("could not play Inundated Archive as the land for the turn")
		}
		if len(g.Battlefield) != 1 {
			t.Fatalf("battlefield has %d permanents after land play, want one", len(g.Battlefield))
		}
		land := g.Battlefield[0]
		if land.CardInstanceID != landCard || land.Face != game.FaceBack ||
			!land.Tapped || !permanentHasType(g, land, types.Land) {
			t.Fatalf("played permanent = %+v, want tapped Inundated Archive land face", land)
		}

		// Run the next beginning phase through the Engine so the land's printed
		// enters-tapped replacement is followed by its ordinary untap step.
		g.Turn.TurnNumber++
		engine.beginningPhase(g, simPassPolicies(), &TurnLog{}, true)
		if land.Tapped {
			t.Fatal("Inundated Archive did not untap during its controller's next untap step")
		}
		setMainPhasePriority(g, game.Player1)
		manaChoice := &tutorChoiceAgent{manaIndex: 1}
		agents = simPassPolicies()
		agents[game.Player1] = manaChoice
		log := &TurnLog{}
		if !engine.applyActionWithChoices(
			g, game.Player1, action.ActivateAbility(land.ObjectID, 0, nil, 0), agents, log,
		) {
			t.Fatal("could not activate Inundated Archive's {T}: add {U} or {B} mana ability")
		}
		if !land.Tapped || g.Players[game.Player1].ManaPool.Amount(mana.B) != 1 ||
			g.Players[game.Player1].ManaPool.Amount(mana.U) != 0 {
			t.Fatalf("mana ability result: tapped=%v pool=%v, want tapped and one black mana", land.Tapped, g.Players[game.Player1].ManaPool)
		}
		if !slices.Equal(manaChoice.manaOptions, []string{"U", "B"}) {
			t.Fatalf("mana choice options = %v, want [U B]", manaChoice.manaOptions)
		}
	})
}

type tutorChoiceAgent struct {
	find          string
	searchOptions [][]string
	manaIndex     int
	manaOptions   []string
}

func (a *tutorChoiceAgent) ChooseAction(_ PlayerObservation, _ []action.Action) action.Action {
	return action.Pass()
}

func (a *tutorChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceSearch {
		labels := make([]string, 0, len(request.Options))
		chosen := -1
		for _, option := range request.Options {
			labels = append(labels, option.Label)
			if option.Label == a.find {
				chosen = option.Index
			}
		}
		a.searchOptions = append(a.searchOptions, labels)
		if chosen >= 0 {
			return []int{chosen}
		}
		return nil
	}
	if request.Kind == game.ChoiceResolution && request.Prompt == "Choose a color" {
		a.manaOptions = make([]string, 0, len(request.Options))
		for _, option := range request.Options {
			a.manaOptions = append(a.manaOptions, option.Label)
		}
		return []int{a.manaIndex}
	}
	return request.DefaultSelection
}

func registeredTutor(t *testing.T, oracleID, name string) (*game.CardDef, cardprogram.Catalog) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup exact %s Oracle identity: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}
	return def, registry.Programs()
}

func tutorFlashCard(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:  name,
		Types: []types.Card{types.Creature},
		StaticAbilities: []game.StaticAbility{{
			KeywordAbilities: []game.KeywordAbility{game.SimpleKeyword{Kind: game.Flash}},
		}},
	}}
}

func tutorBackFaceFlashCard() *game.CardDef {
	return &game.CardDef{
		CardFace: game.CardFace{
			Name:  "Sorcery // Back-face flash",
			Types: []types.Card{types.Sorcery},
		},
		Layout: game.LayoutModalDFC,
		Back: opt.Val(game.CardFace{
			Name:  "Back-face flash",
			Types: []types.Card{types.Creature},
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{game.SimpleKeyword{Kind: game.Flash}},
			}},
		}),
	}
}

func assertTutorSearchOptions(t *testing.T, agent *tutorChoiceAgent, want []string) {
	t.Helper()
	if len(agent.searchOptions) != 1 {
		t.Fatalf("search choice count = %d, want one", len(agent.searchOptions))
	}
	got := slices.Clone(agent.searchOptions[0])
	want = slices.Clone(want)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("search options = %v, want %v", got, want)
	}
}

func tutorCardRevealed(g *game.Game, card game.ObjectID) bool {
	for _, event := range g.Events {
		if event.Kind == game.EventCardRevealed && event.CardID == card {
			return true
		}
	}
	return false
}
