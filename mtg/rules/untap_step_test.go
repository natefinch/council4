package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

type untapChoiceAgent struct {
	simPassPolicy
	pick func(PlayerObservation, game.ChoiceRequest) []int
}

func (a *untapChoiceAgent) ChooseChoice(obs PlayerObservation, request game.ChoiceRequest) []int {
	return a.pick(obs, request)
}

func addTappedUntapFixture(g *game.Game, controller game.PlayerID, name string, cardTypes ...types.Card) *game.Permanent {
	permanent := addCombatPermanent(g, controller, &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: cardTypes, Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}})
	permanent.Tapped = true
	return permanent
}

func runBeginningWithUntapAgent(g *game.Game, e *Engine, active game.PlayerID, agent PlayerAgent) *TurnLog {
	var agents [game.NumPlayers]PlayerAgent
	agents[active] = agent
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = active, active
	addCardToLibraryNamed(g, active, "Draw step card")
	log := &TurnLog{}
	e.runBeginningPhase(g, agents, log)
	return log
}

// Source review: Wizards CR effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked from https://magic.wizards.com/en/rules. CR 502.1, 502.3–4 and 101.4
// put phasing first and determine the untap set before a simultaneous action
// without priority. Static Orb Oracle/rulings (printing 86bf43b1-8d4e-4759-bb2d-0b2e03ba7012)
// require a live untapped source and cap each player's own untap at two.
// Unwinding Clock (c3fd1a59-4ade-459f-90d2-1fc67d6d1384; WotC 2011-06-01
// rulings) untaps its controller's artifacts at the same time without choice;
// a prohibition from the artifact's controller's untap step doesn't apply.
// https://api.scryfall.com/cards/86bf43b1-8d4e-4759-bb2d-0b2e03ba7012/rulings
// https://api.scryfall.com/cards/c3fd1a59-4ade-459f-90d2-1fc67d6d1384/rulings
func TestUntapStepConditionalTotalCap(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	clockDef := registry.Lookup("Unwinding Clock")
	backToBasicsDef := registry.Lookup("Back to Basics")
	if clockDef == nil || backToBasicsDef == nil {
		t.Fatal("Unwinding Clock or Back to Basics is missing from the default registry")
	}
	for _, tc := range []struct {
		name            string
		active          game.PlayerID
		orbStartsTapped bool
	}{
		{name: "Untapped_on_controllers_turn", active: game.Player1},
		{name: "Untapped_on_opponents_turn", active: game.Player2},
		{name: "Tapped_on_controllers_turn", active: game.Player1, orbStartsTapped: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			orb := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name: "Conditional cap fixture", Types: []types.Card{types.Artifact},
				StaticAbilities: []game.StaticAbility{{
					Condition:   opt.Val(game.Condition{SourceIsUntapped: true}),
					RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectUntapLimit, UntapLimit: 2}},
				}},
			}})
			orb.Tapped = tc.orbStartsTapped
			first := addTappedUntapFixture(g, tc.active, "First", types.Artifact)
			second := addTappedUntapFixture(g, tc.active, "Second", types.Creature)
			third := addTappedUntapFixture(g, tc.active, "Third", types.Enchantment)
			addCombatPermanent(g, game.Player4, backToBasicsDef)
			clock := addCombatPermanent(g, game.Player3, clockDef)
			clock.Tapped = true
			granted := addTappedUntapFixture(g, game.Player3, "Granted", types.Artifact)
			land := addTappedUntapFixture(g, game.Player3, "Nonbasic artifact land", types.Artifact, types.Land)
			nonartifact := addTappedUntapFixture(g, game.Player3, "Nonartifact", types.Creature)
			unrelated := addTappedUntapFixture(g, game.Player4, "Unrelated artifact", types.Artifact)

			agent := &untapChoiceAgent{pick: func(obs PlayerObservation, request game.ChoiceRequest) []int {
				if tc.orbStartsTapped || request.Kind != game.ChoiceResolution ||
					request.DecisionKind != game.DecisionRules || request.Player != tc.active ||
					obs.Turn.Step != game.StepUntap || request.MinChoices != 2 || request.MaxChoices != 2 ||
					len(request.Options) != 3 || !first.Tapped || !second.Tapped || !third.Tapped ||
					!clock.Tapped || !granted.Tapped || !land.Tapped {
					t.Fatalf("unexpected untap prompt or untap before selection: %+v", request)
				}
				return []int{request.Options[1].Index, request.Options[2].Index}
			}}
			log := runBeginningWithUntapAgent(g, NewEngine(nil), tc.active, agent)
			wantChoices, wantEvents := 1, 5
			if tc.orbStartsTapped {
				wantChoices, wantEvents = 0, 7
			}
			if len(log.Choices) != wantChoices || first.Tapped == tc.orbStartsTapped || second.Tapped ||
				third.Tapped || orb.Tapped || clock.Tapped || granted.Tapped || !nonartifact.Tapped || !unrelated.Tapped {
				t.Fatal("incorrect active-player choice or nonactive-player untap")
			}
			if land.Tapped {
				t.Fatal("Back to Basics blocked Unwinding Clock from untapping the nonbasic artifact land on another player's turn")
			}
			events := stunUntappedEvents(g)
			if len(events) != wantEvents || events[0].SimultaneousID == 0 {
				t.Fatalf("untap events = %+v, want one simultaneous batch of %d", events, wantEvents)
			}
			for _, event := range events {
				if event.SimultaneousID != events[0].SimultaneousID {
					t.Fatal("active-player and Clock untaps were not simultaneous")
				}
			}
		})
	}
}

