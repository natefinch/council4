package rules

import (
	"fmt"
	"math/rand/v2"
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

// Source review: pinned Oracle printings Natural Selection (315a6bfb-5417-465f-97d9-e157f5c3cf79)
// and Portent (5b360632-9c81-4b9c-8b9f-ac0b51c974a0) let the caster order a
// target player's top three, then optionally have that player shuffle.
// Portent also schedules the caster's draw for the next turn's upkeep.
// Scryfall printing rulings checked 2026-12-28: Natural Selection (2007-07-15)
// is targeted; Portent (2004-10-04) looks at only available cards without a loss.
// Official CR effective 2026-11-06 (https://magic.wizards.com/en/rules,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// 115.1a/601.2c and 608.2b establish and recheck the target; 400.2/401.2 and
// 101.1 keep the library hidden except as instructed; 608.2c-d put the order
// choice with the resolving controller; 701.24a governs the shuffle; 603.7a,d
// govern the delayed draw. These are unregistered shared-operation probes.
func TestTargetLibraryReorderByEffectController(t *testing.T) {
	for _, tc := range []struct {
		name        string
		librarySize int
		delayedDraw bool
		shuffle     bool
		fizzle      bool
	}{
		{name: "Natural_Selection", librarySize: 5},
		{name: "Portent", librarySize: 2, delayedDraw: true, shuffle: true},
		{name: "empty_library"},
		{name: "illegal_target", librarySize: 3, fizzle: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(rand.New(rand.NewPCG(42, 91)))
			const controller, target = game.Player1, game.Player2
			controllerTop := addCardToLibraryNamed(g, controller, "Controller's uninspected card")
			for i := range tc.librarySize {
				addCardToLibraryNamed(g, target, fmt.Sprintf("Private target library card %d", i))
			}
			initial := slices.Clone(g.Players[target].Library.All())
			lookedAt := initial[:min(3, len(initial))]
			want := slices.Clone(initial)
			if !tc.fizzle {
				slices.Reverse(want[:len(lookedAt)])
			}
			sequence := []game.Instruction{
				{Primitive: game.ReorderLibraryTop{
					Amount: game.Fixed(3), Player: game.TargetPlayerReference(0), Chooser: game.ControllerReference(),
				}},
				{Primitive: game.ShuffleLibrary{Player: game.TargetPlayerReference(0)}, Optional: true},
			}
			cardType, manaCost, manaColor := types.Instant, cost.G, mana.G
			if tc.delayedDraw {
				cardType, manaCost, manaColor = types.Sorcery, cost.U, mana.U
				sequence = append(sequence, game.Instruction{Primitive: game.CreateDelayedTrigger{
					Trigger: game.DelayedTriggerDef{
						Timing: game.DelayedAtBeginningOfNextUpkeep,
						Content: game.Mode{Sequence: []game.Instruction{{
							Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)},
						}}}.Ability(),
					},
				}})
			}
			spell := &game.CardDef{CardFace: game.CardFace{
				Name: tc.name, Types: []types.Card{cardType}, ManaCost: opt.Val(cost.Mana{manaCost}),
				SpellAbility: opt.Val(game.Mode{
					Targets:  []game.TargetSpec{{Constraint: "player", Allow: game.TargetAllowPlayer, MinTargets: 1, MaxTargets: 1}},
					Sequence: sequence,
				}.Ability()),
			}}
			spellID := addCardToHand(g, controller, spell)
			setMainPhasePriority(g, controller)
			if cardType == types.Instant {
				g.Turn.ActivePlayer = game.Player3 // neither the chooser nor the library owner
			}
			g.Players[controller].ManaPool.Add(manaColor, 1)
			if !engine.applyAction(g, controller, action.CastSpell(spellID, []game.Target{game.PlayerTarget(target)}, 0, nil)) {
				t.Fatal("could not cast library-order spell")
			}
			if tc.fizzle {
				applyPlayerRuleEffect(engine, g, target, game.RuleEffectPlayerHexproof)
			}
			if tc.shuffle {
				expected := zone.New(zone.Library)
				for i := len(want) - 1; i >= 0; i-- {
					expected.Add(want[i])
				}
				expected.Shuffle(rand.New(rand.NewPCG(42, 91)))
				want = expected.All()
			}

			chooser := &targetLibraryOrderAgent{t: t, order: lookedAt, shuffle: tc.shuffle}
			agents := [game.NumPlayers]PlayerAgent{controller: chooser}
			for seat := range agents {
				if game.PlayerID(seat) != controller {
					agents[seat] = &targetLibraryOrderAgent{t: t}
				}
			}
			eventStart := len(g.Events)
			log := &TurnLog{}
			engine.resolveTopOfStackWithChoices(g, agents, log)
			orders := 0
			if !tc.fizzle && len(lookedAt) > 0 {
				orders = 1
			}
			if chooser.orders != orders || g.Execution.InvalidChoices != 0 {
				t.Fatalf("controller received %d valid order requests, want %d (invalid choices: %d)", chooser.orders, orders, g.Execution.InvalidChoices)
			}
			if got := g.Players[target].Library.All(); !slices.Equal(got, want) {
				t.Fatalf("target's library = %v, want %v", got, want)
			}
			if g.FailedDraws[target] {
				t.Fatal("looking at the target's library caused a failed draw")
			}
			if top, ok := g.Players[controller].Library.Top(); !ok || top != controllerTop || g.Players[controller].Hand.Size() != 0 {
				t.Fatal("the target's reorder changed the controller's library or drew early")
			}
			for _, card := range initial {
				if g.CardInstances[card].ZoneVersion != 0 {
					t.Fatal("an in-library reorder changed a card's zone identity")
				}
			}
			if tc.fizzle {
				if len(log.Choices) != 0 {
					t.Fatalf("failed target validation still prompted choices: %+v", log.Choices)
				}
			} else if len(log.Choices) != 1 || log.Choices[0].Request.Kind != game.ChoiceMay ||
				log.Choices[0].Request.Player != controller {
				t.Fatalf("only the controller's optional shuffle should appear in the public choice log: %+v", log.Choices)
			}
			for _, event := range g.Events[eventStart:] {
				if event.Kind == game.EventCardRevealed || event.FromZone == zone.Library ||
					event.ToZone == zone.Library || slices.Contains(initial, event.CardID) {
					t.Fatalf("private reorder leaked into the event stream: %+v", event)
				}
			}
			for seat := range agents {
				assertTargetLibraryNotExposed(t, NewObservation(g, game.PlayerID(seat)), target)
			}
			if tc.delayedDraw {
				g.Turn.TurnNumber++
				g.Turn.ActivePlayer, g.Turn.Step = target, game.StepUpkeep
				emitBeginningOfStepEvent(g, game.StepUpkeep)
				engine.putTriggeredAbilitiesOnStack(g)
				if g.Stack.Size() != 1 {
					t.Fatal("Portent-style draw was not put on the stack at the next upkeep")
				}
				engine.resolveTopOfStackWithChoices(g, agents, log)
				if !g.Players[controller].Hand.Contains(controllerTop) || g.Players[target].Hand.Size() != 0 {
					t.Fatal("the delayed draw did not go to the spell controller")
				}
			}
		})
	}
}

