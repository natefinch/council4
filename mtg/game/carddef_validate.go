package game

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// CardDefIssueCode identifies a class of structural CardDef validation issue.
type CardDefIssueCode string

// Structural validation issue codes identify problems found purely from game
// data without any tooling or runtime policy.
const (
	CardDefIssueNilCard                     CardDefIssueCode = "nil-card"
	CardDefIssueMissingName                 CardDefIssueCode = "missing-name"
	CardDefIssueOracleWithoutAbilities      CardDefIssueCode = "oracle-without-abilities"
	CardDefIssueTargetIndexOutOfRange       CardDefIssueCode = "target-index-out-of-range"
	CardDefIssueInvalidReference            CardDefIssueCode = "invalid-reference"
	CardDefIssueInvalidTargetSpec           CardDefIssueCode = "invalid-target-spec"
	CardDefIssueInvalidKeywordAbility       CardDefIssueCode = "invalid-keyword-ability"
	CardDefIssueInvalidAbilityBody          CardDefIssueCode = "invalid-ability-body"
	CardDefIssueInvalidSelection            CardDefIssueCode = "invalid-selection"
	CardDefIssueInvalidCondition            CardDefIssueCode = "invalid-condition"
	CardDefIssueInvalidRuleEffect           CardDefIssueCode = "invalid-rule-effect"
	CardDefIssueInvalidAlternativeCost      CardDefIssueCode = "invalid-alternative-cost"
	CardDefIssueInvalidAdditionalCostChoice CardDefIssueCode = "invalid-additional-cost-choice"
	CardDefIssueInvalidPrototype            CardDefIssueCode = "invalid-prototype"
)

// CardDefIssue describes one structural problem found in a CardDef.
type CardDefIssue struct {
	// FaceName is the name of the face the issue was found in, or empty for
	// card-level issues.
	FaceName string `json:"face_name,omitempty"`

	// Path is the dot-separated field path within the card definition where
	// the issue was found, or empty for top-level issues.
	Path string `json:"path,omitempty"`

	// Code identifies the class of issue.
	Code CardDefIssueCode `json:"code"`

	// Message is a human-readable description of the issue.
	Message string `json:"message"`
}

// ValidateCardDef performs deep structural validation of a CardDef and returns
// all issues found. A nil card produces a single CardDefIssueNilCard issue.
// ValidateCardDef is a package function rather than a method so that nil
// CardDef values can be diagnosed without a valid receiver.
func ValidateCardDef(card *CardDef) []CardDefIssue {
	v := &cardDefValidator{card: card}
	v.validate()
	return v.issues
}

type cardDefValidator struct {
	card       *CardDef
	issues     []CardDefIssue
	faceLinked map[LinkedKey]int
}

func (v *cardDefValidator) validate() {
	if v.card == nil {
		v.add("", "", CardDefIssueNilCard, "card definition is nil")
		return
	}
	if strings.TrimSpace(v.card.Name) == "" {
		v.add("", "", CardDefIssueMissingName, "card definition has no name")
	}
	v.validateDeclaredLinkedProducers()
	v.validateFace(v.card.Name, "", &v.card.CardFace)
	if v.card.Back.Exists {
		face := v.card.Back.Val
		name := face.Name
		if strings.TrimSpace(name) == "" {
			name = "back face"
		}
		v.validateFace(name, "Back", &face)
	}
	if v.card.Alternate.Exists {
		face := v.card.Alternate.Val
		name := face.Name
		if strings.TrimSpace(name) == "" {
			name = "alternate face"
		}
		v.validateFace(name, "Alternate", &face)
	}
}

// validatePrototype checks a prototype profile (CR 702.160a, 719.1): only the
// front face of a single-faced creature card may carry one, with a nonempty
// mana cost of printable symbols and fixed power and toughness, since a
// prototyped spell and permanent use exactly those values (CR 719.3b).
func (v *cardDefValidator) validatePrototype(faceName, path string, face *CardFace) {
	if !face.Prototype.Exists {
		return
	}
	prototypePath := appendPath(path, "Prototype")
	if path != "" || v.card.Layout != LayoutNormal || v.card.Back.Exists || v.card.Alternate.Exists {
		v.add(faceName, prototypePath, CardDefIssueInvalidPrototype, "prototype requires the front face of a single-faced normal-layout card")
	}
	if !face.HasType(types.Creature) {
		v.add(faceName, prototypePath, CardDefIssueInvalidPrototype, "prototype requires a creature card")
	}
	if problem := face.Prototype.Val.Problem(); problem != "" {
		v.add(faceName, prototypePath, CardDefIssueInvalidPrototype, problem)
	}
	if face.DynamicPower.Exists || face.DynamicToughness.Exists {
		v.add(faceName, prototypePath, CardDefIssueInvalidPrototype, "prototype requires fixed power and toughness")
	}
}

func (v *cardDefValidator) validateFace(faceName, path string, face *CardFace) {
	v.faceLinked = collectFacePublishedLinkedKeys(face)
	buybackCount := 0
	for i := range face.AbilityCount() {
		for _, keyword := range BodyKeywordAbilities(face.BodyAt(i)) {
			if keyword != nil && KeywordAbilityKind(keyword) == Buyback {
				buybackCount++
			}
		}
	}
	if buybackCount != 0 {
		if _, ok := face.BuybackKeyword(); !ok || buybackCount != 1 || face.IsPermanent() ||
			!face.HasType(types.Instant) && !face.HasType(types.Sorcery) {
			v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "buyback requires one parameterized static keyword without buyback-specific X on an instant or sorcery")
		}
	}
	hasAbilities := face.SpellAbility.Exists ||
		face.Overload.Exists ||
		face.MiracleCost.Exists ||
		face.Prototype.Exists ||
		face.EntersPrepared ||
		len(face.ActivatedAbilities) > 0 ||
		len(face.ManaAbilities) > 0 ||
		len(face.LoyaltyAbilities) > 0 ||
		len(face.TriggeredAbilities) > 0 ||
		len(face.ChapterAbilities) > 0 ||
		len(face.ReplacementAbilities) > 0 ||
		len(face.StaticAbilities) > 0 ||
		len(face.AdditionalCosts) > 0 ||
		len(face.AlternativeCosts) > 0 ||
		len(face.AdditionalCostChoices) > 0 ||
		face.FlashSurcharge > 0 ||
		face.DynamicPower.Exists ||
		face.DynamicToughness.Exists
	if strings.TrimSpace(face.OracleText) != "" && !hasAbilities && face.ImplementationID == "" {
		v.add(faceName, path, CardDefIssueOracleWithoutAbilities, "oracle text is non-empty but no abilities or hand-written implementation are defined")
	}
	v.validateEntryChoiceDependencies(faceName, path, face)
	v.validateLinkedExileColorDependencies(faceName, path, face)
	if face.SpellAbility.Exists {
		spellPath := appendPath(path, "SpellAbility")
		content := &face.SpellAbility.Val
		if contentUsesTriggeredX(content) {
			v.add(faceName, spellPath, CardDefIssueInvalidAbilityBody, "X-limited modes and targets are supported only on triggered abilities")
		}
		_, splice := face.SpliceCost()
		v.validateAbilityContentWithLinked(faceName, spellPath, *content, nil, nil, nil,
			!splice && (face.HasType(types.Instant) || face.HasType(types.Sorcery)))
		checkGates := func(path string, specs []TargetSpec) {
			for i, spec := range specs {
				if int(spec.AlternativeCost) > len(face.AlternativeCosts) {
					v.add(faceName, fmt.Sprintf("%s[%d].AlternativeCost", path, i),
						CardDefIssueInvalidTargetSpec, "target references an undeclared alternative cost")
				}
			}
		}
		checkGates(appendPath(spellPath, "SharedTargets"), content.SharedTargets)
		for i, mode := range content.Modes {
			checkGates(appendPath(spellPath, fmt.Sprintf("Modes[%d].Targets", i)), mode.Targets)
		}
	}

	v.validatePrototype(faceName, path, face)
	if face.MiracleCost.Exists && (path != "" || face.HasType(types.Land) || len(face.MiracleCost.Val) == 0 ||
		!face.IsPermanent() && !face.HasType(types.Instant) && !face.HasType(types.Sorcery)) {
		v.add(faceName, appendPath(path, "MiracleCost"), CardDefIssueInvalidAlternativeCost,
			"miracle requires an explicit mana cost on a castable front face")
	}
	if face.Overload.Exists {
		if !face.SpellAbility.Exists {
			v.add(faceName, appendPath(path, "Overload"), CardDefIssueInvalidAlternativeCost, "overload requires a normal spell ability")
		}
		if len(face.Overload.Val.Cost) == 0 {
			v.add(faceName, appendPath(path, "Overload.Cost"), CardDefIssueInvalidAlternativeCost, "overload cost is empty")
		}
		if abilityContentHasTargets(face.Overload.Val.SpellAbility) {
			v.add(faceName, appendPath(path, "Overload.SpellAbility"), CardDefIssueInvalidAlternativeCost, "overload spell ability must not target")
		}
		v.validateAbilityBody(faceName, appendPath(path, "Overload.SpellAbility"), &face.Overload.Val.SpellAbility, nil)
	}
	for i := range face.ActivatedAbilities {
		body := &face.ActivatedAbilities[i]
		bodyPath := appendPath(path, fmt.Sprintf("ActivatedAbilities[%d]", i))
		if body.ReduceBySourceManaCostIfEnteredThisTurn {
			for _, symbol := range face.ManaCost.Val {
				if symbol.Kind != cost.GenericSymbol && symbol.Kind != cost.ColoredSymbol {
					v.add(faceName, appendPath(bodyPath, "ReduceBySourceManaCostIfEnteredThisTurn"), CardDefIssueInvalidAbilityBody,
						"source mana cost reduction supports only generic and ordinary colored symbols")
					break
				}
			}
		}
		v.validateAbilityBody(faceName, bodyPath, body, nil)
	}
	for i := range face.ManaAbilities {
		v.validateAbilityBody(faceName, appendPath(path, fmt.Sprintf("ManaAbilities[%d]", i)), &face.ManaAbilities[i], nil)
	}
	for i := range face.LoyaltyAbilities {
		v.validateAbilityBody(faceName, appendPath(path, fmt.Sprintf("LoyaltyAbilities[%d]", i)), &face.LoyaltyAbilities[i], nil)
	}
	for i := range face.TriggeredAbilities {
		v.validateAbilityBody(faceName, appendPath(path, fmt.Sprintf("TriggeredAbilities[%d]", i)), &face.TriggeredAbilities[i], nil)
	}
	for i := range face.ChapterAbilities {
		chapterPath := appendPath(path, fmt.Sprintf("ChapterAbilities[%d]", i))
		if len(face.ChapterAbilities[i].Chapters) == 0 {
			v.add(faceName, appendPath(chapterPath, "Chapters"), CardDefIssueInvalidAbilityBody, "chapter ability has no chapter numbers")
		}
		for j, chapter := range face.ChapterAbilities[i].Chapters {
			if chapter <= 0 {
				v.add(faceName, appendPath(chapterPath, fmt.Sprintf("Chapters[%d]", j)), CardDefIssueInvalidAbilityBody, "chapter number must be positive")
			}
		}

		v.validateAbilityBody(faceName, chapterPath, &face.ChapterAbilities[i], nil)
	}
	for i := range face.ReplacementAbilities {
		v.validateReplacementAbility(faceName, appendPath(path, fmt.Sprintf("ReplacementAbilities[%d]", i)), &face.ReplacementAbilities[i])
	}
	for i := range face.StaticAbilities {
		static := &face.StaticAbilities[i]
		staticPath := appendPath(path, fmt.Sprintf("StaticAbilities[%d]", i))
		v.validateStaticAbility(faceName, staticPath, static, nil, !face.HasType(types.Land))
	}
	for i, alternative := range face.AlternativeCosts {
		alternativePath := appendPath(path, fmt.Sprintf("AlternativeCosts[%d]", i))
		v.validateAlternativePredicate(faceName, alternativePath, alternative.PrimaryCondition(), true)
		for j, predicate := range alternative.Conditions {
			conditionPath := appendPath(alternativePath, fmt.Sprintf("Conditions[%d]", j))
			v.validateAlternativePredicate(faceName, conditionPath, predicate, false)
		}
	}
	v.validateAdditionalCostChoices(faceName, path, face)
	if face.FlashSurcharge < 0 || face.FlashSurcharge > 0 && face.HasType(types.Land) {
		v.add(faceName, appendPath(path, "FlashSurcharge"), CardDefIssueInvalidAdditionalCostChoice, "flash surcharge must be a positive generic cost on a spell")
	}
}

func (v *cardDefValidator) validateAlternativePredicate(faceName, path string, predicate cost.AlternativePredicate, primary bool) {
	report := func(field, message string) {
		if primary {
			if field == "Kind" {
				field = ""
			}
			field = "Condition" + field
		}
		v.add(faceName, appendPath(path, field), CardDefIssueInvalidAlternativeCost, message)
	}
	switch predicate.Kind {
	case cost.AlternativeConditionNone, cost.AlternativeConditionControlsCommander,
		cost.AlternativeConditionNotYourTurn, cost.AlternativeConditionYourTurn,
		cost.AlternativeConditionOpponentLostLifeThisTurn, cost.AlternativeConditionOpponentGainedLifeThisTurn,
		cost.AlternativeConditionYourTeamCastSpellThisTurn, cost.AlternativeConditionFreerunning:
	case cost.AlternativeConditionControlsPermanentSubtype, cost.AlternativeConditionOpponentControlsPermanentSubtype:
		if predicate.Subtype == "" {
			report("Subtype", "controls-subtype alternative cost has no subtype")
		}
	case cost.AlternativeConditionCreaturesAttacking:
		if predicate.Count < 1 {
			report("Count", "creatures-attacking alternative cost has a non-positive count")
		}
	case cost.AlternativeConditionOpponentCastSpellsThisTurn:
		if predicate.Count < 1 {
			report("Count", "opponent-cast-spells alternative cost has a non-positive count")
		}
	case cost.AlternativeConditionPermanentsOnBattlefield:
		if predicate.Count < 1 {
			report("Count", "permanents-on-battlefield alternative cost has a non-positive count")
		}
		if predicate.PermanentType == "" {
			report("PermanentType", "permanents-on-battlefield alternative cost has no permanent type")
		}
	default:
		report("Kind", "alternative cost has an unknown condition")
	}
}

// validateAdditionalCostChoices checks each printed "pay A or pay B" additional-
// cost choice: it must offer at least two branches, and every branch must pay
// something (additive mana and/or non-mana costs).
func (v *cardDefValidator) validateAdditionalCostChoices(faceName, path string, face *CardFace) {
	if len(face.AdditionalCostChoices) > 0 && len(face.AlternativeCosts) > 0 {
		// The payment planner selects an additional-cost-choice branch by an
		// expanded cost-option index, while alternative costs (evoke, dash,
		// flashback, escape, ...) are looked up by that same option index. A
		// face carrying both would let the two index schemes collide, so this
		// combination is unsupported and must fail closed rather than mis-pay.
		v.add(
			faceName,
			appendPath(path, "AdditionalCostChoices"),
			CardDefIssueInvalidAdditionalCostChoice,
			"a face cannot combine additional-cost choices with alternative costs",
		)
	}
	for i := range face.AdditionalCostChoices {
		choice := face.AdditionalCostChoices[i]
		if len(choice.Options) < 2 {
			v.add(
				faceName,
				appendPath(path, fmt.Sprintf("AdditionalCostChoices[%d].Options", i)),
				CardDefIssueInvalidAdditionalCostChoice,
				"additional-cost choice must offer at least two branches",
			)
		}
		for j := range choice.Options {
			option := choice.Options[j]
			if len(option.Mana) == 0 && len(option.Costs) == 0 {
				v.add(
					faceName,
					appendPath(path, fmt.Sprintf("AdditionalCostChoices[%d].Options[%d]", i, j)),
					CardDefIssueInvalidAdditionalCostChoice,
					"additional-cost choice branch pays neither mana nor a non-mana cost",
				)
			}
			for k := range option.Costs {
				if option.Costs[k].ChoiceGroup != 0 {
					v.add(
						faceName,
						appendPath(path, fmt.Sprintf("AdditionalCostChoices[%d].Options[%d].Costs[%d]", i, j, k)),
						CardDefIssueInvalidAdditionalCostChoice,
						"additional-cost choice branch cost must not carry a ChoiceGroup",
					)
				}
			}
		}
	}
}

func (v *cardDefValidator) validateEntryChoiceDependencies(faceName, path string, face *CardFace) {
	if !faceProvidesEntryCardTypeChoice(face) {
		for i := range face.StaticAbilities {
			for j := range face.StaticAbilities[i].RuleEffects {
				effect := &face.StaticAbilities[i].RuleEffects[j]
				if effect.Kind == RuleEffectCostModifier &&
					effect.CostModifier.ChosenCardTypeFromEntryChoice {
					v.add(
						faceName,
						appendPath(path, fmt.Sprintf("StaticAbilities[%d]", i)),
						CardDefIssueInvalidAbilityBody,
						"chosen card-type cost modifier requires an entry-time card-type choice",
					)
					return
				}
			}
		}
	}
	if faceProvidesEntryTypeChoice(face) {
		return
	}

	for i := range face.ManaAbilities {
		for _, mode := range face.ManaAbilities[i].Content.Modes {
			for j := range mode.Sequence {
				addMana, ok := mode.Sequence[j].Primitive.(AddMana)
				if !ok || !addMana.SpendRider.Exists ||
					addMana.SpendRider.Val.ChosenSubtypeFrom != EntryTypeChoiceKey {
					continue
				}
				v.add(
					faceName,
					appendPath(path, fmt.Sprintf("ManaAbilities[%d]", i)),
					CardDefIssueInvalidAbilityBody,
					"chosen-type mana spend rider requires an entry-time creature-type choice",
				)
				return
			}
		}

	}
	for i := range face.StaticAbilities {
		for j := range face.StaticAbilities[i].RuleEffects {
			effect := &face.StaticAbilities[i].RuleEffects[j]
			if effect.Kind != RuleEffectCostModifier ||
				!effect.CostModifier.ChosenSubtypeFromEntryChoice {
				continue
			}
			v.add(
				faceName,
				appendPath(path, fmt.Sprintf("StaticAbilities[%d]", i)),
				CardDefIssueInvalidAbilityBody,
				"chosen-type cost modifier requires an entry-time creature-type choice",
			)
			return
		}
	}
}

func faceProvidesEntryTypeChoice(face *CardFace) bool {
	for i := range face.ReplacementAbilities {
		if face.ReplacementAbilities[i].Replacement.EntryTypeChoice {
			return true
		}

	}
	return false
}

func faceProvidesEntryCardTypeChoice(face *CardFace) bool {
	for i := range face.ReplacementAbilities {
		if face.ReplacementAbilities[i].Replacement.EntryCardTypeChoice {
			return true
		}
	}
	return false
}

// validateLinkedExileColorDependencies enforces that a mana ability whose colors
// come from a card imprinted by an exile-from-hand effect (Chrome Mox) only
// appears alongside such an effect on the same face. The imprint mana ability is
// useless without an ExileFromHand publishing the same link, so a face that
// declares one without the other is a lowering error rather than a silently
// dead ability.
func (v *cardDefValidator) validateLinkedExileColorDependencies(faceName, path string, face *CardFace) {
	published := map[string]bool{}
	collectExileFromHandLinks(face, published)
	for i := range face.ManaAbilities {
		for _, mode := range face.ManaAbilities[i].Content.Modes {
			for j := range mode.Sequence {
				choose, ok := mode.Sequence[j].Primitive.(Choose)
				if !ok || choose.Choice.Kind != ResolutionChoiceMana ||
					choose.Choice.ColorSource != ResolutionChoiceColorSourceLinkedExileColors {
					continue
				}
				if choose.Choice.LinkID == "" || !published[choose.Choice.LinkID] {
					v.add(
						faceName,
						appendPath(path, fmt.Sprintf("ManaAbilities[%d]", i)),
						CardDefIssueInvalidAbilityBody,
						"linked-exile-color mana ability requires an exile-from-hand effect publishing its link on the same face",
					)
				}
			}
		}
	}
}

// collectExileFromHandLinks records the link keys published by every exile-from-
// hand choose-from-zone primitive (the imprint family: a hand source, an exile
// destination, an object-scoped publish) across the face's ability contents.
func collectExileFromHandLinks(face *CardFace, into map[string]bool) {
	collect := func(content AbilityContent) {
		for _, mode := range content.Modes {
			for i := range mode.Sequence {
				choose, ok := mode.Sequence[i].Primitive.(ChooseFromZone)
				if ok && choose.SourceZone == zone.Hand && choose.Destination.Zone == zone.Exile &&
					choose.Riders.PublishObjectScoped && choose.Riders.PublishLinked != "" {
					into[string(choose.Riders.PublishLinked)] = true
				}
			}
		}
	}
	if face.SpellAbility.Exists {
		collect(face.SpellAbility.Val)
	}
	for i := range face.ActivatedAbilities {
		collect(face.ActivatedAbilities[i].Content)
	}
	for i := range face.TriggeredAbilities {
		collect(face.TriggeredAbilities[i].Content)
	}
	for i := range face.ChapterAbilities {
		collect(face.ChapterAbilities[i].Content)
	}
	for i := range face.LoyaltyAbilities {
		collect(face.LoyaltyAbilities[i].Content)
	}
}

// collectFacePublishedLinkedKeys records the linked keys published by every
// primitive across the face's top-level ability contents. A primitive in one
// ability (e.g. a triggered return-on-leave) may consume a linked key that a
// different ability on the same face publishes (e.g. an enters-the-battlefield
// exile-until-leaves), because the publishing ability always resolves first.
func collectFacePublishedLinkedKeys(face *CardFace) map[LinkedKey]int {
	keys := map[LinkedKey]int{}
	collect := func(content AbilityContent) {
		for _, mode := range content.Modes {
			for i := range mode.Sequence {
				collectInstructionPublishedLinkedKeys(&mode.Sequence[i], i, keys)
			}
		}
	}
	if face.SpellAbility.Exists {
		collect(face.SpellAbility.Val)
	}
	for i := range face.ActivatedAbilities {
		collect(face.ActivatedAbilities[i].Content)
	}
	for i := range face.TriggeredAbilities {
		collect(face.TriggeredAbilities[i].Content)
	}
	for i := range face.ChapterAbilities {
		collect(face.ChapterAbilities[i].Content)
	}
	for i := range face.LoyaltyAbilities {
		collect(face.LoyaltyAbilities[i].Content)
	}
	for i := range face.ManaAbilities {
		collect(face.ManaAbilities[i].Content)
	}
	return keys
}

// collectInstructionPublishedLinkedKeys records the linked key published by an
// instruction's primitive, if any, keyed to its sequence position. It skips a
// body-carrying Tempting-offer instruction's nil top-level primitive and recurses
// into TemptingOfferBody so a body primitive that publishes a linked key is still
// recorded.
func collectInstructionPublishedLinkedKeys(instr *Instruction, position int, keys map[LinkedKey]int) {
	if instr.Primitive != nil {
		refs := instr.Primitive.instructionRefs()
		if key := refs.publishesLinked; key != "" {
			keys[key] = position
		}
		if key := refs.publishesLinkedGroup; key != "" {
			keys[key] = position
		}
	}
	for i := range instr.TemptingOfferBody {
		collectInstructionPublishedLinkedKeys(&instr.TemptingOfferBody[i], position, keys)
	}
}

