package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func creatureEnteringSuppressorDef() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:  "Creature Entry Suppressor",
		Types: []types.Card{types.Artifact},
		StaticAbilities: []game.StaticAbility{{
			RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectSuppressCreatureEnteringTriggers}},
		}},
	}}
}

// Source review: Torpor Orb (BIG 27, dbf02a38-d10d-463e-ab99-e7fd848a1bd3),
// Scryfall/WotC rulings dated 2024-04-12 and CR 2026-09-25 §§603.6a–d,
// 603.10a, 611.3c, 614.12: use post-entry creature types and simultaneous
// entrants; graveyard departure looks back, and as-enters effects aren't triggers.
func TestSuppressCreatureEnteringTriggersUsesEffectiveEntryType(t *testing.T) {
	for _, tc := range []struct {
		name        string
		printedType types.Card
		animate     bool
		wantStack   int
	}{
		{name: "creature", printedType: types.Creature},
		{name: "animated artifact", printedType: types.Artifact, animate: true},
		{name: "plain artifact", printedType: types.Artifact, wantStack: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			e := NewEngine(nil)
			addCombatPermanent(g, game.Player1, creatureEnteringSuppressorDef())
			for _, player := range []game.PlayerID{game.Player1, game.Player2} {
				addTriggeredPermanent(g, player, &game.TriggerPattern{Event: game.EventPermanentEnteredBattlefield},
					[]game.Instruction{{Primitive: game.GainLife{Amount: game.Fixed(1), Player: game.ControllerReference()}}}, nil)
			}
			entrant := selfEntersTriggerSourceDef([]types.Card{tc.printedType})
			if tc.animate {
				entrant.StaticAbilities = []game.StaticAbility{{ContinuousEffects: []game.ContinuousEffect{
					{Layer: game.LayerType, AffectedSource: true, AddTypes: []types.Card{types.Creature}},
				}}}
			}
			p, ok := createTokenPermanentWithChoices(e, g, game.Player1, entrant, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
			if !ok || permanentHasType(g, p, types.Creature) != (tc.printedType == types.Creature || tc.animate) {
				t.Fatal("fixture did not enter with the expected type")
			}
			e.putTriggeredAbilitiesOnStack(g)
			if got := g.Stack.Size(); got != tc.wantStack {
				t.Fatalf("entry trigger stack size = %d, want %d", got, tc.wantStack)
			}
		})
	}
}

func TestSuppressCreatureEnteringTriggersDuringSimultaneousEntry(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	creature := selfEntersTriggerSourceDef([]types.Card{types.Creature})
	creature.ReplacementAbilities = []game.ReplacementAbility{
		game.EntersWithCountersReplacement("This creature enters with a +1/+1 counter.", game.CounterPlacement{Kind: counter.PlusOnePlusOne, Amount: 1}),
		game.EntryColorChoiceReplacement("As this creature enters, choose a color."),
	}
	creatureID := addCardToLibrary(g, game.Player1, creature)
	artifactID := addCardToLibrary(g, game.Player1, selfEntersTriggerSourceDef([]types.Card{types.Artifact}))
	suppressorID := addCardToLibrary(g, game.Player1, creatureEnteringSuppressorDef())
	r := effectResolver{
		engine: e, game: g, obj: &game.StackObject{Controller: game.Player1}, log: &TurnLog{},
		agents: [game.NumPlayers]PlayerAgent{game.Player1: &choiceOnlyAgent{choices: [][]int{{0}, {2}}}},
	}
	r.putResolvedCardsOnBattlefieldCollecting([]resolvedBattlefieldCard{
		{card: g.CardInstances[creatureID], fromZone: zone.Library, controller: game.Player1},
		{card: g.CardInstances[artifactID], fromZone: zone.Library, controller: game.Player1},
		{card: g.CardInstances[suppressorID], fromZone: zone.Library, controller: game.Player1},
	}, nil, permanentCreationOptions{})
	p := permanentForCard(g, creatureID)
	if p == nil {
		t.Fatal("creature did not enter the battlefield")
	}
	if got := p.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("entry counters = %d, want 1", got)
	}
	if got := p.EntryChoices[game.EntryColorChoiceKey]; got.Kind != game.ResolutionChoiceMana || got.Color != mana.B {
		t.Fatalf("as-enters color choice = %+v, want black", got)
	}
	if !slices.ContainsFunc(g.EventsThisTurn(), func(event game.Event) bool {
		return event.Kind == game.EventPermanentEnteredBattlefield && event.PermanentID == p.ObjectID
	}) {
		t.Fatal("the suppressed entry was lost from event history")
	}
	e.putTriggeredAbilitiesOnStack(g)
	trigger, ok := g.Stack.Peek()
	if !ok || g.Stack.Size() != 1 || trigger.SourceCardID != artifactID {
		t.Fatalf("only the simultaneous noncreature's trigger should fire, got %d trigger(s)", g.Stack.Size())
	}
}