func TestUntapStepOverlappingCaps(t *testing.T) {
	for _, tc := range []struct {
		name       string
		pickHybrid bool
	}{
		{name: "Hybrid_spends_both_budgets", pickHybrid: true},
		{name: "Single_type_leaves_other_budget"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
				Name: "Overlapping caps fixture", Types: []types.Card{types.Enchantment},
				StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{
					{Kind: game.RuleEffectUntapLimit, UntapLimit: 1, PermanentTypes: []types.Card{types.Artifact}},
					{Kind: game.RuleEffectUntapLimit, UntapLimit: 1, PermanentTypes: []types.Card{types.Creature}},
					{Kind: game.RuleEffectUntapLimit, UntapLimit: 1, PermanentTypes: []types.Card{types.Creature}},
				}}},
			}})
			hybrid := addTappedUntapFixture(g, game.Player1, "Artifact creature", types.Artifact, types.Creature)
			artifact := addTappedUntapFixture(g, game.Player1, "Artifact", types.Artifact)
			creature := addTappedUntapFixture(g, game.Player1, "Creature", types.Creature)
			otherCreature := addTappedUntapFixture(g, game.Player1, "Other creature", types.Creature)
			land := addTappedUntapFixture(g, game.Player1, "Land", types.Land)
			calls := 0
			agent := &untapChoiceAgent{pick: func(_ PlayerObservation, request game.ChoiceRequest) []int {
				calls++
				want := []*game.Permanent{hybrid, artifact, creature, otherCreature}
				pick := 1
				if tc.pickHybrid {
					pick = 0
				} else if calls == 2 {
					want = []*game.Permanent{creature, otherCreature}
				}
				if request.MinChoices != 1 || request.MaxChoices != 1 || !slices.EqualFunc(request.Options,
					want, func(option game.ChoiceOption, p *game.Permanent) bool {
						return slices.Equal(option.Targets, []game.Target{game.PermanentTarget(p.ObjectID)})
					}) {
					t.Fatalf("unexpected overlapping-cap choices: %+v", request)
				}
				return []int{request.Options[pick].Index}
			}}
			log := runBeginningWithUntapAgent(g, NewEngine(nil), game.Player1, agent)
			wantChoices := 2
			if tc.pickHybrid {
				wantChoices = 1
			}
			if len(log.Choices) != wantChoices || hybrid.Tapped == tc.pickHybrid || artifact.Tapped != tc.pickHybrid ||
				!creature.Tapped || otherCreature.Tapped != tc.pickHybrid || land.Tapped {
				t.Fatal("did not choose a legal maximal set across overlapping caps")
			}
		})
	}
}