type targetLibraryOrderAgent struct {
	t       *testing.T
	order   []id.ID // exact option identities in original top-first order
	orders  int
	shuffle bool
}

func (*targetLibraryOrderAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *targetLibraryOrderAgent) ChooseChoice(obs PlayerObservation, req game.ChoiceRequest) []int {
	assertTargetLibraryNotExposed(a.t, obs, game.Player2)
	if obs.Player != game.Player1 || obs.DecisionMaker != game.Player1 || req.Player != game.Player1 {
		a.t.Fatalf("choice went to an unauthorized actor or seat: %+v", req)
	}
	switch req.Kind {
	case game.ChoiceMay:
		if a.shuffle {
			return []int{1}
		}
		return []int{0}
	case game.ChoiceOrder:
		a.orders++
		for seat := range game.NumPlayers {
			// Inspect observers while the private request is live as well as after resolution.
			assertTargetLibraryNotExposed(a.t, NewObservation(obs.g, game.PlayerID(seat)), game.Player2)
		}
		if !req.Private || len(req.Options) != len(a.order) ||
			req.MinChoices != len(a.order) || req.MaxChoices != len(a.order) {
			a.t.Fatalf("wanted private exact order of the available looked-at cards, got %+v", req)
		}
		order := make([]int, len(a.order))
		for i, card := range a.order {
			option := req.Options[i]
			if !option.Card.Exists || option.Card.Val.CardID != card {
				a.t.Fatalf("option %d = %+v, want looked-at card %v", i, option, card)
			}
			order[len(order)-1-i] = option.Index
		}
		return order
	default:
		a.t.Fatalf("unexpected choice: %+v", req)
		return nil
	}
}

func assertTargetLibraryNotExposed(t *testing.T, obs PlayerObservation, player game.PlayerID) {
	t.Helper()
	_, lookable := obs.LibraryTopLookable(player)
	_, revealed := obs.LibraryTopRevealed(player)
	if len(obs.LibraryLookable(player)) != 0 || lookable || revealed {
		t.Fatal("private reorder exposed library contents through the player observation")
	}
}