func TestSuppressCreatureEnteringTriggersDoesNotConsumeDelayedTrigger(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	suppressor := addCombatPermanent(g, game.Player1, creatureEnteringSuppressorDef())
	if !scheduleDelayedTrigger(g, &game.StackObject{Controller: game.Player2}, &game.DelayedTriggerDef{
		EventPattern: opt.Val(game.TriggerPattern{Event: game.EventPermanentEnteredBattlefield}),
		OneShot:      true,
		Window:       game.DelayedWindowThisTurn,
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.GainLife{Amount: game.Fixed(1), Player: game.ControllerReference()},
		}}}.Ability(),
	}) {
		t.Fatal("could not schedule the delayed entry trigger")
	}
	token := vanillaCreature("Entry fixture", 2, 2)
	if _, ok := createTokenPermanentWithChoices(e, g, game.Player1, token, [game.NumPlayers]PlayerAgent{}, &TurnLog{}); !ok {
		t.Fatal("could not create the first token")
	}
	if !movePermanentToZone(g, suppressor, zone.Graveyard) {
		t.Fatal("could not remove the suppressor")
	}
	if e.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("suppressor leaving before priority resurrected the delayed trigger")
	}
	if _, ok := createTokenPermanentWithChoices(e, g, game.Player1, token, [game.NumPlayers]PlayerAgent{}, &TurnLog{}); !ok {
		t.Fatal("could not create the second token")
	}
	if !e.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
		t.Fatal("the suppressed event consumed the one-shot delayed trigger")
	}
}

func TestSuppressCreatureEnteringTriggersPreservesGraveyardDeparture(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	imotekh := addCombatPermanent(g, game.Player1, cards.NewDefaultRegistry().Lookup("Imotekh the Stormlord"))
	addCombatPermanent(g, game.Player1, creatureEnteringSuppressorDef())
	returning := selfEntersTriggerSourceDef([]types.Card{types.Artifact, types.Creature})
	returning.TriggeredAbilities[0].Trigger.Pattern.MatchFromZone = true
	returning.TriggeredAbilities[0].Trigger.Pattern.FromZone = zone.Graveyard
	id := addCardToGraveyard(g, game.Player1, returning)

	for _, arrivalsOnly := range []bool{false, true} {
		if !scheduleDelayedTrigger(g, &game.StackObject{Controller: game.Player2}, &game.DelayedTriggerDef{
			EventPattern: opt.Val(game.TriggerPattern{
				Event: game.EventZoneChanged, FromZones: []zone.Type{zone.Graveyard, zone.Exile},
				MatchToZone: arrivalsOnly, ToZone: zone.Battlefield,
			}),
			OneShot: true,
			Window:  game.DelayedWindowThisTurn,
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.GainLife{Amount: game.Fixed(1), Player: game.ControllerReference()},
			}}}.Ability(),
		}) {
			t.Fatal("could not schedule a delayed zone-change trigger")
		}
	}

	r := effectResolver{engine: e, game: g, obj: &game.StackObject{Controller: game.Player1}, log: &TurnLog{}}
	if _, ok := r.putResolvedCardOnBattlefieldValue(g.CardInstances[id], zone.Graveyard, game.Player1, nil, permanentCreationOptions{}); !ok {
		t.Fatal("could not return the artifact creature")
	}
	e.putTriggeredAbilitiesOnStack(g)
	if got := g.Stack.Size(); got != 2 {
		t.Fatalf("trigger count = %d, want the two departure triggers only", got)
	}
	for range 2 {
		trigger, _ := g.Stack.Peek()
		if trigger.Controller == game.Player1 && trigger.SourceID != imotekh.ObjectID {
			t.Fatalf("arrival triggered instead of Imotekh: source %v", trigger.SourceID)
		}
		e.resolveTopOfStack(g, &TurnLog{})
	}
	if len(g.DelayedTriggers) != 1 || !g.DelayedTriggers[0].EventPattern.Val.MatchToZone {
		t.Fatal("only the untriggered delayed arrival ability should remain scheduled")
	}
}

