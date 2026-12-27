package rules

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Manipulate Fate, Oracle ID 541f13aa-a1ed-453a-b719-82daef1be607,
// printing 5bb52acb-dedb-4ed6-a6da-8c036f2b2958: {1}{U} Sorcery.
// “Search your library for three cards, exile them, then shuffle. Draw a card.”
// Foresight, Oracle ID c9640b04-9751-46d5-b7bf-5b8a8ecf145f, printing
// a12e624c-8879-4e60-a1be-286abc5e0106: {1}{U} Sorcery. Same first sentence,
// then “Draw a card at the beginning of the next turn's upkeep.”
// Both current Scryfall responses agreed with pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// https://api.scryfall.com/cards/5bb52acb-dedb-4ed6-a6da-8c036f2b2958/rulings
// and https://api.scryfall.com/cards/a12e624c-8879-4e60-a1be-286abc5e0106/rulings
// returned no rulings on 2026-12-27. Official CR effective 2026-11-06, linked at
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 307.1, 601.2f-h (sorcery cast and payment), 701.23a,d,e (look, find as many
// as possible up to the stated number, no reveal), 400.2, 400.6-.7, 401.2, 406.3,
// 614.5-.6 and 616.1 (private source, face-up arrivals of new objects after
// replacements), 701.24a/e (shuffle even if empty), 608.2c and 121.1 (draw
// after shuffle), 503.1 and 603.7a,b,d (Foresight's one-shot upkeep trigger
// belongs to the spell's controller, not the next turn's active player).
func TestSearchFaceUpExilePrintedPlays(t *testing.T) {
	for _, name := range []string{"Manipulate Fate", "Foresight"} {
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(rand.New(rand.NewPCG(1, 2)))
			player := g.Players[game.Player1]
			search := searchThreeToExile()
			draw := game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}
			followup := game.Primitive(draw)
			delayed := name == "Foresight"
			if delayed {
				search.Spec.FailToFindPolicy = game.SearchMustFindIfAvailable
				followup = game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
					Timing:  game.DelayedAtBeginningOfNextUpkeep,
					Content: game.Mode{Sequence: []game.Instruction{{Primitive: draw}}}.Ability(),
				}}
			}
			mode := game.Mode{Sequence: []game.Instruction{{Primitive: search}, {Primitive: followup}}}
			// Test-only declarations play the printed sequence without registering cards.
			def := &game.CardDef{CardFace: game.CardFace{
				Name: name, Types: []types.Card{types.Sorcery},
				ManaCost: opt.Val(cost.Mana{cost.O(1), cost.U}), SpellAbility: opt.Val(mode.Ability()),
			}}
			if issues := game.ValidateCardDef(def); len(issues) != 0 {
				t.Fatalf("printed sequence rejected: %+v", issues)
			}
			chosen := []id.ID{
				addCardToLibraryNamed(g, game.Player1, "First find"),
				addCardToLibraryNamed(g, game.Player1, "Second find"),
				addCardToLibraryNamed(g, game.Player1, "Third find"),
			}
			for _, name := range []string{"Remainder A", "Remainder B", "Remainder C", "Remainder D"} {
				addCardToLibraryNamed(g, game.Player1, name)
			}
			expected := g.Clone().Players[game.Player1].Library
			for _, card := range chosen {
				expected.Remove(card)
			}
			expected.Shuffle(rand.New(rand.NewPCG(1, 2)))
			wantDraw, _ := expected.Top()
			epoch := player.Library.ReorderVersion()
			spell := addCardToHand(g, game.Player1, def)
			setMainPhasePriority(g, game.Player1)
			cast := action.CastSpell(spell, nil, 0, nil)
			player.ManaPool.Add(mana.U, 1)
			if containsAction(engine.legalActions(g, game.Player1), cast) {
				t.Fatal("spell should not be castable without the generic mana")
			}
			player.ManaPool.Add(mana.C, 1)
			if !containsAction(engine.legalActions(g, game.Player1), cast) ||
				!engine.applyAction(g, game.Player1, cast) || !player.ManaPool.IsEmpty() {
				t.Fatal("spell must be legally cast and pay {1}{U}")
			}
			searches := 0
			agent := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
				if req.Kind != game.ChoiceSearch || !req.Private || req.MinChoices != 3 || req.MaxChoices != 3 {
					t.Fatalf("want an exact three-card search, got %+v", req)
				}
				searches++
				var indices []int
				for _, option := range req.Options {
					if option.Label == "First find" || option.Label == "Second find" || option.Label == "Third find" {
						indices = append(indices, option.Index)
					}
				}
				return indices
			}}
			engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{agent}, &TurnLog{})
			if searches != 1 || g.Execution.InvalidChoices != 0 || player.Library.ReorderVersion() != epoch+1 {
				t.Fatal("spell did not make one valid search followed by one shuffle")
			}
			assertSearchExileArrivals(t, g, spell, chosen)
			if delayed {
				if player.Hand.Size() != 0 || len(g.DelayedTriggers) != 1 || !slices.Equal(player.Library.All(), expected.All()) {
					t.Fatal("Foresight should shuffle now and schedule, not draw")
				}
				engine.runEndingPhase(g, allPassAgents())
				engine.advanceToNextTurn(g)
				if g.Turn.ActivePlayer != game.Player2 || player.Hand.Size() != 0 {
					t.Fatal("Foresight should wait until the next turn's upkeep")
				}
				engine.runUpkeepStep(g, allPassAgents(), &TurnLog{})
			}
			expected.Remove(wantDraw)
			if player.Hand.Size() != 1 || !player.Hand.Contains(wantDraw) ||
				!slices.Equal(player.Library.All(), expected.All()) || len(g.DelayedTriggers) != 0 ||
				g.Players[game.Player2].Hand.Size() != 0 {
				t.Fatal("expected one draw from the shuffled library for the caster at the printed time")
			}
		})
	}
}

