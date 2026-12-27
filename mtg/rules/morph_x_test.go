package rules

import (
	"reflect"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Warbreak Trumpeter, Oracle ID 40e5c7fe-4d7a-41c0-8b90-ea0b46a01c9d,
// printing fc942957-1067-428c-8ee1-01f9e260efe1. Pinned and live Oracle agree:
// {R}, 1/1 red Goblin creature with morph {X}{X}{R} and a trigger that
// creates X 1/1 red Goblin creature tokens when it turns face up.
// https://api.scryfall.com/cards/fc942957-1067-428c-8ee1-01f9e260efe1/rulings
// (2026-12-27): two WotC rulings from 2004-10-04. Morph or an effect turning
// it face up triggers it; reveal or departure does not. Its X is the morph X.
// Official CR effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 116.2b, 605.3a, 702.37a-f, 708.8: cast face down for {3}; its face-up
// payment is a priority special action, not a cast, and passes chosen X to
// its own ability. 603.2/3 and 707.10: the resulting trigger uses the stack,
// and a copy retains X. 701.40b-c: a manifested creature may pay its printed
// mana cost instead; doing so does not set a morph X. 702.61b: split second
// permits the special action and does not suppress the trigger.
// This is an Engine fixture, not a registered card.
func warbreakTrumpeterFixture() *game.CardDef {
	face := game.CardFace{
		Name: "Warbreak Trumpeter", ManaCost: opt.Val(cost.Mana{cost.R}),
		Colors: []color.Color{color.Red}, Types: []types.Card{types.Creature},
		Subtypes: []types.Sub{types.Goblin},
		Power:    opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}
	goblin := face
	goblin.Name, goblin.ManaCost = "Goblin", opt.V[cost.Mana]{}
	face.StaticAbilities = []game.StaticAbility{{
		KeywordAbilities: []game.KeywordAbility{game.MorphKeyword{Cost: cost.Mana{cost.X, cost.X, cost.R}}},
	}}
	face.TriggeredAbilities = []game.TriggeredAbility{{
		Trigger: game.TriggerCondition{
			Type:    game.TriggerWhen,
			Pattern: game.TriggerPattern{Event: game.EventPermanentTurnedFaceUp, Source: game.TriggerSourceSelf},
		},
		Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.CreateToken{
			Amount: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
			Source: game.TokenDef(&game.CardDef{CardFace: goblin}),
		}}}}.Ability(),
	}}
	return &game.CardDef{CardFace: face}
}

