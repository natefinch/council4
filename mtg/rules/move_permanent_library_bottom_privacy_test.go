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

// Two different private permutations must produce identical public logs and
// events. Each owner's decision sees only its own arrivals from the completed
// batch, including separate physical cards from a merged permanent (CR 731.3)
// but not a commander redirected by CR 903.9b or a token (CR 401.4, 111.7).
func TestMovePermanentLibraryBottomPrivateBatch(t *testing.T) {
	run := func(reverse bool) ([]game.Event, TurnLog) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		g.Turn.ActivePlayer = game.Player2
		p3Top := addCardToLibraryNamed(g, game.Player3, "Undisturbed top")
		merged := addCombatCreaturePermanent(g, game.Player3)
		lower := addCardToHand(g, game.Player3, g.CardInstances[merged.CardInstanceID].Def)
		g.Players[game.Player3].Hand.Remove(lower)
		merged.MergedCards = []game.MergedCard{{CardInstanceID: lower, Owner: game.Player3}}
		token := addTokenCreaturePermanent(g, game.Player3, "Token")
		stolen := addCombatCreaturePermanent(g, game.Player2)
		stolen.Controller = game.Player1
		second := addCombatCreaturePermanent(g, game.Player2)
		commander := addCombatCreaturePermanent(g, game.Player2)
		trackCommanderID(g, game.Player2, commander.CardInstanceID)
		addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Reveal only the library top", Types: []types.Card{types.Enchantment},
			StaticAbilities: []game.StaticAbility{game.PlayWithTopCardRevealedStaticBody},
		}})
		addEffectSpellToStack(g, game.Player1, massCreatureLibraryBottomMode().Sequence[0].Primitive, nil)

		wantByOwner := [game.NumPlayers][]id.ID{
			game.Player2: {stolen.CardInstanceID, second.CardInstanceID},
			game.Player3: {merged.CardInstanceID, lower},
		}
		var asked []game.PlayerID
		var agents [game.NumPlayers]PlayerAgent
		for seat := range agents {
			owner := game.PlayerID(seat)
			agents[seat] = miraclePolicy(func(obs PlayerObservation, req game.ChoiceRequest) []int {
				if req.Kind != game.ChoiceOrder {
					return req.DefaultSelection // Commander replacement keeps its ordinary public decision.
				}
				asked = append(asked, owner)
				if req.Player != owner || obs.Player != owner || !req.Private {
					t.Fatalf("seat %v received the wrong or non-private request: %+v", owner, req)
				}
				var offered []id.ID
				for _, option := range req.Options {
					if !option.Card.Exists || option.Card.Val.Name == "" {
						t.Fatalf("owner received an unidentified arrival: %+v", option)
					}
					offered = append(offered, option.Card.Val.CardID)
				}
				if !slices.Equal(offered, wantByOwner[owner]) {
					t.Fatalf("seat %v offered %v, want %v", owner, offered, wantByOwner[owner])
				}
				if len(obs.Battlefield()) != 1 || len(obs.CommandZone(game.Player2)) != 1 ||
					obs.PlayerState(game.Player2).LibrarySize != 2 {
					t.Fatal("owner order was requested before the entire simultaneous move and redirect committed")
				}
				for _, seat := range []game.PlayerID{game.Player2, game.Player3} {
					if _, ok := obs.LibraryTopRevealed(seat); ok || len(obs.LibraryLookable(seat)) != 0 {
						t.Fatalf("seat %v observed a provisional order for library %v", owner, seat)
					}
				}

				if reverse {
					return []int{1, 0}
				}
				return req.DefaultSelection
			})
		}

		engine := NewEngine(nil)
		log := TurnLog{}
		engine.resolveTopOfStackWithChoices(g, agents, &log)
		if !slices.Equal(asked, []game.PlayerID{game.Player2, game.Player3}) {
			t.Fatalf("ordering seats = %v, want owners in APNAP order", asked)
		}
		if len(log.Choices) != 1 || log.Choices[0].Request.Subject.Val.CardID != commander.CardInstanceID {
			t.Fatalf("only the commander replacement belongs in the public choice log: %+v", log.Choices)
		}
		if !g.Players[game.Player3].Library.Contains(token.ObjectID) {
			t.Fatal("token did not change zones with the batch")
		}
		engine.applyStateBasedActions(g)
		for _, owner := range asked {
			want := slices.Clone(wantByOwner[owner])
			if reverse {
				slices.Reverse(want)
			}
			if owner == game.Player3 {
				want = append([]id.ID{p3Top}, want...)
			}
			if got := g.Players[owner].Library.All(); !slices.Equal(got, want) {
				t.Fatalf("seat %v library = %v, want %v", owner, got, want)
			}
		}
		top, _ := g.Players[game.Player2].Library.Top()
		visibleTop, ok := NewObservation(g, game.Player1).LibraryTopRevealed(game.Player2)
		if !ok || visibleTop.CardInstanceID != top {
			t.Fatal("the legitimate final top reveal did not resume after the order was applied")
		}

		var batch id.ID
		var physical []id.ID
		var n int
		for _, event := range g.Events {
			if event.Kind != game.EventZoneChanged || event.FromZone != zone.Battlefield {
				continue
			}
			n++
			if batch == 0 {
				batch = event.SimultaneousID
			}
			if batch == 0 || event.SimultaneousID != batch {
				t.Fatal("departures, including replaced and component moves, must share one batch")
			}
			if card, ok := g.GetCardInstance(event.CardID); ok {
				physical = append(physical, event.CardID)
				if event.CardZoneVersion != 1 || event.CardZoneVersion != card.ZoneVersion {
					t.Fatalf("card %v should change identity once, not again when ordered: %+v", card.ID, event)
				}
			}
		}
		if n != 6 || !slices.Equal(physical, []id.ID{merged.CardInstanceID, lower, stolen.CardInstanceID, second.CardInstanceID, commander.CardInstanceID}) {
			t.Fatalf("public batch changed its original commit order: %d departures, physical cards %v", n, physical)
		}
		return g.Events, log
	}
	defaultEvents, defaultLog := run(false)
	reversedEvents, reversedLog := run(true)
	if !reflect.DeepEqual(defaultEvents, reversedEvents) || !reflect.DeepEqual(defaultLog, reversedLog) {
		t.Fatal("changing the private order altered the public event stream or turn log")
	}
}