func searchThreeToExile() game.Search {
	return game.Search{
		Player: game.ControllerReference(),
		Amount: game.Fixed(3),
		Spec:   game.SearchSpec{SourceZone: zone.Library, Destination: zone.Exile},
	}
}

func assertSearchExileArrivals(t *testing.T, g *game.Game, spell id.ID, chosen []id.ID) {
	t.Helper()
	exile := NewObservation(g, game.Player2).Exile(game.Player1)
	if len(exile) != len(chosen) {
		t.Fatalf("opponent sees %d exiled cards, want %d", len(exile), len(chosen))
	}
	var arrivals []id.ID
	var batch id.ID
	for _, event := range g.Events {
		if event.FromZone != zone.Library {
			continue
		}
		if event.Kind == game.EventCardRevealed {
			t.Fatalf("search revealed a card before exile: %+v", event)
		}
		if event.Kind != game.EventZoneChanged || event.ToZone != zone.Exile {
			continue
		}
		card, _ := g.GetCardInstance(event.CardID)
		if batch == 0 {
			batch = event.SimultaneousID
		}
		if event.FaceDown || event.SourceID != spell || event.StackObjectID == 0 ||
			event.SimultaneousID == 0 || event.SimultaneousID != batch ||
			event.CardZoneVersion != card.ZoneVersion ||
			!slices.ContainsFunc(exile, func(v CardView) bool { return v.CardInstanceID == card.ID && v.Name == card.Def.Name }) {
			t.Fatalf("incorrect or not face-up batch arrival: %+v", event)
		}
		arrivals = append(arrivals, card.ID)
	}
	if !slices.Equal(arrivals, chosen) {
		t.Fatalf("face-up exile arrivals = %v, want %v", arrivals, chosen)
	}
}

