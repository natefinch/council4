package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: WotC Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules; https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 503.1a, 603.2–4 and 702.30a (check Echo against the controller's prior
// upkeep, then recheck on resolution), 701.6a (countered abilities do not
// resolve), 701.21a (only the controller can sacrifice), 611.2a and 613.1b
// (duration and control layer), 514.2 (cleanup expiry), 118.12 (resolution
// payment), 400.7 and 707.2 (new identity and copiable values), and 707.10
// (ability copies have their own controller and make their own payment choice).
// Issue #3014 handoffs: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Deepcavern Imp (1f295f2f-969a-4b82-98d1-7fe307ec83a7, printing
// 13cfa5f3-495f-457b-ad44-bd2cf3414ce4) has flying, haste and Echo—Discard a card;
// Rakdos Headliner (a8828c17-190b-4e64-a0f2-8d14c013d692, printing
// aad6576b-605c-4007-a2a7-0d7550520d6d) has haste and the same Echo cost.
// Scryfall /cards/<printing> and /cards/<printing>/rulings checked 2026-12-25:
// Oracle matches the pin. WotC 2007-05-01: an empty hand cannot pay the Imp's
// cost. WotC 2021-06-18: Headliner's payment is optional on resolution; its
// trigger checks entry or a control gain since the beginning of the last upkeep.

func TestEchoCounteredTriggerDoesNotRepeat(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := removalTokenEngine(t, authored.Disallow)
	ability := game.EchoTriggeredAbility(cost.Mana{cost.O(0)})
	sequence := ability.Content.Modes[0].Sequence
	for i := range sequence {
		if pay, ok := sequence[i].Primitive.(game.Pay); ok {
			pay.Payment = game.ResolutionPayment{AdditionalCosts: []cost.Additional{{
				Kind: cost.AdditionalDiscard, Source: zone.Hand, Amount: 1,
			}}}
			sequence[i].Primitive = pay
		}
	}
	source := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Discard Echo fixture", Types: []types.Card{types.Creature},
		TriggeredAbilities: []game.TriggeredAbility{ability},
	}})
	spare := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Spare card"}})
	echo := expectEchoAtUpkeep(t, engine, g, game.Player1, source)

	// One branch counters Echo. The unmodified branch must still be able to
	// resolve and pay it; neither branch should owe Echo at the next upkeep.
	countered := g.Clone()
	spell := addCardToHand(countered, game.Player2, authored.Disallow.New())
	countered.Players[game.Player2].ManaPool.Add(mana.U, 3)
	countered.Turn.PriorityPlayer = game.Player2
	if !engine.applyAction(countered, game.Player2, action.CastSpell(spell, []game.Target{game.StackObjectTarget(echo.ID)}, 0, nil)) {
		t.Fatal("could not cast Disallow targeting Echo")
	}
	engine.resolveTopOfStack(countered, &TurnLog{})
	if !countered.Stack.IsEmpty() || !countered.Players[game.Player1].Hand.Contains(spare) {
		t.Fatal("countered Echo should leave the stack without discarding")
	}
	expectEchoAtUpkeep(t, engine, countered, game.Player1, nil)
	if _, ok := countered.PermanentByID(source.ObjectID); !ok {
		t.Fatal("countered Echo should not sacrifice its source")
	}

	payEcho(engine, g)
	if !g.Players[game.Player1].Graveyard.Contains(spare) {
		t.Fatal("the original game's Echo did not resolve and discard")
	}
	expectEchoAtUpkeep(t, engine, g, game.Player1, nil)
}

func TestEchoRetriggersWhenTemporaryControlReturnsBeforeUpkeep(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := choicesProgramEngine(t)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(0)})
	expectEchoAtUpkeep(t, engine, g, game.Player1, source)
	payEcho(engine, g)

	expectEchoAtUpkeep(t, engine, g, game.Player2, nil)
	setSicknessMainPhase(g, game.Player2)
	castAndResolveWordOfSeizing(t, g, engine, game.Player2, source)
	engine.runCleanupStep(g, simPassPolicies(), &TurnLog{})
	if _, ok := g.PermanentByID(source.ObjectID); !ok {
		t.Fatal("Echo source did not survive cleanup")
	}
	if effectiveController(g, source) != game.Player1 {
		t.Fatal("temporary control did not end in cleanup")
	}
	expectEchoAtUpkeep(t, engine, g, game.Player3, nil)
	expectEchoAtUpkeep(t, engine, g, game.Player1, source)
	payEcho(engine, g)
	expectEchoAtUpkeep(t, engine, g, game.Player1, nil)
}

