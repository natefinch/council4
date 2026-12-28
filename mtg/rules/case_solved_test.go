package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Case of the Uneaten Feast, pinned Oracle
// 0d8730b5-f7ba-48b0-928d-d8b7685347d3, printing ac63941b-3f78-4bd3-8b05-ca12aaaa006c.
// Its To Solve threshold is 5 life gained this turn and its Solved activation
// sacrifices the Case to grant temporary casting permission to creature cards in
// its controller's graveyard. The fixture isolates those routes; it isn't a card
// definition for registration. Read all nine 2024-02-02 rulings at
// https://api.scryfall.com/cards/ac63941b-3f78-4bd3-8b05-ca12aaaa006c/rulings.
// Official CR, effective November 6, 2026, linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// CR 513.1, 603.2b, 603.4, 608.2a, 720.3a require the controller's end step and
// both checks; 602.2, 602.5, 702.169d gate activation before the cost is paid;
// 113.7a lets the activated ability resolve after sacrifice; 400.7, 702.26d,
// 707.2, 720.3b keep the designation on this object, independent of copied values.
func TestCaseSolved(t *testing.T) {
	t.Run("unsolved_cannot_activate", func(t *testing.T) {
		s := newScenario(t)
		source := s.permanent(game.Player1, caseSolvedFixture()).permanent()
		setMainPhasePriority(s.g, game.Player1)
		activate := action.ActivateAbility(source.ObjectID, 0, nil, 0)
		if actionsContain(s.legalActions(game.Player1), activate) {
			t.Fatal("Engine offers the Case's sacrifice ability while it is unsolved")
		}
		if s.eng.applyAction(s.g, game.Player1, activate) || !s.g.Stack.IsEmpty() || s.g.Players[game.Player1].Graveyard.Contains(source.CardInstanceID) {
			t.Fatal("an attempted unsolved activation used the stack or paid the sacrifice cost")
		}
	})

	t.Run("own_end_step_and_event_time_threshold", func(t *testing.T) {
		s := newScenario(t)
		source := s.permanent(game.Player1, caseSolvedFixture()).permanent()
		gainLife(s.g, game.Player1, 4)
		if queueCaseEndStep(s, game.Player1) {
			t.Fatal("To Solve triggered at four life gained")
		}
		gainLife(s.g, game.Player1, 1)
		if s.eng.putTriggeredAbilitiesOnStack(s.g) || source.Solved {
			t.Fatal("meeting the threshold after the start of the end step retroactively triggered To Solve")
		}
		s.g.Turn.TurnNumber++
		gainLife(s.g, game.Player1, 5)
		if queueCaseEndStep(s, game.Player2) || source.Solved {
			t.Fatal("To Solve triggered on an opponent's end step")
		}
	})

	t.Run("resolve_then_sacrifice_for_permission", func(t *testing.T) {
		s := newScenario(t)
		source := s.permanent(game.Player1, caseSolvedFixture()).permanent()
		cardID := s.graveyard(game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Graveyard creature", Types: []types.Card{types.Creature},
		}})
		activate := action.ActivateAbility(source.ObjectID, 0, nil, 0)
		eligibleCaseEndStep(t, s)
		if source.Solved || actionsContain(s.legalActions(game.Player1), activate) {
			t.Fatal("a pending To Solve trigger unlocked activation before resolving")
		}
		loseLife(s.g, game.Player1, 1) // The printed threshold measures life gained, not net life.
		s.resolveTop()
		if !source.Solved || !source.Counters.IsEmpty() {
			t.Fatal("To Solve did not set the designation without counters")
		}
		if !actionsContain(s.legalActions(game.Player1), activate) || !s.eng.applyAction(s.g, game.Player1, activate) {
			t.Fatal("the solved Case's activation was not offered and accepted")
		}
		if _, live := permanentByObjectID(s.g, source.ObjectID); live || !s.g.Players[game.Player1].Graveyard.Contains(source.CardInstanceID) {
			t.Fatal("activating the ability did not pay its source-sacrifice cost")
		}
		s.resolveTop()
		if !canCastSpellsFromZoneByRuleEffect(s.g, game.Player1, cardID, zone.Graveyard, game.FaceFront, false) {
			t.Fatal("the Solved ability did not resolve and grant permission after the Case was sacrificed")
		}
	})

	t.Run("rechecks_printed_condition", func(t *testing.T) {
		s := newScenario(t)
		def := caseSolvedFixture()
		// Unlike life gained this turn, a life total can fall in response.
		def.TriggeredAbilities[0].Trigger.InterveningCondition.Val.Aggregates[0] = game.AggregateComparison{
			Aggregate: game.AggregateControllerLife, Op: compare.GreaterOrEqual, Value: 40,
		}
		source := s.permanent(game.Player1, def).permanent()
		s.life(game.Player1, 40)
		if !queueCaseEndStep(s, game.Player1) {
			t.Fatal("To Solve did not trigger with its condition true")
		}
		loseLife(s.g, game.Player1, 1)
		log := TurnLog{}
		s.eng.resolveTopOfStack(s.g, &log)
		if source.Solved || len(log.Resolves) != 1 || log.Resolves[0].Result != "intervening if false" {
			t.Fatalf("To Solve must fail its resolving condition check: %+v", log.Resolves)
		}
	})

	t.Run("rechecks_unsolved_condition", func(t *testing.T) {
		s := newScenario(t)
		def := caseSolvedFixture()
		def.TriggeredAbilities = append(def.TriggeredAbilities, def.TriggeredAbilities[0])
		source := s.permanent(game.Player1, def).permanent()
		eligibleCaseEndStep(t, s)
		if s.g.Stack.Size() != 2 {
			t.Fatalf("want two To Solve triggers while unsolved, got %d", s.g.Stack.Size())
		}
		s.resolveTop()
		log := TurnLog{}
		s.eng.resolveTopOfStack(s.g, &log)
		if !source.Solved || len(log.Resolves) != 1 || log.Resolves[0].Result != "intervening if false" {
			t.Fatalf("second To Solve trigger should see the already solved source: %+v", log.Resolves)
		}
	})

	t.Run("countered_trigger_does_not_solve", func(t *testing.T) {
		s := newScenario(t)
		source := s.permanent(game.Player1, caseSolvedFixture()).permanent()
		eligibleCaseEndStep(t, s)
		pending, _ := s.g.Stack.Peek()
		if !counterStackObject(s.g, pending.ID) || !s.g.Stack.IsEmpty() || source.Solved {
			t.Fatal("countering To Solve must leave the Case unsolved")
		}
	})

	t.Run("clone_isolated_and_persists_through_later_turns", func(t *testing.T) {
		s := newScenario(t)
		source := s.permanent(game.Player1, caseSolvedFixture()).permanent()
		eligibleCaseEndStep(t, s)
		branch := s.g.Clone()
		s.eng.resolveTopOfStack(branch, &TurnLog{})
		clonedCase, ok := permanentByObjectID(branch, source.ObjectID)
		activate := action.ActivateAbility(source.ObjectID, 0, nil, 0)
		if !ok || !clonedCase.Solved || source.Solved || !actionsContain(s.eng.legalActions(branch, game.Player1), activate) {
			t.Fatal("the cloned trigger did not solve only the cloned battlefield object")
		}
		s.resolveTop()
		s.eng.runCleanupStep(s.g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		s.g.Turn.TurnNumber++
		setMainPhasePriority(s.g, game.Player1)
		if !actionsContain(s.legalActions(game.Player1), activate) {
			t.Fatal("a later turn without life gain lost the Solved activation")
		}
		gainLife(s.g, game.Player1, 5)
		if queueCaseEndStep(s, game.Player1) {
			t.Fatal("To Solve triggered again on a solved Case")
		}
	})

	t.Run("phasing_and_control_change_keep_designation", func(t *testing.T) {
		s := newScenario(t)
		source := s.permanent(game.Player1, caseSolvedFixture()).permanent()
		eligibleCaseEndStep(t, s)
		s.resolveTop()
		activate := action.ActivateAbility(source.ObjectID, 0, nil, 0)
		if !phaseOutPermanentTrees(s.g, []phaseOutRoot{{permanent: source, phaseInFor: game.Player1}}) ||
			actionsContain(s.legalActions(game.Player1), activate) {
			t.Fatal("a phased-out Case must not offer its Solved ability")
		}
		runUntapStepFor(s.g, s.eng, game.Player1)
		setMainPhasePriority(s.g, game.Player1)
		if source.PhasedOut || !actionsContain(s.legalActions(game.Player1), activate) {
			t.Fatal("phasing in did not restore access to the already Solved ability")
		}
		theft := &game.StackObject{Kind: game.StackSpell, Controller: game.Player2}
		if !applyTypedContinuousEffects(s.g, theft, source, []game.ContinuousEffect{{
			Layer: game.LayerControl, NewController: opt.Val(game.Player2),
		}}, game.DurationUntilEndOfTurn) || effectiveController(s.g, source) != game.Player2 {
			t.Fatal("Case did not change controllers")
		}
		if actionsContain(s.legalActions(game.Player1), activate) {
			t.Fatal("the old controller can still activate the Solved ability")
		}
		s.g.Turn.PriorityPlayer = game.Player2
		if !actionsContain(s.legalActions(game.Player2), activate) {
			t.Fatal("changing controllers removed the solved designation")
		}
	})

	t.Run("new_copy_unsolved_existing_copy_keeps_designation", func(t *testing.T) {
		s := newScenario(t)
		source := s.permanent(game.Player1, caseSolvedFixture()).permanent()
		eligibleCaseEndStep(t, s)
		s.resolveTop()
		def, ok := permanentTokenCopyDef(s.g, source)
		if !ok {
			t.Fatal("could not get the original's copiable values")
		}
		token, ok := createTokenPermanent(s.g, game.Player1, def)
		if !ok || token.Solved || actionsContain(s.legalActions(game.Player1), action.ActivateAbility(token.ObjectID, 0, nil, 0)) {
			t.Fatal("a token created as a copy inherited the solved designation")
		}
		otherDef := caseSolvedFixture()
		otherDef.Name = "Another Case"
		other := s.permanent(game.Player1, otherDef).permanent()
		obj := &game.StackObject{
			Kind: game.StackActivatedAbility, SourceID: source.ObjectID, Controller: game.Player1,
			Targets: []game.Target{game.PermanentTarget(other.ObjectID)},
		}
		resolveInstruction(s.eng, s.g, obj, game.BecomeCopy{Object: game.TargetPermanentReference(0)}, &TurnLog{})
		if effectivePermanentValues(s.g, source).name != otherDef.Name {
			t.Fatal("the solved Case did not become a copy of the other Case")
		}
		if !source.Solved || !actionsContain(s.legalActions(game.Player1), action.ActivateAbility(source.ObjectID, 0, nil, 0)) {
			t.Fatal("becoming a copy of an unsolved Case lost the original object's designation")
		}
	})

	for _, pending := range []bool{false, true} {
		name := "leaving_and_returning_resets_solved"
		if pending {
			name = "old_trigger_cannot_solve_returned_case"
		}
		t.Run(name, func(t *testing.T) {
			s := newScenario(t)
			source := s.permanent(game.Player1, caseSolvedFixture()).permanent()
			eligibleCaseEndStep(t, s)
			if !pending {
				s.resolveTop()
				if !source.Solved {
					t.Fatal("Case did not solve before leaving")
				}
			}
			if !movePermanentToZone(s.g, source, zone.Exile) {
				t.Fatal("Case did not leave the battlefield")
			}
			card, _ := s.g.GetCardInstance(source.CardInstanceID)
			returned, ok := createCardPermanent(s.g, card, game.Player1, zone.Exile)
			if !ok || returned.ObjectID == source.ObjectID {
				t.Fatal("Case did not return as a new battlefield object")
			}
			if pending {
				s.resolveTop()
			}
			if returned.Solved || actionsContain(s.legalActions(game.Player1), action.ActivateAbility(returned.ObjectID, 0, nil, 0)) {
				t.Fatal("returned Case must begin unsolved regardless of its previous existence")
			}
		})
	}
}

