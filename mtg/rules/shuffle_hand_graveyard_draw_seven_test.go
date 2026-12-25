package rules

// Source review: Echo of Eons, pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 23d3e5fe-3f82-44cf-91a1-6646a12a0255, printing
// ff590af2-2d6c-4f16-a9b8-1a6dab6e9ad5: {4}{U}{U} Sorcery; exact Oracle text
// "Each player shuffles their hand and graveyard into their library, then
// draws seven cards.\nFlashback {2}{U} (You may cast this card from your
// graveyard for its flashback cost. Then exile it.)" Scryfall rulings retrieved 2026-12-25
// from https://api.scryfall.com/cards/ff590af2-2d6c-4f16-a9b8-1a6dab6e9ad5/rulings;
// all 7 WotC rulings retained in
// .cardwork/source-review-38/echo-of-eons-rulings.json. They specify flashback's
// alternative cost, timing (including casting before others act if it enters
// the graveyard during your turn) and exile-on-any-stack-exit; casting is
// allowed even if the card entered the graveyard without being cast; the cost
// order, cost reduction and mana value; and that Echo isn't put into its
// graveyard until after its effect resolves, so it cannot shuffle itself in.
// Source review: Timetwister, same pinned corpus, Oracle ID
// c823e687-6311-4c99-974b-fd77d204141a, printing
// fbee1e10-0b8c-44ea-b0e5-44cdd0bfcd76: {2}{U} Sorcery; "Each player shuffles
// their hand and graveyard into their library, then draws seven cards. (Then
// put Timetwister into its owner's graveyard.)" Its one WotC ruling, retrieved
// 2026-12-25 from
// https://api.scryfall.com/cards/fbee1e10-0b8c-44ea-b0e5-44cdd0bfcd76/rulings,
// is retained in .cardwork/source-review-38/timetwister-rulings.json and says
// it enters its owner's graveyard only after resolution, not during its own
// shuffle.
// Both rulings responses were read in full before design. The official
// Comprehensive Rules edition effective 2026-09-25 matches the pinned
// corpus's rules_edition; official TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt,
// SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca,
// retained in .cardwork/source-review-38/MagicCompRules-20260925.txt.
// Read 121.1-.2c (draws are individual and multiple players draw APNAP),
// 400.1-3 and 400.12 (each player owns their hand/graveyard/library and
// zone-shuffle wording affects every card), 401.2 (library is face down and
// players cannot look at or change its order),
// 404.1 (resolving instants/sorceries enter graveyard after resolving),
// 601.2b,f-h and 702.34a (flashback alternative casting/payment/exile),
// and 701.24a,c,d (randomize; shuffle even when no or zero objects move).

// Source review: Game Plan, pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 02746b0e-3ef9-46c0-9517-6c52c2905d0b, printing
// bc068891-c251-4eee-b5ca-342d9df33bdc: {5}{U} Sorcery; exact Oracle text
// "Assist (Another player can pay up to {5} of this spell's cost.)\nEach
// player shuffles their hand and graveyard into their library, then draws
// seven cards. Exile Game Plan." Full rulings response retrieved 2026-12-25
// from https://api.scryfall.com/cards/bc068891-c251-4eee-b5ca-342d9df33bdc/rulings
// is retained in
// .cardwork/source-review-select-63de576f-3e44-425f-bf7f-55767489d34e-39/game-plan-rulings.json;
// it contains four WotC rulings (2018-06-08): targets precede helper choice,
// Assist pays generic mana only, color-flexible mana does not make colored
// costs generic, and the helper limit follows the actual modified generic cost.
// Official Wizards Comprehensive Rules effective 2026-09-25 (the pinned
// corpus edition), TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt,
// SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca,
// retained in
// .cardwork/source-review-select-63de576f-3e44-425f-bf7f-55767489d34e-39/MagicCompRules-20260925.txt.
// Read 307.1 and 601.2a-i (sorcery timing, cast, locked total cost and paying
// it); 702.132a (helper mana window and generic-only contribution); 121.1-.2c
// (individual draws and APNAP order); 400.1-3, 400.12, 401.2 (each player's
// zones, all cards in a shuffled zone, and hidden library order); 404.1 and
// 608.2m-n (a resolving spell continues after leaving the stack and ordinarily
// goes to its owner's graveyard after finishing); and 701.24a,c,d
// (randomization, including an empty set). These require each player's hand
// and graveyard to be shuffled before seven individual draws, preserve the
// colored cost for the caster under Assist, and exile this resolving spell
// only after its effect.

