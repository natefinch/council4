package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// New Generation's Technique Oracle ID e7ae3ee7-824f-4dcb-8f28-7de99e4d8c3e,
// TMT #126 printing f1616a07-e4a1-4574-b341-d6b31d76b3c5. The current Scryfall
// record retrieved 2026-12-26 matched the pinned identity and exact Oracle:
// "Sneak {2}{G} (You may cast this spell for {2}{G} if you also return an
// unblocked attacker you control to hand during the declare blockers step.)
// Search your library for up to two basic land cards, put them onto the
// battlefield tapped, then shuffle." Its rulings URI
// https://api.scryfall.com/cards/f1616a07-e4a1-4574-b341-d6b31d76b3c5/rulings
// returned three WotC rulings (has_more=false), all dated 2026-01-27; the
// applicable ruling places Sneak during the declare blockers step after the
// opponent decides whether to block, while the other two concern creature
// spells and do not apply to this sorcery. The official WotC rules page
// https://magic.wizards.com/en/rules linked MagicCompRules 20261106.txt,
// effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 117.1a, 118.9a,c, 307.1, 509.1h, 601.2b/f-h, and 702.190a for Sneak's
// declare-blockers timing, unblocked-attacker return, and alternative payment;
// 701.23a,b,e and 701.24a-b govern searching up to two quality-matching lands,
// not revealing them, and shuffling; 110.5b requires those lands to enter
// tapped as stated.
func TestNewGenerationsTechniqueSneaksAndSearchesTappedBasics(t *testing.T) {
	t.Run("New Generation's Technique", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("e7ae3ee7-824f-4dcb-8f28-7de99e4d8c3e")
		if err != nil {
			t.Fatalf("exact New Generation's Technique registry lookup failed: %v", err)
		}
		if def.Name != "New Generation's Technique" {
			t.Fatalf("Oracle ID returned %q, want New Generation's Technique", def.Name)
		}

		fixture := newSneakFixture(t)
		basicForest := addCardToLibrary(fixture.game, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Basic Forest", Types: []types.Card{types.Land},
			Supertypes: []types.Super{types.Basic}, Subtypes: []types.Sub{types.Forest},
		}})
		basicIsland := addCardToLibrary(fixture.game, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Basic Island", Types: []types.Card{types.Land},
			Supertypes: []types.Super{types.Basic}, Subtypes: []types.Sub{types.Island},
		}})
		nonbasicForest := addCardToLibrary(fixture.game, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Nonbasic Forest", Types: []types.Card{types.Land}, Subtypes: []types.Sub{types.Forest},
		}})
		spellID := addCardToHand(fixture.game, game.Player1, def)
		fixture.game.Players[game.Player1].ManaPool.Add(mana.C, 2)
		fixture.game.Players[game.Player1].ManaPool.Add(mana.G, 1)

		agent := &newGenerationsTechniqueAgent{
			sneakAgent: sneakAgent{cost: "Sneak"},
			t:          t,
		}
		policies := [game.NumPlayers]PlayerAgent{game.Player1: agent}
		cast := action.CastSpell(spellID, nil, 0, nil)
		if !actionsContain(fixture.engine.legalActions(fixture.game, game.Player1), cast) {
			t.Fatal("Sneak cast was not legal during the declare blockers step")
		}
		if !fixture.engine.applyActionWithChoices(fixture.game, game.Player1, cast, policies, &TurnLog{}) {
			t.Fatal("New Generation's Technique could not be cast for its Sneak cost")
		}
		fixture.assertAttackerReturned(t)
		if got := fixture.game.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana left after paying {2}{G} Sneak cost = %d, want 0", got)
		}
		spell, ok := fixture.game.Stack.Peek()
		if !ok || spell.SourceID != spellID || !spell.Sneaked {
			t.Fatalf("stack object = %+v, want New Generation's Technique cast for Sneak", spell)
		}

		shuffleVersion := fixture.game.Players[game.Player1].Library.ReorderVersion()
		fixture.engine.resolveTopOfStackWithChoices(fixture.game, policies, &TurnLog{})
		if len(agent.searches) != 1 {
			t.Fatalf("search requests = %d, want one up-to-two basic-land choice", len(agent.searches))
		}
		if !fixture.game.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved New Generation's Technique did not go to its owner's graveyard")
		}
		if fixture.game.Players[game.Player1].Library.ReorderVersion() != shuffleVersion+1 {
			t.Fatal("New Generation's Technique did not shuffle its library once after searching")
		}

		entered := 0
		for _, basic := range []game.ObjectID{basicForest, basicIsland} {
			permanent := permanentForCard(fixture.game, basic)
			if permanent == nil {
				if !fixture.game.Players[game.Player1].Library.Contains(basic) {
					t.Fatalf("unselected basic land %v left the library", basic)
				}
				continue
			}
			entered++
			if permanent.Controller != game.Player1 || !permanent.Tapped {
				t.Fatalf("searched basic permanent = %+v, want controlled by Player1 and tapped", permanent)
			}
		}
		if entered != 1 {
			t.Fatalf("basic lands entering = %d, want the chosen one of up to two", entered)
		}
		if !fixture.game.Players[game.Player1].Library.Contains(nonbasicForest) {
			t.Fatal("search selected a nonbasic land")
		}
		for _, event := range fixture.game.Events {
			if event.Kind == game.EventCardRevealed &&
				(event.CardID == basicForest || event.CardID == basicIsland || event.CardID == nonbasicForest) {
				t.Fatal("New Generation's Technique revealed a card it found")
			}
		}
	})
}

type newGenerationsTechniqueAgent struct {
	sneakAgent
	t        *testing.T
	searches []game.ChoiceRequest
}

func (a *newGenerationsTechniqueAgent) ChooseChoice(obs PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceSearch {
		a.searches = append(a.searches, request)
		if request.MinChoices != 0 || request.MaxChoices != 2 || len(request.Options) != 2 {
			a.t.Fatalf("basic-land search request = %+v, want zero-to-two choices among two basics", request)
		}
		return []int{request.Options[1].Index}
	}
	return a.sneakAgent.ChooseChoice(obs, request)
}
