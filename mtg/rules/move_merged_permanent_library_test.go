package rules

import (
	"reflect"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Wizards' 2026-11-06 Comprehensive Rules, linked at
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// CR 400.7, 401.2-5, 713.8/8a/8c, and 731.3/3a/3c: one permanent leaves,
// its components become new objects at the instructed end of the library,
// and the owner may order them without revealing that order. The WotC rulings
// on Misleading Motes (printing 4c6c7a43-c3d1-450e-834a-54e1b9def1cd,
// 2023-09-01) and Uncharted Voyage (e0846820-e595-4743-8a28-29c57d728677,
// 2024-11-08), read at https://api.scryfall.com/cards/{printing}/rulings,
// confirm that the selected end applies to every card of the melded target.
func TestMoveMergedPermanentToLibrary(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bottom bool
	}{
		{name: "Top"},
		{name: "Bottom", bottom: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := func(reverse bool) ([]game.Event, TurnLog) {
				g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
				owner := game.Player3
				oldBottom := addCardToLibraryNamed(g, owner, "Old bottom")
				oldTop := addCardToLibraryNamed(g, owner, "Old top")
				reorderVersion := g.Players[owner].Library.ReorderVersion()
				target, lower := libraryPlacementMergedPermanent(g, owner)
				target.Controller = game.Player2
				addCombatPermanent(g, owner, &game.CardDef{CardFace: game.CardFace{
					Name: "Reveal only the library top", Types: []types.Card{types.Enchantment},
					StaticAbilities: []game.StaticAbility{game.PlayWithTopCardRevealedStaticBody},
				}})
				resolveMove := game.MovePermanent{
					Object: game.TargetPermanentReference(0), Destination: zone.Library, LibraryBottom: tc.bottom,
				}
				addEffectSpellToStack(g, game.Player1, resolveMove, []game.Target{game.PermanentTarget(target.ObjectID)})
				wantArrivals := []id.ID{lower, target.CardInstanceID}
				if tc.bottom {
					slices.Reverse(wantArrivals)
				}
				asked := 0
				agents := [game.NumPlayers]PlayerAgent{}
				for seat := range agents {
					agents[seat] = miraclePolicy(func(obs PlayerObservation, req game.ChoiceRequest) []int {
						asked++
						if game.PlayerID(seat) != owner || req.Player != owner || obs.Player != owner ||
							req.Kind != game.ChoiceOrder || !req.Private || req.MinChoices != 2 || req.MaxChoices != 2 {
							t.Fatalf("unexpected ordering request at seat %d: %+v", seat, req)
						}
						var offered []id.ID
						for _, option := range req.Options {
							if !option.Card.Exists || option.Card.Val.Name == "" {
								t.Fatal("owner cannot identify an arriving component")
							}
							offered = append(offered, option.Card.Val.CardID)
						}
						if !slices.Equal(offered, wantArrivals) {
							t.Fatalf("options = %v, want %v", offered, wantArrivals)
						}
						other := NewObservation(g, game.Player1)
						top, revealed := other.LibraryTopRevealed(owner)
						if len(other.LibraryLookable(owner)) != 0 || revealed != tc.bottom ||
							(revealed && top.CardInstanceID != oldTop) {
							t.Fatal("opponent saw a provisional order, or lost the unchanged public top")
						}
						if other.PlayerState(owner).LibrarySize != 4 || len(other.Battlefield()) != 1 {
							t.Fatal("order was requested before both components left the battlefield")
						}
						if reverse {
							return []int{1, 0}
						}
						return req.DefaultSelection
					})
				}
				log := TurnLog{}
				NewEngine(nil).resolveTopOfStackWithChoices(g, agents, &log)
				if asked != 1 || len(log.Choices) != 0 {
					t.Fatalf("expected one private request only; got %d requests, public choices %+v", asked, log.Choices)
				}
				for _, entry := range log.Entries {
					if entry.Kind == TurnLogEntryChoice {
						t.Fatal("private order was written to the chronological log")
					}
				}
				want := slices.Clone(wantArrivals)
				if reverse {
					slices.Reverse(want)
				}
				if tc.bottom {
					want = append([]id.ID{oldTop, oldBottom}, want...)
				} else {
					want = append(want, oldTop, oldBottom)
				}
				if got := g.Players[owner].Library.All(); !slices.Equal(got, want) {
					t.Fatalf("library = %v, want %v", got, want)
				}
				if g.Players[owner].Library.ReorderVersion() != reorderVersion {
					t.Fatal("placing the components invalidated existing library-order knowledge as if it were shuffled")
				}
				top, revealed := NewObservation(g, game.Player2).LibraryTopRevealed(owner)
				if !revealed || top.CardInstanceID != want[0] {
					t.Fatal("the permanent that reveals the top card did not reveal the final top")
				}
				var batch id.ID
				var moved []id.ID
				for _, event := range g.Events {
					if event.Kind != game.EventZoneChanged || event.FromZone != zone.Battlefield {
						continue
					}
					card, ok := g.GetCardInstance(event.CardID)
					if !ok || card.ZoneVersion != 1 || event.CardZoneVersion != card.ZoneVersion ||
						event.Player != owner || event.ToZone != zone.Library || event.SimultaneousID == 0 ||
						(batch != 0 && batch != event.SimultaneousID) {
						t.Fatalf("incorrect or repeated component transition: %+v", event)
					}
					batch = event.SimultaneousID
					moved = append(moved, event.CardID)
				}
				if !slices.Equal(moved, []id.ID{target.CardInstanceID, lower}) {
					t.Fatalf("wrong component events in commit order: %v", moved)
				}
				return g.Events, log
			}
			defaultEvents, defaultLog := run(false)
			reversedEvents, reversedLog := run(true)
			if !reflect.DeepEqual(defaultEvents, reversedEvents) || !reflect.DeepEqual(defaultLog, reversedLog) {
				t.Fatal("the public event stream or turn log depends on the secret permutation")
			}
		})
	}
}

func TestMoveMergedPermanentToLibraryCommanderRedirect(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	const owner = game.Player3
	target, lower := libraryPlacementMergedPermanent(g, owner)
	trackCommanderID(g, owner, lower)
	addEffectSpellToStack(g, game.Player1, game.MovePermanent{
		Object: game.TargetPermanentReference(0), Destination: zone.Library,
	}, []game.Target{game.PermanentTarget(target.ObjectID)})
	choices := 0
	agents := [game.NumPlayers]PlayerAgent{owner: miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
		choices++
		if req.Kind == game.ChoiceOrder || !req.Subject.Exists || req.Subject.Val.CardID != lower {
			t.Fatalf("redirected lower component should not be offered for ordering: %+v", req)
		}
		return req.DefaultSelection
	})}
	NewEngine(nil).resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if choices != 1 || !g.Players[owner].CommandZone.Contains(lower) ||
		!slices.Equal(g.Players[owner].Library.All(), []id.ID{target.CardInstanceID}) {
		t.Fatal("the command-zone replacement did not leave exactly one library arrival")
	}
}

func libraryPlacementMergedPermanent(g *game.Game, owner game.PlayerID) (*game.Permanent, id.ID) {
	target := addCombatCreaturePermanent(g, owner)
	lower := addCardToHand(g, owner, vanillaCreature("Lower component", 2, 2))
	g.Players[owner].Hand.Remove(lower)
	target.MergedCards = []game.MergedCard{{CardInstanceID: lower, Owner: owner}}
	return target, lower
}