func abilityContentHasTargets(content AbilityContent) bool {
	if len(content.SharedTargets) > 0 {
		return true
	}
	for _, mode := range content.Modes {
		if len(mode.Targets) > 0 {
			return true
		}
	}
	return false
}

// contentUsesTriggeredX reports whether content limits its modes or targets by
// a triggered ability's X. Spells and activated abilities announce X after
// modes (CR 601.2b, 602.2b), so these limits are meaningful only for triggered
// abilities, whose X is known as they are put on the stack.
func contentUsesTriggeredX(content *AbilityContent) bool {
	if content.MaxModesFromX {
		return true
	}
	for i := range content.SharedTargets {
		if content.SharedTargets[i].MaxTargetsFromX {
			return true
		}
	}
	for i := range content.Modes {
		for j := range content.Modes[i].Targets {
			if content.Modes[i].Targets[j].MaxTargetsFromX {
				return true
			}
		}
	}
	return false
}

func (v *cardDefValidator) validateAbilityBody(faceName, path string, body Ability, targets []TargetSpec) {
	if _, triggered := body.(*TriggeredAbility); !triggered && body != nil {
		if content := BodyContent(body); contentUsesTriggeredX(&content) {
			v.add(faceName, path, CardDefIssueInvalidAbilityBody, "X-limited modes and targets are supported only on triggered abilities")
		}
	}
	switch abilityBody := body.(type) {
	case *AbilityContent:
		v.validateAbilityContent(faceName, path, *abilityBody, targets)
	case *ActivatedAbility:
		if abilityBody.AnyPlayerMayActivate && abilityBody.ZoneOfFunction != zone.None && abilityBody.ZoneOfFunction != zone.Battlefield {
			v.add(faceName, appendPath(path, "AnyPlayerMayActivate"), CardDefIssueInvalidAbilityBody, "any-player permission requires a battlefield activation")
		}
		if abilityBody.ReduceBySourceManaCostIfEnteredThisTurn && abilityBody.ZoneOfFunction != zone.None && abilityBody.ZoneOfFunction != zone.Battlefield {
			v.add(faceName, appendPath(path, "ReduceBySourceManaCostIfEnteredThisTurn"), CardDefIssueInvalidAbilityBody, "source mana cost reduction requires a battlefield activation")
		}
		if abilityBody.ActivationCondition.Exists {
			v.validateCondition(faceName, appendPath(path, "ActivationCondition"), &abilityBody.ActivationCondition.Val, targets)
		}
		for i := range abilityBody.CostModifiers {
			v.validateCostModifier(faceName, appendPath(path, fmt.Sprintf("CostModifiers[%d]", i)), abilityBody.CostModifiers[i], true)
		}
		for i := range abilityBody.KeywordAbilities {
			v.validateKeywordAbility(faceName, appendPath(path, fmt.Sprintf("KeywordAbilities[%d]", i)), abilityBody.KeywordAbilities[i], targets)
		}
		v.validateAbilityContent(faceName, appendPath(path, "Content"), abilityBody.Content, targets)
	case *ManaAbility:
		if len(abilityBody.Content.ProgramReferences()) != 0 {
			v.add(faceName, appendPath(path, "Content"), CardDefIssueInvalidAbilityBody,
				"program-backed mana abilities are unsupported; use inspectable mana instruction sequences")
		}
		if reason := ManaAbilityLibraryMovement(abilityBody); reason != "" {
			v.add(faceName, path, CardDefIssueInvalidAbilityBody,
				"not a mana ability (CR 605.1a): "+reason+"; model it as an activated ability that uses the stack")
		}
		if abilityBody.ActivationCondition.Exists {
			v.validateCondition(faceName, appendPath(path, "ActivationCondition"), &abilityBody.ActivationCondition.Val, targets)
		}
		if len(abilityBody.Content.Modes) > 0 {
			v.validateAbilityContent(faceName, appendPath(path, "Content"), abilityBody.Content, targets)
		}
	case *LoyaltyAbility:
		if abilityBody.ActivationCondition.Exists {
			v.validateCondition(faceName, appendPath(path, "ActivationCondition"), &abilityBody.ActivationCondition.Val, targets)
		}
		v.validateAbilityContent(faceName, appendPath(path, "Content"), abilityBody.Content, targets)
	case *TriggeredAbility:
		if !validTriggeredSourceZone(abilityBody) {
			v.add(faceName, appendPath(path, "ZoneOfFunction"), CardDefIssueInvalidAbilityBody,
				"off-battlefield triggers require an explicit graveyard step, dies, or battlefield-entry trigger with a card source")
		}
		v.validateTriggerPattern(faceName, appendPath(path, "Trigger.Pattern"), &abilityBody.Trigger.Pattern)
		if abilityBody.Trigger.InterveningCondition.Exists {
			v.validateCondition(faceName, appendPath(path, "Trigger.InterveningCondition"), &abilityBody.Trigger.InterveningCondition.Val, targets)
		}
		for i := range abilityBody.KeywordAbilities {
			v.validateKeywordAbility(faceName, appendPath(path, fmt.Sprintf("KeywordAbilities[%d]", i)), abilityBody.KeywordAbilities[i], targets)
		}
		v.validateAbilityContent(faceName, appendPath(path, "Content"), abilityBody.Content, targets)
	case *ChapterAbility:
		v.validateAbilityContent(faceName, appendPath(path, "Content"), abilityBody.Content, targets)
	case *StaticAbility:
		v.validateStaticAbility(faceName, path, abilityBody, targets, false)
	case nil:
		v.add(faceName, path, CardDefIssueInvalidAbilityBody, "ability body is nil")
	default:
		v.add(faceName, path, CardDefIssueInvalidAbilityBody, fmt.Sprintf("unknown ability body %T", body))
	}
}

func (v *cardDefValidator) validateStaticAbility(faceName, path string, abilityBody *StaticAbility, targets []TargetSpec, castableFace bool) {
	if abilityBody.CastRestriction.Exists {
		castPath := appendPath(path, "CastRestriction")
		if !castableFace || abilityBody.CastRestriction.Val.Empty() {
			v.add(faceName, castPath, CardDefIssueInvalidCondition, "cast restriction requires a nonempty condition on a spell face")
		}
		v.validateCondition(faceName, castPath, &abilityBody.CastRestriction.Val, nil)
	}
	if abilityBody.CastWhileSearchingOwnLibrary && abilityBody.ZoneOfFunction != zone.Library {
		v.add(faceName, appendPath(path, "ZoneOfFunction"), CardDefIssueInvalidAbilityBody,
			"search-time casting permission must function from the library")
	}
	if abilityBody.ZoneTransitionPolicy < ZoneTransitionOrdinary ||
		abilityBody.ZoneTransitionPolicy > ZoneTransitionRetainCountersExceptHandLibrary {
		v.add(faceName, appendPath(path, "ZoneTransitionPolicy"), CardDefIssueInvalidAbilityBody, "unknown zone-transition policy")
	}
	if abilityBody.Condition.Exists {
		v.validateCondition(faceName, appendPath(path, "Condition"), &abilityBody.Condition.Val, targets)
		condition := &abilityBody.Condition.Val
		if (condition.TurnWindow.Exists || condition.OpponentTurn) && !staticHonorsTurnCondition(abilityBody) {
			v.add(faceName, appendPath(path, "Condition"), CardDefIssueInvalidCondition,
				"this static ability does not honor the turn condition; use CastRestriction for printed spell restrictions")
		}
	}
	if abilityBody.ExertAsItAttacks.Exists {
		exertPath := appendPath(path, "ExertAsItAttacks")
		if abilityBody.ZoneOfFunction != zone.None && abilityBody.ZoneOfFunction != zone.Battlefield {
			v.add(faceName, exertPath, CardDefIssueInvalidAbilityBody, "exert-as-it-attacks must function on the battlefield")
		}
		if abilityBody.ExertAsItAttacks.Val.WhenYouDo.Exists {
			v.validateAbilityContent(faceName, appendPath(exertPath, "WhenYouDo"), abilityBody.ExertAsItAttacks.Val.WhenYouDo.Val, nil)
		}
	}
	for i := range abilityBody.KeywordAbilities {
		v.validateKeywordAbility(faceName, appendPath(path, fmt.Sprintf("KeywordAbilities[%d]", i)), abilityBody.KeywordAbilities[i], targets)
	}
	for i := range abilityBody.ContinuousEffects {
		effectPath := appendPath(path, fmt.Sprintf("ContinuousEffects[%d]", i))
		v.validateContinuousEffect(faceName, effectPath, &abilityBody.ContinuousEffects[i], targets)
		functionsOffBattlefield := abilityBody.ZoneOfFunction != zone.None && abilityBody.ZoneOfFunction != zone.Battlefield
		if abilityBody.ContinuousEffects[i].SpellSelection != nil && functionsOffBattlefield {
			v.add(faceName, appendPath(effectPath, "SpellSelection"), CardDefIssueInvalidAbilityBody,
				"spell type effects require a static ability that functions on the battlefield")
		}
		if abilityBody.ContinuousEffects[i].OwnedCardSelection != nil && functionsOffBattlefield {
			v.add(faceName, appendPath(effectPath, "OwnedCardSelection"), CardDefIssueInvalidAbilityBody,
				"owned card type effects require a static ability that functions on the battlefield")
		}
	}
	for i := range abilityBody.RuleEffects {
		effectPath := appendPath(path, fmt.Sprintf("RuleEffects[%d]", i))
		effect := &abilityBody.RuleEffects[i]
		v.validateRuleEffect(faceName, effectPath, effect)
		if (effect.Kind == RuleEffectSetMaximumHandSize || effect.Kind == RuleEffectReduceMaximumHandSize) &&
			abilityBody.ZoneOfFunction != zone.None && abilityBody.ZoneOfFunction != zone.Battlefield {
			v.add(faceName, effectPath, CardDefIssueInvalidRuleEffect, "maximum hand size changes require a battlefield static ability")
		}
		if effect.Kind == RuleEffectGrantSpellAlternativeManaCost &&
			abilityBody.ZoneOfFunction != zone.None && abilityBody.ZoneOfFunction != zone.Battlefield {
			v.add(faceName, effectPath, CardDefIssueInvalidRuleEffect, "alternative mana cost grants require a battlefield static ability")
		}
	}
}

func staticHonorsTurnCondition(body *StaticAbility) bool {
	// These fields are consumed directly, not through the static condition
	// evaluator. Put conditional keyword grants in a continuous effect.
	if body.BeginsGameOnBattlefield || body.CrewPowerBonus != 0 || len(body.KeywordAbilities) != 0 {
		return false
	}
	if body.ZoneTransitionPolicy != ZoneTransitionOrdinary || body.CastWhileSearchingOwnLibrary {
		return true
	}
	switch body.ZoneOfFunction {
	case zone.None, zone.Battlefield:
		return len(body.RuleEffects) > 0 || len(body.ContinuousEffects) > 0 || body.ExertAsItAttacks.Exists
	case zone.Stack, zone.Graveyard, zone.Exile:
		return len(body.RuleEffects) > 0 && len(body.ContinuousEffects) == 0
	default:
		return false
	}
}

func (v *cardDefValidator) validateReplacementAbility(faceName, path string, ability *ReplacementAbility) {
	if ability == nil {
		v.add(faceName, path, CardDefIssueInvalidAbilityBody, "replacement ability is nil")
		return
	}
	if ability.UnlessPaid.Exists {
		paymentPath := appendPath(path, "UnlessPaid")
		if err := validateResolutionPayment(ability.UnlessPaid.Val, nil, true); err != nil {
			v.add(faceName, paymentPath, CardDefIssueInvalidAbilityBody, err.Error())
		} else if err := validateEnterBattlefieldResolutionPayment(ability.UnlessPaid.Val); err != nil {
			v.add(faceName, paymentPath, CardDefIssueInvalidAbilityBody, err.Error())
		}
	}
	if ability.Replacement.Condition.Exists {
		v.validateCondition(faceName, appendPath(path, "Replacement.Condition"), &ability.Replacement.Condition.Val, nil)
	}
	v.validateReplacementProgram(faceName, appendPath(path, "Replacement"), &ability.Replacement)
	if ability.Replacement.EntersBecomesCharacteristic {
		v.validateEntersBecomesReplacement(faceName, appendPath(path, "Replacement"), &ability.Replacement)
	}
}

// validateEntersBecomesReplacement checks a continuous static group ETB
// characteristic replacement (Displaced Dinosaurs). The entrant filter must be a
// valid selection, the replacement must grant at least one characteristic, and a
// fixed base power or toughness must set both so the entrant gets a complete P/T.
func (v *cardDefValidator) validateEntersBecomesReplacement(faceName, path string, replacement *ReplacementEffect) {
	if replacement.EntersBecomesSelection != nil {
		v.validateSelection(faceName, appendPath(path, "EntersBecomesSelection"), *replacement.EntersBecomesSelection)
	}
	if len(replacement.EntersBecomesAddTypes) == 0 &&
		len(replacement.EntersBecomesAddSubtypes) == 0 &&
		len(replacement.EntersBecomesAddColors) == 0 &&
		!replacement.EntersBecomesBasePower.Exists &&
		!replacement.EntersBecomesBaseToughness.Exists {
		v.add(faceName, path, CardDefIssueInvalidAbilityBody, "enters-becomes replacement grants no characteristics")
	}
	if replacement.EntersBecomesBasePower.Exists != replacement.EntersBecomesBaseToughness.Exists {
		v.add(faceName, path, CardDefIssueInvalidAbilityBody, "enters-becomes replacement must set both base power and base toughness or neither")
	}
}

func validateEnterBattlefieldResolutionPayment(payment ResolutionPayment) error {
	if payment.DynamicGenericManaCost.Exists && payment.DynamicGenericManaCost.Val != nil {
		if err := validateEnterBattlefieldResolutionPaymentDynamic("dynamic generic mana cost", payment.DynamicGenericManaCost.Val); err != nil {
			return err
		}
	}
	if payment.ManaCostMultiplier.Exists && payment.ManaCostMultiplier.Val != nil {
		if err := validateEnterBattlefieldResolutionPaymentDynamic("mana cost multiplier", payment.ManaCostMultiplier.Val); err != nil {
			return err
		}
	}
	return nil
}

func validateEnterBattlefieldResolutionPaymentDynamic(name string, dynamic *DynamicAmount) error {
	switch dynamic.Kind {
	case DynamicAmountConstant,
		DynamicAmountX,
		DynamicAmountControllerLife,
		DynamicAmountControllerHandSize,
		DynamicAmountControllerGraveyardSize,
		DynamicAmountControllerBasicLandTypeCount,
		DynamicAmountOpponentCount:
		return nil
	case DynamicAmountObjectManaValue,
		DynamicAmountObjectCounters:
		if dynamic.Object != SourcePermanentReference() {
			return fmt.Errorf("enter-the-battlefield replacement %s must reference the source permanent", name)
		}
		return nil
	default:
		return fmt.Errorf("enter-the-battlefield replacement cannot safely evaluate %s kind %d", name, dynamic.Kind)
	}
}

func (v *cardDefValidator) validateAbilityContent(faceName, path string, content AbilityContent, fallbackTargets []TargetSpec) {
	v.validateAbilityContentWithLinked(faceName, path, content, fallbackTargets, nil, nil, false)
}

func (v *cardDefValidator) validateAbilityContentWithLinked(
	faceName, path string,
	content AbilityContent,
	fallbackTargets []TargetSpec,
	inheritedLinked map[LinkedKey]int,
	capturedTargets []TargetSpec,
	spellDivision bool,
) {
	if len(content.Modes) == 0 {
		v.add(faceName, path, CardDefIssueInvalidAbilityBody, "ability content has no modes")
		return
	}
	minModes, maxModes := content.MinModes, content.MaxModes
	if minModes == 0 && maxModes == 0 {
		minModes, maxModes = 1, 1
	}
	if minModes < 0 {
		v.add(faceName, appendPath(path, "MinModes"), CardDefIssueInvalidAbilityBody, "minimum modes must not be negative")
	}
	if maxModes < 1 {
		v.add(faceName, appendPath(path, "MaxModes"), CardDefIssueInvalidAbilityBody, "maximum modes must be at least one")
	}
	if maxModes < minModes {
		v.add(faceName, appendPath(path, "MaxModes"), CardDefIssueInvalidAbilityBody, "maximum modes must not be less than minimum modes")
	}
	if !content.AllowDuplicateModes && maxModes > len(content.Modes) {
		v.add(faceName, appendPath(path, "MaxModes"), CardDefIssueInvalidAbilityBody, "maximum modes exceeds available distinct modes")
	}
	if content.ModesUniquePerTurn && (content.RandomModes || minModes != 1 || maxModes != 1 || len(content.Modes) > 64) {
		v.add(faceName, appendPath(path, "ModesUniquePerTurn"), CardDefIssueInvalidAbilityBody, "per-turn unique modes must choose one nonrandom mode from at most 64 modes")
	}
	if content.MaxModesFromX && (!content.IsModal() || content.MinModes != 0 || content.RandomModes ||
		content.AllowDuplicateModes || content.ModesUniquePerTurn || content.ModeChoiceBonus != (ModeChoiceBonus{})) {
		v.add(faceName, appendPath(path, "MaxModesFromX"), CardDefIssueInvalidAbilityBody, "X-limited modes require a plain \"choose up to\" modal range")
	}
	if bonus := content.ModeChoiceBonus; bonus != (ModeChoiceBonus{}) {
		switch bonus.Condition {
		case ModeChoiceConditionControlsCommander:
			if bonus.ReplaceRange || bonus.MinModes != 0 || bonus.MaxModes != 0 {
				v.add(faceName, appendPath(path, "ModeChoiceBonus"), CardDefIssueInvalidAbilityBody, "commander mode choice bonus must be additive")
			}
			if bonus.AdditionalMaxModes < 1 {
				v.add(faceName, appendPath(path, "ModeChoiceBonus"), CardDefIssueInvalidAbilityBody, "mode choice bonus must add at least one maximum mode")
			}
			if !content.AllowDuplicateModes && maxModes+bonus.AdditionalMaxModes > len(content.Modes) {
				v.add(faceName, appendPath(path, "ModeChoiceBonus"), CardDefIssueInvalidAbilityBody, "mode choice bonus exceeds available modes")
			}
		case ModeChoiceConditionSpellKicked:
			if !bonus.ReplaceRange || bonus.AdditionalMaxModes != 0 {
				v.add(faceName, appendPath(path, "ModeChoiceBonus"), CardDefIssueInvalidAbilityBody, "kicked mode choice bonus must replace the mode range")
			}
			if bonus.MinModes < 0 || bonus.MaxModes < bonus.MinModes {
				v.add(faceName, appendPath(path, "ModeChoiceBonus"), CardDefIssueInvalidAbilityBody, "replacement mode range is invalid")
			}
			if !content.AllowDuplicateModes && bonus.MaxModes > len(content.Modes) {
				v.add(faceName, appendPath(path, "ModeChoiceBonus"), CardDefIssueInvalidAbilityBody, "replacement mode range exceeds available modes")
			}
		default:
			v.add(faceName, appendPath(path, "ModeChoiceBonus"), CardDefIssueInvalidAbilityBody, "mode choice bonus has unsupported condition")
		}
	}
	for i := range content.SharedTargets {
		targetPath := appendPath(path, fmt.Sprintf("SharedTargets[%d]", i))
		v.validateTargetSpecWithDivision(faceName, targetPath, &content.SharedTargets[i], spellDivision)
		v.validateTargetPlayerGraveyard(faceName, targetPath, &content.SharedTargets[i], content.SharedTargets[:i])
	}
	for i := range content.Modes {
		mode := &content.Modes[i]
		modePath := appendPath(path, fmt.Sprintf("Modes[%d]", i))
		if !mode.Program.IsZero() {
			if err := mode.Program.Validate(); err != nil {
				v.add(faceName, appendPath(modePath, "Program"), CardDefIssueInvalidAbilityBody, err.Error())
			}
			if len(mode.Sequence) != 0 {
				v.add(faceName, appendPath(modePath, "Program"), CardDefIssueInvalidAbilityBody, "mode must use either a Go program or an instruction sequence")
			}
		}
		for j := range mode.Targets {
			targetPath := appendPath(modePath, fmt.Sprintf("Targets[%d]", j))
			v.validateTargetSpecWithDivision(faceName, targetPath, &mode.Targets[j], spellDivision)
			prior := mode.Targets[:j]
			if j == 0 {
				prior = content.SharedTargets
			}
			v.validateTargetPlayerGraveyard(faceName, targetPath, &mode.Targets[j], prior)
		}
		targets := append([]TargetSpec(nil), content.SharedTargets...)
		targets = append(targets, mode.Targets...)
		if len(targets) == 0 {
			targets = fallbackTargets
		}
		enclosingTargets := capturedTargets
		if enclosingTargets == nil {
			enclosingTargets = targets
		}
		v.validateInstructionSequence(
			faceName,
			appendPath(modePath, "Sequence"),
			mode.Sequence,
			targets,
			enclosingTargets,
			inheritedLinked,
		)
	}
}