// Source review: Time Reversal, pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 9a63f6fc-dcf8-4529-a598-ca3d511f29e2, printing
// 2d6500a1-5aea-4b83-b4dc-560fe547590d: {3}{U}{U} Sorcery; exact Oracle text
// "Each player shuffles their hand and graveyard into their library, then
// draws seven cards. Exile Time Reversal." Full rulings response retrieved
// 2026-12-25 from
// https://api.scryfall.com/cards/2d6500a1-5aea-4b83-b4dc-560fe547590d/rulings
// is retained in
// .cardwork/source-review-select-63de576f-3e44-425f-bf7f-55767489d34e-39/time-reversal-rulings.json
// and returned an empty list. The same verified official Wizards CR edition,
// URL, SHA-256, and retained local path above were read for 307.1, 601.2a-i,
// 121.1-.2c, 400.1-3, 400.12, 401.2, 404.1, 608.2m-n, and 701.24a,c,d. They
// require all players' hands and graveyards to enter their respective
// randomized libraries before each player draws seven cards; this sorcery
// stays on the stack until its instructions finish, then its printed exile
// instruction overrides the ordinary graveyard destination.

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

var shuffleDrawPlayers = [game.NumPlayers]game.PlayerID{
	game.Player1, game.Player2, game.Player3, game.Player4,
}

type shuffleDrawFixture struct {
	hand      id.ID
	graveyard id.ID
}

func addShuffleDrawFixture(g *game.Game, player game.PlayerID, libraryCards int) shuffleDrawFixture {
	fixture := shuffleDrawFixture{
		hand: addCardToHand(g, player, &game.CardDef{CardFace: game.CardFace{
			Name: fmt.Sprintf("Hand card for player %d", player),
		}}),
		graveyard: addCardToGraveyard(g, player, &game.CardDef{CardFace: game.CardFace{
			Name: fmt.Sprintf("Graveyard card for player %d", player),
		}}),
	}
	for i := range libraryCards {
		addCardToLibrary(g, player, &game.CardDef{CardFace: game.CardFace{
			Name: fmt.Sprintf("Library card %d for player %d", i, player),
		}})
	}
	return fixture
}

func addShuffleDrawFixtures(g *game.Game, libraryCards int) [game.NumPlayers]shuffleDrawFixture {
	var fixtures [game.NumPlayers]shuffleDrawFixture
	for _, player := range shuffleDrawPlayers {
		fixtures[player] = addShuffleDrawFixture(g, player, libraryCards)
	}
	return fixtures
}

func libraryShuffleVersions(g *game.Game) [game.NumPlayers]uint64 {
	var versions [game.NumPlayers]uint64
	for _, player := range shuffleDrawPlayers {
		versions[player] = g.Players[player].Library.ReorderVersion()
	}
	return versions
}

func assertShuffleDrawResult(
	t *testing.T,
	g *game.Game,
	fixtures [game.NumPlayers]shuffleDrawFixture,
	shuffleVersions [game.NumPlayers]uint64,
	wantLibrarySize int,
) {
	t.Helper()
	for _, player := range shuffleDrawPlayers {
		state := g.Players[player]
		if got := state.Hand.Size(); got != 7 {
			t.Errorf("player %d hand size = %d, want seven draws", player, got)
		}
		if got := state.Library.Size(); got != wantLibrarySize {
			t.Errorf("player %d library size = %d, want %d after drawing seven", player, got, wantLibrarySize)
		}
		if got := state.Library.ReorderVersion(); got != shuffleVersions[player]+1 {
			t.Errorf("player %d library shuffle version = %d, want %d", player, got, shuffleVersions[player]+1)
		}
		for _, cardID := range []id.ID{fixtures[player].hand, fixtures[player].graveyard} {
			if state.Graveyard.Contains(cardID) {
				t.Errorf("player %d card %d remained in graveyard after shuffling hand and graveyard", player, cardID)
			}
			if !state.Library.Contains(cardID) && !state.Hand.Contains(cardID) {
				t.Errorf("player %d card %d was lost instead of entering library or being drawn", player, cardID)
			}
		}
	}
}