func TestSuppressCreatureEnteringTriggersSeesPendingEntryHistory(t *testing.T) {
	for _, tc := range []struct {
		name        string
		priorEntry  bool
		batchCards  bool
		batchTokens bool
		zoneHistory bool
	}{
		{name: "one entry counts once"},
		{name: "single card completes condition", priorEntry: true},
		{name: "simultaneous cards complete condition", batchCards: true},
		{name: "simultaneous tokens complete condition", batchTokens: true},
		{name: "simultaneous cards complete zone-change condition", batchCards: true, zoneHistory: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			setMainPhasePriority(g, game.Player1)
			e := NewEngine(nil)
			addCombatPermanent(g, game.Player1, creatureEnteringSuppressorDef())
			if tc.priorEntry {
				enterEntryHistoryCard(t, g, game.Player1, entryHistoryArtifact())
			}
			guest := selfEntersTriggerSourceDef([]types.Card{types.Artifact})
			dedicatedEntryAbility := guest.TriggeredAbilities[0]
			dedicatedEntryAbility.Trigger.Pattern.Event = game.EventPermanentEnteredBattlefield
			guest.TriggeredAbilities = append(guest.TriggeredAbilities, dedicatedEntryAbility)
			ability := entryHistoryCelebrationGuest("Type condition").StaticAbilities[0]
			if tc.zoneHistory {
				pattern := &ability.Condition.Val.EventHistory.Val.Pattern
				pattern.Event, pattern.MatchToZone, pattern.ToZone = game.EventZoneChanged, true, zone.Battlefield
			}
			ability.ContinuousEffects = []game.ContinuousEffect{{
				AffectedSource: true, Layer: game.LayerType, AddTypes: []types.Card{types.Creature},
			}}
			guest.StaticAbilities = []game.StaticAbility{ability}
			var entrant *game.Permanent
			switch {
			case tc.batchCards:
				guestID := addCardToLibrary(g, game.Player1, guest)
				otherID := addCardToLibrary(g, game.Player1, entryHistoryArtifact())
				r := effectResolver{engine: e, game: g, obj: &game.StackObject{Controller: game.Player1}, log: &TurnLog{}}
				r.putResolvedCardsOnBattlefieldCollecting([]resolvedBattlefieldCard{
					{card: g.CardInstances[guestID], fromZone: zone.Library, controller: game.Player1},
					{card: g.CardInstances[otherID], fromZone: zone.Library, controller: game.Player1},
				}, nil, permanentCreationOptions{})
				entrant = permanentForCard(g, guestID)
			case tc.batchTokens:
				guests, ok := createTokenPermanentsCollectingWithChoices(e, g, game.Player1, guest, 2, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
				if !ok || len(guests) != 2 {
					t.Fatal("could not create both tokens")
				}
				entrant = guests[0]
			default:
				entrant = enterEntryHistoryCard(t, g, game.Player1, guest)
			}
			animated := tc.priorEntry || tc.batchCards || tc.batchTokens
			if entrant == nil || permanentHasType(g, entrant, types.Creature) != animated {
				t.Fatal("fixture did not enter with the expected type")
			}
			entryCaptureAssertNoPendingOverlay(t, g)
			e.putTriggeredAbilitiesOnStack(g)
			want := 0
			if !animated {
				want = 2
			}
			if got := g.Stack.Size(); got != want {
				t.Fatalf("entry trigger stack size = %d, want %d", got, want)
			}
		})
	}
}