func (v *cardDefValidator) validateKeywordAbility(faceName, path string, ability KeywordAbility, targets []TargetSpec) {
	switch keyword := ability.(type) {
	case SimpleKeyword:
		if keyword.Kind == KeywordNone {
			v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "simple keyword must set Kind")
		}
		if keyword.Kind == Replicate {
			v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "replicate requires a ReplicateKeyword cost")
		}
		if keyword.Kind == Squad {
			v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "squad requires a SquadKeyword cost")
		}
	case WardKeyword:
		v.validateWardKeywordCost(faceName, path, keyword)
	case CumulativeUpkeepKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case EchoKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case EquipKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case ReconfigureKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case EnchantKeyword:
		v.validateTargetSpec(faceName, appendPath(path, "Target"), &keyword.Target)
	case BestowKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
		v.validateTargetSpec(faceName, appendPath(path, "Target"), &keyword.Target)
	case CyclingKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case ScavengeKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case TransmuteKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case UnearthKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case NinjutsuKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case OutlastKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case MutateKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case ReplicateKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
		for _, symbol := range keyword.Cost {
			if symbol.Kind != cost.GenericSymbol && symbol.Kind != cost.ColoredSymbol && symbol.Kind != cost.ColorlessSymbol {
				v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "replicate requires fixed generic, colored or colorless mana")
				break
			}
		}
	case SquadKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
		for _, symbol := range keyword.Cost {
			if symbol.Kind != cost.GenericSymbol && symbol.Kind != cost.ColoredSymbol && symbol.Kind != cost.ColorlessSymbol {
				v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "squad requires fixed generic, colored or colorless mana")
				break
			}
		}
	case KickerKeyword:
		v.validateKickerKeywordCost(faceName, path, keyword)
		if len(keyword.BonusContent.Modes) > 0 {
			v.validateAbilityContent(faceName, appendPath(path, "BonusContent"), keyword.BonusContent, targets)
		}
	case BuybackKeyword:
		if len(keyword.Cost) == 0 && len(keyword.AdditionalCosts) == 0 {
			v.add(faceName, appendPath(path, "Cost"), CardDefIssueInvalidKeywordAbility, "buyback cost must be explicit")
		}
	case GiftKeyword:
		if len(keyword.Delivery.Modes) == 0 {
			v.add(faceName, appendPath(path, "Delivery"), CardDefIssueInvalidKeywordAbility, "gift keyword requires delivery content")
		} else {
			v.validateAbilityContent(faceName, appendPath(path, "Delivery"), keyword.Delivery, targets)
		}
	case MadnessKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case OffspringKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case FlashbackKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case SpliceKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case PlotKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case ForetellKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case MorphKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case DisguiseKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
	case SuspendKeyword:
		v.validateManaKeywordCost(faceName, path, keyword.Cost)
		if keyword.TimeCounters <= 0 {
			v.add(faceName, appendPath(path, "TimeCounters"), CardDefIssueInvalidKeywordAbility, "suspend time counters must be positive")
		}
	case ProtectionKeyword:
		// Count how many mutually exclusive predicate groups are set.
		predicateCount := 0
		if len(keyword.FromColors) > 0 {
			predicateCount++
		}
		if len(keyword.FromTypes) > 0 {
			predicateCount++
		}
		if len(keyword.FromSubtypes) > 0 {
			predicateCount++
		}
		if keyword.Multicolored {
			predicateCount++
		}
		if keyword.Monocolored {
			predicateCount++
		}
		if keyword.Everything {
			predicateCount++
		}
		if keyword.EachColor {
			predicateCount++
		}
		if keyword.ChosenColor {
			predicateCount++
		}
		if keyword.CommanderIdentityComplement {
			predicateCount++
		}
		if predicateCount == 0 {
			v.add(faceName, appendPath(path, "FromColors"), CardDefIssueInvalidKeywordAbility, "protection needs at least one protected predicate")
		} else if predicateCount > 1 {
			v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "protection must use exactly one predicate group (mixed predicates are not supported)")
		}
		// Validate that FromSubtypes values are known creature or land subtypes.
		for _, sub := range keyword.FromSubtypes {
			if !isKnownProtectionSubtype(sub) {
				v.add(faceName, appendPath(path, "FromSubtypes"), CardDefIssueInvalidKeywordAbility,
					fmt.Sprintf("unknown protection subtype %q", string(sub)))
			}
		}
		// Validate that FromTypes values are known renderable card types.
		for _, t := range keyword.FromTypes {
			if !isKnownProtectionCardType(t) {
				v.add(faceName, appendPath(path, "FromTypes"), CardDefIssueInvalidKeywordAbility,
					fmt.Sprintf("unknown protection card type %q", string(t)))
			}
		}
		// Validate that FromColors values are known magic colors.
		for _, c := range keyword.FromColors {
			if !isKnownProtectionColor(c) {
				v.add(faceName, appendPath(path, "FromColors"), CardDefIssueInvalidKeywordAbility,
					fmt.Sprintf("unknown protection color %q", string(c)))
			}
		}
	case ToxicKeyword:
		if keyword.Amount <= 0 {
			v.add(faceName, appendPath(path, "Amount"), CardDefIssueInvalidKeywordAbility, "toxic amount must be positive")
		}
	case HexproofFromKeyword:
		if len(keyword.FromColors) == 0 {
			v.add(faceName, appendPath(path, "FromColors"), CardDefIssueInvalidKeywordAbility, "hexproof from needs at least one color")
		}
		for _, c := range keyword.FromColors {
			if !isKnownProtectionColor(c) {
				v.add(faceName, appendPath(path, "FromColors"), CardDefIssueInvalidKeywordAbility,
					fmt.Sprintf("unknown hexproof-from color %q", string(c)))
			}
		}
	case FabricateKeyword:
		if keyword.Count <= 0 {
			v.add(faceName, appendPath(path, "Count"), CardDefIssueInvalidKeywordAbility, "fabricate count must be positive")
		}
	case HideawayKeyword:
		if keyword.Amount <= 0 {
			v.add(faceName, appendPath(path, "Amount"), CardDefIssueInvalidKeywordAbility, "hideaway amount must be positive")
		}
	case SoulshiftKeyword:
		if keyword.Count <= 0 {
			v.add(faceName, appendPath(path, "Count"), CardDefIssueInvalidKeywordAbility, "soulshift count must be positive")
		}
	case MobilizeKeyword:
		switch keyword.Amount.Dynamic {
		case MobilizeDynamicNone:
			if keyword.Amount.Fixed <= 0 {
				v.add(faceName, appendPath(path, "Amount"), CardDefIssueInvalidKeywordAbility, "mobilize fixed amount must be positive")
			}
		case MobilizeDynamicCreatureCardsInGraveyard:
		default:
			v.add(faceName, appendPath(path, "Amount"), CardDefIssueInvalidKeywordAbility, fmt.Sprintf("unknown mobilize dynamic amount %d", keyword.Amount.Dynamic))
		}
	case DredgeKeyword:
		if keyword.Count <= 0 {
			v.add(faceName, appendPath(path, "Count"), CardDefIssueInvalidKeywordAbility, "dredge count must be positive")
		}
	case RampageKeyword:
		if keyword.Count <= 0 {
			v.add(faceName, appendPath(path, "Count"), CardDefIssueInvalidKeywordAbility, "rampage count must be positive")
		}
	case LandwalkKeyword:
		if !keyword.AnyLand && !keyword.Nonbasic && keyword.Subtype == "" {
			v.add(faceName, appendPath(path, "Subtype"), CardDefIssueInvalidKeywordAbility, "landwalk needs a land subtype, AnyLand, or Nonbasic")
		}
		if keyword.AnyLand && keyword.Subtype != "" {
			v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "landwalk must not combine AnyLand with a subtype")
		}
		if keyword.Nonbasic && (keyword.AnyLand || keyword.Subtype != "") {
			v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "landwalk must not combine Nonbasic with AnyLand or a subtype")
		}
	case BandsWithOtherKeyword:
		if keyword.Quality.Empty() {
			v.add(faceName, appendPath(path, "Quality"), CardDefIssueInvalidKeywordAbility, "bands with other needs a quality")
		}
		v.validateSelection(faceName, appendPath(path, "Quality"), keyword.Quality)
	case SaddleKeyword:
		if keyword.Power <= 0 {
			v.add(faceName, appendPath(path, "Power"), CardDefIssueInvalidKeywordAbility, "saddle power must be positive")
		}
	case CrewKeyword:
		if keyword.Power <= 0 {
			v.add(faceName, appendPath(path, "Power"), CardDefIssueInvalidKeywordAbility, "crew power must be positive")
		}
	case nil:
		v.add(faceName, path, CardDefIssueInvalidKeywordAbility, "keyword ability is nil")
	default:
		v.add(faceName, path, CardDefIssueInvalidKeywordAbility, fmt.Sprintf("unknown keyword ability %T", ability))
	}
}

func (v *cardDefValidator) validateInstructionSequence(
	faceName, path string,
	seq []Instruction,
	targets []TargetSpec,
	capturedTargets []TargetSpec,
	inheritedLinked map[LinkedKey]int,
) {
	if err := validateInstructionSequenceWithLinked(seq, targets, true, inheritedLinked, capturedTargets, true, v.faceLinked); err != nil {
		v.add(faceName, path, CardDefIssueInvalidAbilityBody, err.Error())
	}
	publishedLinked := make(map[LinkedKey]int, len(inheritedLinked))
	maps.Copy(publishedLinked, inheritedLinked)
	for i := range seq {
		instructionPath := appendPath(path, fmt.Sprintf("Instructions[%d]", i))
		if seq[i].OptionalActor.Exists {
			if !seq[i].Optional {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "OptionalActor set on a non-optional instruction")
			}
			referenceTargets := targets
			if seq[i].OptionalActor.Val.Kind() == PlayerReferenceCapturedTargetController {
				referenceTargets = capturedTargets
			}
			v.validatePlayerRef(faceName, appendPath(instructionPath, "OptionalActor"), seq[i].OptionalActor.Val, referenceTargets)
		}
		if seq[i].OptionalActorGroup.Exists {
			if !seq[i].Optional {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "OptionalActorGroup set on a non-optional instruction")
			}
			if seq[i].OptionalActor.Exists {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "OptionalActorGroup and OptionalActor are mutually exclusive")
			}
			for _, problem := range seq[i].OptionalActorGroup.Val.Validate() {
				v.add(faceName, appendPath(instructionPath, "OptionalActorGroup"), CardDefIssueInvalidAbilityBody, problem)
			}
		}
		if seq[i].TemptingOffer {
			if !seq[i].Optional {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "TemptingOffer set on a non-optional instruction")
			}
			if !seq[i].OptionalActorGroup.Exists {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "TemptingOffer requires OptionalActorGroup")
			}
			if len(seq[i].TemptingOfferBody) > 0 {
				v.validateInstructionSequence(
					faceName,
					appendPath(instructionPath, "TemptingOfferBody"),
					seq[i].TemptingOfferBody,
					targets,
					capturedTargets,
					inheritedLinked,
				)
			}
		}
		if seq[i].ForEachPlayerGroup.Exists {
			if seq[i].Optional {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "ForEachPlayerGroup and Optional are mutually exclusive")
			}
			if seq[i].OptionalActor.Exists || seq[i].OptionalActorGroup.Exists || seq[i].TemptingOffer {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "ForEachPlayerGroup is mutually exclusive with the optional-offer fields")
			}
			if seq[i].Primitive == nil {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "ForEachPlayerGroup requires a primitive")
			}
			if _, ok := seq[i].Primitive.(ChooseFromZone); ok {
				// Per-member resolution would move each member's cards before the
				// next member chooses (CR 101.4); ChooseFromZone.Choosers stages them.
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "ForEachPlayerGroup cannot wrap ChooseFromZone; use ChooseFromZone.Choosers")
			}
			for _, problem := range seq[i].ForEachPlayerGroup.Val.Validate() {
				v.add(faceName, appendPath(instructionPath, "ForEachPlayerGroup"), CardDefIssueInvalidAbilityBody, problem)
			}
		}
		effectCondition := seq[i].Condition
		if seq[i].ClearLinkedBeforeGate {
			primitive := seq[i].Primitive
			if PublishedLinkedKey(primitive) == "" ||
				primitive.Kind() != PrimitiveCreateToken && primitive.Kind() != PrimitivePutOnBattlefield &&
					primitive.Kind() != PrimitiveMovePermanent && primitive.Kind() != PrimitiveMoveTopOfLibrary &&
					primitive.Kind() != PrimitiveMoveCard {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "transient publication clearing requires a supported linked publisher")
			}
		}
		if effectCondition.Exists && effectCondition.Val.Condition.Exists {
			condition := effectCondition.Val.Condition.Val
			v.validateCondition(
				faceName,
				appendPath(instructionPath, "Condition.Condition"),
				&condition,
				targets,
			)
		}
		if delayed, ok := seq[i].Primitive.(CreateDelayedTrigger); ok {
			if delayed.Trigger.EventPattern.Exists {
				pattern := delayed.Trigger.EventPattern.Val
				v.validateTriggerPattern(
					faceName,
					appendPath(instructionPath, "Primitive.Trigger.EventPattern"),
					&pattern,
				)
				if delayed.Trigger.Timing != 0 {
					v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "delayed trigger sets both Timing and EventPattern")
				}
				if delayed.Trigger.Window == DelayedWindowNone {
					v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "event delayed trigger has no Window")
				}
				if delayed.Trigger.Window == DelayedWindowUntilFires && !delayed.Trigger.OneShot {
					v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "until-fires delayed trigger must be one-shot")
				}
			} else if delayed.Trigger.Window != DelayedWindowNone {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "fixed-phase delayed trigger sets Window without EventPattern")
			}
			if delayed.Trigger.CapturedObject.Exists {
				if err := firstProblem(delayed.Trigger.CapturedObject.Val.Validate()); err != nil {
					v.add(faceName, appendPath(instructionPath, "Primitive.Trigger.CapturedObject"), CardDefIssueInvalidAbilityBody, err.Error())
				}
			}
			if delayed.Trigger.CapturedObjectGroup.Exists {
				if delayed.Trigger.EventPattern.Exists {
					v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "delayed trigger sets CapturedObjectGroup with EventPattern")
				}
				if delayed.Trigger.CapturedObjectGroup.Val.Kind() != ObjectReferenceLinkedObject {
					v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "delayed trigger CapturedObjectGroup must be a linked-object reference")
				}
				if err := firstProblem(delayed.Trigger.CapturedObjectGroup.Val.Validate()); err != nil {
					v.add(faceName, appendPath(instructionPath, "Primitive.Trigger.CapturedObjectGroup"), CardDefIssueInvalidAbilityBody, err.Error())
				}
			}
			if delayed.Trigger.CapturedCard.Exists {
				if delayed.Trigger.EventPattern.Exists || delayed.Trigger.Timing == 0 {
					v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "delayed CapturedCard requires fixed-phase timing")
				}
				switch delayed.Trigger.CapturedCard.Val.Kind() {
				case ObjectReferenceLinkedObject, ObjectReferenceSourcePermanent, ObjectReferenceSourceCard, ObjectReferenceEventPermanent:
				default:
					v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "delayed CapturedCard has an incompatible reference domain")
				}
				if err := firstProblem(delayed.Trigger.CapturedCard.Val.Validate()); err != nil {
					v.add(faceName, appendPath(instructionPath, "Primitive.Trigger.CapturedCard"), CardDefIssueInvalidAbilityBody, err.Error())
				}
			}
			if delayed.Trigger.CapturedObject.Exists && (delayed.Trigger.CapturedObjectGroup.Exists || delayed.Trigger.CapturedCard.Exists) ||
				delayed.Trigger.CapturedObjectGroup.Exists && delayed.Trigger.CapturedCard.Exists {
				v.add(faceName, instructionPath, CardDefIssueInvalidAbilityBody, "delayed trigger has conflicting captured subject domains")
			}
			if contentUsesTriggeredX(&delayed.Trigger.Content) {
				v.add(faceName, appendPath(instructionPath, "Primitive.Trigger.Content"), CardDefIssueInvalidAbilityBody, "delayed trigger cannot limit modes or targets by X")
			}
			v.validateAbilityContentWithLinked(
				faceName,
				appendPath(instructionPath, "Primitive.Trigger.Content"),
				delayed.Trigger.Content,
				nil,
				publishedLinked,
				targets,
				false,
			)
		}
		if extraTurn, ok := seq[i].Primitive.(TakeExtraTurn); ok {
			for j := range extraTurn.EndStepTriggers {
				v.validateAbilityContentWithLinked(
					faceName,
					appendPath(instructionPath, fmt.Sprintf("Primitive.EndStepTriggers[%d].Content", j)),
					extraTurn.EndStepTriggers[j].Content,
					nil,
					publishedLinked,
					targets,
					false,
				)
			}
		}
		if reflexive, ok := seq[i].Primitive.(CreateReflexiveTrigger); ok {
			v.validateAbilityContentWithLinked(
				faceName,
				appendPath(instructionPath, "Primitive.Trigger.Content"),
				reflexive.Trigger.Content,
				nil,
				publishedLinked,
				targets,
				false,
			)
		}
		if emblem, ok := seq[i].Primitive.(CreateEmblem); ok {
			for j, ability := range emblem.EmblemAbilities {
				v.validateAbilityBody(
					faceName,
					appendPath(instructionPath, fmt.Sprintf("Primitive.EmblemAbilities[%d]", j)),
					ability,
					nil,
				)
			}
		}
		if replacement, ok := seq[i].Primitive.(CreateReplacement); ok && replacement.Replacement != nil {
			v.validateReplacementEffect(
				faceName,
				appendPath(instructionPath, "Primitive.Replacement"),
				replacement.Replacement,
			)
		}
		if seq[i].Primitive != nil {
			refs := seq[i].Primitive.instructionRefs()
			if key := refs.publishesLinked; key != "" {
				publishedLinked[key] = i
			}
			if key := refs.publishesLinkedGroup; key != "" {
				publishedLinked[key] = i
			}
		}
	}
}

func (v *cardDefValidator) validateManaKeywordCost(faceName, path string, manaCost cost.Mana) {
	if len(manaCost) == 0 {
		v.add(faceName, appendPath(path, "Cost"), CardDefIssueInvalidKeywordAbility, "mana-valued keyword cost must be explicit")
	}
}

// validateWardKeywordCost accepts a Ward cost composed of a mana component, one
// or more non-mana additional components ("Ward—Pay 2 life."), or both
// ("Ward—{2}, Pay 2 life."). At least one component must be present.
func (v *cardDefValidator) validateWardKeywordCost(faceName, path string, ward WardKeyword) {
	if len(ward.Cost) == 0 && len(ward.AdditionalCosts) == 0 {
		v.add(faceName, appendPath(path, "Cost"), CardDefIssueInvalidKeywordAbility, "ward cost must be explicit")
	}
}

func (v *cardDefValidator) validateKickerKeywordCost(faceName, path string, kicker KickerKeyword) {
	if len(kicker.Cost) == 0 && len(kicker.AdditionalCosts) == 0 {
		v.add(faceName, appendPath(path, "Cost"), CardDefIssueInvalidKeywordAbility, "kicker cost must be explicit")
	}
}

const knownTargetAllows = TargetAllowPermanent | TargetAllowPlayer | TargetAllowStackObject | TargetAllowCard

func (v *cardDefValidator) validateTargetSpec(faceName, path string, target *TargetSpec) {
	v.validateTargetSpecWithDivision(faceName, path, target, false)
}

func (v *cardDefValidator) validateTargetSpecWithDivision(faceName, path string, target *TargetSpec, spellDivision bool) {
	if target.MinTargets < 0 || target.MaxTargets < 0 {
		v.add(faceName, path, CardDefIssueInvalidTargetSpec, "target counts must be non-negative")
		return
	}
	if target.MaxTargets < target.MinTargets {
		v.add(faceName, path, CardDefIssueInvalidTargetSpec, "max targets is less than min targets")
	}
	if target.DamageDivision != 0 {
		kinds := target.MatchableKinds()
		if !spellDivision {
			v.add(faceName, appendPath(path, "DamageDivision"), CardDefIssueInvalidTargetSpec,
				"damage division is supported only on instant or sorcery spell targets, not on spliced text")
		}
		if target.MaxTargets < 1 || target.MaxTargets > target.DamageDivision ||
			target.CountEqualsX || target.CountEqualsKickerPlusOne || target.MaxTargetsFromTriggerEventX ||
			kinds == 0 || kinds&^(TargetAllowPermanent|TargetAllowPlayer) != 0 || target.Chooser != TargetChooserController {
			v.add(faceName, appendPath(path, "DamageDivision"), CardDefIssueInvalidTargetSpec,
				"damage division requires a positive fixed total and caster-chosen permanent or player targets capped by that total")
		}
	}
	if target.MaxTargetsFromX && (target.MinTargets != 0 || target.MaxTargets < 1 ||
		target.CountEqualsX || target.CountEqualsKickerPlusOne || target.MaxTargetsFromTriggerEventX) {
		v.add(faceName, appendPath(path, "MaxTargetsFromX"), CardDefIssueInvalidTargetSpec, "X-limited targets require an \"up to\" range with a positive ceiling")
	}
	if target.Allow&^knownTargetAllows != 0 {
		v.add(faceName, appendPath(path, "Allow"), CardDefIssueInvalidTargetSpec, "unknown target allow category")
	}
	if !target.Gate.Valid() {
		v.add(faceName, appendPath(path, "Gate"), CardDefIssueInvalidTargetSpec, "unknown target gate")
	}
	if target.AlternativeCost < 0 {
		v.add(faceName, appendPath(path, "AlternativeCost"), CardDefIssueInvalidTargetSpec, "target alternative cost index must be non-negative")
	}
	v.validateStackObjectTargetPredicate(faceName, path, target)
	allowsPermanents := target.Allow&TargetAllowPermanent != 0
	allowsPlayers := target.Allow&TargetAllowPlayer != 0
	allowsCards := target.Allow&TargetAllowCard != 0
	allowsStackObjects := target.Allow&TargetAllowStackObject != 0
	if target.SuspendedCard && (!allowsCards || target.TargetZone != zone.Exile) {
		v.add(faceName, appendPath(path, "SuspendedCard"), CardDefIssueInvalidTargetSpec, "suspended-card targets require an exiled card target")
	}
	if target.GraveyardOfPreviousTargetPlayer &&
		(target.Allow != TargetAllowCard || target.TargetZone != zone.Graveyard || target.Chooser != TargetChooserController) {
		v.add(faceName, appendPath(path, "GraveyardOfPreviousTargetPlayer"), CardDefIssueInvalidTargetSpec, "linked graveyard targets must be graveyard cards chosen by the controller")
	}
	if target.ShareCreatureSubtype &&
		(target.Allow != TargetAllowCard || target.TargetZone != zone.Graveyard || target.Chooser != TargetChooserController ||
			target.MinTargets != 2 || target.MaxTargets != 2 || target.CountEqualsX || target.CountEqualsKickerPlusOne || target.MaxTargetsFromTriggerEventX) {
		v.add(faceName, appendPath(path, "ShareCreatureSubtype"), CardDefIssueInvalidTargetSpec, "shared creature subtype requires exactly two graveyard card targets chosen by the controller")
	}
	if target.ControlledByActivePlayer && target.MatchableKinds() != TargetAllowPermanent {
		v.add(faceName, appendPath(path, "ControlledByActivePlayer"), CardDefIssueInvalidTargetSpec, "active-player control requires a permanent-only target")
	}
	if target.MoreLifeThanControllerAtAnnouncement && (target.Allow != TargetAllowPlayer || target.Chooser != TargetChooserController) {
		v.add(faceName, appendPath(path, "MoreLifeThanControllerAtAnnouncement"), CardDefIssueInvalidTargetSpec, "announcement life comparison requires a player-only target chosen by the controller")
	}
	if !allowsStackObjects && !target.Predicate.Empty() {
		v.add(faceName, appendPath(path, "Predicate"), CardDefIssueInvalidTargetSpec, "stack-object predicate requires a stack-object target")
	}
	if target.Selection.Exists {
		selection := target.Selection.Val
		v.validateSelection(faceName, appendPath(path, "Selection"), selection)
		if target.Allow == TargetAllowUnspecified {
			v.add(faceName, path, CardDefIssueInvalidTargetSpec, "Selection-based TargetSpec must set Allow")
		}
		// A combined "spell or permanent" target allows both stack objects and
		// permanents; its Selection constrains only the permanent alternative,
		// so permanent predicates are legal as long as permanents are allowed.
		if allowsPlayers && !allowsPermanents && selectionHasPermanentPredicates(selection) {
			v.add(faceName, appendPath(path, "Selection"), CardDefIssueInvalidSelection, "player targets cannot use permanent Selection predicates")
		}
		if !allowsPlayers && selection.Player != PlayerAny {
			v.add(faceName, appendPath(path, "Selection.Player"), CardDefIssueInvalidSelection, "non-player targets cannot use a player relation")
		}
		if !allowsPermanents && !allowsPlayers && !allowsCards && !selection.Empty() {
			v.add(faceName, appendPath(path, "Selection"), CardDefIssueInvalidSelection, "Selection requires permanent, card, or player targets")
		}
	}

	switch target.Chooser {
	case TargetChooserController:
	case TargetChooserOpponent:
		if target.MinTargets != 1 || target.MaxTargets != 1 {
			v.add(faceName, path, CardDefIssueInvalidTargetSpec, "non-controller target chooser requires exactly one target")
		}
		controller := ControllerAny
		if target.Selection.Exists {
			controller = target.Selection.Val.Controller
		}
		if controller != ControllerAny && controller != ControllerYou {
			v.add(faceName, appendPath(path, "Selection.Controller"), CardDefIssueInvalidTargetSpec, "opponent target chooser only supports controller-any or controller-you predicates")
		}
	default:
		v.add(faceName, appendPath(path, "Chooser"), CardDefIssueInvalidTargetSpec, "unknown target chooser")
	}
	v.validateTargetControlledBy(faceName, path, target)
}

