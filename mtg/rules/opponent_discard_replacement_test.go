package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Loxodon Smiter, oracle
// 18ac2282-83af-4acc-b20b-6a95771da688, printing
// 69247168-2bfb-4cce-a2a6-61459a0fbce4. Oracle text: “This spell can't be
// countered. If a spell or ability an opponent controls causes you to discard
// this card, put it onto the battlefield instead of putting it into your
// graveyard.” Its Scryfall rulings endpoint returned one ruling dated
// 2012-10-01, confirming it was still discarded when its replacement puts it
// onto the battlefield: https://api.scryfall.com/cards/69247168-2bfb-4cce-a2a6-61459a0fbce4/rulings.
// Source review: Wilt-Leaf Liege, oracle
// 2441696b-a9ba-4813-ba2e-e71f85281d05, printing
// 4d383bbf-6bb1-4c2c-899b-65d8df9d0889. Oracle text: “({G/W} can be paid with
// either {G} or {W}.) Other green creatures you control get +1/+1. Other white
// creatures you control get +1/+1. If a spell or ability an opponent controls
// causes you to discard this card, put it onto the battlefield instead of
// putting it into your graveyard.” Its Scryfall rulings endpoint returned three
// rulings dated 2024-11-08, including that its replacement competes with other
// replacements and the discard still happened:
// https://api.scryfall.com/cards/4d383bbf-6bb1-4c2c-899b-65d8df9d0889/rulings.
// Source review: Obstinate Baloth, oracle
// ee2ab1ab-be1e-4e56-99f2-7784f7350b41, printing
// e1b7809f-f3a3-439e-8bae-c083842de1bf. Oracle text: “When this creature
// enters, you gain 4 life. If a spell or ability an opponent controls causes
// you to discard this card, put it onto the battlefield instead of putting it
// into your graveyard.” Its Scryfall rulings endpoint returned four rulings
// dated 2017-11-17 and 2022-10-14, including that it was still discarded and
// that its replacement competes with other replacements:
// https://api.scryfall.com/cards/e1b7809f-f3a3-439e-8bae-c083842de1bf/rulings.
// Rules source: official Wizards Comprehensive Rules, effective November 6, 2026
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.docx;
// matching PDF: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf),
// sections 701.9a, 400.7, 614.1a, 614.5, and 616.1e-f, require a discard to
// move hand-to-graveyard absent replacement, make the redirected card a new
// object, and apply/re-evaluate one applicable replacement at a time; the
// affected player chooses among competing effects.