func TestUntapStepCapEligibilityAndStun(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Artifact cap fixture", Types: []types.Card{types.Enchantment},
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{
			{Kind: game.RuleEffectUntapLimit, UntapLimit: 1, PermanentTypes: []types.Card{types.Artifact}},
		}}},
	}})
	stunned := addTappedUntapFixture(g, game.Player1, "Stunned", types.Artifact)
	stunned.Counters.Add(counter.Stun, 1)
	other := addTappedUntapFixture(g, game.Player1, "Other", types.Artifact)
	other.SummoningSick = true
	skipped := addTappedUntapFixture(g, game.Player1, "Skipped", types.Artifact)
	skipped.SkipsNextUntap = true
	exerted := addTappedUntapFixture(g, game.Player1, "Exerted", types.Artifact)
	exerted.ExertedBy[game.Player1] = true
	untapped := addTappedUntapFixture(g, game.Player1, "Already untapped", types.Artifact)
	untapped.Tapped = false
	prohibited := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Prohibited", Types: []types.Card{types.Artifact},
		StaticAbilities: []game.StaticAbility{game.DoesntUntapStaticBody},
	}})
	prohibited.Tapped = true
	phaser := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Phaser", Types: []types.Card{types.Artifact},
		StaticAbilities: []game.StaticAbility{game.PhasingStaticBody},
	}})
	phaser.Tapped = true

	agent := &untapChoiceAgent{pick: func(_ PlayerObservation, request game.ChoiceRequest) []int {
		if request.MinChoices != 1 || request.MaxChoices != 1 || !slices.EqualFunc(request.Options,
			[]*game.Permanent{stunned, other}, func(option game.ChoiceOption, p *game.Permanent) bool {
				return slices.Equal(option.Targets, []game.Target{game.PermanentTarget(p.ObjectID)})
			}) {
			t.Fatalf("offered ineligible permanents or omitted the stunned one: %+v", request)
		}
		return []int{request.Options[0].Index}
	}}
	log := runBeginningWithUntapAgent(g, e, game.Player1, agent)
	if len(log.Choices) != 1 || !stunned.Tapped || stunned.Counters.Has(counter.Stun) ||
		!other.Tapped || other.SummoningSick || !skipped.Tapped || skipped.SkipsNextUntap ||
		!exerted.Tapped || exerted.ExertedBy[game.Player1] || !prohibited.Tapped ||
		!phaser.PhasedOut || !phaser.Tapped || len(stunUntappedEvents(g)) != 0 {
		t.Fatal("untap attempt did not preserve timing, eligibility, or stun replacement")
	}

	setMainPhasePriority(g, game.Player1)
	e.resolveInstructionWithChoices(g, &game.StackObject{
		Controller: game.Player1,
		Targets:    []game.Target{game.PermanentTarget(other.ObjectID)},
	}, &game.Instruction{Primitive: game.Untap{Object: game.TargetPermanentReference(0)}}, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if other.Tapped {
		t.Fatal("step cap interfered with a resolving untap at another time")
	}
}

// Source review: Back to Basics (0600d6c2-0f72-4e79-a55d-1f06dffa48c2) and
// Choke (e1ce4bab-6eb1-421f-b425-7bb0076defc7) Oracle, no card-specific rulings;
// CR 502.3 (November 6, 2026, linked above): a restriction excludes matching
// permanents from their controller's own turn-based untap.
func TestUntapStepRegisteredBlanketRestrictions(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	for _, name := range []string{"Back to Basics", "Choke"} {
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			e := NewEngine(nil)
			def := registry.Lookup(name)
			if def == nil {
				t.Fatalf("%s is missing from the default registry", name)
			}
			addCombatPermanent(g, game.Player2, def)
			for _, player := range []game.PlayerID{game.Player1, game.Player2} {
				nonbasic := addTappedUntapFixture(g, player, "Nonbasic non-Island", types.Land)
				island := addCombatPermanent(g, player, &game.CardDef{CardFace: game.CardFace{
					Name: "Basic Island", Types: []types.Card{types.Land}, Supertypes: []types.Super{types.Basic},
					Subtypes: []types.Sub{"Island"},
				}})
				island.Tapped = true
				artifact := addTappedUntapFixture(g, player, "Artifact", types.Artifact)
				log := runBeginningWithUntapAgent(g, e, player, nil)
				if nonbasic.Tapped != (name == "Back to Basics") || island.Tapped != (name == "Choke") ||
					artifact.Tapped || len(log.Choices) != 0 {
					t.Fatalf("%s restricted the wrong permanents during %v's untap", name, player)
				}
			}
		})
	}
}