func (v *cardDefValidator) validateTargetPlayerGraveyard(faceName, path string, target *TargetSpec, prior []TargetSpec) {
	if !target.GraveyardOfPreviousTargetPlayer {
		return
	}
	if len(prior) > 0 {
		previous := prior[len(prior)-1]
		if previous.MatchableKinds() == TargetAllowPlayer && previous.MinTargets == 1 && previous.MaxTargets == 1 &&
			previous.Chooser == TargetChooserController && !previous.CountEqualsX && !previous.CountEqualsKickerPlusOne &&
			!previous.MaxTargetsFromTriggerEventX &&
			(previous.Gate == TargetGateAlways || previous.Gate == target.Gate) &&
			(previous.AlternativeCost == 0 || previous.AlternativeCost == target.AlternativeCost) {
			return
		}
	}
	v.add(faceName, appendPath(path, "GraveyardOfPreviousTargetPlayer"), CardDefIssueInvalidTargetSpec, "linked graveyard targets require a preceding spec for exactly one player on the same cast branch")
}

// validateTargetControlledBy checks a per-player target slot: it names a real
// seat, targets only permanents, is announced by the ability's controller, and
// holds at most one target, matching "up to one target ... that player
// controls".
func (v *cardDefValidator) validateTargetControlledBy(faceName, path string, target *TargetSpec) {
	if !target.ControlledBy.Exists {
		return
	}
	seat := target.ControlledBy.Val
	if seat < 0 || int(seat) >= NumPlayers {
		v.add(faceName, appendPath(path, "ControlledBy"), CardDefIssueInvalidTargetSpec, "per-player target slot names an unknown seat")
	}
	if target.Allow != TargetAllowPermanent {
		v.add(faceName, appendPath(path, "ControlledBy"), CardDefIssueInvalidTargetSpec, "per-player target slot requires a permanent-only target")
	}
	if target.Chooser != TargetChooserController {
		v.add(faceName, appendPath(path, "ControlledBy"), CardDefIssueInvalidTargetSpec, "per-player target slot requires the controller target chooser")
	}
	if target.MaxTargets > 1 {
		v.add(faceName, appendPath(path, "ControlledBy"), CardDefIssueInvalidTargetSpec, "per-player target slot allows at most one target")
	}
}

func (v *cardDefValidator) validateStackObjectTargetPredicate(faceName, path string, target *TargetSpec) {
	kinds := target.Predicate.StackObjectKinds
	knownAllows := target.Allow & knownTargetAllows
	allowsStackObjects := knownAllows&TargetAllowStackObject != 0
	allowsPermanents := knownAllows&TargetAllowPermanent != 0
	// A combined "spell or permanent" target allows both stack objects and
	// permanents; its Selection constrains only the permanent alternative. A
	// stack-only target carries no permanent characteristics, so it must not set
	// a Selection.
	if allowsStackObjects && !allowsPermanents && target.Selection.Exists {
		v.add(faceName, appendPath(path, "Selection"), CardDefIssueInvalidTargetSpec, "stack-object target cannot use Selection")
	}
	if allowsStackObjects && len(kinds) == 0 {
		v.add(faceName, appendPath(path, "Predicate.StackObjectKinds"), CardDefIssueInvalidTargetSpec, "stack-object target must allow at least one stack-object kind")
		return
	}
	if len(kinds) > 0 && !allowsStackObjects {
		v.add(faceName, appendPath(path, "Predicate.StackObjectKinds"), CardDefIssueInvalidTargetSpec, "stack-object kinds require stack-object targets")
	}
	seen := make(map[StackObjectKind]bool, len(kinds))
	allowsSpells := false
	allowsAbilities := false
	for i, kind := range kinds {
		switch kind {
		case StackSpell:
			allowsSpells = true
		case StackActivatedAbility, StackTriggeredAbility:
			allowsAbilities = true
		default:
			v.add(faceName, appendPath(path, fmt.Sprintf("Predicate.StackObjectKinds[%d]", i)), CardDefIssueInvalidTargetSpec, "unknown stack-object kind")
		}
		if seen[kind] {
			v.add(faceName, appendPath(path, fmt.Sprintf("Predicate.StackObjectKinds[%d]", i)), CardDefIssueInvalidTargetSpec, "duplicate stack-object kind")
		}
		seen[kind] = true
	}
	// SpellCardTypes, SpellCardTypesAny, and ExcludedSpellCardTypes qualify only
	// matched spells, so like the spell-shape predicates below they may accompany
	// ability kinds in a mixed target ("target instant spell, sorcery spell,
	// activated ability, or triggered ability") but require that spells be
	// allowed. The runtime matcher ignores spell qualifiers for ability stack
	// objects, restricting only the spell choice (CR 115.4).
	hasSpellTypePredicate := len(target.Predicate.SpellCardTypes) > 0 ||
		len(target.Predicate.SpellCardTypesAny) > 0 ||
		len(target.Predicate.ExcludedSpellCardTypes) > 0
	if hasSpellTypePredicate && !allowsSpells {
		v.add(faceName, appendPath(path, "Predicate"), CardDefIssueInvalidTargetSpec, "spell type predicates require a stack-object target that allows spells")
	}
	if len(target.Predicate.SpellCardTypes) > 0 && len(target.Predicate.SpellCardTypesAny) > 0 {
		v.add(faceName, appendPath(path, "Predicate"), CardDefIssueInvalidTargetSpec, "spell type target cannot combine all-of and any-of predicates")
	}
	if len(target.Predicate.SpellCardTypesAny) == 1 {
		v.add(faceName, appendPath(path, "Predicate.SpellCardTypesAny"), CardDefIssueInvalidTargetSpec, "spell type union requires at least two card types")
	}
	seenTypes := make(map[types.Card]bool, len(target.Predicate.SpellCardTypesAny))
	for i, cardType := range target.Predicate.SpellCardTypesAny {
		if seenTypes[cardType] {
			v.add(faceName, appendPath(path, fmt.Sprintf("Predicate.SpellCardTypesAny[%d]", i)), CardDefIssueInvalidTargetSpec, "duplicate spell card type")
		}
		seenTypes[cardType] = true
	}
	// SpellSupertypes, SpellColorless, SpellColors, SpellExcludedColors, and
	// SpellMulticolored qualify only matched spells, so they may accompany ability
	// kinds in a mixed target but require that spells be allowed.
	hasSpellShapePredicate := len(target.Predicate.SpellSupertypes) > 0 ||
		target.Predicate.SpellColorless ||
		len(target.Predicate.SpellColors) > 0 ||
		len(target.Predicate.SpellExcludedColors) > 0 ||
		target.Predicate.SpellMulticolored
	if hasSpellShapePredicate && !allowsSpells {
		v.add(faceName, appendPath(path, "Predicate"), CardDefIssueInvalidTargetSpec, "spell shape predicates require a stack-object target that allows spells")
	}
	if len(target.Predicate.StackObjectSourceTypes) > 0 && !allowsStackObjects {
		v.add(faceName, appendPath(path, "Predicate.StackObjectSourceTypes"), CardDefIssueInvalidTargetSpec, "stack-object source types require stack-object targets")
	}
	v.validateSpellTargetRequirements(faceName, path, target.Predicate.SpellTargets, allowsSpells, allowsAbilities)
}

// validateSpellTargetRequirements checks a "Counter target spell [or ability]
// that targets <X>" restriction. The restriction filters the matched stack
// object by its own chosen targets, so it requires a stack-object target, and
// each requirement must name a recognized kind and well-formed relations
// (CR 115.9b).
func (v *cardDefValidator) validateSpellTargetRequirements(faceName, path string, requirements []SpellTargetRequirement, allowsSpells, allowsAbilities bool) {
	if len(requirements) == 0 {
		return
	}
	if !allowsSpells && !allowsAbilities {
		v.add(faceName, appendPath(path, "Predicate.SpellTargets"), CardDefIssueInvalidTargetSpec, "spell-target restriction requires stack-object targets")
	}
	for i := range requirements {
		requirement := requirements[i]
		itemPath := appendPath(path, fmt.Sprintf("Predicate.SpellTargets[%d]", i))
		switch requirement.Kind {
		case SpellTargetRequirementPermanent:
			if requirement.Player != PlayerAny {
				v.add(faceName, itemPath, CardDefIssueInvalidTargetSpec, "permanent spell-target requirement cannot set a player relation")
			}
			seenTypes := make(map[types.Card]bool, len(requirement.RequiredTypes))
			for j, cardType := range requirement.RequiredTypes {
				if seenTypes[cardType] {
					v.add(faceName, appendPath(itemPath, fmt.Sprintf("RequiredTypes[%d]", j)), CardDefIssueInvalidTargetSpec, "duplicate required card type")
				}
				seenTypes[cardType] = true
			}
		case SpellTargetRequirementPlayer:
			if len(requirement.RequiredTypes) > 0 || requirement.Controller != ControllerAny || requirement.Power.Exists {
				v.add(faceName, itemPath, CardDefIssueInvalidTargetSpec, "player spell-target requirement cannot set permanent filters")
			}
			if !requirement.Player.Valid() {
				v.add(faceName, itemPath, CardDefIssueInvalidTargetSpec, "unknown player relation")
			}
		default:
			v.add(faceName, itemPath, CardDefIssueInvalidTargetSpec, "unknown spell-target requirement kind")
		}
	}
}

func (v *cardDefValidator) validateSelection(faceName, path string, selection Selection) {
	for _, problem := range selection.Validate() {
		v.add(faceName, path, CardDefIssueInvalidSelection, problem)
	}
}

func selectionHasPermanentPredicates(selection Selection) bool {
	return len(selection.RequiredTypes) > 0 ||
		len(selection.RequiredTypesAny) > 0 ||
		len(selection.ExcludedTypes) > 0 ||
		len(selection.Supertypes) > 0 ||
		selection.ExcludedSupertype != "" ||
		len(selection.SubtypesAny) > 0 ||
		selection.ExcludedSubtype != "" ||
		len(selection.ColorsAny) > 0 ||
		len(selection.ExcludedColors) > 0 ||
		selection.Colorless ||
		selection.Multicolored ||
		selection.Controller != ControllerAny ||
		selection.Tapped != TriAny ||
		selection.CombatState != CombatStateAny ||
		selection.Keyword != KeywordNone ||
		selection.ExcludedKeyword != KeywordNone ||
		selection.ManaValue.Exists ||
		selection.Power.Exists ||
		selection.Toughness.Exists ||
		selection.ExcludeSource ||
		selection.NonToken ||
		selection.TokenOnly
}

// spellTypeSelectionSupported reports whether a SpellSelection uses only the
// type-line predicates a spell's computed type line can answer.
func spellTypeSelectionSupported(selection Selection) bool {
	for _, alternative := range selection.AnyOf {
		if !spellTypeSelectionSupported(alternative) {
			return false
		}
	}
	selection.AnyOf = nil
	selection.RequiredTypes = nil
	selection.RequiredTypesAny = nil
	selection.ExcludedTypes = nil
	selection.Supertypes = nil
	selection.ExcludedSupertype = ""
	selection.SubtypesAny = nil
	selection.ExcludedSubtype = ""
	return reflect.ValueOf(selection).IsZero()
}

// validateTypeLineEffectSelection checks a SpellSelection or OwnedCardSelection:
// it extends only a type-layer effect with no card zone, single affected object
// or basic land type setting, and selects only by type line.
func (v *cardDefValidator) validateTypeLineEffectSelection(faceName, path string, continuous *ContinuousEffect, selection Selection, kind, subjects string) {
	if continuous.Layer != LayerType || continuous.CardZone != zone.None ||
		continuous.AffectedSource || continuous.AffectedObjectID != 0 || len(continuous.SetBasicLandTypes) > 0 {
		v.add(faceName, path, CardDefIssueInvalidAbilityBody,
			kind+" type effects require the type layer, no card zone, no single affected object and no basic land type setting")
	}
	v.validateSelection(faceName, path, selection)
	if !spellTypeSelectionSupported(selection) {
		v.add(faceName, path, CardDefIssueInvalidSelection,
			kind+" type effects select "+subjects+" only by type, supertype and subtype")
	}
}

func (v *cardDefValidator) validateContinuousEffect(faceName, path string, continuous *ContinuousEffect, targets []TargetSpec) {
	if continuous.SetPowerToManaValue || continuous.SetToughnessToManaValue {
		if continuous.Layer != LayerPowerToughnessSet ||
			continuous.SetPowerToManaValue && (continuous.SetPower.Exists || continuous.SetPowerDynamic.Exists) ||
			continuous.SetToughnessToManaValue && (continuous.SetToughness.Exists || continuous.SetToughnessDynamic.Exists) {
			v.add(faceName, path, CardDefIssueInvalidAbilityBody, "mana-value base characteristics require layer 7b and no competing setter")
		}
	}
	if continuous.CardZone != zone.None {
		if continuous.CardZone < zone.Library || continuous.CardZone > zone.Command ||
			continuous.CardZone == zone.Battlefield || continuous.Layer != LayerAbility ||
			continuous.AffectedSource || continuous.AffectedObjectID != 0 || !continuous.Group.Empty() {
			v.add(faceName, appendPath(path, "CardZone"), CardDefIssueInvalidAbilityBody, "card-zone effects require the ability layer and no permanent target")
		}
		if continuous.CardSelection != nil {
			v.validateSelection(faceName, appendPath(path, "CardSelection"), *continuous.CardSelection)
			if handCardSelectionHasUnsupportedPredicates(*continuous.CardSelection) {
				v.add(faceName, appendPath(path, "CardSelection"), CardDefIssueInvalidSelection, "card-zone ability effects support printed card characteristics")
			}
		}
	}
	if continuous.SpellSelection != nil {
		v.validateTypeLineEffectSelection(faceName, appendPath(path, "SpellSelection"), continuous, *continuous.SpellSelection, "spell", "spells")
	}
	if continuous.OwnedCardSelection != nil {
		v.validateTypeLineEffectSelection(faceName, appendPath(path, "OwnedCardSelection"), continuous, *continuous.OwnedCardSelection, "owned card", "cards")
	}
	if len(continuous.SetBasicLandTypes) > 0 {
		if continuous.Layer != LayerType {
			v.add(faceName, appendPath(path, "Layer"), CardDefIssueInvalidAbilityBody, "setting basic land types requires the type layer")
		}
		for _, subtype := range continuous.SetBasicLandTypes {
			if subtype != types.Plains && subtype != types.Island && subtype != types.Swamp &&
				subtype != types.Mountain && subtype != types.Forest {
				v.add(faceName, appendPath(path, "SetBasicLandTypes"), CardDefIssueInvalidAbilityBody, "setting basic land types requires basic land subtypes")
			}
		}
	}
	for i := range continuous.AddAbilities {
		abilityPath := appendPath(path, fmt.Sprintf("AddAbilities[%d]", i))
		v.validateAbilityBody(faceName, abilityPath, continuous.AddAbilities[i], nil)
		if manaAbility, ok := continuous.AddAbilities[i].(*ManaAbility); ok &&
			!IsTapAnyColorManaAbility(manaAbility) &&
			!isTapTwoManaOfAnyOneColorAbility(manaAbility) &&
			!IsTapColorlessManaAbility(manaAbility) &&
			!IsTapOneColorManaAbility(manaAbility) &&
			!IsTapSacrificeAnyOneColorManaAbility(manaAbility) &&
			!IsTapSacrificeAnyColorManaAbility(manaAbility) &&
			!IsTapAnyColorCreatureSpellRestrictedManaAbility(manaAbility) {
			v.add(faceName, abilityPath, CardDefIssueInvalidAbilityBody, "continuous effects support only the standard tap-for-one-mana-of-any-color ability, the tap-for-two-mana-of-any-one-color ability, the bare tap-for-one-mana ability, the Treasure-style sacrifice mana ability, the count-1 sacrifice any-color mana ability, or the any-color mana ability restricted to casting creature spells")
		}
	}
	if continuous.CopyValues.Exists {
		for i, body := range continuous.CopyValues.Val.Abilities {
			v.validateAbilityBody(faceName, appendPath(path, fmt.Sprintf("CopyValues.Abilities[%d]", i)), body, nil)
		}
	}
	if len(continuous.AddAbilities) > 0 && continuous.Layer != LayerAbility {
		v.add(faceName, appendPath(path, "Layer"), CardDefIssueInvalidAbilityBody, "granted abilities require the ability layer")
	}
	if continuous.AffectedSource && !continuous.Group.Empty() {
		v.add(faceName, path, CardDefIssueInvalidReference, "continuous effect sets both AffectedSource and Group")
	}
	if continuous.NewControllerRef.Exists {
		if continuous.NewController.Exists {
			v.add(faceName, appendPath(path, "NewControllerRef"), CardDefIssueInvalidReference, "continuous effect sets both NewController and NewControllerRef")
		}
		if continuous.Layer != LayerControl {
			v.add(faceName, appendPath(path, "Layer"), CardDefIssueInvalidAbilityBody, "NewControllerRef requires the control layer")
		}
		v.validatePlayerRef(faceName, appendPath(path, "NewControllerRef"), continuous.NewControllerRef.Val, targets)
	}
	if continuous.NewControllerIsMonarch {
		if continuous.NewController.Exists || continuous.NewControllerRef.Exists {
			v.add(faceName, appendPath(path, "NewControllerIsMonarch"), CardDefIssueInvalidReference, "continuous effect sets NewControllerIsMonarch together with NewController or NewControllerRef")
		}
		if continuous.Layer != LayerControl {
			v.add(faceName, appendPath(path, "Layer"), CardDefIssueInvalidAbilityBody, "NewControllerIsMonarch requires the control layer")
		}
	}
	if !continuous.Group.Empty() {
		v.validateGroupRef(faceName, appendPath(path, "Group"), continuous.Group, targets)
	}
	if continuous.AddSubtypeFromEntryChoice != "" {
		if continuous.AddSubtypeFromEntryChoice != EntryTypeChoiceKey {
			v.add(faceName, appendPath(path, "AddSubtypeFromEntryChoice"), CardDefIssueInvalidReference, "entry-choice subtype reference must use EntryTypeChoiceKey")
		}
		if continuous.Layer != LayerType {
			v.add(faceName, appendPath(path, "Layer"), CardDefIssueInvalidAbilityBody, "entry-choice subtype reference requires the type layer")
		}
		if !continuous.AffectedSource && continuous.Group.Empty() {
			v.add(faceName, appendPath(path, "AffectedSource"), CardDefIssueInvalidReference, "entry-choice subtype reference must affect its source or a group")
		}
	}
	if continuous.SetNameFromSourceChoice != "" {
		if continuous.SetNameFromSourceChoice != AttachmentCardNameChoiceKey {
			v.add(faceName, appendPath(path, "SetNameFromSourceChoice"), CardDefIssueInvalidReference, "source-choice name reference must use AttachmentCardNameChoiceKey")
		}
		if continuous.Layer != LayerText {
			v.add(faceName, appendPath(path, "Layer"), CardDefIssueInvalidAbilityBody, "source-choice name reference requires the text layer")
		}
		if !continuous.AffectedSource && continuous.Group.Empty() {
			v.add(faceName, appendPath(path, "AffectedSource"), CardDefIssueInvalidReference, "source-choice name reference must affect its source or a group")
		}
	}
	if continuous.SetSubtypeFromSourceChoice != "" {
		switch continuous.SetSubtypeFromSourceChoice {
		case AttachmentSubtypeChoiceKey:
		case EntryTypeChoiceKey:
			// The entry choice is a creature type ("choose a creature type"),
			// so it can overwrite only creature types (Conspiracy).
			if continuous.SetSubtypeChoiceType != types.Creature {
				v.add(faceName, appendPath(path, "SetSubtypeChoiceType"), CardDefIssueInvalidReference, "entry-choice subtype overwrite must replace creature types")
			}
		default:
			v.add(faceName, appendPath(path, "SetSubtypeFromSourceChoice"), CardDefIssueInvalidReference, "source-choice subtype reference must use AttachmentSubtypeChoiceKey or EntryTypeChoiceKey")
		}
		if continuous.SetSubtypeChoiceType == "" {
			v.add(faceName, appendPath(path, "SetSubtypeChoiceType"), CardDefIssueInvalidReference, "source-choice subtype reference requires a card-type family")
		}
		if continuous.Layer != LayerType {
			v.add(faceName, appendPath(path, "Layer"), CardDefIssueInvalidAbilityBody, "source-choice subtype reference requires the type layer")
		}
		if !continuous.AffectedSource && continuous.Group.Empty() {
			v.add(faceName, appendPath(path, "AffectedSource"), CardDefIssueInvalidReference, "source-choice subtype reference must affect its source or a group")
		}
	} else if continuous.SetSubtypeChoiceType != "" {
		v.add(faceName, appendPath(path, "SetSubtypeChoiceType"), CardDefIssueInvalidReference, "source-choice subtype family requires a source-choice key")
	}
}

// validateCastEntryCounters checks a cast-permission entry-counter rider: only
// a cast-from-zone permission carries one, and each placement is a fixed
// positive number of counters of a recognized kind.
func (v *cardDefValidator) validateCastEntryCounters(faceName, path string, effect *RuleEffect) {
	if len(effect.CastEntryCounters) == 0 {
		return
	}
	if effect.Kind != RuleEffectCastFromZone && effect.Kind != RuleEffectCastSpellsFromZone {
		v.add(faceName, appendPath(path, "CastEntryCounters"), CardDefIssueInvalidRuleEffect, "entry-counter riders require a cast-from-zone permission")
		return
	}
	for i, placement := range effect.CastEntryCounters {
		if !placement.Kind.Valid() || placement.Kind.PlayerOnly() || placement.Amount <= 0 || placement.AmountFromX || placement.Dynamic.Exists {
			v.add(faceName, appendPath(path, fmt.Sprintf("CastEntryCounters[%d]", i)), CardDefIssueInvalidRuleEffect, "entry-counter riders require a permanent counter kind and a fixed positive amount")
		}
	}
}

// honorsControllerTurnScope follows the rule-effect consumers, not just the
// effect kind: only the grouped per-object spell modifier reads the old field.
func (effect *RuleEffect) honorsControllerTurnScope() bool {
	switch effect.Kind {
	case RuleEffectCantCastSpells, RuleEffectCantCastFromZones, RuleEffectCantActivateAbilities,
		RuleEffectCastLimitPerTurn, RuleEffectDrawLimitPerTurn, RuleEffectPlayFromGraveyardPerPermanentType, RuleEffectGrantGraveyardCardKeyword:
		return true
	case RuleEffectCostModifier:
		modifier := &effect.CostModifier
		return !effect.AffectedSource && modifier.Kind == CostModifierSpell &&
			modifier.PerObjectReduction > 0 && modifier.SharedExiledCardTypeReduction == 0
	default:
		return false
	}
}