func TestMorphTurnFaceUpX(t *testing.T) {
	t.Run("Warbreak Trumpeter", func(t *testing.T) {
		g, engine, qarsi := qarsiMainPhaseGame(t)
		cardID := addCardToHand(g, game.Player1, warbreakTrumpeterFixture())
		player := g.Players[game.Player1]
		player.ManaPool.Add(mana.C, 3)
		castFaceDownPaying(t, engine, g, cardID, game.FaceDownMorph, 3)
		engine.resolveTopOfStack(g, &TurnLog{})
		morph, ok := findPermanentByCardID(g, cardID)
		if !ok || !morph.FaceDown || effectivePower(g, morph) != 2 || qarsi.Tapped {
			t.Fatal("expected the face-down creature and untapped payment-time mana source")
		}

		// Pay four generic (three floating and one restricted from Qarsi)
		// plus red. The untapped mana ability cannot fund X=3.
		player.ManaPool.Add(mana.C, 3)
		player.ManaPool.Add(mana.R, 1)
		turn := action.TurnFaceUpWithX(morph.ObjectID, 2)
		legal := engine.legalActions(g, game.Player1)
		if !containsAction(legal, turn) || !containsAction(legal, action.TurnFaceUp(morph.ObjectID)) ||
			containsAction(legal, action.TurnFaceUpWithX(morph.ObjectID, 3)) {
			t.Fatal("expected payable X=0 and X=2 offers, but not X=3")
		}
		eventsBefore := len(g.Events)
		if !engine.applyAction(g, game.Player1, turn) {
			t.Fatal("paying {4}{R} to turn Warbreak Trumpeter face up failed")
		}
		if morph.FaceDown || !qarsi.Tapped || player.ManaPool.Total() != 0 ||
			len(player.ManaRiders) != 0 || !g.Stack.IsEmpty() {
			t.Fatal("expected only the special action, paid with all five mana including Qarsi's")
		}
		events := g.Events[eventsBefore:]
		assertEvent(t, events, game.EventActionCostAnnounced, func(event game.Event) bool {
			return event.PermanentID == morph.ObjectID && event.AnnouncedManaCost == "{X}{X}{R}" && event.XValue == 2
		})
		assertEvent(t, events, game.EventPermanentTurnedFaceUp, func(event game.Event) bool {
			return event.PermanentID == morph.ObjectID && event.XValue == 2
		})
		for _, event := range events {
			if event.Kind == game.EventSpellCast || event.Kind == game.EventPermanentEnteredBattlefield {
				t.Fatalf("turn-up incorrectly emitted cast/entry event: %+v", event)
			}
		}

		beforeTrigger := g.Clone()
		trigger := putMorphXTriggerOnStack(t, engine, g, morph.ObjectID, 2)
		engine.resolveTopOfStack(g, &TurnLog{})
		assertMorphGoblinTokens(t, g, 2)

		// A clone before detection must preserve the event's X, and cloning
		// the trigger on the stack and copying it must each retain that X.
		putMorphXTriggerOnStack(t, engine, beforeTrigger, morph.ObjectID, 2)
		onStack := beforeTrigger.Clone()
		addEffectSpellToStack(onStack, game.Player1, game.CopyStackObject{Object: game.TargetStackObjectReference(0)},
			[]game.Target{game.StackObjectTarget(trigger.ID)})
		engine.resolveTopOfStack(onStack, &TurnLog{})
		copy, ok := onStack.Stack.Peek()
		if !ok || !copy.Copy || copy.XValue != 2 {
			t.Fatal("copy of the face-up trigger lost its X")
		}
		engine.resolveTopOfStack(onStack, &TurnLog{})
		assertMorphGoblinTokens(t, onStack, 2)
		engine.resolveTopOfStack(onStack, &TurnLog{})
		assertMorphGoblinTokens(t, onStack, 4)
	})

	t.Run("rejected payments leave no turn-up", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			x, c int
			red  int
			kind game.FaceDownKind
		}{
			{"negative X", -1, 4, 1, game.FaceDownMorph},
			{"short one generic mana", 2, 3, 1, game.FaceDownMorph},
			{"missing red mana", 2, 5, 0, game.FaceDownMorph},
			{"manifest cost cannot substitute for morph X", 2, 0, 1, game.FaceDownManifest},
		} {
			t.Run(tc.name, func(t *testing.T) {
				g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
				setMainPhasePriority(g, game.Player1)
				engine := NewEngine(nil)
				morph := addFaceDownPermanent(g, game.Player1, warbreakTrumpeterFixture(), tc.kind)
				pool := &g.Players[game.Player1].ManaPool
				if tc.c > 0 {
					pool.Add(mana.C, tc.c)
				}
				if tc.red > 0 {
					pool.Add(mana.R, tc.red)
				}
				eventsBefore := len(g.Events)
				turn := action.TurnFaceUpWithX(morph.ObjectID, tc.x)
				if containsAction(engine.legalActions(g, game.Player1), turn) || engine.applyAction(g, game.Player1, turn) {
					t.Fatal("invalid morph X payment was offered or accepted")
				}
				if !morph.FaceDown || len(g.Events) != eventsBefore || !g.Stack.IsEmpty() ||
					pool.Amount(mana.C) != tc.c || pool.Amount(mana.R) != tc.red {
					t.Fatal("rejected action turned up, revealed, or spent mana")
				}
			})
		}
	})

	t.Run("manifest and zero morph costs remain distinct", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)
		engine := NewEngine(nil)
		morph := addFaceDownPermanent(g, game.Player1, warbreakTrumpeterFixture(), game.FaceDownManifest)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		for _, pick := range []int{0, 1} {
			branch := g.Clone()
			policy := &megamorphMayPolicy{payment: []int{pick}}
			if !engine.applyActionWithChoices(branch, game.Player1, action.TurnFaceUp(morph.ObjectID), megamorphAgents(policy), &TurnLog{}) {
				t.Fatalf("turn-up for choice %d failed", pick)
			}
			want := []string{"Pay {R} (mana cost)", "Pay {X}{X}{R} (morph)"}
			if len(policy.requests) == 0 || len(policy.requests[0].Options) != len(want) ||
				policy.requests[0].Options[0].Label != want[0] || policy.requests[0].Options[1].Label != want[1] {
				t.Fatalf("expected distinct X=0 cost choices %v; got %v", want, policy.requests)
			}
			if branch.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatal("the selected X=0 action did not spend {R}")
			}
			assertEvent(t, branch.Events, game.EventActionCostAnnounced, func(event game.Event) bool {
				return event.PermanentID == morph.ObjectID && event.XValue == 0 &&
					(pick == 0 && event.AnnouncedManaCost == "{R}" && event.CardID == morph.CardInstanceID ||
						pick == 1 && event.AnnouncedManaCost == "{X}{X}{R}" && event.CardID == 0)
			})
			putMorphXTriggerOnStack(t, engine, branch, morph.ObjectID, 0)
			engine.resolveTopOfStack(branch, &TurnLog{})
			assertMorphGoblinTokens(t, branch, 0)
		}
	})

	t.Run("exact announcement above samples replays", func(t *testing.T) {
		const x = maxSampledXValue + 1
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player2) // Player 1 has priority on an opponent's turn.
		g.Turn.PriorityPlayer = game.Player1
		engine := NewEngine(nil)
		morph := addFaceDownPermanent(g, game.Player1, warbreakTrumpeterFixture(), game.FaceDownManifest)
		addImplementationSpellToStack(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Split Second Spell", Types: []types.Card{types.Instant},
			StaticAbilities: []game.StaticAbility{game.SplitSecondStaticBody},
		}}, nil)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2*x)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		turn := action.TurnFaceUpWithX(morph.ObjectID, x)
		legal := engine.legalActions(g, game.Player1)
		if !containsAction(legal, action.TurnFaceUpWithX(morph.ObjectID, 2)) || containsAction(legal, turn) {
			t.Fatal("split second should still allow sampled Morph actions, but X is beyond the samples")
		}
		replay := g.Clone()
		policies := simPassPolicies()
		policies[game.Player1] = &exactNumericPolicy{announcement: turn}
		log := &TurnLog{}
		engine.runPriorityLoop(g, policies, log)
		if len(log.Actions) == 0 || !actionsEqual(log.Actions[0].Action, turn) || g.Execution.InvalidActions != 0 {
			t.Fatal("live priority did not record the exact turn-up action")
		}
		assertMorphGoblinTokens(t, g, x)
		replayed, ok := engine.Simulator().Apply(replay, game.Player1, log.Actions[0].Action, replayAgentsFromTurnLog(log))
		if !ok || replayed.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("simulator replay did not accept and pay the recorded X")
		}
		replayed = engine.Simulator().ResolvePriority(replayed, simPassPolicies())
		assertMorphGoblinTokens(t, replayed, x)
		if !reflect.DeepEqual(g.Events, replayed.Events) {
			t.Fatal("replay produced different events for the same announced X")
		}
	})
}