func TestEchoRetriggersWhenStaticControlEndsWithoutInterveningUpkeep(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := choicesProgramEngine(t)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(0)})
	expectEchoAtUpkeep(t, engine, g, game.Player1, source)
	payEcho(engine, g)

	setSicknessMainPhase(g, game.Player2)
	castAndResolveRegistered(t, g, engine, game.Player2, "Control Magic", mana.U, 4, source)
	aura := g.Battlefield[len(g.Battlefield)-1]
	if effectiveController(g, source) != game.Player2 {
		t.Fatal("Control Magic did not take control")
	}
	// No upkeep or priority-loop SBA pass saw Player2 in control. The
	// committed Aura entry itself must record the intermediate controller.
	castAndResolveRegistered(t, g, engine, game.Player1, "Disenchant", mana.W, 2, aura)
	expectEchoAtUpkeep(t, engine, g, game.Player1, source)
}

func TestEchoCopiesUsePhysicalControlHistory(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	blueprint := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(0)})
	existing := addCreaturePermanent(g, game.Player1)
	expectEchoAtUpkeep(t, engine, g, game.Player1, blueprint)
	payEcho(engine, g)

	// These changes occur during the upkeep. Becoming an Echo copy didn't
	// acquire control, but creating a token copy did.
	becomeStaticCopy(t, g, existing, blueprint, false)
	def, ok := permanentTokenCopyDef(g, blueprint)
	if !ok {
		t.Fatal("failed to capture token copy definition")
	}
	token, ok := createTokenPermanent(g, game.Player1, def)
	if !ok {
		t.Fatal("failed to create Echo token copy")
	}
	expectEchoAtUpkeep(t, engine, g, game.Player1, token)
	payEcho(engine, g)
	expectEchoAtUpkeep(t, engine, g, game.Player1, nil)
}

func TestEchoAbilityCopiesRecheckForTheirController(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(0)})
	original := expectEchoAtUpkeep(t, engine, g, game.Player1, source)
	for _, player := range []game.PlayerID{game.Player2, game.Player1} {
		addEffectSpellToStack(g, player, game.CopyStackObject{Object: game.TargetStackObjectReference(0)},
			[]game.Target{game.StackObjectTarget(original.ID)})
		engine.resolveTopOfStack(g, &TurnLog{})
		if g.Stack.Size() != 2 {
			t.Fatal("expected the copy above the original Echo ability")
		}
		log := TurnLog{}
		agents := simPassPolicies()
		agents[player] = &choiceOnlyAgent{choices: [][]int{{1}}}
		engine.resolveTopOfStackWithChoices(g, agents, &log)
		wantChoices := 0 // Player2 has never gained control of the source.
		if player == game.Player1 {
			wantChoices = 1
		}
		if len(log.Choices) != wantChoices {
			t.Fatalf("Echo copy controlled by player %d offered %d payments, want %d", player, len(log.Choices), wantChoices)
		}
	}
	payEcho(engine, g)
	if _, ok := g.PermanentByID(source.ObjectID); !ok {
		t.Fatal("paying Echo twice should keep the permanent")
	}
	expectEchoAtUpkeep(t, engine, g, game.Player1, nil)
}

func TestEchoStillRechecksHistoryWhenSourceIsStolenInResponse(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := choicesProgramEngine(t)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(0)})
	expectEchoAtUpkeep(t, engine, g, game.Player1, source)
	castAndResolveWordOfSeizing(t, g, engine, game.Player2, source)

	log := TurnLog{}
	agents := simPassPolicies()
	agents[game.Player1] = &choiceOnlyAgent{choices: [][]int{{0}}}
	engine.resolveTopOfStackWithChoices(g, agents, &log)
	if len(log.Choices) != 1 || log.Choices[0].Request.Player != game.Player1 {
		t.Fatal("only the original trigger controller should be offered payment after a steal")
	}
	if _, ok := g.PermanentByID(source.ObjectID); !ok {
		t.Fatal("the original trigger controller cannot sacrifice the stolen source")
	}
	engine.runCleanupStep(g, simPassPolicies(), &TurnLog{})
	expectEchoAtUpkeep(t, engine, g, game.Player1, source)
}