func (v *cardDefValidator) validateRuleEffect(faceName, path string, effect *RuleEffect) {
	if effect == nil {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "rule effect is nil")
		return
	}
	if !effect.Kind.Valid() {
		v.add(faceName, appendPath(path, "Kind"), CardDefIssueInvalidRuleEffect, "rule effect has an unsupported kind")
		return
	}
	if effect.RestrictedDuringControllerTurn && !effect.honorsControllerTurnScope() {
		v.add(faceName, appendPath(path, "RestrictedDuringControllerTurn"), CardDefIssueInvalidRuleEffect,
			"this rule effect does not honor the turn scope; put the turn condition on the static ability instead")
	}
	v.validateCastEntryCounters(faceName, path, effect)
	if effect.AttackTaxSacrificeType != "" && effect.Kind != RuleEffectAttackTaxPerCreature {
		v.add(faceName, appendPath(path, "AttackTaxSacrificeType"), CardDefIssueInvalidRuleEffect, "only per-creature attack taxes can charge a sacrifice")
	}
	if effect.AttackTaxPhyrexianColor != "" && effect.Kind != RuleEffectAttackTaxPerCreature {
		v.add(faceName, appendPath(path, "AttackTaxPhyrexianColor"), CardDefIssueInvalidRuleEffect, "only per-creature attack taxes can charge Phyrexian mana")
	}
	if effect.RequiredBlockAttackerRef.Exists || effect.RequiredBlockAttacker != 0 {
		v.add(faceName, appendPath(path, "RequiredBlockAttackerRef"), CardDefIssueInvalidRuleEffect, "a directed block requirement must be created by an ApplyRule instruction")
	}
	if effect.ExemptBlockerID != 0 {
		v.add(faceName, appendPath(path, "ExemptBlockerID"), CardDefIssueInvalidRuleEffect, "a blocker exemption names an object chosen at resolution, not in a static declaration")
	}
	if err := effect.BlockerRestriction.validate(); err != nil {
		v.add(faceName, appendPath(path, "BlockerRestriction"), CardDefIssueInvalidRuleEffect, err.Error())
	}
	switch effect.Kind {
	case RuleEffectPlayFromGraveyardPerPermanentType:
		if effect.PermissionKey == "" || effect.AffectedPlayer != PlayerYou ||
			effect.CastFromZone != zone.Graveyard || !effect.RestrictedDuringControllerTurn ||
			effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 ||
			effect.AffectedCardID != 0 || effect.WithoutPayingManaCost || effect.SpendAnyMana != ManaSpendNormal {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "permanent-type play permissions require a key, the controller's graveyard and turn, and ordinary costs")
		}
	case RuleEffectCostModifier:
		v.validateCostModifier(faceName, appendPath(path, "CostModifier"), effect.CostModifier, false)
		if len(effect.CostModifier.PerTargetBeyondFirstIncrease) > 0 && !effect.AffectedSource {
			v.add(faceName, appendPath(path, "AffectedSource"), CardDefIssueInvalidRuleEffect, "per-target-beyond-first cost increases must affect their source spell")
		}
		if len(effect.CostModifier.ColoredReduction) > 0 && !effect.AffectedSource {
			v.add(faceName, appendPath(path, "AffectedSource"), CardDefIssueInvalidRuleEffect, "colored cost reductions must affect their source spell")
		}
	case RuleEffectGrantHandCardAbility:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "hand-card ability grants must set affected player")
		}
		v.validateSelection(faceName, appendPath(path, "CardSelection"), effect.CardSelection)
		if effect.CardSelection.Empty() {
			v.add(faceName, appendPath(path, "CardSelection"), CardDefIssueInvalidSelection, "hand-card ability grants require a card selection")
		}
		if handCardSelectionHasUnsupportedPredicates(effect.CardSelection) {
			v.add(faceName, appendPath(path, "CardSelection"), CardDefIssueInvalidSelection, "hand-card ability grants support only printed card characteristics")
		}
		cyclingCost, ok := ActivatedBodyCyclingCost(&effect.GrantedAbility)
		if !ok {
			v.add(faceName, appendPath(path, "GrantedAbility"), CardDefIssueInvalidRuleEffect, "hand-card ability grant must grant Cycling")
			return
		}
		if effect.GrantedAbility.ZoneOfFunction != zone.Hand {
			v.add(faceName, appendPath(path, "GrantedAbility.ZoneOfFunction"), CardDefIssueInvalidRuleEffect, "hand-card granted ability must function from hand")
		}
		if !reflect.DeepEqual(effect.GrantedAbility, CyclingActivatedAbility(cyclingCost)) {
			v.add(faceName, appendPath(path, "GrantedAbility"), CardDefIssueInvalidRuleEffect, "hand-card ability grant must use the standard Cycling ability template")
		}
	case RuleEffectGrantGraveyardCardKeyword:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "graveyard-card keyword grants must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "graveyard-card keyword grants cannot affect a permanent")
		}
		v.validateSelection(faceName, appendPath(path, "CardSelection"), effect.CardSelection)
		if effect.CardSelection.Empty() {
			v.add(faceName, appendPath(path, "CardSelection"), CardDefIssueInvalidSelection, "graveyard-card keyword grants require a card selection")
		}
		if handCardSelectionHasUnsupportedPredicates(effect.CardSelection) {
			v.add(faceName, appendPath(path, "CardSelection"), CardDefIssueInvalidSelection, "graveyard-card keyword grants support only printed card characteristics")
		}
		if effect.GrantedKeyword == KeywordNone {
			v.add(faceName, appendPath(path, "GrantedKeyword"), CardDefIssueInvalidRuleEffect, "graveyard-card keyword grant must grant a keyword")
		}
		v.validateGraveyardCastGrantCost(faceName, appendPath(path, "GraveyardCastCost"), effect)
	case RuleEffectGrantSpellKeyword:
		if effect.AffectedController == ControllerAny {
			v.add(faceName, appendPath(path, "AffectedController"), CardDefIssueInvalidRuleEffect, "spell keyword grants must set affected controller")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "spell keyword grants cannot affect a permanent")
		}
		v.validateSelection(faceName, appendPath(path, "CardSelection"), effect.CardSelection)
		if !effect.CardSelection.Empty() && handCardSelectionHasUnsupportedPredicates(effect.CardSelection) {
			v.add(faceName, appendPath(path, "CardSelection"), CardDefIssueInvalidSelection, "spell keyword grants support only printed card characteristics")
		}
		switch effect.GrantedKeyword {
		case Improvise, Convoke, Delve:
		case Cascade:
			if effect.AppliesToNextSpellOnly {
				v.add(faceName, appendPath(path, "AppliesToNextSpellOnly"), CardDefIssueInvalidRuleEffect, "cascade spell grants cannot be next-spell-only")
			}
		case KeywordNone:
			v.add(faceName, appendPath(path, "GrantedKeyword"), CardDefIssueInvalidRuleEffect, "spell keyword grant must grant a keyword")
		default:
			v.add(faceName, appendPath(path, "GrantedKeyword"), CardDefIssueInvalidRuleEffect, "spell keyword grants support only improvise, convoke, delve, or cascade")
		}
		switch effect.CastFromZone {
		case zone.None, zone.Hand, zone.Graveyard, zone.Exile, zone.Library, zone.Command:
		default:
			v.add(faceName, appendPath(path, "CastFromZone"), CardDefIssueInvalidRuleEffect, "spell keyword grant cast-from zone must be a zone spells are cast from")
		}
	case RuleEffectGrantSpellAlternativeManaCost:
		if len(effect.GrantedAlternativeManaCost) == 0 || slices.ContainsFunc(effect.GrantedAlternativeManaCost, func(symbol cost.Symbol) bool {
			return symbol.Kind == cost.VariableSymbol
		}) {
			v.add(faceName, appendPath(path, "GrantedAlternativeManaCost"), CardDefIssueInvalidRuleEffect, "granted alternative mana cost must be explicit and cannot include X")
		}
	case RuleEffectSetMaximumHandSize, RuleEffectReduceMaximumHandSize:
		if !effect.AffectedPlayer.Valid() || effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "maximum hand size changes must set an affected player relation")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "maximum hand size changes cannot affect a permanent")
		}
		if effect.MaximumHandSizeAmount < 0 || (effect.Kind == RuleEffectReduceMaximumHandSize && effect.MaximumHandSizeAmount == 0) {
			v.add(faceName, appendPath(path, "MaximumHandSizeAmount"), CardDefIssueInvalidRuleEffect, "a maximum hand size must be nonnegative and a reduction must be positive")
		}
	case RuleEffectNoMaximumHandSize, RuleEffectLifeTotalCantChange, RuleEffectPlayWithTopCardRevealed, RuleEffectLookAtTopCardAnyTime, RuleEffectSkipDrawStep, RuleEffectPlayerHexproof, RuleEffectPlayerShroud, RuleEffectDamageDoesntCauseLifeLoss, RuleEffectRedirectDamageToSource, RuleEffectActivateAbilitiesAsThoughHaste, RuleEffectSkipExtraTurns, RuleEffectLegendRuleDoesNotApply:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "player rule effects must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "player rule effects cannot affect a permanent")
		}
	case RuleEffectCastSpellsAsThoughFlash:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "cast-as-though-flash effects must set affected player")
		}
		if len(effect.SpellCharacteristicFilters) != 0 &&
			(len(effect.SpellTypes) != 0 || len(effect.SpellSubtypes) != 0 || len(effect.ExcludedSpellTypes) != 0) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "cast-as-though-flash characteristic branches cannot combine with legacy spell filters")
		}
		v.validateCharacteristicFilters(faceName, appendPath(path, "SpellCharacteristicFilters"), effect.SpellCharacteristicFilters)
	case RuleEffectAdditionalLandPlays:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "additional land plays must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "additional land plays cannot affect a permanent")
		}
		if effect.AdditionalLandPlays < 1 {
			v.add(faceName, appendPath(path, "AdditionalLandPlays"), CardDefIssueInvalidRuleEffect, "additional land plays must grant at least one extra land play")
		}
	case RuleEffectDrawLimitPerTurn:
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "draw limit cannot affect a permanent")
		}
		if effect.DrawLimitPerTurn < 1 {
			v.add(faceName, appendPath(path, "DrawLimitPerTurn"), CardDefIssueInvalidRuleEffect, "draw limit must allow at least one card each turn")
		}
	case RuleEffectCastLimitPerTurn:
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "cast limit cannot affect a permanent")
		}
		if effect.CastLimitPerTurn < 1 {
			v.add(faceName, appendPath(path, "CastLimitPerTurn"), CardDefIssueInvalidRuleEffect, "cast limit must allow at least one spell each turn")
		}
	case RuleEffectUntapLimit:
		if effect.UntapLimit < 1 {
			v.add(faceName, appendPath(path, "UntapLimit"), CardDefIssueInvalidRuleEffect, "untap limit must be positive")
		}
		v.validateSelection(faceName, appendPath(path, "AffectedSelection"), effect.AffectedSelection)
	case RuleEffectAttackTax:
		v.validateAttackTaxRuleEffect(faceName, path, effect)
	case RuleEffectAttackTaxPerCreature:
		v.validatePerCreatureAttackTaxRuleEffect(faceName, path, effect)
	case RuleEffectPayLifeForColoredMana:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "life-for-mana payment must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "life-for-mana payment cannot affect a permanent")
		}
		if !manaColorValid(effect.ManaColor) {
			v.add(faceName, appendPath(path, "ManaColor"), CardDefIssueInvalidRuleEffect, "life-for-mana payment must set a colored mana color")
		}
	case RuleEffectPayLifeForCommanderTax:
		if effect.AffectedPlayer != PlayerYou {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "life-for-commander-tax payment must affect the controller")
		}
		if !effect.AffectedSource {
			v.add(faceName, appendPath(path, "AffectedSource"), CardDefIssueInvalidRuleEffect, "life-for-commander-tax payment must be self-scoped")
		}
	case RuleEffectPlayFromZone:
		if err := validatePlayFromZoneRuleEffect(effect, false, true); err != nil {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, err.Error())
		}
	case RuleEffectPlayLandsFromZone:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "play-from-zone permission must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "play-from-zone permission cannot affect a permanent")
		}
		if effect.CastFromZone == zone.None {
			v.add(faceName, appendPath(path, "CastFromZone"), CardDefIssueInvalidRuleEffect, "play-from-zone permission must set a source zone")
		}
		if effect.TopCardOnly && effect.CastFromZone != zone.Library {
			v.add(faceName, appendPath(path, "TopCardOnly"), CardDefIssueInvalidRuleEffect, "top-card-only play permission requires the library source zone")
		}
	case RuleEffectCastSpellsFromZone:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "cast-from-zone permission must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "cast-from-zone permission cannot affect a permanent")
		}
		if effect.CastFromZone == zone.None {
			v.add(faceName, appendPath(path, "CastFromZone"), CardDefIssueInvalidRuleEffect, "cast-from-zone permission must set a source zone")
		}
		if effect.TopCardOnly && effect.CastFromZone != zone.Library {
			v.add(faceName, appendPath(path, "TopCardOnly"), CardDefIssueInvalidRuleEffect, "top-card-only cast permission requires the library source zone")
		}
	case RuleEffectCastSpellsFromGraveyardWithSneak:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "graveyard sneak-cast permission must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "graveyard sneak-cast permission cannot affect a permanent")
		}
	case RuleEffectCastLinkedExileForFree:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "linked-exile free-cast permission must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "linked-exile free-cast permission cannot affect a permanent")
		}
		if effect.ExiledLinkKey == "" {
			v.add(faceName, appendPath(path, "ExiledLinkKey"), CardDefIssueInvalidRuleEffect, "linked-exile free-cast permission requires a linked-exile key")
		}
	case RuleEffectPlayerProtection:
		if effect.AffectedPlayer == PlayerAny {
			v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "player protection must set affected player")
		}
		if effect.AffectedSource || effect.AffectedAttached {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "player protection cannot affect a permanent")
		}
		if !effect.Protection.Everything ||
			len(effect.Protection.FromColors) != 0 ||
			len(effect.Protection.FromTypes) != 0 ||
			len(effect.Protection.FromSubtypes) != 0 ||
			effect.Protection.Multicolored ||
			effect.Protection.Monocolored ||
			effect.Protection.EachColor {
			v.add(faceName, appendPath(path, "Protection"), CardDefIssueInvalidRuleEffect, "player protection currently supports only protection from everything")
		}
	case RuleEffectAdditionalTriggerForChosenCreatureType:
		payload := *effect
		payload.Kind = RuleEffectNone
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "chosen-type trigger multiplier does not accept additional payload")
		}
	case RuleEffectCantCastSpells, RuleEffectCantActivateAbilities:
		v.validateActionRestrictionRuleEffect(faceName, path, effect)
	case RuleEffectCantActivateAbilitiesOfPermanent:
		v.validatePermanentActivationRestrictionRuleEffect(faceName, path, effect)
	case RuleEffectCantCastFromZones:
		v.validateCastZoneRestrictionRuleEffect(faceName, path, effect)
	case RuleEffectCantEnterFromZones:
		v.validateEnterZoneRestrictionRuleEffect(faceName, path, effect)
	case RuleEffectAdditionalTriggerForEnteringPermanent:
		payload := *effect
		payload.Kind = RuleEffectNone
		payload.PermanentTypes = nil
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "entering-permanent trigger multiplier accepts only a permanent-type filter")
		}
	case RuleEffectAdditionalTriggerForControlledPermanent:
		if effect.TriggerCauseCastOrCopyInstantSorcery &&
			(len(effect.TriggerCausePermanentFilters) != 0 ||
				effect.TriggerCausePermanentEnters ||
				effect.TriggerCausePermanentLeaves) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "controlled trigger multiplier cannot combine cast-or-copy and permanent-zone-change causes")
		}
		if len(effect.TriggerCausePermanentFilters) != 0 &&
			!effect.TriggerCausePermanentEnters &&
			!effect.TriggerCausePermanentLeaves {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "permanent-zone-change trigger cause must select entering or leaving")
		}
		if len(effect.TriggerCausePermanentFilters) == 0 &&
			(effect.TriggerCausePermanentEnters || effect.TriggerCausePermanentLeaves) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "permanent-zone-change trigger cause requires a characteristic filter")
		}
		v.validateCharacteristicFilters(faceName, appendPath(path, "TriggerCausePermanentFilters"), effect.TriggerCausePermanentFilters)
		payload := *effect
		payload.Kind = RuleEffectNone
		payload.AffectedSelection = Selection{}
		payload.TriggerCauseCastOrCopyInstantSorcery = false
		payload.TriggerCausePermanentFilters = nil
		payload.TriggerCausePermanentEnters = false
		payload.TriggerCausePermanentLeaves = false
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "controlled-permanent trigger multiplier accepts only a source-permanent selection filter and an optional supported cause")
		}
	case RuleEffectSuppressOpponentEnteringTriggers, RuleEffectSuppressCreatureEnteringTriggers:
		payload := *effect
		payload.Kind = RuleEffectNone
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "entering-trigger suppression does not accept additional payload")
		}
	case RuleEffectControlOpponentSearches:
		payload := *effect
		payload.Kind = RuleEffectNone
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "opponent-search control does not accept additional payload")
		}
	case RuleEffectDamageCantBePrevented:
		if err := validateDamageCantBePreventedRuleEffect(effect, false); err != nil {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, err.Error())
		}
		v.validateSelection(faceName, appendPath(path, "AffectedSelection"), effect.AffectedSelection)
	case RuleEffectDamageToCantBePreventedOrRedirected:
		if err := validateDamageToCantBePreventedOrRedirectedRuleEffect(effect, false); err != nil {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, err.Error())
		}
		v.validateSelection(faceName, appendPath(path, "AffectedSelection"), effect.AffectedSelection)
	case RuleEffectCascadeLandOption:
		payload := *effect
		payload.Kind = RuleEffectNone
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "cascade land option does not accept additional payload")
		}
	case RuleEffectExileOpponentSearchFinds:
		payload := *effect
		payload.Kind = RuleEffectNone
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "opponent-search exile does not accept additional payload")
		}
	case RuleEffectAscend:
		payload := *effect
		payload.Kind = RuleEffectNone
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "ascend does not accept additional payload")
		}
	case RuleEffectManaProductionMultiplier:
		payload := *effect
		payload.Kind = RuleEffectNone
		payload.ManaProductionMultiplier = 0
		if !reflect.DeepEqual(payload, RuleEffect{}) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "mana-production multiplier accepts only a multiplier factor")
		}
		if effect.ManaProductionMultiplier < 2 {
			v.add(faceName, appendPath(path, "ManaProductionMultiplier"), CardDefIssueInvalidRuleEffect, "mana-production multiplier requires a factor of at least two")
		}
	case RuleEffectCantAttack:
		if !effect.AttackDefenderControlsSelection.Empty() {
			v.validateSelection(faceName, appendPath(path, "AttackDefenderControlsSelection"), effect.AttackDefenderControlsSelection)
		}
	default:
	}
}

func (v *cardDefValidator) validateCharacteristicFilters(faceName, path string, filters []CharacteristicFilter) {
	for i := range filters {
		filter := &filters[i]
		if len(filter.Types) == 0 && len(filter.Supertypes) == 0 && len(filter.Subtypes) == 0 {
			v.add(faceName, appendPath(path, fmt.Sprintf("%d", i)), CardDefIssueInvalidRuleEffect, "characteristic filter branch must constrain at least one characteristic")
		}
	}
}

// validateGraveyardCastGrantCost checks the computed alternative cost a
// RuleEffectGrantGraveyardCardKeyword synthesizes for the cards it makes
// castable. The Escape grant must escape for the card's own mana cost plus at
// least one graveyard-exile additional cost that excludes the escaping card
// itself (Underworld Breach). The Sneak grant must carry only the fixed mana
// cost its text names (Ninja Teen); the return-an-unblocked-attacker cost is
// intrinsic to sneak. Every other granted keyword derives its cost from the
// keyword's intrinsic rules, so it must carry no computed cost.
func (v *cardDefValidator) validateGraveyardCastGrantCost(faceName, path string, effect *RuleEffect) {
	gc := effect.GraveyardCastCost
	if effect.GrantedKeyword == Sneak {
		if !gc.ManaCost.Exists || len(gc.ManaCost.Val) == 0 {
			v.add(faceName, appendPath(path, "ManaCost"), CardDefIssueInvalidRuleEffect, "sneak grant must carry its mana cost")
		}
		if gc.UseCardManaCost || len(gc.AdditionalCosts) != 0 {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "sneak grant cost supports only a fixed mana cost")
		}
		return
	}
	if gc.ManaCost.Exists {
		v.add(faceName, appendPath(path, "ManaCost"), CardDefIssueInvalidRuleEffect, "only sneak grants may carry a fixed graveyard cast mana cost")
	}
	if effect.GrantedKeyword != Escape {
		if !gc.IsZero() {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "only escape and sneak grants may carry a computed graveyard cast cost")
		}
		return
	}
	if gc.IsZero() {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "escape grant must carry a computed cast cost")
		return
	}
	if !gc.UseCardManaCost {
		v.add(faceName, appendPath(path, "UseCardManaCost"), CardDefIssueInvalidRuleEffect, "escape grant cost must use the card's own mana cost")
	}
	if len(gc.AdditionalCosts) == 0 {
		v.add(faceName, appendPath(path, "AdditionalCosts"), CardDefIssueInvalidRuleEffect, "escape grant cost requires a graveyard-exile additional cost")
	}
	for i := range gc.AdditionalCosts {
		additional := gc.AdditionalCosts[i]
		if additional.Kind != cost.AdditionalExile {
			v.add(faceName, appendPath(path, "AdditionalCosts"), CardDefIssueInvalidRuleEffect, "escape grant cost supports only graveyard-exile additional costs")
			continue
		}
		if additional.Source != zone.Graveyard {
			v.add(faceName, appendPath(path, "AdditionalCosts"), CardDefIssueInvalidRuleEffect, "escape grant exile cost must draw from the graveyard")
		}
		if !additional.ExcludeSource {
			v.add(faceName, appendPath(path, "AdditionalCosts"), CardDefIssueInvalidRuleEffect, "escape grant exile cost must exclude the escaping card")
		}
		if additional.Amount < 1 {
			v.add(faceName, appendPath(path, "AdditionalCosts"), CardDefIssueInvalidRuleEffect, "escape grant exile cost must exile at least one card")
		}
	}
}

// validateActionRestrictionRuleEffect checks a cast- or activation-prohibition
// rule effect. These prohibitions target players, never permanents, and the
// permanent-type filter only constrains the activation prohibition.
func (v *cardDefValidator) validateActionRestrictionRuleEffect(faceName, path string, effect *RuleEffect) {
	if !effect.AffectedPlayer.Valid() {
		v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "action restriction must set a recognized affected player")
	}
	if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "action restriction cannot affect a permanent")
	}
	if effect.Kind == RuleEffectCantCastSpells && len(effect.PermanentTypes) != 0 {
		v.add(faceName, appendPath(path, "PermanentTypes"), CardDefIssueInvalidRuleEffect, "cast prohibition does not constrain permanent types")
	}
	if effect.Kind == RuleEffectCantActivateAbilities && len(effect.SpellTypes) != 0 {
		v.add(faceName, appendPath(path, "SpellTypes"), CardDefIssueInvalidRuleEffect, "activation prohibition does not constrain spell types")
	}
	if effect.Kind == RuleEffectCantActivateAbilities && len(effect.ExcludedSpellTypes) != 0 {
		v.add(faceName, appendPath(path, "ExcludedSpellTypes"), CardDefIssueInvalidRuleEffect, "activation prohibition does not constrain spell types")
	}
}