func TestSearchFaceUpExileShortLibraryPrivateTrace(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	cards := []id.ID{
		addCardToLibraryNamed(g, game.Player1, "Hidden find A"),
		addCardToLibraryNamed(g, game.Player1, "Hidden find B"),
	}
	spell := addEffectSpellToStack(g, game.Player1, searchThreeToExile(), nil)
	permuted := g.Clone()
	reorderLibraryTop(permuted.Players[game.Player1], cards)
	if slices.Equal(g.Players[game.Player1].Library.All(), permuted.Players[game.Player1].Library.All()) {
		t.Fatal("fixture did not permute the hidden library")
	}
	for _, state := range []*game.Game{g, permuted} {
		player := state.Players[game.Player1]
		epoch := player.Library.ReorderVersion()
		requests := 0
		agent := &controlScript{choice: func(obs PlayerObservation, req game.ChoiceRequest) []int {
			requests++
			public := NewObservation(state, game.Player2)
			if req.Kind != game.ChoiceSearch || !req.Private || req.MinChoices != 2 || req.MaxChoices != 2 ||
				len(obs.LibraryLookable(game.Player1)) != 2 ||
				len(public.LibraryLookable(game.Player1)) != 0 || len(public.Exile(game.Player1)) != 0 ||
				len(req.Options) != 2 || req.Options[0].Label == req.Options[1].Label {
				t.Fatalf("short search did not require all available cards privately: %+v", req)
			}
			return []int{0} // Illegal: cannot decline the other card.
		}}
		log := &TurnLog{}
		NewEngine(nil).resolveTopOfStackWithChoices(state, [game.NumPlayers]PlayerAgent{agent}, log)
		if requests != 1 || state.Execution.InvalidChoices != 1 || player.Library.Size() != 0 ||
			player.Library.ReorderVersion() != epoch+1 || len(log.Choices) != 0 ||
			len(NewObservation(state, game.Player1).LibraryLookable(game.Player1)) != 0 {
			t.Fatal("short search did not take all cards, shuffle, or keep search choices out of the public turn log")
		}
		assertSearchExileArrivals(t, state, spell, cards)
	}
	if !reflect.DeepEqual(g.Events, permuted.Events) {
		t.Fatal("public event trace exposes the exiled cards' previous hidden order")
	}
}

func TestSearchFaceUpExileEmptyStillShuffles(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	library := &g.Players[game.Player1].Library
	epoch := library.ReorderVersion()
	addEffectSpellToStack(g, game.Player1, searchThreeToExile(), nil)
	agent := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		t.Fatalf("empty library should not need a choice: %+v", req)
		return nil
	}}
	spell, _ := g.Stack.Peek()
	ctx := &programContext{engine: NewEngine(nil), game: g, obj: spell, active: true,
		agents: [game.NumPlayers]PlayerAgent{agent}, log: &TurnLog{}}
	outcome, err := ctx.Execute(searchThreeToExile())
	if err != nil || !outcome.Available || outcome.Succeeded ||
		library.ReorderVersion() != epoch+1 || countEventsOfKind(g.Events, game.EventLibrarySearched) != 1 ||
		g.Players[game.Player1].Exile.Size() != 0 {
		t.Fatalf("empty authored Search should search and shuffle once without moving cards: %+v, %v", outcome, err)
	}
}