// expectEchoAtUpkeep opens a real beginning-of-upkeep trigger window. nil
// expects an empty stack; otherwise only the named source should trigger.
func expectEchoAtUpkeep(t *testing.T, engine *Engine, g *game.Game, player game.PlayerID, source *game.Permanent) *game.StackObject {
	t.Helper()
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = player, player
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	engine.putTriggeredAbilitiesOnStack(g)
	trigger, ok := g.Stack.Peek()
	if source == nil {
		if ok {
			t.Fatalf("player %d's upkeep: unexpected trigger from object %d", player, trigger.SourceID)
		}
		return nil
	}
	if !ok || g.Stack.Size() != 1 || trigger.Kind != game.StackTriggeredAbility ||
		trigger.Controller != player || trigger.SourceID != source.ObjectID {
		t.Fatalf("player %d's upkeep: want one Echo trigger from object %d, got %v", player, source.ObjectID, g.Stack.Objects())
	}
	return trigger
}

func payEcho(engine *Engine, g *game.Game) {
	trigger, _ := g.Stack.Peek()
	agents := simPassPolicies()
	agents[trigger.Controller] = &choiceOnlyAgent{choices: [][]int{{1}}}
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
}

// addEchoPermanent puts an Echo permanent controlled by controller onto the
// battlefield with the generic Echo triggered ability from the game template.
func addEchoPermanent(g *game.Game, controller game.PlayerID, manaCost cost.Mana) *game.Permanent {
	ability := game.EchoTriggeredAbility(manaCost)
	def := &game.CardDef{CardFace: game.CardFace{
		Name:               "Echo Permanent",
		Types:              []types.Card{types.Creature},
		Power:              opt.Val(game.PT{Value: 2}),
		Toughness:          opt.Val(game.PT{Value: 2}),
		TriggeredAbilities: []game.TriggeredAbility{ability},
	}}
	return addCombatPermanent(g, controller, def)
}

func TestEchoTriggersFirstUpkeepAndPaysToKeep(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(1)})
	land := addBasicLandPermanent(g, game.Player1, types.Island)

	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("echo trigger was not put on the stack on the first upkeep")
	}
	agents := [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
	}
	log := TurnLog{}
	engine.resolveTopOfStackWithChoices(g, agents, &log)

	if _, ok := g.PermanentByID(source.ObjectID); !ok {
		t.Fatal("paid echo permanent was sacrificed")
	}
	if !land.Tapped {
		t.Fatal("echo payment did not tap a land")
	}
	if len(log.Choices) != 1 || log.Choices[0].Request.Prompt != "Pay resolution cost?" {
		t.Fatalf("choices = %+v; want single payment prompt", log.Choices)
	}
}

func TestEchoDoesNotTriggerOnLaterUpkeeps(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(1)})
	addBasicLandPermanent(g, game.Player1, types.Island)

	// First upkeep: pay to keep.
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("echo trigger was not put on the stack on the first upkeep")
	}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
	}, &TurnLog{})
	if _, ok := g.PermanentByID(source.ObjectID); !ok {
		t.Fatal("source should survive the first paid upkeep")
	}

	// Second upkeep: no control acquisition since the prior upkeep.
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("echo re-triggered on a later upkeep without a control change")
	}
	if g.Stack.Size() != 0 {
		t.Fatalf("stack size = %d; want empty on later upkeep", g.Stack.Size())
	}
}

func TestEchoSacrificesOnDeclineOrInability(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		lands       int
		choices     [][]int
		wantChoices int
	}{
		{name: "controller declines", lands: 1, choices: [][]int{{0}}, wantChoices: 1},
		{name: "controller cannot pay", lands: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(1)})
			for i := 0; i < test.lands; i++ {
				addBasicLandPermanent(g, game.Player1, types.Island)
			}

			emitBeginningOfStepEvent(g, game.StepUpkeep)
			if !engine.putTriggeredAbilitiesOnStack(g) {
				t.Fatal("echo trigger was not put on the stack")
			}
			log := TurnLog{}
			engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
				game.Player1: &choiceOnlyAgent{choices: test.choices},
			}, &log)

			if _, ok := g.PermanentByID(source.ObjectID); ok {
				t.Fatal("unpaid echo permanent remains on the battlefield")
			}
			if got := g.Players[game.Player1].Graveyard.Size(); got != 1 {
				t.Fatalf("graveyard size = %d; want 1", got)
			}
			if len(log.Choices) != test.wantChoices {
				t.Fatalf("choices = %+v; want %d", log.Choices, test.wantChoices)
			}
			assertEvent(t, g.Events, game.EventPermanentSacrificed, func(event game.Event) bool {
				return event.PermanentID == source.ObjectID
			})
		})
	}
}