// validatePermanentActivationRestrictionRuleEffect checks a
// RuleEffectCantActivateAbilitiesOfPermanent prohibition. Unlike the
// player-scoped action restriction, this prohibition scopes to a single
// permanent (AffectedSource, AffectedAttached, or a resolved AffectedObjectID)
// and carries no player relation, permanent-type, or spell-type filter.
func (v *cardDefValidator) validatePermanentActivationRestrictionRuleEffect(faceName, path string, effect *RuleEffect) {
	if !effect.AffectedSource && !effect.AffectedAttached && effect.AffectedObjectID == 0 {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "permanent activation restriction must affect a permanent")
	}
	if len(effect.PermanentTypes) != 0 {
		v.add(faceName, appendPath(path, "PermanentTypes"), CardDefIssueInvalidRuleEffect, "permanent activation restriction does not constrain permanent types")
	}
	if len(effect.SpellTypes) != 0 {
		v.add(faceName, appendPath(path, "SpellTypes"), CardDefIssueInvalidRuleEffect, "permanent activation restriction does not constrain spell types")
	}
}

// validateCastZoneRestrictionRuleEffect checks a cast-zone restriction rule
// effect. These prohibitions target players, never permanents, and list one or
// more real non-hand cast zones from which the affected players cannot cast.
func (v *cardDefValidator) validateCastZoneRestrictionRuleEffect(faceName, path string, effect *RuleEffect) {
	if !effect.AffectedPlayer.Valid() {
		v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "cast-zone restriction must set a recognized affected player")
	}
	if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "cast-zone restriction cannot affect a permanent")
	}
	if len(effect.CantCastFromZones) == 0 {
		v.add(faceName, appendPath(path, "CantCastFromZones"), CardDefIssueInvalidRuleEffect, "cast-zone restriction must list at least one zone")
	}
	for _, restricted := range effect.CantCastFromZones {
		if restricted == zone.None || restricted == zone.Hand {
			v.add(faceName, appendPath(path, "CantCastFromZones"), CardDefIssueInvalidRuleEffect, "cast-zone restriction must list real non-hand cast zones")
		}
	}
}

// validateEnterZoneRestrictionRuleEffect checks an enter-the-battlefield zone
// restriction rule effect. The restriction is global (it never targets a player
// or permanent) and lists one or more real zones cards cannot enter the
// battlefield out of.
func (v *cardDefValidator) validateEnterZoneRestrictionRuleEffect(faceName, path string, effect *RuleEffect) {
	if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "enter-zone restriction cannot affect a permanent")
	}
	if len(effect.EnterFromZones) == 0 {
		v.add(faceName, appendPath(path, "EnterFromZones"), CardDefIssueInvalidRuleEffect, "enter-zone restriction must list at least one zone")
	}
	for _, restricted := range effect.EnterFromZones {
		if restricted == zone.None || restricted == zone.Battlefield {
			v.add(faceName, appendPath(path, "EnterFromZones"), CardDefIssueInvalidRuleEffect, "enter-zone restriction must list real source zones")
		}
	}
}

func (v *cardDefValidator) validateAttackTaxRuleEffect(faceName, path string, effect *RuleEffect) {
	if !effect.AffectedPlayer.Valid() || effect.AffectedPlayer == PlayerAny {
		v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "attack tax must set a recognized affected player")
	}
	if effect.AttackTaxGeneric <= 0 {
		v.add(faceName, appendPath(path, "AttackTaxGeneric"), CardDefIssueInvalidRuleEffect, "attack tax must have a positive generic mana amount")
	}
	if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "attack tax cannot affect a permanent")
	}
}

// validatePerCreatureAttackTaxRuleEffect checks a filtered or unfiltered tax
// on declared attackers, with exactly one per-attacker cost declaration.
func (v *cardDefValidator) validatePerCreatureAttackTaxRuleEffect(faceName, path string, effect *RuleEffect) {
	if effect.AffectedPlayer != PlayerYou && effect.AffectedPlayer != PlayerAny {
		v.add(faceName, appendPath(path, "AffectedPlayer"), CardDefIssueInvalidRuleEffect, "per-creature attack tax must protect the controller or apply to all attacks")
	}
	if effect.AffectedPlayer == PlayerAny && effect.AttackTaxIncludesPlaneswalkers {
		v.add(faceName, appendPath(path, "AttackTaxIncludesPlaneswalkers"), CardDefIssueInvalidRuleEffect, "an all-attacks tax already covers planeswalkers")
	}
	v.validateSelection(faceName, appendPath(path, "AffectedSelection"), effect.AffectedSelection)
	sources := 0
	if effect.AttackTaxGeneric != 0 {
		sources++
	}
	if !effect.CardSelection.Empty() {
		sources++
	}
	if effect.AttackTaxScaledAmount != AggregateNone {
		sources++
	}
	if effect.AttackTaxPhyrexianColor != "" {
		sources++
		if !manaColorValid(effect.AttackTaxPhyrexianColor) {
			v.add(faceName, appendPath(path, "AttackTaxPhyrexianColor"), CardDefIssueInvalidRuleEffect, "Phyrexian attack tax must name a mana color")
		}
	}
	if effect.AttackTaxSacrificeType != "" {
		sources++
		if !effect.AttackTaxSacrificeType.IsPermanent() {
			v.add(faceName, appendPath(path, "AttackTaxSacrificeType"), CardDefIssueInvalidRuleEffect, "attack-tax sacrifice must name a permanent type")
		}
	}
	if sources != 1 {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "per-creature attack tax must set exactly one per-attacker cost")
	}
	if effect.AttackTaxGeneric < 0 {
		v.add(faceName, appendPath(path, "AttackTaxGeneric"), CardDefIssueInvalidRuleEffect, "per-creature attack tax generic amount must be non-negative")
	}
	if effect.AffectedSource || effect.AffectedAttached || effect.AffectedObjectID != 0 {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "per-creature attack tax cannot affect a permanent")
	}
}

// costModifierSelectionMatchesCreatureType reports whether a cost modifier's
// card-subject selection narrows to creature spells by card type with no color
// filter, the shape an entry-choice creature-subtype cost modifier requires.
func costModifierSelectionMatchesCreatureType(selection Selection) bool {
	return len(selection.RequiredTypes) == 1 &&
		selection.RequiredTypes[0] == types.Creature &&
		len(selection.ColorsAny) == 0 &&
		!selection.Colorless
}

func (v *cardDefValidator) validateCostModifier(faceName, path string, modifier CostModifier, sourceAbility bool) {
	if sourceAbility && modifier.Kind != CostModifierAbility {
		v.add(faceName, appendPath(path, "Kind"), CardDefIssueInvalidRuleEffect, "source ability cost modifiers must have ability kind")
	}
	if modifier.GenericIncrease < 0 {
		v.add(faceName, appendPath(path, "GenericIncrease"), CardDefIssueInvalidRuleEffect, "generic cost increase cannot be negative")
	}
	if modifier.GenericReduction < 0 {
		v.add(faceName, appendPath(path, "GenericReduction"), CardDefIssueInvalidRuleEffect, "generic cost reduction cannot be negative")
	}
	for _, field := range []struct {
		name string
		mana cost.Mana
	}{
		{name: "ManaIncrease", mana: modifier.ManaIncrease},
		{name: "PerTargetBeyondFirstIncrease", mana: modifier.PerTargetBeyondFirstIncrease},
	} {
		if len(field.mana) > 0 && modifier.Kind != CostModifierSpell {
			v.add(faceName, appendPath(path, field.name), CardDefIssueInvalidRuleEffect, "mana cost increases must be spell modifiers")
		}
	}
	if modifier.LifeIncrease < 0 {
		v.add(faceName, appendPath(path, "LifeIncrease"), CardDefIssueInvalidRuleEffect, "life cost increase cannot be negative")
	}
	if modifier.LifeIncrease > 0 && modifier.Kind != CostModifierSpell {
		v.add(faceName, appendPath(path, "LifeIncrease"), CardDefIssueInvalidRuleEffect, "life cost increases must be spell modifiers")
	}
	for _, c := range modifier.ColoredIncrease {
		if modifier.Kind != CostModifierSpell {
			v.add(faceName, appendPath(path, "ColoredIncrease"), CardDefIssueInvalidRuleEffect, "colored cost increases must be spell modifiers")
		}
		if !manaColorValid(c) {
			v.add(faceName, appendPath(path, "ColoredIncrease"), CardDefIssueInvalidRuleEffect, "colored cost increase must be a basic colored mana symbol")
		}
	}
	if len(modifier.ColoredReduction) > 0 {
		reductionPath := appendPath(path, "ColoredReduction")
		if modifier.Kind != CostModifierSpell || (modifier.ReductionTarget == nil && !modifier.ReductionCondition.Exists) {
			v.add(faceName, reductionPath, CardDefIssueInvalidRuleEffect, "colored cost reductions require a spell modifier gated by ReductionTarget or ReductionCondition")
		}
		for _, c := range modifier.ColoredReduction {
			if !manaColorValid(c) {
				v.add(faceName, reductionPath, CardDefIssueInvalidRuleEffect, "colored cost reduction must be a basic colored mana symbol")
			}
		}
	}
	if modifier.SetGeneric.Exists && modifier.SetGeneric.Val < 0 {
		v.add(faceName, appendPath(path, "SetGeneric"), CardDefIssueInvalidRuleEffect, "generic cost replacement cannot be negative")
	}
	if modifier.MinimumGeneric < 0 {
		v.add(faceName, appendPath(path, "MinimumGeneric"), CardDefIssueInvalidRuleEffect, "minimum generic cost cannot be negative")
	}
	if modifier.FirstCycleEachTurn && modifier.AbilityKeyword != Cycling {
		v.add(faceName, appendPath(path, "FirstCycleEachTurn"), CardDefIssueInvalidRuleEffect, "first-cycle cost modifiers must match Cycling")
	}
	if !sourceAbility && modifier.Kind == CostModifierAbility && modifier.AbilityKeyword == KeywordNone {
		v.add(faceName, appendPath(path, "AbilityKeyword"), CardDefIssueInvalidRuleEffect, "ability cost modifiers must set AbilityKeyword")
	}
	if modifier.SetManaCost.Exists && modifier.SetGeneric.Exists {
		v.add(faceName, path, CardDefIssueInvalidRuleEffect, "cost modifier cannot set both full mana cost and generic cost")
	}
	if !modifier.CardSelection.Empty() {
		if modifier.Kind != CostModifierSpell {
			v.add(faceName, appendPath(path, "CardSelection"), CardDefIssueInvalidRuleEffect, "card-subject cost modifiers must be spell modifiers")
		}
		v.validateSelection(faceName, appendPath(path, "CardSelection"), modifier.CardSelection)
	}
	if modifier.ChosenSubtypeFromEntryChoice &&
		(modifier.Kind != CostModifierSpell ||
			!costModifierSelectionMatchesCreatureType(modifier.CardSelection)) {
		v.add(faceName, appendPath(path, "ChosenSubtypeFromEntryChoice"), CardDefIssueInvalidRuleEffect, "chosen subtype cost modifier must match creature spells from the entry-time creature-type choice")
	}
	if modifier.ChosenCardTypeFromEntryChoice && modifier.Kind != CostModifierSpell {
		v.add(faceName, appendPath(path, "ChosenCardTypeFromEntryChoice"), CardDefIssueInvalidRuleEffect, "chosen card-type cost modifier must be a spell modifier")
	}
	if modifier.SourceZone.Exists {
		if modifier.Kind != CostModifierSpell {
			v.add(faceName, appendPath(path, "SourceZone"), CardDefIssueInvalidRuleEffect, "source-zone cost modifiers must be spell modifiers")
		}
		if modifier.SourceZone.Val == zone.None {
			v.add(faceName, appendPath(path, "SourceZone"), CardDefIssueInvalidRuleEffect, "source-zone cost modifiers require a real zone")
		}
	}
	if len(modifier.SourceZones) > 0 {
		if modifier.Kind != CostModifierSpell {
			v.add(faceName, appendPath(path, "SourceZones"), CardDefIssueInvalidRuleEffect, "source-zone cost modifiers must be spell modifiers")
		}
		if modifier.SourceZone.Exists {
			v.add(faceName, appendPath(path, "SourceZones"), CardDefIssueInvalidRuleEffect, "cost modifier cannot set both SourceZone and SourceZones")
		}
		for _, z := range modifier.SourceZones {
			if z == zone.None {
				v.add(faceName, appendPath(path, "SourceZones"), CardDefIssueInvalidRuleEffect, "source-zone cost modifiers require real zones")
			}
		}
	}
	if modifier.TargetsSource && (sourceAbility ||
		modifier.Kind != CostModifierSpell && (modifier.Kind != CostModifierAbility || modifier.AbilityKeyword != Equip)) {
		v.add(faceName, appendPath(path, "TargetsSource"), CardDefIssueInvalidRuleEffect, "targets-source cost modifiers require a rule effect modifying spell or Equip costs")
	}
	if modifier.PerObjectReduction < 0 {
		v.add(faceName, appendPath(path, "PerObjectReduction"), CardDefIssueInvalidRuleEffect, "per-object cost reduction cannot be negative")
	}
	switch {
	case modifier.PerObjectReduction > 0:
		if modifier.Kind != CostModifierSpell && (!sourceAbility || modifier.Kind != CostModifierAbility) {
			v.add(faceName, path, CardDefIssueInvalidRuleEffect, "per-object cost reduction requires a spell modifier or a source ability modifier")
		}
		if modifier.CountSelection == nil || modifier.CountSelection.Empty() {
			v.add(faceName, appendPath(path, "CountSelection"), CardDefIssueInvalidRuleEffect, "per-object cost reduction requires a count selection")
		} else {
			v.validateSelection(faceName, appendPath(path, "CountSelection"), *modifier.CountSelection)
		}
		if modifier.CountZone.Exists {
			if modifier.Kind != CostModifierSpell {
				v.add(faceName, appendPath(path, "CountZone"), CardDefIssueInvalidRuleEffect, "card-zone count reductions must be spell modifiers")
			}
			if modifier.CountZone.Val != zone.Graveyard && modifier.CountZone.Val != zone.Hand {
				v.add(faceName, appendPath(path, "CountZone"), CardDefIssueInvalidRuleEffect, "card-zone count reductions require the graveyard or hand zone")
			}
		}
	case modifier.CountSelection != nil && !modifier.CountSelection.Empty():
		v.add(faceName, appendPath(path, "CountSelection"), CardDefIssueInvalidRuleEffect, "count selection requires a per-object reduction")
	case modifier.CountZone.Exists:
		v.add(faceName, appendPath(path, "CountZone"), CardDefIssueInvalidRuleEffect, "card-zone count requires a per-object reduction")
	default:
	}
	if modifier.DynamicReduction != nil {
		if modifier.Kind != CostModifierSpell {
			v.add(faceName, appendPath(path, "DynamicReduction"), CardDefIssueInvalidRuleEffect, "dynamic cost reduction requires a spell modifier")
		}
		if modifier.PerObjectReduction > 0 {
			v.add(faceName, appendPath(path, "DynamicReduction"), CardDefIssueInvalidRuleEffect, "dynamic cost reduction cannot combine with a per-object reduction")
		}
		if !dynamicCostReductionKindSupported(modifier.DynamicReduction.Kind) {
			v.add(faceName, appendPath(path, "DynamicReduction"), CardDefIssueInvalidRuleEffect, "dynamic cost reduction amount kind is unsupported")
		}
	}
	if modifier.ReductionCondition.Exists {
		if modifier.Kind != CostModifierSpell && modifier.Kind != CostModifierAbility {
			v.add(faceName, appendPath(path, "ReductionCondition"), CardDefIssueInvalidRuleEffect, "conditional cost reduction requires a spell or ability modifier")
		}
		if modifier.GenericReduction <= 0 && len(modifier.ColoredReduction) == 0 {
			v.add(faceName, appendPath(path, "ReductionCondition"), CardDefIssueInvalidRuleEffect, "conditional cost reduction requires a positive generic or colored reduction")
		}
		if modifier.PerObjectReduction > 0 || modifier.DynamicReduction != nil {
			v.add(faceName, appendPath(path, "ReductionCondition"), CardDefIssueInvalidRuleEffect, "conditional cost reduction cannot combine with a per-object or dynamic reduction")
		}
	}
	if target := modifier.ReductionTarget; target != nil {
		targetPath := appendPath(path, "ReductionTarget")
		if modifier.Kind != CostModifierSpell {
			v.add(faceName, targetPath, CardDefIssueInvalidRuleEffect, "target-gated cost reduction requires a spell modifier")
		}
		if modifier.GenericReduction <= 0 && len(modifier.ColoredReduction) == 0 {
			v.add(faceName, targetPath, CardDefIssueInvalidRuleEffect, "target-gated cost reduction requires a positive generic or colored reduction")
		}
		if modifier.ReductionCondition.Exists || modifier.PerObjectReduction > 0 || modifier.DynamicReduction != nil {
			v.add(faceName, targetPath, CardDefIssueInvalidRuleEffect, "target-gated cost reduction cannot combine with another conditional or dynamic reduction")
		}
		if target.Allow == TargetAllowUnspecified || target.Constraint != "" || target.MinTargets != 0 || target.MaxTargets != 0 ||
			target.Chooser != TargetChooserController || target.ControlledBy.Exists || target.ControlledByActivePlayer ||
			target.MoreLifeThanControllerAtAnnouncement {
			v.add(faceName, targetPath, CardDefIssueInvalidRuleEffect, "target-gated cost reduction describes qualifying targets only by Allow, Selection, Predicate and TargetZone")
		}
		v.validateTargetSpec(faceName, targetPath, target)
	}
	v.validateSharedExiledCardTypeReduction(faceName, path, modifier)
}

// validateSharedExiledCardTypeReduction checks the shared-exiled-card-type
// generic reduction ("Spells you cast cost {N} less to cast for each card type
// they share with cards exiled with this creature.", Cemetery Prowler). The
// reduction is a spell modifier whose amount scales per shared card type, so it
// must name the linked-exile key it reads, cannot be negative, and is mutually
// exclusive with the per-object and dynamic reductions. An empty key without a
// positive amount is the inert zero value.
func (v *cardDefValidator) validateSharedExiledCardTypeReduction(faceName string, path string, modifier CostModifier) {
	if modifier.SharedExiledCardTypeReduction < 0 {
		v.add(faceName, appendPath(path, "SharedExiledCardTypeReduction"), CardDefIssueInvalidRuleEffect, "shared-exiled-card-type cost reduction cannot be negative")
	}
	if modifier.SharedExiledCardTypeReductionOnce && modifier.SharedExiledCardTypeReduction <= 0 {
		v.add(faceName, appendPath(path, "SharedExiledCardTypeReductionOnce"), CardDefIssueInvalidRuleEffect, "one-shot shared-type reduction requires a positive reduction")
	}
	if modifier.SharedExiledCardTypeReduction > 0 {
		if modifier.Kind != CostModifierSpell {
			v.add(faceName, appendPath(path, "SharedExiledCardTypeReduction"), CardDefIssueInvalidRuleEffect, "shared-exiled-card-type cost reduction requires a spell modifier")
		}
		if modifier.ExiledLinkKey == "" {
			v.add(faceName, appendPath(path, "ExiledLinkKey"), CardDefIssueInvalidRuleEffect, "shared-exiled-card-type cost reduction requires a linked-exile key")
		}
		if modifier.PerObjectReduction > 0 || modifier.DynamicReduction != nil {
			v.add(faceName, appendPath(path, "SharedExiledCardTypeReduction"), CardDefIssueInvalidRuleEffect, "shared-exiled-card-type cost reduction cannot combine with another dynamic reduction")
		}
	} else if modifier.ExiledLinkKey != "" {
		v.add(faceName, appendPath(path, "ExiledLinkKey"), CardDefIssueInvalidRuleEffect, "linked-exile key requires a shared-exiled-card-type cost reduction")
	}
	if modifier.ExiledLinkObjectScoped && modifier.ExiledLinkKey == "" {
		v.add(faceName, appendPath(path, "ExiledLinkObjectScoped"), CardDefIssueInvalidRuleEffect, "object-scoped exile link requires a link key")
	}
}

// dynamicCostReductionKindSupported reports whether a dynamic amount kind can be
// evaluated at cost time without a resolving stack object, so it may scale a
// source-spell DynamicReduction. Object-referencing kinds (target/source power,
// counters) need a resolving effect and fail closed.
func dynamicCostReductionKindSupported(kind DynamicAmountKind) bool {
	switch kind {
	case DynamicAmountCountSelector,
		DynamicAmountGreatestPowerInGroup,
		DynamicAmountGreatestToughnessInGroup,
		DynamicAmountGreatestManaValueInGroup,
		DynamicAmountTotalPowerInGroup,
		DynamicAmountTotalToughnessInGroup,
		DynamicAmountTotalManaValueInGroup,
		DynamicAmountControllerLife,
		DynamicAmountControllerHandSize,
		DynamicAmountControllerGraveyardSize,
		DynamicAmountControllerBasicLandTypeCount,
		DynamicAmountOpponentCount,
		DynamicAmountPartySize,
		DynamicAmountCreaturesAttackedThisTurn,
		DynamicAmountDevotion:
		return true
	default:
		return false
	}
}

func handCardSelectionHasUnsupportedPredicates(selection Selection) bool {
	return selection.Controller != ControllerAny ||
		selection.Player != PlayerAny ||
		selection.Tapped != TriAny ||
		selection.CombatState != CombatStateAny ||
		selection.Keyword != KeywordNone ||
		selection.ExcludedKeyword != KeywordNone ||
		selection.Power.Exists ||
		selection.Toughness.Exists ||
		selection.ExcludeSource ||
		selection.NonToken ||
		selection.TokenOnly
}

// validateGroupRef validates the structural consistency of a GroupReference and
// checks contextual target-slot bounds for its anchor and exclusion. Structural
// issues are reported only once: group.Validate() handles the nested references,
// and validateObjectRefBounds adds bounds without re-reporting structure.
func (v *cardDefValidator) validateGroupRef(faceName, path string, group GroupReference, targets []TargetSpec) {
	for _, problem := range group.Validate() {
		v.add(faceName, path, CardDefIssueInvalidReference, problem)
	}
	if anchor, ok := group.Anchor(); ok {
		v.validateObjectRefBounds(faceName, appendPath(path, "Anchor"), anchor, targets)
	}
	if exclude, ok := group.Exclusion(); ok {
		v.validateObjectRefBounds(faceName, appendPath(path, "Exclusion"), exclude, targets)
	}
}

func (v *cardDefValidator) validateNestedCard(faceName, path string, card *CardDef) {
	if card == nil {
		return
	}
	v.validateFace(faceName, path, &card.CardFace)
	if card.Back.Exists {
		face := card.Back.Val
		v.validateFace(faceName, appendPath(path, "Back"), &face)
	}
}

func (v *cardDefValidator) validateTargetIndex(faceName, path string, targetIndex int, targets []TargetSpec, label string) {
	// Negative target indexes are reserved for rules-owned internal bindings.
	if targetIndex < 0 {
		return
	}
	// Object references address chosen targets by a flat slot index across all
	// specs, so a single multi-target spec admits MaxTargets consecutive slots.
	if targetIndex >= targetSlotCapacity(targets) {
		v.add(faceName, path, CardDefIssueTargetIndexOutOfRange, fmt.Sprintf("%s index %d has no matching TargetSpec", label, targetIndex))
	}
}

