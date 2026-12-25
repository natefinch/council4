package game

import (
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func TestValidateCardDefTurnConditions(t *testing.T) {
	condition := func(w TurnWindow) opt.V[Condition] { return opt.Val(Condition{TurnWindow: opt.Val(w)}) }
	validWindow := condition(TurnWindow{Step: opt.Val(StepEnd)})
	for _, test := range []struct {
		name string
		body StaticAbility
		path string
	}{
		{"valid spell window", StaticAbility{CastRestriction: validWindow}, ""},
		{"phase and step disagree", StaticAbility{CastRestriction: condition(TurnWindow{
			Phase: opt.Val(PhaseCombat), Step: opt.Val(StepEnd),
		})}, "CastRestriction.TurnWindow"},
		{"relative window and step disagree", StaticAbility{CastRestriction: condition(TurnWindow{
			Relative: TurnBeforeBlockersInCombat, Step: opt.Val(StepDeclareBlockers),
		})}, "CastRestriction.TurnWindow"},
		{"unknown relative window", StaticAbility{CastRestriction: condition(TurnWindow{Relative: 255})}, "CastRestriction.TurnWindow"},
		{"empty window", StaticAbility{CastRestriction: condition(TurnWindow{})}, "CastRestriction.TurnWindow"},
		{"trigger marker is not a step", StaticAbility{CastRestriction: condition(TurnWindow{Step: opt.Val(StepPrecombatMain)})}, "CastRestriction.TurnWindow"},
		{"mutually exclusive player turns", StaticAbility{CastRestriction: opt.Val(Condition{
			OpponentTurn: true, SourceControllerTurn: true,
		})}, "CastRestriction"},
		{"cast-only static ignores Condition", StaticAbility{CastRestriction: validWindow, Condition: validWindow}, "Condition"},
		{"static effect does not function from hand", StaticAbility{
			ZoneOfFunction: zone.Hand,
			Condition:      validWindow,
			RuleEffects:    []RuleEffect{{Kind: RuleEffectCantCastSpells, AffectedPlayer: PlayerOpponent}},
		}, "Condition"},
		{"ordinary cost modifier ignores legacy scope", StaticAbility{RuleEffects: []RuleEffect{{
			Kind: RuleEffectCostModifier, AffectedPlayer: PlayerYou, RestrictedDuringControllerTurn: true,
			CostModifier: CostModifier{Kind: CostModifierSpell, GenericReduction: 1},
		}}}, "RuleEffects[0].RestrictedDuringControllerTurn"},
		{"static effect honors condition", StaticAbility{
			Condition: validWindow, RuleEffects: []RuleEffect{{Kind: RuleEffectCantCastSpells, AffectedPlayer: PlayerOpponent}},
		}, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			def := &CardDef{CardFace: CardFace{
				Name: "Turn window validation", Types: []types.Card{types.Instant},
				StaticAbilities: []StaticAbility{test.body},
				SpellAbility:    opt.Val(Mode{}.Ability()),
			}}
			issues := ValidateCardDef(def)
			if test.path == "" {
				if len(issues) != 0 {
					t.Fatalf("unexpected issues: %v", issues)
				}

				return
			}
			for _, issue := range issues {
				if strings.HasSuffix(issue.Path, test.path) &&
					(issue.Code == CardDefIssueInvalidCondition || issue.Code == CardDefIssueInvalidRuleEffect) {
					return
				}
			}
			t.Fatalf("expected rejection at %s, got %v", test.path, issues)
		})
	}
}

func TestValidateCardDefRejectsIgnoredTurnScopeInApplyRule(t *testing.T) {
	def := &CardDef{CardFace: CardFace{
		Name: "Turn scope validation", Types: []types.Card{types.Instant},
		SpellAbility: opt.Val(Mode{Sequence: []Instruction{{
			Primitive: ApplyRule{Duration: DurationUntilEndOfTurn, RuleEffects: []RuleEffect{{
				Kind: RuleEffectCostModifier, AffectedPlayer: PlayerOpponent, RestrictedDuringControllerTurn: true,
				CostModifier: CostModifier{Kind: CostModifierSpell, GenericIncrease: 1},
			}}},
		}}}.Ability()),
	}}
	for _, issue := range ValidateCardDef(def) {
		if strings.Contains(issue.Message, "does not honor RestrictedDuringControllerTurn") {
			return
		}
	}
	t.Fatal("ValidateCardDef accepted an ApplyRule cost modifier that silently ignores the turn scope")
}