func TestEchoOfEons(t *testing.T) {
	t.Parallel()
	t.Run("FlashbackPath", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		setMainPhasePriority(g, game.Player1)

		firstFixtures := addShuffleDrawFixtures(g, 8)
		spellID := addCardToHand(g, game.Player1, authored.EchoOfEons.New())
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)
		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
			t.Fatal("could not cast Echo of Eons for its {4}{U}{U} mana cost")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatalf("normal cast left %d mana, want all six paid", g.Players[game.Player1].ManaPool.Total())
		}
		if top, ok := g.Stack.Peek(); !ok || top.Flashback {
			t.Fatalf("normal cast stack object = %+v, want ordinary cast", top)
		}

		firstShuffleVersions := libraryShuffleVersions(g)
		engine.resolveTopOfStack(g, &TurnLog{})
		assertShuffleDrawResult(t, g, firstFixtures, firstShuffleVersions, 3)
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Echo of Eons did not enter its owner's graveyard after the first resolution")
		}

		secondFixtures := addShuffleDrawFixtures(g, 0)
		g.Turn.PriorityPlayer = game.Player1
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(spellID, zone.Graveyard, nil, 0, nil)) {
			t.Fatal("could not flash back Echo of Eons for its {2}{U} cost")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatalf("flashback cast left %d mana, want all three paid", g.Players[game.Player1].ManaPool.Total())
		}
		if top, ok := g.Stack.Peek(); !ok || !top.Flashback {
			t.Fatalf("flashback stack object = %+v, want flashback cast", top)
		}

		secondShuffleVersions := libraryShuffleVersions(g)
		engine.resolveTopOfStack(g, &TurnLog{})
		assertShuffleDrawResult(t, g, secondFixtures, secondShuffleVersions, 5)
		if !g.Players[game.Player1].Exile.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) ||
			g.Players[game.Player1].Library.Contains(spellID) {
			t.Fatal("resolved flashback Echo of Eons was not exiled after its effect")
		}
	})
}

func TestTimetwister(t *testing.T) {
	t.Parallel()
	t.Run("NormalCast", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		setMainPhasePriority(g, game.Player1)

		fixtures := addShuffleDrawFixtures(g, 8)
		spellID := addCardToHand(g, game.Player1, authored.Timetwister.New())
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
			t.Fatal("could not cast Timetwister for its {2}{U} mana cost")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatalf("cast left %d mana, want all three paid", g.Players[game.Player1].ManaPool.Total())
		}
		shuffleVersions := libraryShuffleVersions(g)

		engine.resolveTopOfStack(g, &TurnLog{})
		assertShuffleDrawResult(t, g, fixtures, shuffleVersions, 3)
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Timetwister was not put into its owner's graveyard after resolving")
		}
		if g.Players[game.Player1].Library.Contains(spellID) ||
			g.Players[game.Player1].Hand.Contains(spellID) {
			t.Fatal("Timetwister was shuffled into a library before it finished resolving")
		}
	})
}

const (
	gamePlanShuffleDrawOracleID     = "02746b0e-3ef9-46c0-9517-6c52c2905d0b"
	timeReversalShuffleDrawOracleID = "9a63f6fc-dcf8-4529-a598-ca3d511f29e2"
)