func (v *cardDefValidator) validateCondition(faceName, path string, condition *Condition, targets []TargetSpec) {
	if condition.TurnWindow.Exists && !condition.TurnWindow.Val.Valid() {
		v.add(faceName, appendPath(path, "TurnWindow"), CardDefIssueInvalidCondition, "turn window must match a real phase and step")
	}
	if condition.SourceControllerTurn && condition.OpponentTurn {
		v.add(faceName, path, CardDefIssueInvalidCondition, "cannot require both the controller's turn and an opponent's turn")
	}
	v.validateAggregateThresholds(faceName, appendPath(path, "Aggregates"), condition.Aggregates)
	v.validateAggregateThresholds(faceName, appendPath(path, "AnyAggregates"), condition.AnyAggregates)
	if c := condition.PlayerComparison; c.Exists {
		if err := c.Val.Validate(); err != nil {
			v.add(faceName, appendPath(path, "PlayerComparison"), CardDefIssueInvalidCondition, err.Error())
		}
	}
	if condition.AnyPlayerLifeAtMost < 0 {
		v.add(faceName, appendPath(path, "AnyPlayerLifeAtMost"), CardDefIssueInvalidCondition, "life threshold cannot be negative")
	}
	if condition.ControllerGraveyardCardOfTypeCountAtLeast < 0 {
		v.add(faceName, appendPath(path, "ControllerGraveyardCardOfTypeCountAtLeast"), CardDefIssueInvalidCondition, "graveyard-card-of-type threshold cannot be negative")
	}
	if condition.ControlsMatching.Exists {
		v.validateConditionSelectionCount(faceName, appendPath(path, "ControlsMatching"), condition.ControlsMatching.Val)
	}
	if condition.AnyOpponentControls.Exists {
		v.validateConditionSelectionCount(faceName, appendPath(path, "AnyOpponentControls"), condition.AnyOpponentControls.Val)
	}
	if condition.OpponentsControl.Exists {
		v.validateConditionSelectionCount(faceName, appendPath(path, "OpponentsControl"), condition.OpponentsControl.Val)
	}
	if condition.ControlComparison.Exists {
		v.validateControlCountComparison(faceName, appendPath(path, "ControlComparison"), condition.ControlComparison.Val)
	}
	if c := condition.MostCommonPermanentColor; c.Exists && !slices.Contains(color.AllColors(), c.Val) {
		v.add(faceName, appendPath(path, "MostCommonPermanentColor"), CardDefIssueInvalidCondition,
			"most common permanent color must be one of the five colors")
	}
	if condition.Object.Exists {
		v.validateObjectRef(faceName, appendPath(path, "Object"), condition.Object.Val, targets)
	}
	if condition.ObjectMatches.Exists {
		v.validateSelection(faceName, appendPath(path, "ObjectMatches"), condition.ObjectMatches.Val)
		if !condition.Object.Exists {
			v.add(faceName, appendPath(path, "ObjectMatches"), CardDefIssueInvalidCondition, "ObjectMatches requires an Object reference")
		}
		if len(condition.Types) > 0 {
			v.add(faceName, path, CardDefIssueInvalidSelection, "Condition sets both legacy Types and ObjectMatches")
		}
		if condition.ObjectMatches.Val.Player != PlayerAny {
			v.add(faceName, appendPath(path, "ObjectMatches.Player"), CardDefIssueInvalidSelection, "object Selection cannot use a player relation")
		}
		if condition.Object.Exists && condition.Object.Val.Kind() == ObjectReferencePaidCost &&
			!PaidCostSelectionSupported(condition.ObjectMatches.Val) {
			v.add(faceName, appendPath(path, "ObjectMatches"), CardDefIssueInvalidSelection,
				"paid-cost Selection requires captured characteristic predicates")
		}
	}
	if condition.EventHistory.Exists {
		v.validateEventHistoryCondition(faceName, appendPath(path, "EventHistory"), &condition.EventHistory.Val)
	}
	if condition.UseCounteredSpellManaValue {
		selection := condition.ObjectMatches.Val
		numeric := selection.ManaValue.Exists
		selection.ManaValue = opt.V[compare.Int]{}
		if !condition.Object.Exists || condition.Object.Val.Kind() != ObjectReferenceTargetStackObject ||
			!condition.ObjectMatches.Exists || !numeric || !selection.Empty() || len(condition.Types) != 0 {
			v.add(faceName, appendPath(path, "UseCounteredSpellManaValue"), CardDefIssueInvalidCondition,
				"countered spell information requires a target stack object and only a mana-value Selection")
		}
	}
	if condition.TargetCardResultKey != "" &&
		(!condition.Object.Exists || condition.Object.Val.Kind() != ObjectReferenceTargetCard || !condition.ObjectMatches.Exists) {
		v.add(faceName, appendPath(path, "TargetCardResultKey"), CardDefIssueInvalidCondition,
			"targeted-card result information requires a target card and an ObjectMatches Selection")
	}
	if condition.SpellColorManaSpent.Count < 0 {
		v.add(faceName, appendPath(path, "SpellColorManaSpent.Count"), CardDefIssueInvalidCondition, "colored-mana-spend threshold cannot be negative")
	}
	if condition.SpellColorManaSpent.Count > 0 && condition.SpellColorManaSpent.Color == "" {
		v.add(faceName, appendPath(path, "SpellColorManaSpent.Color"), CardDefIssueInvalidCondition, "colored-mana-spend predicate requires a color")
	}
	if condition.SpellSameColorManaSpentAtLeast < 0 {
		v.add(faceName, appendPath(path, "SpellSameColorManaSpentAtLeast"), CardDefIssueInvalidCondition, "same-color-mana-spend threshold cannot be negative")
	}
}

func (v *cardDefValidator) validateAggregateThresholds(faceName, path string, comparisons []AggregateComparison) {
	for i, comparison := range comparisons {
		if comparison.Value < 0 {
			v.add(faceName, fmt.Sprintf("%s[%d].Value", path, i), CardDefIssueInvalidCondition, "aggregate threshold cannot be negative")
		}
	}
}

func (v *cardDefValidator) validateConditionSelectionCount(faceName, path string, count SelectionCount) {
	if count.MinCount < 0 {
		v.add(faceName, appendPath(path, "MinCount"), CardDefIssueInvalidCondition, "permanent-count threshold cannot be negative")
	}
	selection := count.Selection
	v.validateSelection(faceName, appendPath(path, "Selection"), selection)
	if selection.Player != PlayerAny {
		v.add(faceName, appendPath(path, "Selection.Player"), CardDefIssueInvalidSelection, "controlled-permanent Selection cannot use a player relation")
	}
}

func (v *cardDefValidator) validateControlCountComparison(faceName, path string, cmp ControlCountComparison) {
	v.validateSelection(faceName, appendPath(path, "Selection"), cmp.Selection)
	if cmp.Selection.Player != PlayerAny {
		v.add(faceName, appendPath(path, "Selection.Player"), CardDefIssueInvalidSelection, "control-comparison Selection cannot use a player relation")
	}
	if (cmp.Left == ControlPlayerController) == (cmp.Right == ControlPlayerController) {
		v.add(faceName, path, CardDefIssueInvalidCondition, "control comparison must contrast the controller with an opponent scope")
	}
	if cmp.Op != compare.GreaterThan && cmp.Op != compare.LessThan {
		v.add(faceName, appendPath(path, "Op"), CardDefIssueInvalidCondition, "control comparison operator must be a strict greater/less comparison")
	}
}

func (v *cardDefValidator) validateEventHistoryCondition(faceName, path string, hist *EventHistoryCondition) {
	if hist.Pattern.Event == EventUnknown {
		v.add(faceName, appendPath(path, "Pattern.Event"), CardDefIssueInvalidCondition, "EventHistoryCondition Pattern.Event must not be EventUnknown")
	}
	if !hist.Pattern.SubjectSelection.Empty() {
		v.validateSelection(faceName, appendPath(path, "Pattern.SubjectSelection"), hist.Pattern.SubjectSelection)
	}
}

func (v *cardDefValidator) validateReplacementEffect(faceName, path string, replacement *ReplacementEffect) {
	v.validateReplacementProgram(faceName, path, replacement)
	if replacement.Condition.Exists {
		condition := replacement.Condition.Val
		v.validateCondition(faceName, appendPath(path, "Condition"), &condition, nil)
	}

	if (replacement.AttachCardNameChoiceType == "") != (replacement.AttachSubtypeChoiceType == "") {
		v.add(faceName, path, CardDefIssueInvalidReference, "attachment choices require both card-name and subtype card types")
	}
}

func (v *cardDefValidator) validateReplacementProgram(faceName, path string, replacement *ReplacementEffect) {
	if err := replacement.ValidateProgram(); err != nil {
		v.add(faceName, path, CardDefIssueInvalidAbilityBody, err.Error())
	}
}

func (v *cardDefValidator) validateTriggerPattern(faceName, path string, pattern *TriggerPattern) {
	if !pattern.SubjectSelection.Empty() {
		v.validateSelection(faceName, appendPath(path, "SubjectSelection"), pattern.SubjectSelection)
		if !triggerSubjectSelectionResidue(pattern.SubjectSelection, pattern.Event).Empty() {
			v.add(faceName, appendPath(path, "SubjectSelection"), CardDefIssueInvalidSelection, "trigger subject Selection uses predicates unavailable from event data")
		}
		if len(pattern.RequirePermanentTypes) > 0 || len(pattern.ExcludePermanentTypes) > 0 || pattern.RequireNonToken {
			v.add(faceName, path, CardDefIssueInvalidSelection, "TriggerPattern sets both permanent-type filters and SubjectSelection")
		}
	}
	if pattern.SubjectSelectionOrSelf {
		v.validateSubjectSelectionOrSelf(faceName, path, pattern)
	}
	if !pattern.RelatedSubjectSelection.Empty() {
		v.validateSelection(faceName, appendPath(path, "RelatedSubjectSelection"), pattern.RelatedSubjectSelection)
	}
	if !pattern.CardSelection.Empty() {
		v.validateSelection(faceName, appendPath(path, "CardSelection"), pattern.CardSelection)
		unsupported := pattern.CardSelection
		unsupported.RequiredTypes = nil
		unsupported.RequiredTypesAny = nil
		unsupported.ExcludedTypes = nil
		if pattern.Event == EventSpellCast {
			unsupported.Supertypes = nil
			unsupported.SubtypesAny = nil
			unsupported.ExcludedSubtype = ""
			unsupported.SubtypeChoice = SubtypeChoiceWithoutEntry(unsupported.SubtypeChoice)
			unsupported.ColorsAny = nil
			unsupported.Colorless = false
			unsupported.Multicolored = false
			unsupported.ManaValue.Exists = false
			unsupported.ManaValueLessThanSourcePower = false
			unsupported.ColorChoice = ColorChoiceNone
			// The spell's cascade at cast time is recorded on the cast event
			// (Event.CascadeInstances); a copy event carries no such record.
			if !pattern.MatchSpellCopy && unsupported.Keyword == Cascade {
				unsupported.Keyword = KeywordNone
			}
		}
		if eventCarriesMovedCardCharacteristics(pattern.Event) {
			unsupported.Supertypes = nil
			unsupported.SubtypesAny = nil
			unsupported.ExcludedSubtype = ""
			unsupported.ColorsAny = nil
			unsupported.Colorless = false
			unsupported.Multicolored = false
		}
		if !unsupported.Empty() {
			v.add(faceName, appendPath(path, "CardSelection"), CardDefIssueInvalidSelection, "trigger card Selection uses predicates unavailable from event data")
		}
		if len(pattern.RequireCardTypes) > 0 || len(pattern.ExcludeCardTypes) > 0 {
			v.add(faceName, path, CardDefIssueInvalidSelection, "TriggerPattern sets both card-type filters and CardSelection")
		}
	}
	if !pattern.DamageRecipientSelection.Empty() {
		v.validateSelection(faceName, appendPath(path, "DamageRecipientSelection"), pattern.DamageRecipientSelection)
		if len(pattern.DamageRecipientTypes) > 0 {
			v.add(faceName, path, CardDefIssueInvalidSelection, "TriggerPattern sets both damage-recipient type filters and DamageRecipientSelection")
		}
	}
	if !pattern.DamageSourceSelection.Empty() {
		v.validateSelection(faceName, appendPath(path, "DamageSourceSelection"), pattern.DamageSourceSelection)
	}
	if pattern.DamageSourceSelectionOrSelf {
		v.validateDamageSourceSelectionOrSelf(faceName, path, pattern)
	}
	if pattern.DamageSourceWasEnchanted && pattern.Event != EventDamageDealt {
		v.add(faceName, appendPath(path, "DamageSourceWasEnchanted"), CardDefIssueInvalidSelection, "enchanted damage-source filter requires a damage-dealt event")
	}
	if pattern.DamageRecipientIsSource && pattern.DamageRecipient&DamageRecipientPermanent == 0 {
		v.add(faceName, path, CardDefIssueInvalidSelection, "DamageRecipientIsSource requires a permanent damage recipient")
	}
	if !pattern.AttackRecipientSelection.Empty() {
		v.validateSelection(faceName, appendPath(path, "AttackRecipientSelection"), pattern.AttackRecipientSelection)
	}
	if pattern.RequireCombatDamage && pattern.RequireNonCombatDamage {
		v.add(faceName, path, CardDefIssueInvalidSelection, "trigger pattern cannot require both combat and noncombat damage")
	}
	if pattern.DamageSourceCaptured {
		if pattern.Event != EventDamageDealt {
			v.add(faceName, appendPath(path, "DamageSourceCaptured"), CardDefIssueInvalidSelection, "DamageSourceCaptured requires a damage-dealt event")
		}
		if pattern.Source != TriggerSourceAny || pattern.Subject != TriggerSubjectDefault || !pattern.DamageSourceSelection.Empty() {
			v.add(faceName, appendPath(path, "DamageSourceCaptured"), CardDefIssueInvalidSelection, "DamageSourceCaptured must not be combined with a damage-source filter")
		}
	}
	if pattern.AttackerCaptured {
		if pattern.Event != EventAttackerDeclared {
			v.add(faceName, appendPath(path, "AttackerCaptured"), CardDefIssueInvalidSelection, "AttackerCaptured requires an attacker-declared event")
		}
		if pattern.Source != TriggerSourceAny || pattern.Subject != TriggerSubjectDefault {
			v.add(faceName, appendPath(path, "AttackerCaptured"), CardDefIssueInvalidSelection, "AttackerCaptured must not be combined with an attacker source filter")
		}
	}
	if pattern.DyingObjectCaptured {
		if pattern.Event != EventPermanentDied {
			v.add(faceName, appendPath(path, "DyingObjectCaptured"), CardDefIssueInvalidSelection, "DyingObjectCaptured requires a permanent-died event")
		}
		if pattern.Source != TriggerSourceAny || pattern.Subject != TriggerSubjectDefault {
			v.add(faceName, appendPath(path, "DyingObjectCaptured"), CardDefIssueInvalidSelection, "DyingObjectCaptured must not be combined with a dying source filter")
		}
		if pattern.filtersCapturedDyingSubject() {
			v.add(faceName, appendPath(path, "DyingObjectCaptured"), CardDefIssueInvalidSelection, capturedDyingSubjectFilterMessage)
		}
	}
	if pattern.OneOrMorePerAttackTarget && (!pattern.OneOrMore || pattern.Event != EventAttackerDeclared) {
		v.add(faceName, path, CardDefIssueInvalidSelection, "OneOrMorePerAttackTarget requires a one-or-more attacker-declared pattern")
	}
	if pattern.OneOrMorePerDamagedPlayer && (!pattern.OneOrMore || pattern.Event != EventDamageDealt ||
		pattern.DamageRecipient&DamageRecipientPlayer == 0) {
		v.add(faceName, path, CardDefIssueInvalidSelection, "OneOrMorePerDamagedPlayer requires a one-or-more combat-damage-to-player pattern")
	}
	if pattern.OneOrMorePerPlayer && (!pattern.OneOrMore || pattern.Event != EventCardDiscarded) {
		v.add(faceName, path, CardDefIssueInvalidSelection, "OneOrMorePerPlayer requires a one-or-more discard pattern")
	}
	if c := pattern.AttackComparison; c.Exists && (pattern.Event != EventAttackerDeclared || pattern.UnionEvent != EventUnknown || !c.Val.valid()) {
		v.add(faceName, appendPath(path, "AttackComparison"), CardDefIssueInvalidSelection, "attack comparison requires an attacker-declared pattern and a valid comparison subject and scope")
	}
	if pattern.AttackedPlayerIsSourceEnchantedPlayer && pattern.Event != EventAttackerDeclared {
		v.add(faceName, appendPath(path, "AttackedPlayerIsSourceEnchantedPlayer"), CardDefIssueInvalidSelection, "attacked-enchanted-player trigger filter is only supported for attacker-declared events")
	}
	if pattern.DyingDamagedBySource && pattern.Event != EventPermanentDied {
		v.add(faceName, appendPath(path, "DyingDamagedBySource"), CardDefIssueInvalidSelection, "dealt-damage-by-source trigger filter is only supported for permanent-died events")
	}
	v.validateAttackerCountRelations(faceName, path, pattern)
	v.validateBlockerScope(faceName, path, pattern)
	v.validateBlockedScope(faceName, path, pattern)
	if !pattern.StepPlayerSourceAttachedSelection.Empty() {
		v.validateSelection(faceName, appendPath(path, "StepPlayerSourceAttachedSelection"), pattern.StepPlayerSourceAttachedSelection)
		if pattern.Event != EventBeginningOfStep {
			v.add(faceName, path, CardDefIssueInvalidSelection, "StepPlayerSourceAttachedSelection requires a beginning-of-step pattern")
		}
	}
	if pattern.StepPlayerIsSourceEnchantedPlayer && pattern.Event != EventBeginningOfStep {
		v.add(faceName, appendPath(path, "StepPlayerIsSourceEnchantedPlayer"), CardDefIssueInvalidSelection, "enchanted-player step trigger filter is only supported for beginning-of-step events")
	}
	if pattern.FirstUpkeepStepEachTurn && (pattern.Event != EventBeginningOfStep || pattern.Step != StepUpkeep) {
		v.add(faceName, appendPath(path, "FirstUpkeepStepEachTurn"), CardDefIssueInvalidSelection, "first-upkeep-each-turn trigger filter is only supported for beginning-of-upkeep events")
	}
	if pattern.RequireKickerPaid && pattern.Event != EventSpellCast {
		v.add(faceName, appendPath(path, "RequireKickerPaid"), CardDefIssueInvalidSelection, "kicker-paid trigger filter is only supported for spell-cast events")
	}
	if linked := pattern.SpellSharesWithLinkedExiledCard; !linked.Empty() &&
		(pattern.Event != EventSpellCast || !linked.Producer.valid() || !linked.SharesColor && !linked.SameManaValue) {
		v.add(faceName, appendPath(path, "SpellSharesWithLinkedExiledCard"), CardDefIssueInvalidSelection,
			"linked exiled card comparison requires a spell-cast event, a valid producer and a color or mana value comparison")
	}
	if pattern.RequireHistoric && pattern.Event != EventSpellCast {
		v.add(faceName, appendPath(path, "RequireHistoric"), CardDefIssueInvalidSelection, "historic trigger filter is only supported for spell-cast events")
	}
	if pattern.RequireClashWon && pattern.Event != EventClashed {
		v.add(faceName, appendPath(path, "RequireClashWon"), CardDefIssueInvalidSelection, "clash-won trigger filter is only supported for clash events")
	}
	if pattern.MatchSpellCopy && pattern.Event != EventSpellCast {
		v.add(faceName, appendPath(path, "MatchSpellCopy"), CardDefIssueInvalidSelection, "spell-copy matching is only supported for spell-cast events")
	}
	if pattern.SelfWasCast && pattern.Event != EventSpellCast {
		v.add(faceName, appendPath(path, "SelfWasCast"), CardDefIssueInvalidSelection, "self-cast trigger filter is only supported for spell-cast events")
	}
	if pattern.ExcludeManaAbility && pattern.Event != EventAbilityActivated {
		v.add(faceName, appendPath(path, "ExcludeManaAbility"), CardDefIssueInvalidSelection, "mana-ability exclusion is only supported for ability-activated events")
	}
	if pattern.Event == EventAbilityActivated && !pattern.ExcludeManaAbility {
		v.add(faceName, appendPath(path, "ExcludeManaAbility"), CardDefIssueInvalidSelection, "unrestricted ability-activated triggers are unavailable because the runtime event stream omits payment-time mana abilities")
	}
	if pattern.PlayerEventOrdinalThisTurn < 0 {
		v.add(faceName, appendPath(path, "PlayerEventOrdinalThisTurn"), CardDefIssueInvalidSelection, "player-event ordinal cannot be negative")
	}
	if pattern.PlayerEventOrdinalThisTurn > 0 &&
		pattern.Event != EventCardDrawn &&
		pattern.Event != EventCardDiscarded &&
		pattern.Event != EventCycled &&
		pattern.Event != EventLifeGained &&
		pattern.Event != EventLifeLost &&
		pattern.Event != EventScry &&
		pattern.Event != EventSurveil &&
		pattern.Event != EventSpellCast {
		v.add(faceName, appendPath(path, "PlayerEventOrdinalThisTurn"), CardDefIssueInvalidSelection, "player-event ordinal is unavailable for this event")
	}
	if pattern.ExcludeFirstDrawInDrawStep && pattern.Event != EventCardDrawn {
		v.add(faceName, appendPath(path, "ExcludeFirstDrawInDrawStep"), CardDefIssueInvalidSelection, "first-draw-in-draw-step exclusion is only supported for card-drawn events")
	}
	if pattern.MatchFromZone && pattern.FromZone == zone.None {
		v.add(faceName, appendPath(path, "FromZone"), CardDefIssueInvalidSelection, "from-zone trigger filter must set a source zone")
	}
	if pattern.MatchToZone && pattern.ToZone == zone.None {
		v.add(faceName, appendPath(path, "ToZone"), CardDefIssueInvalidSelection, "to-zone trigger filter must set a destination zone")
	}
	if pattern.ExcludeToZone && pattern.ToZone == zone.None {
		v.add(faceName, appendPath(path, "ToZone"), CardDefIssueInvalidSelection, "excluded to-zone trigger filter must set a destination zone")
	}
	if pattern.MatchToZone && pattern.ExcludeToZone {
		v.add(faceName, appendPath(path, "ToZone"), CardDefIssueInvalidSelection, "to-zone trigger filter cannot both require and exclude its destination")
	}
	if pattern.ExcludeFromZone && pattern.FromZone == zone.None {
		v.add(faceName, appendPath(path, "FromZone"), CardDefIssueInvalidSelection, "excluded from-zone trigger filter must set a source zone")
	}
	if pattern.MatchFromZone && pattern.ExcludeFromZone {
		v.add(faceName, appendPath(path, "FromZone"), CardDefIssueInvalidSelection, "from-zone trigger filter cannot both require and exclude its source")
	}
	if len(pattern.FromZones) > 0 {
		if pattern.Event != EventZoneChanged {
			v.add(faceName, appendPath(path, "FromZones"), CardDefIssueInvalidSelection, "multi-origin from-zone trigger filter is only supported for zone-changed events")
		}
		if pattern.MatchFromZone || pattern.ExcludeFromZone {
			v.add(faceName, appendPath(path, "FromZones"), CardDefIssueInvalidSelection, "multi-origin from-zone trigger filter cannot be combined with a single from-zone filter")
		}
		if len(pattern.FromZones) < 2 {
			v.add(faceName, appendPath(path, "FromZones"), CardDefIssueInvalidSelection, "multi-origin from-zone trigger filter must name at least two source zones")
		}
		for i, z := range pattern.FromZones {
			if z == zone.None {
				v.add(faceName, appendPath(path, "FromZones"), CardDefIssueInvalidSelection, "multi-origin from-zone trigger filter must set each source zone")
			}
			if slices.Contains(pattern.FromZones[:i], z) {
				v.add(faceName, appendPath(path, "FromZones"), CardDefIssueInvalidSelection, "multi-origin from-zone trigger filter must not repeat a source zone")
			}
		}
	}
	if pattern.FaceDown && !pattern.MatchFaceDown {
		v.add(faceName, appendPath(path, "FaceDown"), CardDefIssueInvalidSelection, "face-down trigger filter must be enabled")
	}
}