func TestMovePermanentLibraryBottomControlledChoice(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	first := addCombatCreaturePermanent(g, game.Player2)
	unselected := addCombatCreaturePermanent(g, game.Player1)
	second := addCombatCreaturePermanent(g, game.Player2)
	first.Controller, second.Controller = game.Player1, game.Player1
	addEffectSpellToStack(g, game.Player1, game.MovePermanent{
		Group: game.BattlefieldGroup(game.Selection{
			RequiredTypesAny: []types.Card{types.Creature}, Controller: game.ControllerYou,
		}),
		ControlledChoice: true,
		Amount:           game.Fixed(2),
		Destination:      zone.Library,
		LibraryBottom:    true,
	}, nil)
	var ordered bool
	agents := [game.NumPlayers]PlayerAgent{
		game.Player1: miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if req.Kind != game.ChoiceResolution || req.Private || len(req.Options) != 3 {
				t.Fatalf("controller should only choose which two creatures move: %+v", req)
			}
			return []int{0, 2}
		}),
		game.Player2: miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if req.Kind != game.ChoiceOrder || !req.Private || len(req.Options) != 2 ||
				req.Options[0].Card.Val.CardID != first.CardInstanceID || req.Options[1].Card.Val.CardID != second.CardInstanceID {
				t.Fatalf("owner should only order the two selected creatures: %+v", req)
			}
			ordered = true
			return []int{1, 0}
		}),
	}
	log := TurnLog{}
	NewEngine(nil).resolveTopOfStackWithChoices(g, agents, &log)
	if _, present := permanentByObjectID(g, unselected.ObjectID); !present {
		t.Fatal("unselected creature moved")
	}
	if got := g.Players[game.Player2].Library.All(); !ordered ||
		!slices.Equal(got, []id.ID{second.CardInstanceID, first.CardInstanceID}) {
		t.Fatalf("the two chosen creatures did not reach the library in owner-selected order: %v", got)
	}
	if len(log.Choices) != 1 || log.Choices[0].Request.Kind != game.ChoiceResolution {
		t.Fatal("only the controller's initial selection should be in the public choice log")
	}
}