func TestGamePlan(t *testing.T) {
	t.Parallel()
	t.Run("AssistCastAndResolution", func(t *testing.T) {
		def := registeredShuffleDrawSpell(t, gamePlanShuffleDrawOracleID, "Game Plan")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		setMainPhasePriority(g, game.Player1)

		fixtures := addShuffleDrawFixtures(g, 8)
		spellID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		g.Players[game.Player2].ManaPool.Add(mana.C, 5)

		agent := &gamePlanAssistChoiceAgent{}
		agents := simPassPolicies()
		agents[game.Player1], agents[game.Player2] = agent, agent
		if !engine.applyActionWithChoices(
			g, game.Player1, action.CastSpell(spellID, nil, 0, nil), agents, &TurnLog{},
		) {
			t.Fatal("Game Plan could not be cast with Player 2 paying its generic cost using Assist")
		}
		if agent.helper != game.Player2 || agent.contribution != 5 {
			t.Fatalf("Assist chose player %d and contribution %d, want Player 2 and all five generic mana",
				agent.helper, agent.contribution)
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() || !g.Players[game.Player2].ManaPool.IsEmpty() {
			t.Fatalf("Game Plan did not charge the caster's {U} and helper's {5}: caster=%v helper=%v",
				g.Players[game.Player1].ManaPool, g.Players[game.Player2].ManaPool)
		}
		if top, ok := g.Stack.Peek(); !ok || top.Kind != game.StackSpell || top.SourceID != spellID {
			t.Fatalf("cast stack object = %+v, want Game Plan spell", top)
		}

		shuffleVersions := libraryShuffleVersions(g)
		engine.resolveTopOfStack(g, &TurnLog{})
		assertShuffleDrawResult(t, g, fixtures, shuffleVersions, 3)
		if !g.Players[game.Player1].Exile.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) ||
			g.Players[game.Player1].Library.Contains(spellID) ||
			g.Players[game.Player1].Hand.Contains(spellID) {
			t.Fatal("resolved Game Plan was not exiled after shuffling every player's hand and graveyard and drawing seven")
		}
	})
}

func TestTimeReversal(t *testing.T) {
	t.Parallel()
	t.Run("CastAndResolution", func(t *testing.T) {
		def := registeredShuffleDrawSpell(t, timeReversalShuffleDrawOracleID, "Time Reversal")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		setMainPhasePriority(g, game.Player1)

		fixtures := addShuffleDrawFixtures(g, 8)
		spellID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.U, 2)
		if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
			t.Fatal("Time Reversal could not be cast for its {3}{U}{U} mana cost")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatalf("Time Reversal cast left %d mana, want all five paid", g.Players[game.Player1].ManaPool.Total())
		}
		if top, ok := g.Stack.Peek(); !ok || top.Kind != game.StackSpell || top.SourceID != spellID {
			t.Fatalf("cast stack object = %+v, want Time Reversal spell", top)
		}

		shuffleVersions := libraryShuffleVersions(g)
		engine.resolveTopOfStack(g, &TurnLog{})
		assertShuffleDrawResult(t, g, fixtures, shuffleVersions, 3)
		if !g.Players[game.Player1].Exile.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) ||
			g.Players[game.Player1].Library.Contains(spellID) ||
			g.Players[game.Player1].Hand.Contains(spellID) {
			t.Fatal("resolved Time Reversal was not exiled after shuffling every player's hand and graveyard and drawing seven")
		}
	})
}

func registeredShuffleDrawSpell(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup exact %s Oracle identity: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}
	return def
}

type gamePlanAssistChoiceAgent struct {
	simPassPolicy
	helper       game.PlayerID
	contribution int
}

func (a *gamePlanAssistChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	switch request.Prompt {
	case assistPlayerPrompt:
		for _, option := range request.Options {
			for _, target := range option.Targets {
				if target.Kind == game.TargetPlayer && target.PlayerID == game.Player2 {
					a.helper = target.PlayerID
					return []int{option.Index}
				}
			}
		}
	case assistContributionPrompt:
		if request.Player != game.Player2 {
			return request.DefaultSelection
		}
		a.contribution = request.NumberRange.Val.Maximum.Val
		return []int{a.contribution}
	}
	return request.DefaultSelection
}
