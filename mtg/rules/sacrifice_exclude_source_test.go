package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

var anotherCreatureSelection = game.Selection{RequiredTypes: []types.Card{types.Creature}, ExcludeSource: true}

func TestSacrificePermanentsExcludesLiveSource(t *testing.T) {
	for _, tc := range []struct {
		name     string
		any      bool
		all      bool
		extremum game.PermanentChoiceExtremum
	}{
		{name: "Fixed"},
		{name: "AnyNumber", any: true},
		{name: "All", all: true},
		{name: "GreatestPower", extremum: game.PermanentChoiceGreatestPower},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			// Same name for all three; only the resolving source is excluded.
			source := addCombatCreaturePermanentWithPower(g, game.Player1, 6)
			first := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
			second := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
			agent := &edictChoiceRecorder{choice: []int{1}}
			agents := [game.NumPlayers]PlayerAgent{game.Player1: agent}
			engine.resolveInstructionWithChoices(g, triggeredObjFor(source), &game.Instruction{
				Primitive: game.SacrificePermanents{
					Player: game.ControllerReference(), Amount: game.Fixed(1), Selection: anotherCreatureSelection,
					AnyNumber: tc.any, All: tc.all, Extremum: tc.extremum,
				},
			}, agents, &TurnLog{})

			wantFirstPresent := !tc.all
			if !containsEdictPermanent(g, source) || containsEdictPermanent(g, second) ||
				containsEdictPermanent(g, first) != wantFirstPresent {
				t.Fatal("sacrifice did not preserve the source and remove exactly the selected creatures")
			}
			if tc.all {
				if len(agent.requests) != 0 {
					t.Fatal("sacrifice-all unexpectedly requested a choice")
				}
				return
			}
			if len(agent.requests) != 1 {
				t.Fatalf("got %d choice requests, want one", len(agent.requests))
			}
			request := agent.requests[0]
			wantMin, wantMax := 1, 1
			if tc.any {
				wantMin, wantMax = 0, 2
			}
			if len(request.Options) != 2 || request.Options[0].Card.Val.CardID != first.CardInstanceID ||
				request.Options[1].Card.Val.CardID != second.CardInstanceID {
				t.Fatalf("options = %v, want only the two other creatures in battlefield order", request.Options)
			}
			if request.MinChoices != wantMin || request.MaxChoices != wantMax {
				t.Fatalf("choice bounds = %d..%d, want %d..%d", request.MinChoices, request.MaxChoices, wantMin, wantMax)
			}
		})
	}

	t.Run("Fallback", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		source := addCombatCreaturePermanentWithPower(g, game.Player1, 6)
		before := g.Players[game.Player1].Life
		resolveInstruction(NewEngine(nil), g, triggeredObjFor(source), game.SacrificePermanents{
			Player: game.ControllerReference(), Amount: game.Fixed(1), Selection: anotherCreatureSelection,
			Fallback: game.SacrificeFallback{Kind: game.SacrificeFallbackLoseLife, Amount: game.Fixed(3)},
		}, &TurnLog{})
		if !containsEdictPermanent(g, source) || g.Players[game.Player1].Life != before-3 {
			t.Fatal("the source alone should not prevent the fallback")
		}
	})
}