func queueCaseEndStep(s *scenario, active game.PlayerID) bool {
	s.g.Turn.Phase, s.g.Turn.Step = game.PhaseEnding, game.StepEnd
	s.g.Turn.ActivePlayer, s.g.Turn.PriorityPlayer = active, active
	emitBeginningOfStepEvent(s.g, game.StepEnd)
	return s.eng.putTriggeredAbilitiesOnStack(s.g)
}

func eligibleCaseEndStep(t *testing.T, s *scenario) {
	t.Helper()
	gainLife(s.g, game.Player1, 5)
	if !queueCaseEndStep(s, game.Player1) {
		t.Fatal("To Solve did not trigger after gaining five life")
	}
}

func caseSolvedFixture() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:     "Case solved-state fixture",
		Types:    []types.Card{types.Enchantment},
		Subtypes: []types.Sub{types.Case},
		ActivatedAbilities: []game.ActivatedAbility{{
			ActivationCondition: opt.Val(game.Condition{SourceSolved: opt.Val(true)}),
			AdditionalCosts:     []cost.Additional{{Kind: cost.AdditionalSacrificeSource, Amount: 1}},
			Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.ApplyRule{
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCastSpellsFromZone,
					AffectedPlayer: game.PlayerYou,
					CastFromZone:   zone.Graveyard,
					SpellTypes:     []types.Card{types.Creature},
				}},
				Duration: game.DurationUntilEndOfTurn,
			}}}}.Ability(),
		}},
		TriggeredAbilities: []game.TriggeredAbility{{
			Trigger: game.TriggerCondition{
				Type:    game.TriggerAt,
				Pattern: game.TriggerPattern{Event: game.EventBeginningOfStep, Step: game.StepEnd, Player: game.TriggerPlayerYou},
				InterveningCondition: opt.Val(game.Condition{
					SourceSolved: opt.Val(false),
					Aggregates: []game.AggregateComparison{{
						Aggregate: game.AggregateControllerGainedLifeThisTurn, Op: compare.GreaterOrEqual, Value: 5,
					}},
				}),
			},
			Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.SolveCase{}}}}.Ability(),
		}},
	}}
}