// Source review: Opposition Agent printing 086f97e9-8b62-44f3-b467-149c2ac5ca78,
// https://api.scryfall.com/cards/086f97e9-8b62-44f3-b467-149c2ac5ca78/rulings:
// the 2020-11-10 ruling gives search control to the newest Agent's controller
// but lets that player choose which Agent gives permission for each find.
func TestSearchFaceUpExileControlledBatchReplacement(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addCombatPermanent(g, game.Player2, oppositionAgentDef())
	addCombatPermanent(g, game.Player3, oppositionAgentDef())
	redirected := addCardToLibraryNamed(g, game.Player1, "Redirected find")
	exiled := addCardToLibraryNamed(g, game.Player1, "Ordinary find")
	p := g.Players[game.Player1]
	epoch := p.Library.ReorderVersion()
	for _, destination := range []zone.Type{zone.Graveyard, zone.Command} {
		g.ReplacementEffects = append(g.ReplacementEffects, game.ReplacementEffect{
			ID: g.IDGen.Next(), AffectedCardID: redirected, MatchEvent: game.EventZoneChanged,
			MatchFromZone: true, FromZone: zone.Library, MatchToZone: true, ToZone: zone.Exile,
			ReplaceToZone: destination,
		})
	}
	spell := addEffectSpellToStack(g, game.Player1, searchThreeToExile(), nil)
	searches, exilePermissions, redirects := 0, 0, 0
	agent := &controlScript{choice: func(obs PlayerObservation, req game.ChoiceRequest) []int {
		if obs.Player != game.Player1 || obs.DecisionMaker != game.Player3 ||
			!p.Library.Contains(exiled) || !p.Library.Contains(redirected) ||
			NewObservation(g, game.Player2).LibraryLookable(game.Player1) != nil {
			t.Fatal("controlled search did not keep both finds in a private pre-move batch")
		}
		switch {
		case req.Kind == game.ChoiceSearch:
			searches++
			if len(obs.LibraryLookable(game.Player1)) != 2 || req.MinChoices != 2 {
				t.Fatal("search controller should see and have to take both cards")
			}
		case req.Kind == game.ChoiceReplacement && req.Private && req.Subject.Exists:
			exilePermissions++
			return []int{1} // The older Opposition Agent, not the search controller.
		case req.Kind == game.ChoiceReplacement && req.Private:
			redirects++
			return []int{1} // Command instead of the default graveyard redirect.
		default:
			t.Fatalf("unexpected choice: %+v", req)
		}
		return req.DefaultSelection
	}}
	log := &TurnLog{}
	NewEngine(nil).resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{game.Player3: agent}, log)
	if searches != 1 || exilePermissions != 2 || redirects != 1 || len(log.Choices) != 0 ||
		len(g.ReplacementDecisions) != 0 || g.Execution.InvalidChoices != 0 {
		t.Fatal("controlled search did not privately resolve its search and replacement choices")
	}
	if !p.CommandZone.Contains(redirected) || !p.Exile.Contains(exiled) ||
		p.Library.Size() != 0 || p.Library.ReorderVersion() != epoch+1 {
		t.Fatal("replacement did not resolve before the batch's closing shuffle")
	}
	assertSearchExileArrivals(t, g, spell, []id.ID{exiled})
	var realized []game.Event
	for _, event := range g.Events {
		if event.Kind == game.EventZoneChanged && event.FromZone == zone.Library {
			realized = append(realized, event)
		}
	}
	if len(realized) != 2 || realized[0].CardID != redirected || realized[0].ToZone != zone.Command ||
		realized[0].SimultaneousID != realized[1].SimultaneousID || realized[0].SourceID != spell {
		t.Fatalf("replaced event must record only actual destinations in one batch: %+v", realized)
	}
	permission, ok := playFromExilePermissionFor(g, exiled)
	if !ok || permission.Controller != game.Player2 {
		t.Fatal("only the selected Opposition Agent beneficiary should gain permission for the real exile arrival")
	}
	if _, ok := playFromExilePermissionFor(g, redirected); ok {
		t.Fatal("redirected find incorrectly gained a play-from-exile permission")
	}
}

// Source review: CR 404.3 from the official 2026-11-06 rules above lets the
// owner order the cards that replacements send together to their graveyard.
func TestSearchFaceUpExileReplacementOrdersActualGraveyardArrivals(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	cards := []id.ID{
		addCardToLibraryNamed(g, game.Player1, "Redirect A"),
		addCardToLibraryNamed(g, game.Player1, "Redirect B"),
		addCardToLibraryNamed(g, game.Player1, "Unredirected"),
	}
	for _, card := range cards[:2] {
		g.ReplacementEffects = append(g.ReplacementEffects, game.ReplacementEffect{
			ID: g.IDGen.Next(), AffectedCardID: card, MatchEvent: game.EventZoneChanged,
			MatchFromZone: true, FromZone: zone.Library, MatchToZone: true, ToZone: zone.Exile,
			ReplaceToZone: zone.Graveyard,
		})
	}
	spell := addEffectSpellToStack(g, game.Player1, searchThreeToExile(), nil)
	orders := 0
	agent := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		if req.Kind != game.ChoiceOrder {
			return req.DefaultSelection
		}
		orders++
		if !req.Private || req.Player != game.Player1 || len(req.Options) != 2 ||
			req.Options[0].Label != "Redirect A" || req.Options[1].Label != "Redirect B" {
			t.Fatalf("owner must privately order only the actual graveyard arrivals: %+v", req)
		}
		return []int{0, 1} // A on top, unlike the default placement order.
	}}
	log := &TurnLog{}
	NewEngine(nil).resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{agent}, log)
	// The resolving sorcery goes to the graveyard after the ordered batch.
	want := []id.ID{spell, cards[0], cards[1]}
	if got := g.Players[game.Player1].Graveyard.All(); orders != 1 || !slices.Equal(got, want) || len(log.Choices) != 0 {
		t.Fatalf("graveyard = %v, want %v after one private ordering (orders=%d, log=%+v)", got, want, orders, log.Choices)
	}
	assertSearchExileArrivals(t, g, spell, cards[2:])
}