func TestSacrificePermanentsExcludeSourceAfterZoneChange(t *testing.T) {
	for _, name := range []string{"Left", "LeftAndReturned"} {
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			source := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
			trigger := triggeredObjFor(source)

			var eligible *game.Permanent
			if name == "Left" {
				eligible = addCombatCreaturePermanentWithPower(g, game.Player1, 2)
				if !movePermanentToZone(g, source, zone.Exile) {
					t.Fatal("source did not leave")
				}
			} else {
				blink := &game.StackObject{
					ID: g.IDGen.Next(), Kind: game.StackSpell, Controller: game.Player1,
					Targets: []game.Target{game.PermanentTarget(source.ObjectID)},
				}
				for _, instruction := range immediateBlinkInstructions(game.PutOnBattlefield{}) {
					engine.resolveInstructionWithChoices(g, blink, &instruction, simPassPolicies(), &TurnLog{})
				}
				eligible = permanentByCardID(g, source.CardInstanceID)
			}
			if eligible == nil || eligible.ObjectID == source.ObjectID || containsEdictPermanent(g, source) {
				t.Fatal("expected the original object gone with one eligible creature remaining")
			}
			resolveInstruction(engine, g, trigger, game.SacrificePermanents{
				Player: game.ControllerReference(), Amount: game.Fixed(1), Selection: anotherCreatureSelection,
			}, &TurnLog{})
			if containsEdictPermanent(g, eligible) || len(sacrificeBatchIDs(g, eligible)) != 1 {
				t.Fatal("the old source identity barred a legal sacrifice")
			}
		})
	}
}

// These are the other candidate routes that previously called the same matcher
// without a source. Exercise each at its own observable resolution boundary.
func TestResolvingPermanentSelectionsExcludeSource(t *testing.T) {
	board := func() (*game.Game, *game.Permanent, *game.Permanent) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		source := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		other := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		return g, source, other
	}
	t.Run("PermanentChoice", func(t *testing.T) {
		g, source, other := board()
		choice := game.ResolutionChoice{Kind: game.ResolutionChoicePermanent, Selection: &anotherCreatureSelection}
		options, values := resolutionChoiceOptions(g, triggeredObjFor(source), game.Player1, &choice)
		if len(options) != 1 || values[options[0].Index].PermanentID != other.ObjectID {
			t.Fatalf("choices = %v, want only player 2's creature", values)
		}
	})
	t.Run("PlayerGroupControls", func(t *testing.T) {
		g, source, _ := board()
		group := game.AllPlayersReference().ControllingMatching(anotherCreatureSelection)
		if players := newReferenceResolver(g, triggeredObjFor(source)).playerGroup(group); !slices.Equal(players, []game.PlayerID{game.Player2}) {
			t.Fatalf("players controlling another creature = %v, want only player 2", players)
		}
	})
	t.Run("Punisher", func(t *testing.T) {
		g, source, other := board()
		before1, before2 := g.Players[game.Player1].Life, g.Players[game.Player2].Life
		agent := &edictChoiceRecorder{choice: []int{1}}
		agents := [game.NumPlayers]PlayerAgent{game.Player1: agent, game.Player2: &choiceOnlyAgent{choices: [][]int{{1}}}}
		NewEngine(nil).resolveInstructionWithChoices(g, triggeredObjFor(source), &game.Instruction{Primitive: game.PunisherEachLoseLife{
			PlayerGroup: game.AllPlayersReference(), Amount: game.Fixed(3),
			AllowSacrifice: true, SacrificeSelection: anotherCreatureSelection,
		}}, agents, &TurnLog{})
		if len(agent.requests) != 0 || !containsEdictPermanent(g, source) || g.Players[game.Player1].Life != before1-3 {
			t.Fatal("the controller was able to sacrifice the source instead of losing life")
		}
		if containsEdictPermanent(g, other) || g.Players[game.Player2].Life != before2 {
			t.Fatal("player 2 was not able to sacrifice their eligible creature to avoid life loss")
		}
	})
	t.Run("MassReanimationExchange", func(t *testing.T) {
		g, source, other := board()
		resolveInstruction(NewEngine(nil), g, triggeredObjFor(source), game.MassReanimationExchange{Selection: anotherCreatureSelection}, &TurnLog{})
		if !containsEdictPermanent(g, source) || containsEdictPermanent(g, other) {
			t.Fatal("exchange should sacrifice the other creature but not its resolving source")
		}
	})
}