func putMorphXTriggerOnStack(t *testing.T, engine *Engine, g *game.Game, source id.ID, x int) *game.StackObject {
	t.Helper()
	if !engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
		t.Fatal("expected one face-up trigger, and no special-action stack object")
	}
	obj, _ := g.Stack.Peek()
	if obj.Kind != game.StackTriggeredAbility || obj.SourceID != source ||
		obj.XValue != x || obj.TriggerEvent.XValue != x {
		t.Fatalf("turn-up trigger did not retain X=%d and source %v: %+v", x, source, obj)
	}
	return obj
}

func assertMorphGoblinTokens(t *testing.T, g *game.Game, want int) {
	t.Helper()
	got := 0
	for _, p := range g.Battlefield {
		if !p.Token {
			continue
		}
		got++
		toughness, _ := effectiveToughness(g, p)
		if effectiveController(g, p) != game.Player1 || permanentEffectiveName(g, p) != "Goblin" ||
			effectivePower(g, p) != 1 || toughness != 1 || !permanentHasType(g, p, types.Creature) ||
			!permanentHasSubtype(g, p, types.Goblin) ||
			!slices.Equal(permanentEffectiveColors(g, p), []color.Color{color.Red}) {
			t.Fatalf("expected a 1/1 red Goblin creature token controlled by player 1, got %+v", p)
		}
	}
	if got != want {
		t.Fatalf("got %d Goblin tokens, want %d", got, want)
	}
}