func TestDiscardToBattlefieldReplacementGap(t *testing.T) {
	t.Run("Loxodon Smiter", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		smiter := addCardToHand(g, game.Player1, opponentDiscardReplacementCreature("Loxodon Smiter"))
		watcher := addTriggeredPermanent(g, game.Player1, &game.TriggerPattern{
			Event: game.EventCardDiscarded, Player: game.TriggerPlayerYou,
		}, discardTriggerInstructions(), nil)
		addEffectSpellToStack(g, game.Player2, game.Discard{
			Amount: game.Fixed(1),
			Player: game.TargetPlayerReference(0),
		}, []game.Target{game.PlayerTarget(game.Player1)})
		engine.resolveTopOfStack(g, &TurnLog{})

		assertOpponentDiscardDestination(t, g, smiter, game.Player1, game.Player2, zone.Battlefield)
		engine.putTriggeredAbilitiesOnStack(g)
		if got := len(pendingTriggersFrom(g, watcher.ObjectID)); got != 1 {
			t.Fatalf("discard watcher fired %d times, want one", got)
		}
	})

	t.Run("Wilt-Leaf Liege", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			pick string
			want zone.Type
		}{
			{"choose battlefield", "Wilt-Leaf Liege", zone.Battlefield},
			{"choose exile", "exile it instead", zone.Exile},
		} {
			t.Run(tc.name, func(t *testing.T) {
				g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
				engine := NewEngine(nil)
				resolveHiddenReplacementPermanent(t, g, engine, game.Player2, hiddenReplacementRegistry(t).leyline)
				liege := addCardToHand(g, game.Player1, opponentDiscardReplacementCreature("Wilt-Leaf Liege"))
				var asked []game.PlayerID
				recorder := replacementChoiceRecorder{
					t: t, g: g, pending: map[id.ID]game.PlayerID{liege: game.Player1},
					pick: tc.pick, asked: &asked,
				}
				var agents [game.NumPlayers]PlayerAgent
				for player := range agents {
					agents[player] = recorder.agent(game.PlayerID(player))
				}
				addEffectSpellToStack(g, game.Player2, game.Discard{
					Player: game.TargetPlayerReference(0), Amount: game.Fixed(1), AtRandom: true,
				}, []game.Target{game.PlayerTarget(game.Player1)})
				engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

				assertOpponentDiscardDestination(t, g, liege, game.Player1, game.Player2, tc.want)
				if !slices.Equal(asked, []game.PlayerID{game.Player1}) {
					t.Fatalf("replacement choosers = %v, want the discarder only", asked)
				}
			})
		}
	})

	t.Run("Obstinate Baloth", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		def := opponentDiscardReplacementCreature("Obstinate Baloth")
		def.TriggeredAbilities = []game.TriggeredAbility{{
			Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
				Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
			}},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.GainLife{Amount: game.Fixed(4), Player: game.ControllerReference()},
			}}}.Ability(),
		}}
		baloth := addCardToHand(g, game.Player2, def)
		// Seat zero controls the ability, not the card it causes to be discarded.
		g.Stack.Push(&game.StackObject{
			ID: g.IDGen.Next(), Kind: game.StackTriggeredAbility, Controller: game.Player1,
			Targets: []game.Target{game.PlayerTarget(game.Player2)},
			InlineTrigger: &game.TriggeredAbility{Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.Discard{EntireHand: true, Player: game.TargetPlayerReference(0)},
			}}}.Ability()},
		})
		life := g.Players[game.Player2].Life
		engine.resolveTopOfStack(g, &TurnLog{})
		assertOpponentDiscardDestination(t, g, baloth, game.Player2, game.Player1, zone.Battlefield)
		resolveWholeStack(t, engine, g)
		if got := g.Players[game.Player2].Life; got != life+4 {
			t.Fatalf("discarded Baloth owner's life = %d, want %d after the entry trigger", got, life+4)
		}
	})
}

func TestOpponentDiscardReplacementGroupAndCleanup(t *testing.T) {
	engine := NewEngine(nil)
	t.Run("simultaneous opponents and self", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		def := opponentDiscardReplacementCreature("Discard replacement creature")
		watcher := opponentDiscardReplacementCreature("Discard replacement watcher")
		watcher.TriggeredAbilities = []game.TriggeredAbility{{
			Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
				Event: game.EventCardDiscarded, Player: game.TriggerPlayerOpponent,
			}},
			Content: game.Mode{Sequence: discardTriggerInstructions()}.Ability(),
		}}
		first := addCardToHand(g, game.Player1, watcher)
		second := addCardToHand(g, game.Player2, def)
		own := addCardToHand(g, game.Player3, def)
		addEffectSpellToStack(g, game.Player3, game.Discard{
			PlayerGroup: game.AllPlayersReference(), EntireHand: true,
		}, nil)
		engine.resolveTopOfStack(g, &TurnLog{})

		batch := assertOpponentDiscardDestination(t, g, first, game.Player1, game.Player3, zone.Battlefield)
		secondBatch := assertOpponentDiscardDestination(t, g, second, game.Player2, game.Player3, zone.Battlefield)
		ownBatch := assertOpponentDiscardDestination(t, g, own, game.Player3, game.Player3, zone.Graveyard)
		if batch == 0 || batch != secondBatch || batch != ownBatch {
			t.Fatalf("discard batch IDs = %v, %v, %v; want one simultaneous batch", batch, secondBatch, ownBatch)
		}
		engine.putTriggeredAbilitiesOnStack(g)
		pending := pendingTriggersFrom(g, permanentByCardID(g, first).ObjectID)
		if len(pending) != 2 || !slices.ContainsFunc(pending, func(obj *game.StackObject) bool {
			return obj.TriggerEvent.CardID == own
		}) {
			t.Fatal("entering discard watcher missed an opponent's simultaneous discard")
		}
	})

	t.Run("cleanup has no opponent cause", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		fillHands(g, maximumHandSize, game.Player1, game.Player3, game.Player4)
		card := addCardToHand(g, game.Player2, opponentDiscardReplacementCreature("Discard replacement creature"))
		g.Turn.ActivePlayer = game.Player2
		var agents [game.NumPlayers]PlayerAgent
		agents[game.Player2] = authoredChoicePolicy{choose: func(_ PlayerObservation, req game.ChoiceRequest) []int {
			for _, option := range req.Options {
				if option.Card.Exists && option.Card.Val.CardID == card {
					return []int{option.Index}
				}
			}
			return req.DefaultSelection
		}}
		engine.runCleanupStep(g, agents, &TurnLog{})

		assertOpponentDiscardDestination(t, g, card, game.Player2, game.Player2, zone.Graveyard)
	})

	t.Run("activation cost has no opponent cause", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		def := opponentDiscardReplacementCreature("Discard replacement creature")
		def.ActivatedAbilities = cyclingCard().ActivatedAbilities
		card := addCardToHand(g, game.Player2, def)
		addBasicLandPermanent(g, game.Player2, types.Forest)
		g.Turn.PriorityPlayer = game.Player2
		if !engine.applyAction(g, game.Player2, action.ActivateAbility(card, 0, nil, 0)) {
			t.Fatal("could not pay cycling's discard cost")
		}

		assertOpponentDiscardDestination(t, g, card, game.Player2, game.Player2, zone.Graveyard)
	})
}