func TestPermanentSelectionMatcherHonorsSourceOverride(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	source := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	override := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	obj := triggeredObjFor(source)

	matches := newReferenceResolverWithSource(g, obj, override).permanentSelectionMatcher(&anotherCreatureSelection)
	if !matches(source) || matches(override) {
		t.Fatal("an explicit source should replace the stack-derived source")
	}
	matches = newReferenceResolverWithSource(g, obj, nil).permanentSelectionMatcher(&anotherCreatureSelection)
	if !matches(source) || !matches(override) {
		t.Fatal("explicitly absent source should not exclude any creature in an ordinary selection")
	}
}

// Source review: Ruthless Lawbringer (Oracle ID 82b6a283-9897-4ce1-8de3-e7579cc9b75b,
// OTJ 927b5498-23f1-47c0-b441-7daaeb54f9b8, pinned corpus): its enters trigger
// offers another creature, and its 2024-04-12 Scryfall ruling confirms the
// target is selected only when the reflexive trigger goes on the stack.
// Official CR 2026-11-06: 400.7 (zone changes create new objects), 603.12
// (reflexive triggers), 608.2d (legal resolution choices), 701.21a (sacrifice).
func TestRuthlessLawbringerSacrificesAnotherCreature(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	other := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	victim := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	def, err := cards.NewDefaultRegistry().LookupChecked("Ruthless Lawbringer")
	if err != nil {
		t.Fatal(err)
	}
	cardID := addCardToHand(g, game.Player1, def)
	for _, c := range []mana.Color{mana.C, mana.W, mana.B} {
		g.Players[game.Player1].ManaPool.Add(c, 1)
	}
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) ||
		!g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Lawbringer did not cast for exactly {1}{W}{B}")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	source := permanentByCardID(g, cardID)
	if source == nil {
		t.Fatal("Lawbringer did not enter the battlefield")
	}
	agents := simPassPolicies()
	agent := &lawbringerChoiceAgent{victim: victim.ObjectID}
	agents[game.Player1] = agent
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
		t.Fatal("Lawbringer's enters ability did not trigger")
	}
	etb, _ := g.Stack.Peek()
	if len(etb.Targets) != 0 {
		t.Fatal("enters ability targeted before the optional sacrifice")
	}

	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if !agent.accepted || len(agent.sacrificeOptions) != 0 || !containsEdictPermanent(g, source) || containsEdictPermanent(g, other) {
		t.Fatalf("accepted=%t, offered=%v, Lawbringer still present=%t, other still present=%t; want only the other creature sacrificed without a choice",
			agent.accepted, agent.sacrificeOptions, containsEdictPermanent(g, source), containsEdictPermanent(g, other))
	}
	if !g.Stack.IsEmpty() || !containsEdictPermanent(g, victim) {
		t.Fatal("destruction happened inline with the sacrifice")
	}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
		t.Fatal("successful sacrifice did not generate the reflexive trigger")
	}
	trigger, _ := g.Stack.Peek()
	if len(trigger.Targets) != 1 || trigger.Targets[0] != game.PermanentTarget(victim.ObjectID) {
		t.Fatalf("reflexive target = %v, want %v", trigger.Targets, victim.ObjectID)
	}
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if containsEdictPermanent(g, victim) {
		t.Fatal("reflexive trigger did not destroy its target")
	}
}

type lawbringerChoiceAgent struct {
	victim           game.ObjectID
	accepted         bool
	sacrificeOptions []string
}

func (*lawbringerChoiceAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *lawbringerChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceMay {
		a.accepted = true
		return []int{1}
	}
	if request.Kind == game.ChoicePayment {
		for _, option := range request.Options {
			a.sacrificeOptions = append(a.sacrificeOptions, option.Card.Val.Name)
		}
		// Lawbringer entered after the other creature, so this takes Lawbringer
		// if it is erroneously offered.
		return []int{len(request.Options) - 1}
	}
	for _, option := range request.Options {
		for _, target := range option.Targets {
			if target == game.PermanentTarget(a.victim) {
				return []int{option.Index}
			}
		}
	}
	return request.DefaultSelection
}