func TestEchoRetriggersAfterControlChange(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := choicesProgramEngine(t)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(0)})
	expectEchoAtUpkeep(t, engine, g, game.Player1, source)
	payEcho(engine, g)

	// A persistent static effect gives Player2 control until the Aura leaves.
	setSicknessMainPhase(g, game.Player2)
	castAndResolveRegistered(t, g, engine, game.Player2, "Control Magic", mana.U, 4, source)
	aura := g.Battlefield[len(g.Battlefield)-1]
	expectEchoAtUpkeep(t, engine, g, game.Player2, source)
	payEcho(engine, g)
	expectEchoAtUpkeep(t, engine, g, game.Player2, nil)

	// A third player temporarily takes the creature from the Aura controller.
	// On expiry it returns to Player2, not its owner.
	expectEchoAtUpkeep(t, engine, g, game.Player3, nil)
	setSicknessMainPhase(g, game.Player3)
	castAndResolveWordOfSeizing(t, g, engine, game.Player3, source)
	engine.runCleanupStep(g, simPassPolicies(), &TurnLog{})
	expectEchoAtUpkeep(t, engine, g, game.Player2, source)
	payEcho(engine, g)

	setSicknessMainPhase(g, game.Player1)
	castAndResolveRegistered(t, g, engine, game.Player1, "Disenchant", mana.W, 2, aura)
	expectEchoAtUpkeep(t, engine, g, game.Player1, source)
}

func TestEchoFizzlesWhenSourceLeavesBeforeResolution(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(1)})
	addBasicLandPermanent(g, game.Player1, types.Island)

	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("echo trigger was not put on the stack")
	}
	if !movePermanentToZone(g, source, zone.Graveyard) {
		t.Fatal("failed to move echo source out of play")
	}

	log := TurnLog{}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{}, &log)

	if len(log.Choices) != 0 {
		t.Fatalf("choices = %+v; want no payment prompt for a missing source", log.Choices)
	}
}

func TestEchoBlinkYieldsFreshObligation(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(1)})

	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("echo trigger was not put on the stack")
	}
	if !movePermanentToZone(g, source, zone.Exile) {
		t.Fatal("failed to exile echo source")
	}
	card, ok := g.GetCardInstance(source.CardInstanceID)
	if !ok {
		t.Fatal("source card instance not found")
	}
	returned, ok := createCardPermanent(g, card, game.Player1, zone.Exile)
	if !ok {
		t.Fatal("failed to return echo source")
	}
	if returned.ObjectID == source.ObjectID {
		t.Fatal("blink preserved object identity")
	}

	// The old object's trigger fizzles: its source is gone, so the returned
	// permanent is not sacrificed by it.
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if _, ok := g.PermanentByID(returned.ObjectID); !ok {
		t.Fatal("returned permanent was sacrificed by the old object's trigger")
	}
	// The freshly returned object owes echo again on the next upkeep.
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("returned permanent did not owe a fresh echo on its next upkeep")
	}
}

func TestEchoMultiplePermanentsEachTrigger(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	first := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(1)})
	second := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(1)})

	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("echo triggers were not put on the stack")
	}
	if got := g.Stack.Size(); got != 2 {
		t.Fatalf("stack size = %d; want 2 echo triggers", got)
	}

	log := TurnLog{}
	// Neither controller pays; both are sacrificed.
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{}, &log)
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{}, &log)

	if _, ok := g.PermanentByID(first.ObjectID); ok {
		t.Fatal("first echo permanent should have been sacrificed")
	}
	if _, ok := g.PermanentByID(second.ObjectID); ok {
		t.Fatal("second echo permanent should have been sacrificed")
	}
}

func TestEchoZeroCostIsPayableAndKeepsPermanent(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addEchoPermanent(g, game.Player1, cost.Mana{cost.O(0)})

	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("echo trigger was not put on the stack")
	}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
	}, &TurnLog{})

	if _, ok := g.PermanentByID(source.ObjectID); !ok {
		t.Fatal("echo {0} permanent was sacrificed despite a free, payable cost")
	}
}