func opponentDiscardReplacementCreature(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 4}), Toughness: opt.Val(game.PT{Value: 4}),
		ReplacementAbilities: []game.ReplacementAbility{{
			Replacement: game.ReplacementEffect{
				Description: name + ": put it onto the battlefield instead",
				MatchEvent:  game.EventZoneChanged, MatchFromZone: true, FromZone: zone.Hand,
				MatchToZone: true, ToZone: zone.Graveyard, ReplaceToZone: zone.Battlefield,
				ControllerFilter: game.TriggerControllerOpponent,
			},
		}},
	}}
}

func assertOpponentDiscardDestination(t *testing.T, g *game.Game, card id.ID, owner, cause game.PlayerID, want zone.Type) id.ID {
	t.Helper()
	actual, _ := cardZone(g, card)
	if p := permanentByCardID(g, card); want == zone.Battlefield {
		if actual != zone.None || p == nil || p.Owner != owner || p.Controller != owner || p.EnteredFromCast {
			t.Fatalf("discarded card did not enter uncast under player %d's control; nonbattlefield zone = %v", owner, actual)
		}
	} else if actual != want || p != nil {
		t.Fatalf("discarded card zone = %v (on battlefield: %v), want %v", actual, p != nil, want)
	}
	var movement, discard game.Event
	for _, event := range g.Events {
		if event.CardID != card {
			continue
		}
		switch event.Kind {
		case game.EventZoneChanged:
			if movement.Kind != game.EventUnknown {
				t.Fatal("discard emitted multiple movement events")
			}
			movement = event
		case game.EventCardDiscarded:
			if discard.Kind != game.EventUnknown {
				t.Fatal("discard emitted multiple discard events")
			}
			discard = event
		}
	}
	if discard.Kind == game.EventUnknown || discard.Player != owner || discard.Controller != cause ||
		discard.FromZone != zone.Hand || discard.ToZone != want || discard.Amount != 1 {
		t.Fatalf("discard event = %v player %d controller %d %v -> %v amount %d; want one %v discard by %d caused by %d",
			discard.Kind, discard.Player, discard.Controller, discard.FromZone, discard.ToZone, discard.Amount, want, owner, cause)
	}
	if movement.Kind == game.EventUnknown || movement.FromZone != zone.Hand || movement.ToZone != want ||
		movement.CardZoneVersion == 0 || movement.CardZoneVersion != discard.CardZoneVersion ||
		movement.SimultaneousID != discard.SimultaneousID {
		t.Fatalf("movement and discard must describe the same hand-to-%v transition: movement %v -> %v version %v batch %v; discard version %v batch %v",
			want, movement.FromZone, movement.ToZone, movement.CardZoneVersion, movement.SimultaneousID, discard.CardZoneVersion, discard.SimultaneousID)
	}
	return discard.SimultaneousID
}