// eventCarriesMovedCardCharacteristics reports whether a player-card event
// carries the moved card's printed characteristics, so a trigger card Selection
// may filter on supertypes, subtypes, and colors in addition to card types. The
// draw, discard, and cycle events reference the moved card instance, from which
// the runtime reads those characteristics.
func eventCarriesMovedCardCharacteristics(event EventKind) bool {
	switch event {
	case EventCardDrawn, EventCardDiscarded, EventCycled:
		return true
	default:
		return false
	}
}

// eventExposesSubjectCounters reports whether a trigger's subject permanent has
// its counters available to a "with a [<kind>] counter on it" SubjectSelection
// filter. The subject is a battlefield permanent for these events, or — for a
// death — the last-known snapshot the runtime preserves at the moment the
// permanent left the battlefield (CR 603.10), the same snapshot undying and
// persist read. Events whose subject is a card, spell, or player expose no
// per-permanent counters and are excluded so those filters fail closed.
func eventExposesSubjectCounters(event EventKind) bool {
	switch event {
	case EventPermanentDied,
		EventPermanentEnteredBattlefield,
		EventPermanentSacrificed,
		EventPermanentTapped,
		EventPermanentUntapped,
		EventPermanentTurnedFaceUp,
		EventPermanentMutated,
		EventPermanentPhasedOut,
		EventPermanentPhasedIn,
		EventAttackerDeclared,
		EventBlockerDeclared,
		EventAttackerBecameBlocked,
		EventAttackerBecameUnblocked,
		EventCountersAdded,
		EventFight:
		return true
	default:
		return false
	}
}

// eventExposesSubjectCommander reports whether a trigger event identifies a
// specific battlefield permanent (or last-known snapshot) as its subject, so the
// runtime can read whether that permanent's card is a commander to honor a "your
// commander" subject filter. It shares the battlefield-subject event set with
// eventExposesSubjectCounters: whenever the subject permanent's counters are
// readable, its commander identity is too.
func eventExposesSubjectCommander(event EventKind) bool {
	return eventExposesSubjectCounters(event)
}

// eventExposesSubjectGoaded reports whether a trigger event captures the
// subject's goad status at event time. Attack, block, zone-change, death, and
// sacrifice events snapshot continuous and turn-limited goad while the subject
// is still on the battlefield.
func eventExposesSubjectGoaded(event EventKind) bool {
	switch event {
	case EventAttackerDeclared, EventBlockerDeclared, EventZoneChanged,
		EventPermanentDied, EventPermanentSacrificed:
		return true
	default:
		return eventExposesSubjectCounters(event)
	}
}

// triggerSubjectSelectionResidue returns the trigger subject Selection with every
// predicate the runtime can satisfy from the event's subject cleared, leaving
// only the predicates that are unavailable. A caller treats an empty residue as a
// fully supported subject filter. The runtime reads the subject permanent's card
// characteristics (types, subtypes, supertypes, colors), controller, tapped and
// combat state, keywords, mana value, and power/toughness for every subject
// event, plus its counters and commander identity for the battlefield-subject
// events. A type-or-subtype disjunction (Selection.AnyOf, "another creature or
// Vehicle you control enters") stays supported when every alternative is itself
// supported, since the runtime matches each alternative against the same readable
// characteristics.
func triggerSubjectSelectionResidue(selection Selection, event EventKind) Selection {
	residue := selection
	residue.RequiredTypes = nil
	residue.RequiredTypesAny = nil
	residue.ExcludedTypes = nil
	residue.Supertypes = nil
	residue.SubtypesAny = nil
	residue.ExcludedSubtype = ""
	residue.ColorsAny = nil
	residue.ExcludedColors = nil
	residue.Colorless = false
	residue.Multicolored = false
	residue.Controller = ControllerAny
	residue.Tapped = TriAny
	residue.CombatState = CombatStateAny
	residue.Keyword = KeywordNone
	residue.ExcludedKeyword = KeywordNone
	residue.ManaValue.Exists = false
	residue.Power.Exists = false
	residue.Toughness.Exists = false
	residue.NonToken = false
	residue.TokenOnly = false
	residue.SubtypeChoice = SubtypeChoiceWithoutEntry(residue.SubtypeChoice)
	if eventExposesSubjectCounters(event) || event == EventDamageDealt {
		// The subject is a battlefield permanent (or, for a death, its
		// last-known snapshot), so the runtime can read its counters to honor a
		// "with a [<kind>] counter on it" subject filter. A damage event's
		// subject is the damaged permanent; damage triggers are matched when
		// the damage is dealt, before state-based actions can move a lethally
		// damaged recipient, so its live counters are read (Termination
		// Facilitator: "a creature ... with a bounty counter on it is dealt
		// damage").
		residue.MatchCounter = false
		residue.RequiredCounter = 0
		residue.MatchAnyCounter = false
	}
	if eventExposesSubjectCommander(event) {
		// The subject is an identifiable battlefield permanent, so the runtime
		// can read whether its card is a commander to honor a "your commander"
		// subject filter (Nakia, Wakandan Operative: "Whenever your commander
		// enters, ...").
		residue.MatchCommander = false
	}
	if eventExposesSubjectGoaded(event) {
		// The subject is a live battlefield permanent, so the runtime can read
		// whether it is goaded to honor a "goaded" subject filter (Vengeful
		// Ancestor: "Whenever a goaded creature attacks, ...").
		residue.MatchGoaded = false
	}
	if len(residue.AnyOf) > 0 {
		supported := true
		for i := range residue.AnyOf {
			if !triggerSubjectSelectionResidue(residue.AnyOf[i], event).Empty() {
				supported = false
				break
			}
		}
		if supported {
			residue.AnyOf = nil
		}
	}
	return residue
}

const capturedDyingSubjectFilterMessage = "DyingObjectCaptured must not be combined with a dying-subject characteristic or controller filter"

// filtersCapturedDyingSubject reports whether a DyingObjectCaptured pattern
// also filters the dying permanent by its characteristics or controller. The
// captured identity alone determines the match: a delayed trigger that refers
// to a particular object still affects it even if it changes characteristics
// (CR 603.7c), and it dies whenever it is put into a graveyard from the
// battlefield (CR 700.4), so "when that creature dies this turn" must still
// fire after the object stopped being a creature or changed controller.
func (p *TriggerPattern) filtersCapturedDyingSubject() bool {
	return p.Controller != TriggerControllerAny ||
		p.ExcludeSelf ||
		len(p.RequirePermanentTypes) != 0 ||
		len(p.ExcludePermanentTypes) != 0 ||
		p.RequireNonToken ||
		!p.SubjectSelection.Empty() ||
		p.SubjectSelectionOrSelf
}

// validateBlockerScope requires every EventBlockerDeclared pattern whose
// subject is the blocker to choose between "blocks" (CR 509.3a) and "blocks a
// creature" (CR 509.3b), and rejects a scope on any other pattern.
func (v *cardDefValidator) validateBlockerScope(faceName, path string, pattern *TriggerPattern) {
	blockerDeclared := pattern.Event == EventBlockerDeclared || pattern.UnionEvent == EventBlockerDeclared
	blockerSubject := pattern.Subject == TriggerSubjectDefault || pattern.Subject == TriggerSubjectPermanent
	scopePath := appendPath(path, "BlockerScope")
	switch {
	case pattern.BlockerScope > BlockerTriggerEachBlockedCreature:
		v.add(faceName, scopePath, CardDefIssueInvalidSelection, "unknown blocker trigger scope")
	case !blockerDeclared || !blockerSubject:
		if pattern.BlockerScope != BlockerTriggerUnspecified {
			v.add(faceName, scopePath, CardDefIssueInvalidSelection, "blocker trigger scope is only valid for a blocker-declared event whose subject is the blocker")
		}
	case pattern.BlockerScope == BlockerTriggerUnspecified:
		v.add(faceName, scopePath, CardDefIssueInvalidSelection, "blocker-declared trigger must choose \"blocks\" (CR 509.3a) or \"blocks a creature\" (CR 509.3b)")
	}
}

// validateBlockedScope requires every EventAttackerBecameBlocked pattern whose
// subject is the blocked attacker to choose between "becomes blocked"
// (CR 509.3c) and "becomes blocked by a creature" (CR 509.3d), and rejects a
// scope on any other pattern.
func (v *cardDefValidator) validateBlockedScope(faceName, path string, pattern *TriggerPattern) {
	becameBlocked := pattern.Event == EventAttackerBecameBlocked || pattern.UnionEvent == EventAttackerBecameBlocked
	attackerSubject := pattern.Subject == TriggerSubjectDefault || pattern.Subject == TriggerSubjectPermanent
	scopePath := appendPath(path, "BlockedScope")
	switch {
	case pattern.BlockedScope > BlockedTriggerEachBlocker:
		v.add(faceName, scopePath, CardDefIssueInvalidSelection, "unknown blocked trigger scope")
	case !becameBlocked || !attackerSubject:
		if pattern.BlockedScope != BlockedTriggerUnspecified {
			v.add(faceName, scopePath, CardDefIssueInvalidSelection, "blocked trigger scope is only valid for an attacker-became-blocked event whose subject is the attacker")
		}
	case pattern.BlockedScope == BlockedTriggerUnspecified:
		v.add(faceName, scopePath, CardDefIssueInvalidSelection, "attacker-became-blocked trigger must choose \"becomes blocked\" (CR 509.3c) or \"becomes blocked by a creature\" (CR 509.3d)")
	}
}

// validateAttackerCountRelations checks the attacker-count combat relations.
// AttackAlone only applies to attacker-declared events; AttackerCountAtLeast
// must require at least two attackers via a one-or-more attacker-declared
// pattern that is not also attacks-alone.
func (v *cardDefValidator) validateAttackerCountRelations(faceName, path string, pattern *TriggerPattern) {
	if pattern.AttackAlone && pattern.Event != EventAttackerDeclared {
		v.add(faceName, appendPath(path, "AttackAlone"), CardDefIssueInvalidSelection, "attacks-alone trigger filter is only supported for attacker-declared events")
	}
	if pattern.AttackWhileSaddled && pattern.Event != EventAttackerDeclared {
		v.add(faceName, appendPath(path, "AttackWhileSaddled"), CardDefIssueInvalidSelection, "attacks-while-saddled trigger filter is only supported for attacker-declared events")
	}
	if pattern.AttacksDifferentPlayerThanAnother && pattern.Event != EventAttackerDeclared {
		v.add(faceName, appendPath(path, "AttacksDifferentPlayerThanAnother"), CardDefIssueInvalidSelection, "attacks-different-player trigger filter is only supported for attacker-declared events")
	}
	if pattern.AttackerCountAtLeast == 0 {
		return
	}
	if pattern.AttackerCountAtLeast < 2 {
		v.add(faceName, appendPath(path, "AttackerCountAtLeast"), CardDefIssueInvalidSelection, "attacker-count trigger filter must require at least two attackers")
	}
	if pattern.Event != EventAttackerDeclared || pattern.AttackAlone ||
		(!pattern.OneOrMore && pattern.Source != TriggerSourceSelf) {
		v.add(faceName, appendPath(path, "AttackerCountAtLeast"), CardDefIssueInvalidSelection, "attacker-count trigger filter requires a one-or-more or self-source attacker-declared pattern without attacks-alone")
	}
}

func (v *cardDefValidator) validateSubjectSelectionOrSelf(faceName, path string, pattern *TriggerPattern) {
	subPath := appendPath(path, "SubjectSelectionOrSelf")
	if pattern.SubjectSelection.Empty() {
		v.add(faceName, subPath, CardDefIssueInvalidSelection, "SubjectSelectionOrSelf requires a SubjectSelection")
	}
	if pattern.Source != TriggerSourceAny {
		v.add(faceName, subPath, CardDefIssueInvalidSelection, "SubjectSelectionOrSelf cannot combine with a source filter")
	}
	if pattern.ExcludeSelf {
		v.add(faceName, subPath, CardDefIssueInvalidSelection, "SubjectSelectionOrSelf cannot combine with ExcludeSelf")
	}
	switch pattern.Event {
	case EventPermanentEnteredBattlefield, EventPermanentDied, EventZoneChanged:
	default:
		v.add(faceName, subPath, CardDefIssueInvalidSelection, "SubjectSelectionOrSelf is only supported for permanent zone-change events")
	}
}

func (v *cardDefValidator) validateDamageSourceSelectionOrSelf(faceName, path string, pattern *TriggerPattern) {
	subPath := appendPath(path, "DamageSourceSelectionOrSelf")
	if pattern.Event != EventDamageDealt {
		v.add(faceName, subPath, CardDefIssueInvalidSelection, "DamageSourceSelectionOrSelf requires a damage-dealt event")
	}
	if pattern.ExcludeSelf {
		v.add(faceName, subPath, CardDefIssueInvalidSelection, "DamageSourceSelectionOrSelf cannot combine with ExcludeSelf")
	}
	switch pattern.Source {
	case TriggerSourceAny:
		if pattern.DamageSourceSelection.Empty() {
			v.add(faceName, subPath, CardDefIssueInvalidSelection, "DamageSourceSelectionOrSelf requires a DamageSourceSelection unless the source is an attached permanent")
		}
	case TriggerSourceAttachedPermanent:
	default:
		v.add(faceName, subPath, CardDefIssueInvalidSelection, "DamageSourceSelectionOrSelf cannot combine with this source filter")
	}
}

func (v *cardDefValidator) validateObjectRef(faceName, path string, ref ObjectReference, targets []TargetSpec) {
	for _, problem := range ref.Validate() {
		v.add(faceName, path, CardDefIssueInvalidReference, problem)
	}
	v.validateObjectRefBounds(faceName, path, ref, targets)
}

// validateObjectRefBounds checks only the contextual target-slot bounds for an
// object reference. Structural consistency is reported by validateObjectRef so
// that nested references are not diagnosed twice.
func (v *cardDefValidator) validateObjectRefBounds(faceName, path string, ref ObjectReference, targets []TargetSpec) {
	switch ref.Kind() {
	case ObjectReferenceTargetPermanent, ObjectReferenceTargetStackObject, ObjectReferenceTargetObject:
		v.validateTargetIndex(faceName, path, ref.TargetIndex(), targets, "object reference target")
	case ObjectReferenceTargetCard:
		v.validateTargetIndex(faceName, path, ref.TargetIndex(), targets, "object reference target card")
		if specIndex, ok := targetSpecForSlot(targets, ref.TargetIndex()); ok &&
			targetSpecAllowedKinds(&targets[specIndex]) != TargetAllowCard {
			v.add(faceName, path, CardDefIssueInvalidReference, "target card reference requires a card target")
		}
	case ObjectReferenceTargetAttachedPermanent:
		v.validateTargetIndex(faceName, path, ref.TargetIndex(), targets, "attached permanent reference target")
	default:
	}
}

func (v *cardDefValidator) validatePlayerRef(faceName, path string, ref PlayerReference, targets []TargetSpec) {
	for _, problem := range ref.Validate() {
		v.add(faceName, path, CardDefIssueInvalidReference, problem)
	}
	switch ref.Kind() {
	case PlayerReferenceTargetPlayer:
		v.validateTargetIndex(faceName, path, ref.TargetIndex(), targets, "player reference target")
	case PlayerReferenceCapturedTargetController:
		v.validateTargetIndex(faceName, path, ref.TargetIndex(), targets, "captured target controller")
		if specIndex, ok := targetSpecForSlot(targets, ref.TargetIndex()); ok &&
			targetSpecAllowedKinds(&targets[specIndex]) != TargetAllowStackObject {
			v.add(faceName, path, CardDefIssueInvalidReference, "captured target controller requires a stack-object target")
		}
	case PlayerReferenceObjectController, PlayerReferenceObjectOwner:
		if object, ok := ref.Object(); ok {
			v.validateObjectRefBounds(faceName, appendPath(path, "Object"), object, targets)
		}
	default:
	}
}

func (v *cardDefValidator) validateCardCondition(faceName, path string, condition CardSelection) {
	v.validateCardRef(faceName, appendPath(path, "Card"), condition.Card)
	sel := condition.Selection
	if sel.ChosenSubtypeFrom != "" && sel.ChosenSubtypeFrom != EntryTypeChoiceKey {
		v.add(faceName, appendPath(path, "Selection.ChosenSubtypeFrom"), CardDefIssueInvalidCondition, "chosen subtype condition must use the entry-time creature-type choice")
	}
	if !sel.RequirePermanentCard && len(sel.RequiredTypes) == 0 && len(sel.Supertypes) == 0 && len(sel.SubtypesAny) == 0 && sel.ChosenSubtypeFrom == "" {
		v.add(faceName, path, CardDefIssueInvalidReference, "card condition has no filters")
	}
}

func (v *cardDefValidator) validateCardRef(faceName, path string, ref CardReference) bool {
	switch ref.Kind {
	case CardReferenceLinked:
		if ref.LinkID == "" {
			v.add(faceName, path, CardDefIssueInvalidReference, "linked card reference requires LinkID")
			return false
		}
	case CardReferenceSource, CardReferenceEvent, CardReferenceTarget:
		if ref.LinkID != "" {
			v.add(faceName, path, CardDefIssueInvalidReference, "source/event/target card reference must not set LinkID")
			return false
		}
		if ref.Kind != CardReferenceTarget && ref.TargetIndex != 0 {
			v.add(faceName, path, CardDefIssueInvalidReference, "source/event card reference must not set TargetIndex")
			return false
		}
		if ref.TargetIndex < 0 {
			v.add(faceName, path, CardDefIssueInvalidReference, "target card reference must not use a negative TargetIndex")
			return false
		}
	case CardReferenceCaptured:
		if ref.LinkID != "" {
			v.add(faceName, path, CardDefIssueInvalidReference, "captured card reference must not set LinkID")
			return false
		}
		if ref.TargetIndex != 0 {
			v.add(faceName, path, CardDefIssueInvalidReference, "captured card reference must not set TargetIndex")
			return false
		}
	case CardReferenceNone:
		v.add(faceName, path, CardDefIssueInvalidReference, "card reference has no kind")
		return false
	default:
		v.add(faceName, path, CardDefIssueInvalidReference, fmt.Sprintf("unknown card reference kind %d", ref.Kind))
		return false
	}
	return true
}

func (v *cardDefValidator) validateTokenCopySpec(faceName, path string, spec TokenCopySpec, targets []TargetSpec) {
	switch spec.Source {
	case TokenCopySourceObject:
		v.validateObjectRef(faceName, appendPath(path, "Object"), spec.Object, targets)
	case TokenCopySourceSourceCard, TokenCopySourceChosenFromTriggerBatch, TokenCopySourceChosenControlledCreatureToken:
	case TokenCopySourceLinkedExiledCard:
		if spec.LinkID == "" {
			v.add(faceName, appendPath(path, "LinkID"), CardDefIssueInvalidReference, "linked-exile token copy requires a link ID")
		}
	case TokenCopySourceEachInGroup, TokenCopySourceChosenFromGroup:
		if spec.Group == nil {
			v.add(faceName, appendPath(path, "Group"), CardDefIssueInvalidReference, "token copy group is nil")
			return
		}
		v.validateGroupRef(faceName, appendPath(path, "Group"), *spec.Group, targets)
	case TokenCopySourceNone:
		v.add(faceName, appendPath(path, "Source"), CardDefIssueInvalidReference, "token copy source has no kind")
	default:
		v.add(faceName, appendPath(path, "Source"), CardDefIssueInvalidReference, fmt.Sprintf("unknown token copy source %d", spec.Source))
	}
}

func (v *cardDefValidator) add(faceName, path string, code CardDefIssueCode, message string) {
	v.issues = append(v.issues, CardDefIssue{
		FaceName: faceName,
		Path:     path,
		Code:     code,
		Message:  message,
	})
}

func appendPath(parent, child string) string {
	if parent == "" {
		return child
	}
	return parent + "." + child
}

// isKnownProtectionSubtype reports whether sub is a known creature or land subtype.
func isKnownProtectionSubtype(sub types.Sub) bool {
	return types.KnownSubtypeForType(types.Creature, sub) ||
		types.KnownSubtypeForType(types.Land, sub)
}

// isKnownProtectionCardType reports whether t is a supported protection card type.
func isKnownProtectionCardType(t types.Card) bool {
	switch t {
	case types.Land, types.Creature, types.Artifact, types.Enchantment,
		types.Instant, types.Sorcery, types.Planeswalker, types.Battle,
		types.Kindred, types.Plane, types.Dungeon, types.Phenomenon,
		types.Scheme, types.Vanguard, types.Conspiracy:
		return true
	default:
		return false
	}
}

// isKnownProtectionColor reports whether c is one of the five Magic colors.
func isKnownProtectionColor(c color.Color) bool {
	switch c {
	case color.White, color.Blue, color.Black, color.Red, color.Green:
		return true
	default:
		return false
	}
}

// validateDamageCantBePreventedRuleEffect accepts only a duration and at most
// one damage-source scope: the effect's source, an instruction object, or a
// permanent selection.
func validateDamageCantBePreventedRuleEffect(effect *RuleEffect, hasObject bool) error {
	if damageRuleEffectScopes(effect, hasObject) > 1 {
		return errors.New("unpreventable-damage rule accepts at most one damage-source scope")
	}
	if !damageRuleEffectHasOnlyScope(effect) {
		return errors.New("unpreventable-damage rule accepts only a duration and a damage-source scope")
	}
	return nil
}

// validateDamageToCantBePreventedOrRedirectedRuleEffect accepts only a
// duration and exactly one damage-recipient scope: the effect's source, an
// instruction object, or a permanent selection.
func validateDamageToCantBePreventedOrRedirectedRuleEffect(effect *RuleEffect, hasObject bool) error {
	if damageRuleEffectScopes(effect, hasObject) != 1 {
		return errors.New("unpreventable, unredirectable damage rule requires exactly one damage-recipient scope")
	}
	if !damageRuleEffectHasOnlyScope(effect) {
		return errors.New("unpreventable, unredirectable damage rule accepts only a duration and a damage-recipient scope")
	}
	return nil
}

func damageRuleEffectScopes(effect *RuleEffect, hasObject bool) int {
	scopes := 0
	for _, scoped := range []bool{effect.AffectedSource, hasObject, !effect.AffectedSelection.Empty()} {
		if scoped {
			scopes++
		}
	}
	return scopes
}

func damageRuleEffectHasOnlyScope(effect *RuleEffect) bool {
	payload := *effect
	payload.Kind = RuleEffectNone
	payload.Duration = DurationPermanent
	payload.AffectedSource = false
	payload.AffectedSelection = Selection{}
	return reflect.DeepEqual(payload, RuleEffect{})
}
