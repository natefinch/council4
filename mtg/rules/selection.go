package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// selectionSubjectKind identifies which characteristic source a selectionSubject
// reads from. It lets one Selection matcher serve targets, controller-controls
// conditions, trigger event subjects, cast spells, and mass effects without
// interface dispatch.
type selectionSubjectKind int

const (
	// subjectPermanent reads a live permanent's effective or base values.
	subjectPermanent selectionSubjectKind = iota
	// subjectEventPermanent reads a triggering event's permanent, including
	// last-known information, the cast card, or a token definition.
	subjectEventPermanent
	// subjectCastSpell reads a cast spell's card types from the event.
	subjectCastSpell
	// subjectCard reads a card's characteristics outside the battlefield and
	// stack, including characteristic-defining abilities and applicable type-
	// changing effects.
	subjectCard
)

// selectionSubject is the context a Selection is matched against. It captures
// the genuine per-context differences (effective vs base values, controller
// relativity, source exclusion, event last-known information) while the field
// semantics live once in matchSelection.
type selectionSubject struct {
	kind selectionSubjectKind
	g    *game.Game

	// permanent and values back subjectPermanent matching. values is the
	// already-computed effective or base value set so hot paths stay
	// allocation-free.
	permanent *game.Permanent
	values    permanentEffectiveValues

	// controller is the subject's resolved controller for ControllerRelation
	// checks; viewer is the player that "you" is relative to.
	controller game.PlayerID
	viewer     game.PlayerID

	// sourceObjectID is the predicate source object excluded by ExcludeSource.
	sourceObjectID id.ID

	// snapshotObjectID enables source exclusion for resolved condition snapshots.
	// Ordinary trigger-event subjects leave it zero.
	snapshotObjectID id.ID

	// clampPower selects the target-style power read (clamped to >= 0, always
	// applicable) over the strict controller-controls read (requires printed
	// power). useBase forfeits power and toughness, preserving the base
	// characteristic condition behavior.
	clampPower bool
	useBase    bool

	// event and cardTypes back the event-permanent and cast-spell subjects.
	event     game.Event
	snapshot  *game.ObjectSnapshot
	cardTypes []types.Card
	card      *game.CardInstance

	// Exact hand-card payments read both halves of a split card (CR 709.4).
	offStackCardCharacteristics bool

	// cardLine caches a subjectCard's effective type line, computed on first read
	// (cardLineOK) so one match reads the card's type-changing effects once.
	cardLine   spellTypeLine
	cardLineOK bool

	// resolutionChoices holds the resolving stack object's published choices so a
	// SubtypeChoiceResolution predicate can read the creature type chosen earlier in
	// the same resolution. It is set only for group-membership matching, where the
	// resolving object is available; other callers leave it nil and a
	// SubtypeChoiceResolution predicate matches nothing.
	resolutionChoices map[string]game.ResolutionChoiceResult

	// obj is the resolving stack object, set only for group-membership matching.
	// A SharesCardTypeFromLinked predicate reads it to resolve the linked object
	// an earlier instruction published (the sacrificed permanent whose card types
	// "it" refers to); other callers leave it nil and that predicate matches
	// nothing.
	obj *game.StackObject
}

// matchSelection reports whether the subject satisfies every active predicate in
// sel. It is the single implementation of Selection field semantics; callers
// supply context through the subject.
func matchSelection(s *selectionSubject, sel *game.Selection) bool {
	if s.kind == subjectPermanent && !activeBattlefieldPermanent(s.permanent) {
		return false
	}
	if len(sel.AnyOf) > 0 && !slices.ContainsFunc(sel.AnyOf, func(alternative game.Selection) bool {
		return matchSelection(s, &alternative)
	}) {
		return false
	}
	for _, cardType := range sel.RequiredTypes {
		if !s.hasType(cardType) {
			return false
		}
	}
	if len(sel.RequiredTypesAny) > 0 && !s.hasAnyType(sel.RequiredTypesAny) {
		return false
	}
	if slices.ContainsFunc(sel.ExcludedTypes, s.hasType) {
		return false
	}
	for _, supertype := range sel.Supertypes {
		if !s.hasSupertype(supertype) {
			return false
		}
	}
	if sel.ExcludedSupertype != "" && s.hasSupertype(sel.ExcludedSupertype) {
		return false
	}
	if len(sel.SubtypesAny) > 0 && !s.hasAnySubtype(sel.SubtypesAny) {
		return false
	}
	if sel.ExcludedSubtype != "" && s.hasAnySubtype([]types.Sub{sel.ExcludedSubtype}) {
		return false
	}
	if sel.ChosenSubtypeFrom != "" {
		subtype, ok := s.chosenSubtypeFromResolution(sel.ChosenSubtypeFrom)
		if !ok || !s.hasAnySubtype([]types.Sub{subtype}) {
			return false
		}
	}
	if sel.ChosenCardTypeFrom != "" {
		cardType, ok := s.chosenCardTypeFromResolution(sel.ChosenCardTypeFrom)
		if !ok || !s.hasType(cardType) {
			return false
		}
	}
	if sel.SharesCardTypeFromLinked != "" && !s.sharesCardTypeWithLinked(sel.SharesCardTypeFromLinked) {
		return false
	}
	if sel.SubtypeChoice == game.SubtypeChoiceSourceEntry {
		subtype, ok := s.sourceEntryChoiceSubtype(game.EntryTypeChoiceKey)
		if !ok || !s.hasAnySubtype([]types.Sub{subtype}) {
			return false
		}
	}
	if sel.SubtypeChoice == game.SubtypeChoiceResolution {
		subtype, ok := s.resolutionChoiceSubtype(game.SpellChosenTypeChoiceKey)
		if !ok || !s.hasAnySubtype([]types.Sub{subtype}) {
			return false
		}
	}
	if sel.SubtypeChoice == game.SubtypeChoiceResolutionExcluded {
		subtype, ok := s.resolutionChoiceSubtype(game.SpellChosenTypeChoiceKey)
		if !ok || s.hasAnySubtype([]types.Sub{subtype}) {
			return false
		}
	}
	if sel.ColorChoice == game.ColorChoiceSourceEntry {
		chosen, ok := s.sourceEntryChoiceColor(game.EntryColorChoiceKey)
		if !ok || !s.hasColor(chosen) {
			return false
		}
	}
	if len(sel.ColorsAny) > 0 && !s.hasAnyColor(sel.ColorsAny) {
		return false
	}
	if slices.ContainsFunc(sel.ExcludedColors, s.hasColor) {
		return false
	}
	if sel.Colorless && s.colorCount() != 0 {
		return false
	}
	if sel.Multicolored && s.colorCount() < 2 {
		return false
	}
	if sel.Colored && s.colorCount() == 0 {
		return false
	}
	if !s.controllerMatches(sel.Controller) {
		return false
	}
	if !s.ownerMatches(sel.Owner) {
		return false
	}
	if sel.Tapped == game.TriTrue && !s.tapped() {
		return false
	}
	if sel.Tapped == game.TriFalse && s.tapped() {
		return false
	}
	if !s.combatStateMatches(sel.CombatState) {
		return false
	}
	if sel.Keyword != game.KeywordNone && !s.hasKeyword(sel.Keyword) {
		return false
	}
	if sel.ExcludedKeyword != game.KeywordNone && s.hasKeyword(sel.ExcludedKeyword) {
		return false
	}
	if sel.ManaValue.Exists {
		manaValue, ok := s.manaValue()
		if !ok || !sel.ManaValue.Val.Matches(manaValue) {
			return false
		}
	}
	if sel.ManaValueDynamic.Exists {
		bound, ok := dynamicManaValueBound(s.g, s.viewer, sel.ManaValueDynamic.Val)
		if !ok {
			return false
		}
		manaValue, ok := s.manaValue()
		if !ok || manaValue > bound {
			return false
		}
	}
	if sel.Power.Exists {
		power, ok := s.power()
		if !ok || !sel.Power.Val.Matches(power) {
			return false
		}
	}
	if sel.PowerLessThanSource || sel.PowerGreaterThanSource {
		power, ok := s.power()
		if !ok {
			return false
		}
		sourcePower, ok := s.sourcePower()
		if !ok {
			return false
		}
		if sel.PowerLessThanSource && power >= sourcePower {
			return false
		}
		if sel.PowerGreaterThanSource && power <= sourcePower {
			return false
		}
	}
	if sel.PowerAboveBase && !s.powerAboveBase() {
		return false
	}
	if sel.ManaValueLessThanEventPermanent {
		manaValue, ok := s.manaValue()
		if !ok {
			return false
		}
		bound, ok := s.eventPermanentManaValue()
		if !ok || manaValue >= bound {
			return false
		}
	}
	if sel.ManaValueLessOrEqualEventPermanent {
		manaValue, ok := s.manaValue()
		if !ok {
			return false
		}
		bound, ok := s.eventPermanentManaValue()
		if !ok || manaValue > bound {
			return false
		}
	}
	if sel.ManaValueLessThanSourcePower {
		manaValue, ok := s.manaValue()
		if !ok {
			return false
		}
		sourcePower, ok := s.sourcePower()
		if !ok || manaValue >= sourcePower {
			return false
		}
	}
	if sel.Toughness.Exists {
		toughness, ok := s.toughness()
		if !ok || !sel.Toughness.Val.Matches(toughness) {
			return false
		}
	}
	if sel.ToughnessLessThanSource {
		toughness, ok := s.toughness()
		if !ok {
			return false
		}
		sourceToughness, ok := s.sourceToughness()
		if !ok || toughness >= sourceToughness {
			return false
		}
	}
	if sel.MatchCounter && !s.hasCounter(sel.RequiredCounter) {
		return false
	}
	if sel.RequiredCounterCount.Exists && !sel.RequiredCounterCount.Val.Matches(s.counterCount(sel.RequiredCounter)) {
		return false
	}
	if sel.MatchAnyCounter && !s.hasAnyCounter() {
		return false
	}
	if sel.MatchNoCounters && !s.hasNoCounters() {
		return false
	}
	if sel.MatchExcludedCounter && !s.lacksCounter(sel.ExcludedCounter) {
		return false
	}
	if sel.EnteredThisTurn && !s.enteredThisTurn() {
		return false
	}
	if sel.MatchModified && !s.modified() {
		return false
	}
	if sel.MatchCommander && !s.isCommander() {
		return false
	}
	if sel.MatchGoaded && !s.goaded() {
		return false
	}
	if sel.MatchEnchanted && !s.enchanted() {
		return false
	}
	if sel.MatchEquipped && !s.equipped() {
		return false
	}
	if sel.MatchAttachedToPermanent && !s.attachedToPermanent() {
		return false
	}
	if sel.ExcludeSource && s.isSource() {
		return false
	}
	if sel.NonToken && s.isToken() {
		return false
	}
	if sel.TokenOnly && !s.isToken() {
		return false
	}
	if sel.Name != "" {
		name, ok := s.name()
		if !ok || name != sel.Name {
			return false
		}
	}
	if sel.RequirePermanentCard && !s.isPermanentCard() {
		return false
	}
	if sel.NameUniqueAmongControlled && !s.nameUniqueAmongControlled() {
		return false
	}
	if sel.SharesCreatureTypeWithSource && !s.sharesCreatureTypeWithSource() {
		return false
	}
	if sel.DealtDamageThisTurn && !s.dealtDamageThisTurn() {
		return false
	}
	if sel.OwnerNotController && !s.ownerDiffersFromController() {
		return false
	}
	if sel.ControllerGraveyardCount.Exists {
		count, ok := s.controllerGraveyardSize()
		if !ok || !sel.ControllerGraveyardCount.Val.Matches(count) {
			return false
		}
	}
	if sel.ControlledByEventPlayer && !s.controlledByEventPlayer() {
		return false
	}
	if sel.ControlledByDefendingPlayer && !s.controlledByDefendingPlayer() {
		return false
	}
	if sel.BandedWithSource && !s.bandedWithSource() {
		return false
	}
	if sel.PutIntoGraveyardThisTurn != game.GraveyardArrivalNone && !s.putIntoGraveyardThisTurn(sel.PutIntoGraveyardThisTurn) {
		return false
	}
	return true
}

// putIntoGraveyardThisTurn reports whether the card subject is in its owner's
// graveyard as the object created by a zone change to a graveyard during the
// current turn. The event must stamp the card's current zone version, so a card
// that left the graveyard and returned is judged by its latest arrival alone
// (CR 400.7). The battlefield origin also requires that arrival to come from the
// battlefield. Every non-card subject fails closed.
func (s *selectionSubject) putIntoGraveyardThisTurn(origin game.GraveyardArrivalThisTurn) bool {
	if s.kind != subjectCard || s.card == nil || s.card.ID == 0 || s.g == nil {
		return false
	}
	owner, ok := playerByID(s.g, s.card.Owner)
	if !ok || !owner.Graveyard.Contains(s.card.ID) {
		return false
	}
	cardID, version := s.card.ID, s.card.ZoneVersion
	return eventsThisTurnWindow(s.g).any(func(event game.Event) bool {
		return event.Kind == game.EventZoneChanged &&
			event.ToZone == zone.Graveyard &&
			event.CardID == cardID &&
			event.CardZoneVersion == version &&
			(origin == game.GraveyardArrivalFromAnywhere || event.FromZone == zone.Battlefield)
	})
}

// bandedWithSource reports whether the battlefield subject and the predicate's
// source permanent are distinct members of one current attacking band. Bands
// live on the public combat record (CR 702.22c-f), so a subject without a live
// source, outside combat or outside the source's band never matches; a
// last-known snapshot carries no band and never matches either.
func (s *selectionSubject) bandedWithSource() bool {
	if s.kind != subjectPermanent || s.permanent == nil || s.sourceObjectID == 0 ||
		s.g == nil || s.g.Combat == nil || s.permanent.ObjectID == s.sourceObjectID {
		return false
	}
	for _, band := range s.g.Combat.Bands {
		if slices.Contains(band.Members, s.sourceObjectID) {
			return slices.Contains(band.Members, s.permanent.ObjectID)
		}
	}
	return false
}

// dynamicManaValueBound evaluates the controller-relative upper bound for a
// Selection.ManaValueDynamic predicate (CR 608.2c). It supports the turn-event
// life totals and a controlled-permanent count ("the number of lands you
// control", Beseech the Queen), applying the amount's multiplier and addend; any
// other dynamic amount fails closed so a card-definition bug never silently
// widens the bound.
func dynamicManaValueBound(g *game.Game, controller game.PlayerID, bound game.ManaValueDynamicBound) (int, bool) {
	switch bound.Kind {
	case game.DynamicAmountLifeLostThisTurn, game.DynamicAmountLifeGainedThisTurn:
		multiplier := max(bound.Multiplier, 1)
		return turnEventDynamicAmount(g, controller, bound.Kind)*multiplier + bound.Addend, true
	case game.DynamicAmountCountSelector:
		if bound.Group == nil || bound.Group.Empty() {
			return 0, false
		}
		multiplier := max(bound.Multiplier, 1)
		return countPermanentsMatchingGroup(g, nil, controller, *bound.Group)*multiplier + bound.Addend, true
	default:
		return 0, false
	}
}

func (s *selectionSubject) hasType(cardType types.Card) bool {
	switch s.kind {
	case subjectPermanent:
		return slices.Contains(s.values.types, cardType)
	case subjectEventPermanent:
		if s.snapshot != nil {
			return slices.Contains(s.snapshot.Types, cardType)
		}
		return eventPermanentHasType(s.g, s.event, cardType)
	case subjectCastSpell:
		return slices.Contains(s.cardTypes, cardType)
	case subjectCard:
		if s.card == nil || s.card.Def == nil {
			return false
		}
		return slices.Contains(s.cardTypeLine().types, cardType)
	default:
		return false
	}
}

func (s *selectionSubject) hasAnyType(cardTypes []types.Card) bool {
	return slices.ContainsFunc(cardTypes, s.hasType)
}

func (s *selectionSubject) hasSupertype(supertype types.Super) bool {
	if s.kind == subjectPermanent {
		return slices.Contains(s.values.supertypes, supertype)
	}
	if s.kind == subjectEventPermanent {
		if values, ok := s.eventPermanentValues(); ok {
			return slices.Contains(values.supertypes, supertype)
		}
		if def, ok := s.eventPermanentCardDef(); ok {
			return slices.Contains(def.DefaultFace().Supertypes, supertype)
		}
	}
	if s.kind == subjectCastSpell {
		return slices.Contains(s.event.CardSupertypes, supertype)
	}
	if s.kind == subjectCard && s.card != nil && s.card.Def != nil {
		return slices.Contains(s.cardTypeLine().supertypes, supertype)
	}
	return false
}

func (s *selectionSubject) hasAnySubtype(subtypes []types.Sub) bool {
	if s.kind == subjectPermanent {
		for _, subtype := range subtypes {
			if slices.Contains(s.values.subtypes, subtype) {
				return true
			}
		}
	}
	if s.kind == subjectEventPermanent {
		if values, ok := s.eventPermanentValues(); ok {
			return slices.ContainsFunc(subtypes, func(subtype types.Sub) bool {
				return slices.Contains(values.subtypes, subtype)
			})
		}
		if def, ok := s.eventPermanentCardDef(); ok {
			return slices.ContainsFunc(subtypes, func(subtype types.Sub) bool {
				return def.HasSubtype(subtype)
			})
		}
	}
	if s.kind == subjectCastSpell {
		for _, subtype := range subtypes {
			if slices.Contains(s.event.CardSubtypes, subtype) {
				return true
			}
		}
	}
	if s.kind == subjectCard && s.card != nil && s.card.Def != nil {
		line := s.cardTypeLine()
		for _, subtype := range subtypes {
			if slices.Contains(line.subtypes, subtype) {
				return true
			}
		}
	}
	return false
}

// sourceEntryChoiceSubtype resolves the creature subtype the predicate's source
// permanent recorded under key as it entered the battlefield. It reports false
// when the source permanent, the choice, or its subtype is absent.
func (s *selectionSubject) sourceEntryChoiceSubtype(key game.ChoiceKey) (types.Sub, bool) {
	source, ok := permanentByObjectID(s.g, s.sourceObjectID)
	if !ok {
		return "", false
	}
	choice, ok := source.EntryChoices[key]
	if !ok || choice.Kind != game.ResolutionChoiceSubtype || choice.Subtype == "" {
		return "", false
	}
	return choice.Subtype, true
}

// sharesCreatureTypeWithSource reports whether the subject shares at least one
// creature type with the predicate's source permanent, the "if it shares a
// creature type with this creature" Kinship gate. It reads the source
// permanent's effective subtypes, keeps only those that are creature types, and
// matches the subject against them. It reports false when the source permanent
// is absent or has no creature types.
func (s *selectionSubject) sharesCreatureTypeWithSource() bool {
	source, ok := permanentByObjectID(s.g, s.sourceObjectID)
	if !ok {
		return false
	}
	var creatureSubtypes []types.Sub
	for _, subtype := range effectivePermanentValues(s.g, source).subtypes {
		if types.KnownSubtypeForType(types.Creature, subtype) {
			creatureSubtypes = append(creatureSubtypes, subtype)
		}
	}
	if len(creatureSubtypes) == 0 {
		return false
	}
	return s.hasAnySubtype(creatureSubtypes)
}

// sharesCardTypeWithLinked reports whether the subject shares at least one card
// type with the object an earlier instruction in the same resolution published
// under key (the "a permanent ... that shares a card type with it" gate, where
// "it" is a just-sacrificed permanent). It reads the linked object's card types
// through last-known information, so it still sees them after the permanent has
// left the battlefield. It reports false when the resolving object is absent, no
// linked object is recorded, or the recorded object has no known card types.
func (s *selectionSubject) sharesCardTypeWithLinked(key game.LinkedKey) bool {
	if s.obj == nil {
		return false
	}
	linked := linkedObjects(s.g, linkedObjectSourceKey(s.g, s.obj, string(key)))
	if len(linked) == 0 {
		return false
	}
	var cardTypes []types.Card
	for _, ref := range linked {
		snapshot, ok := lastKnownObject(s.g, ref.ObjectID)
		if !ok {
			continue
		}
		cardTypes = append(cardTypes, snapshot.Types...)
	}
	if len(cardTypes) == 0 {
		return false
	}
	return s.hasAnyType(cardTypes)
}

// sourceEntryChoiceColor resolves the color the predicate's source permanent
// recorded under key as it entered the battlefield (CR 614.12). It reports false
// when the source permanent, the choice, or a representable color is absent.
func (s *selectionSubject) sourceEntryChoiceColor(key game.ChoiceKey) (color.Color, bool) {
	source, ok := permanentByObjectID(s.g, s.sourceObjectID)
	if !ok {
		return "", false
	}
	choice, ok := source.EntryChoices[key]
	if !ok {
		return "", false
	}
	return manaColor(choice.Color)
}

// resolutionChoiceSubtype resolves the creature subtype published under key by an
// earlier Choose instruction in the same resolution (the "of that type"
// back-reference). It reports false when the choice is absent, is not a subtype
// choice, or carries no subtype.
func (s *selectionSubject) resolutionChoiceSubtype(key game.ChoiceKey) (types.Sub, bool) {
	if s.resolutionChoices == nil {
		return "", false
	}
	choice, ok := s.resolutionChoices[string(key)]
	if !ok || choice.Kind != game.ResolutionChoiceSubtype || choice.Subtype == "" {
		return "", false
	}
	return choice.Subtype, true
}

// chosenSubtypeFromResolution resolves the creature subtype published under key
// in the resolving object's choices for a Selection.ChosenSubtypeFrom predicate.
// Unlike resolutionChoiceSubtype it additionally requires the chosen value to be
// a known creature subtype, failing closed otherwise, matching the chosen-type
// library-top gate (Herald's Horn).
func (s *selectionSubject) chosenSubtypeFromResolution(key game.ChoiceKey) (types.Sub, bool) {
	if s.resolutionChoices == nil {
		return "", false
	}

	choice, ok := s.resolutionChoices[string(key)]
	if !ok || choice.Kind != game.ResolutionChoiceSubtype || !types.KnownSubtypeForType(types.Creature, choice.Subtype) {
		return "", false
	}
	return choice.Subtype, true
}

func (s *selectionSubject) chosenCardTypeFromResolution(key game.ChoiceKey) (types.Card, bool) {
	if s.resolutionChoices == nil {
		return "", false
	}
	choice, ok := s.resolutionChoices[string(key)]
	if !ok || choice.Kind != game.ResolutionChoiceCardType || choice.CardType == "" {
		return "", false
	}
	return choice.CardType, true
}

// isPermanentCard reports whether the subject is a permanent card, for the
// Selection.RequirePermanentCard gate. Only a card in a non-battlefield zone
// carries the card type line this predicate reads; other subjects fail closed.
func (s *selectionSubject) isPermanentCard() bool {
	if s.kind == subjectCard && s.card != nil && s.card.Def != nil {
		return slices.ContainsFunc(s.cardTypeLine().types, types.Card.IsPermanent)
	}
	return false
}

// cardTypeLine returns a subjectCard's effective type line: its default face
// with its own characteristic-defining abilities (CR 604.3) and the
// type-changing effects that apply to cards its owner owns outside the
// battlefield and stack (ownedCardTypeLine). A synthetic card without an ID,
// such as a cast face matched against a cost selection, keeps its face's type
// line. Callers ensure s.card and its Def are present.
func (s *selectionSubject) cardTypeLine() spellTypeLine {
	if !s.cardLineOK {
		s.cardLine = offBattlefieldCardTypeLine(s.g, s.card)
		s.cardLineOK = true
	}
	return s.cardLine
}

func (s *selectionSubject) hasColor(c color.Color) bool {
	if s.kind == subjectPermanent {
		return slices.Contains(s.values.colors, c)
	}
	if s.kind == subjectEventPermanent {
		if values, ok := s.eventPermanentValues(); ok {
			return slices.Contains(values.colors, c)
		}
		if def, ok := s.eventPermanentCardDef(); ok {
			return slices.Contains(def.DefaultFace().Colors, c)
		}
	}
	if s.kind == subjectCastSpell {
		return slices.Contains(s.event.Colors, c)
	}
	if s.kind == subjectCard && s.card != nil && s.card.Def != nil {
		if s.offStackCardCharacteristics {
			return offStackCardHasColor(s.card, c)
		}
		return slices.Contains(s.card.Def.DefaultFace().Colors, c)
	}
	return false
}

func (s *selectionSubject) hasAnyColor(colors []color.Color) bool {
	return slices.ContainsFunc(colors, s.hasColor)
}

func (s *selectionSubject) colorCount() int {
	seen := map[color.Color]bool{}
	var colors []color.Color
	switch s.kind {
	case subjectPermanent:
		colors = s.values.colors
	case subjectEventPermanent:
		if values, ok := s.eventPermanentValues(); ok {
			colors = values.colors
		} else if def, ok := s.eventPermanentCardDef(); ok {
			colors = def.DefaultFace().Colors
		}
	case subjectCastSpell:
		colors = s.event.Colors
	case subjectCard:
		if s.card != nil && s.card.Def != nil {
			colors = s.card.Def.DefaultFace().Colors
		}
	default:
		return 0
	}
	for _, c := range colors {
		seen[c] = true
	}
	return len(seen)
}

func (s *selectionSubject) hasKeyword(keyword game.Keyword) bool {
	if s.kind == subjectPermanent {
		return s.values.keywords.has(keyword)
	}
	if s.kind == subjectEventPermanent {
		if values, ok := s.eventPermanentValues(); ok {
			return values.keywords.has(keyword)
		}
		if def, ok := s.eventPermanentCardDef(); ok {
			return def.HasKeyword(keyword)
		}
	}
	if s.kind == subjectCastSpell && keyword == game.Cascade {
		// "Whenever you cast a spell with cascade" reads the cascade the spell
		// had as it became cast, printed, conditional or granted.
		return eventCascadeInstances(s.g, s.event) > 0
	}
	if s.kind == subjectCard && s.card != nil && s.card.Def != nil {
		return s.card.Def.HasKeyword(keyword)
	}
	return false
}

func (s *selectionSubject) tapped() bool {
	if s.kind == subjectEventPermanent {
		if s.event.PermanentID != 0 {
			if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
				return permanent.Tapped
			}
			if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
				return snapshot.Tapped
			}
		}
		return false
	}
	return s.kind == subjectPermanent && s.permanent != nil && s.permanent.Tapped
}

// hasCounter reads live card/permanent counters or an event's last-known counters.
func (s *selectionSubject) hasCounter(kind counter.Kind) bool {
	if s.kind == subjectCard {
		return s.counterCount(kind) > 0
	}
	if s.kind == subjectPermanent {
		return s.permanent != nil && s.permanent.Counters.Has(kind)
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
			return permanent.Counters.Has(kind)
		}
		if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
			return snapshot.Counters.Has(kind)
		}
	}
	return false
}

func (s *selectionSubject) counterCount(kind counter.Kind) int {
	if s.kind == subjectCard && s.card != nil && s.g != nil {
		set := s.g.CardCounters[s.card.ID]
		return set.Get(kind)
	}
	if s.kind == subjectPermanent {
		if s.permanent == nil {
			return 0
		}
		return s.permanent.Counters.Get(kind)
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
			return permanent.Counters.Get(kind)
		}
		if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
			return snapshot.Counters.Get(kind)
		}
	}
	return 0
}

func (s *selectionSubject) hasAnyCounter() bool {
	if s.kind == subjectCard && s.card != nil && s.g != nil {
		set := s.g.CardCounters[s.card.ID]
		return !set.IsEmpty()
	}
	if s.kind == subjectPermanent {
		return s.permanent != nil && !s.permanent.Counters.IsEmpty()
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
			return !permanent.Counters.IsEmpty()
		}
		if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
			return !snapshot.Counters.IsEmpty()
		}
	}
	return false
}

// lacksCounter reports whether the subject is a battlefield (or event) permanent
// that carries no counter of the named kind ("without a +1/+1 counter on it").
// It is the kind-specific counterpart of hasNoCounters: a card, spell, or player
// subject has no counters to inspect and fails closed rather than matching,
// mirroring hasNoCounters' non-battlefield handling.
func (s *selectionSubject) lacksCounter(kind counter.Kind) bool {
	if s.kind == subjectPermanent {
		return s.permanent != nil && !s.permanent.Counters.Has(kind)
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
			return !permanent.Counters.Has(kind)
		}
		if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
			return !snapshot.Counters.Has(kind)
		}
	}
	return false
}

// hasNoCounters reports whether the subject is a battlefield (or event)
// permanent that carries no counters of any kind ("with no counters on them").
// It is the negation of hasAnyCounter restricted to permanents: a card, spell,
// or player subject has no counters to inspect and fails closed rather than
// matching, mirroring hasAnyCounter's non-battlefield handling.
func (s *selectionSubject) hasNoCounters() bool {
	if s.kind == subjectPermanent {
		return s.permanent != nil && s.permanent.Counters.IsEmpty()
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
			return permanent.Counters.IsEmpty()
		}
		if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
			return snapshot.Counters.IsEmpty()
		}
	}
	return false
}

// enteredThisTurn reports whether the subject permanent entered the battlefield
// this turn. Only a live or event permanent can match; a card or cast-spell
// subject never entered the battlefield and fails closed.
func (s *selectionSubject) enteredThisTurn() bool {
	if s.kind == subjectPermanent {
		return s.permanent != nil && permanentEnteredThisTurn(s.g, s.permanent.ObjectID)
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		return permanentEnteredThisTurn(s.g, s.event.PermanentID)
	}
	return false
}

// dealtDamageThisTurn reports whether the subject permanent was dealt damage
// during the current turn ("target creature that was dealt damage this turn",
// Fatal Blow). Only battlefield and event permanents can receive damage; other
// subjects never match.
func (s *selectionSubject) dealtDamageThisTurn() bool {
	if s.kind == subjectPermanent {
		return s.permanent != nil && permanentDealtDamageThisTurn(s.g, s.permanent.ObjectID)
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		return permanentDealtDamageThisTurn(s.g, s.event.PermanentID)
	}
	return false
}

// ownerDiffersFromController reports whether the subject permanent's owner is a
// different player than its effective controller ("creatures you control but
// don't own"). Only on-battlefield permanents have a distinct controller; every
// other subject never matches.
func (s *selectionSubject) ownerDiffersFromController() bool {
	if s.kind != subjectPermanent || s.permanent == nil {
		return false
	}
	return s.permanent.Owner != effectiveController(s.g, s.permanent)
}

// controllerGraveyardSize returns the number of cards in the graveyard of the
// subject permanent's current effective controller ("whose controller has
// eight or more cards in their graveyard"). Only an on-battlefield permanent
// has a controller, so every other subject reports no count.
func (s *selectionSubject) controllerGraveyardSize() (int, bool) {
	if s.kind != subjectPermanent || s.permanent == nil || s.g == nil {
		return 0, false
	}
	controller, ok := playerByID(s.g, effectiveController(s.g, s.permanent))
	if !ok || controller == nil {
		return 0, false
	}
	return controller.Graveyard.Size(), true
}

// controlledByEventPlayer reports whether the subject permanent is controlled by
// the player of the resolving ability's triggering event ("target creature that
// player controls", Garland, Royal Kidnapper, where "that player" is the
// opponent who just became the monarch). The event player is read from the
// subject's captured triggering event, which the trigger target-choice path and
// the resolution recheck thread in (a triggered ability chooses its targets
// before its stack object exists, so the event cannot be recovered from the
// stack). Only a battlefield permanent has a controller, and only a triggered
// selection carries an event player, so every other case fails closed.
func (s *selectionSubject) controlledByEventPlayer() bool {
	if s.kind != subjectPermanent || s.permanent == nil {
		return false
	}
	eventPlayer, ok := triggeringEventPlayer(s.event)
	if !ok {
		return false
	}
	return effectiveController(s.g, s.permanent) == eventPlayer
}

// controlledByDefendingPlayer reports whether the permanent is controlled by the
// defending player of the subject's captured triggering attack ("target tapped
// nonland permanent that player controls", The Spear of Bashenga, where "that
// player" is the monarch attacked by the equipped creature). The defending
// player is read from the attack event's Player field, gated on an attack event
// that populates it (defendingPlayerEvent), because an attack records the
// attacker separately in the event player. Only a battlefield permanent has a
// controller, and only a triggered selection whose event is an attack carries a
// defending player, so every other case fails closed.
func (s *selectionSubject) controlledByDefendingPlayer() bool {
	if s.kind != subjectPermanent || s.permanent == nil {
		return false
	}
	if !defendingPlayerEvent(s.event.Kind) {
		return false
	}
	return effectiveController(s.g, s.permanent) == s.event.Player
}

// modified reports whether the permanent is modified: it carries one or more
// counters, or has one or more Auras or Equipment attached to it. Only
// battlefield permanents can be modified; other subjects never match.
func (s *selectionSubject) modified() bool {
	if s.kind == subjectPermanent {
		return s.permanent != nil &&
			(!s.permanent.Counters.IsEmpty() || len(s.permanent.Attachments) > 0)
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
			return !permanent.Counters.IsEmpty() || len(permanent.Attachments) > 0
		}
		if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
			return !snapshot.Counters.IsEmpty() || len(snapshot.Attachments) > 0
		}
	}
	return false
}

// enchanted reports whether the subject permanent has one or more Auras
// attached to it (CR 702.5e), and equipped whether it has one or more Equipment
// attached (CR 702.6e). Only battlefield and event permanents carry
// attachments; other subjects never match.
func (s *selectionSubject) enchanted() bool {
	if permanent, ok := s.attachmentSubjectPermanent(); ok {
		return permanentIsEnchanted(s.g, permanent)
	}
	return false
}

func (s *selectionSubject) equipped() bool {
	if permanent, ok := s.attachmentSubjectPermanent(); ok {
		return permanentIsEquipped(s.g, permanent)
	}
	return false
}

// attachedToPermanent reports whether the subject permanent is itself attached
// to a permanent on the battlefield. An Aura attached to a player records only
// AttachedToPlayer, so it never matches.
func (s *selectionSubject) attachedToPermanent() bool {
	permanent, ok := s.attachmentSubjectPermanent()
	if !ok || permanent == nil || !permanent.AttachedTo.Exists {
		return false
	}
	host, ok := permanentByObjectID(s.g, permanent.AttachedTo.Val)
	return ok && activeBattlefieldPermanent(host)
}

// goaded reports whether the subject permanent is goaded right now, by either a
// turn-limited goad (the goad keyword action) or an active continuous
// RuleEffectGoaded contribution (CR 701.38). Only battlefield and event
// permanents can be goaded; other subjects never match.
func (s *selectionSubject) goaded() bool {
	if s.kind == subjectEventPermanent && s.event.SubjectGoadedKnown {
		return s.event.SubjectGoaded
	}
	if permanent, ok := s.attachmentSubjectPermanent(); ok {
		return isGoadedNow(s.g, permanent)
	}
	return false
}

// attachmentSubjectPermanent resolves the live battlefield permanent whose
// attachments an attachment-state filter inspects, for both the live-permanent
// and triggering-event-permanent subject kinds.
func (s *selectionSubject) attachmentSubjectPermanent() (*game.Permanent, bool) {
	if s.kind == subjectPermanent {
		return s.permanent, s.permanent != nil
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		return permanentByObjectID(s.g, s.event.PermanentID)
	}
	return nil, false
}

// isCommander reports whether the subject permanent is a commander. The game
// records every commander's CardInstance ID in Game.CommanderIDs, so a
// permanent matches when its underlying card instance is a commander. Only
// battlefield and event permanents carry a card instance; other subjects never
// match.
func (s *selectionSubject) isCommander() bool {
	if len(s.g.CommanderIDs) == 0 {
		return false
	}
	if s.kind == subjectPermanent {
		return s.permanent != nil && s.g.CommanderIDs[s.permanent.CardInstanceID]
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
			return s.g.CommanderIDs[permanent.CardInstanceID]
		}
		if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
			return s.g.CommanderIDs[snapshot.CardID]
		}
	}
	return false
}

func (s *selectionSubject) combatStateMatches(filter game.CombatStateFilter) bool {
	if filter == game.CombatStateAny {
		return true
	}
	if s.kind == subjectPermanent && s.permanent != nil {
		return combatStateMatches(s.g, s.permanent, filter)
	}
	if s.kind != subjectEventPermanent || s.event.PermanentID == 0 {
		return false
	}
	if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
		return combatStateMatches(s.g, permanent, filter)
	}
	snapshot, ok := lastKnownObject(s.g, s.event.PermanentID)
	if !ok {
		return false
	}
	switch filter {
	case game.CombatStateAttacking:
		return snapshot.Attacking
	case game.CombatStateBlocking:
		return snapshot.Blocking
	case game.CombatStateAttackingOrBlocking:
		return snapshot.Attacking || snapshot.Blocking
	default:
		return false
	}
}

func (s *selectionSubject) manaValue() (int, bool) {
	if s.kind == subjectCastSpell {
		return s.event.ManaValue.Val, s.event.ManaValue.Exists
	}
	if s.kind == subjectCard && s.card != nil && s.card.Def != nil {
		if s.offStackCardCharacteristics {
			return offStackCardManaValue(s.card), true
		}
		return s.card.Def.ManaValue(), true
	}
	if s.kind == subjectEventPermanent {
		if s.snapshot != nil {
			if s.snapshot.ManaValue.Exists {
				return s.snapshot.ManaValue.Val, true
			}
			if s.snapshot.FaceDown {
				return 0, true
			}
			if s.snapshot.CopiableDef != nil {
				return s.snapshot.CopiableDef.ManaValue(), true
			}
		}
		def, ok := s.eventPermanentCardDef()
		if !ok {
			return 0, false
		}
		return def.ManaValue(), true
	}
	if s.kind != subjectPermanent {
		return 0, false
	}
	return effectivePermanentManaValue(s.g, s.permanent)
}

// name resolves the matched object's card name for a Selection.Name equality
// filter. It reports false when no name is available (a face-down permanent, a
// token without a card def, or a cast-spell subject the event does not name), so
// a name filter fails closed rather than matching an unnamed object.
func (s *selectionSubject) name() (string, bool) {
	switch s.kind {
	case subjectCard:
		if s.card == nil || s.card.Def == nil {
			return "", false
		}
		name := s.card.Def.Name
		if s.g != nil {
			name = cardStickerName(name, s.g.CardStickers[s.card.ID])
		}
		return name, name != ""
	case subjectPermanent:
		return permanentComparisonName(s.g, s.permanent)
	case subjectEventPermanent:
		if s.snapshot != nil {
			return s.snapshot.Name, s.snapshot.Name != ""
		}
		def, ok := s.eventPermanentCardDef()
		if !ok {
			return "", false
		}
		return def.Name, true
	default:
		return "", false
	}
}

// nameUniqueAmongControlled reports whether the subject permanent's name differs
// from every other permanent its controller controls, the runtime side of
// Selection.NameUniqueAmongControlled ("... that doesn't have the same name as
// another permanent you control"). Both sides compare current effective names,
// so copies and name-changing effects count and printed names beneath them
// don't. A nameless subject or other permanent shares no name (CR 201.2a). A
// non-permanent subject fails it closed.
func (s *selectionSubject) nameUniqueAmongControlled() bool {
	if s.kind != subjectPermanent || s.permanent == nil {
		return false
	}
	name, ok := permanentComparisonName(s.g, s.permanent)
	if !ok {
		return true
	}
	controller := effectiveController(s.g, s.permanent)
	for _, other := range s.g.Battlefield {
		if !activeBattlefieldPermanent(other) || other.ObjectID == s.permanent.ObjectID {
			continue
		}
		if effectiveController(s.g, other) != controller {
			continue
		}
		if otherName, ok := permanentComparisonName(s.g, other); ok && otherName == name {
			return false
		}
	}
	return true
}

func (s *selectionSubject) power() (int, bool) {
	if s.kind == subjectEventPermanent {
		values, ok := s.eventPermanentValues()
		return values.power, ok && values.powerOK
	}
	if s.kind == subjectCard {
		return cardPower(s.g, s.card)
	}
	if s.kind != subjectPermanent || s.useBase {
		return 0, false
	}
	if s.clampPower {
		if s.values.powerOK {
			return max(0, s.values.power), true
		}
		return 0, true
	}
	return s.values.power, s.values.powerOK
}

// sourcePower returns the effective power of the predicate's source permanent.
// It backs the source-relative "with lesser/greater power" filters; a missing
// source, a source that is not a battlefield permanent, or a source with no
// power yields no value so the relative comparison fails closed.
func (s *selectionSubject) sourcePower() (int, bool) {
	if s.sourceObjectID == 0 {
		return 0, false
	}
	permanent, ok := permanentByObjectID(s.g, s.sourceObjectID)
	if !ok {
		return 0, false
	}
	values := effectivePermanentValues(s.g, permanent)
	if !values.powerOK {
		return 0, false
	}
	return values.power, true
}

// powerAboveBase reports whether the subject permanent's current power exceeds
// its base power (CR 208.3): the power after characteristic-defining and set
// effects but before counters and other modifiers. It backs the "with power
// greater than its base power" subject filter (Kutzil, Malamet Exemplar). Base
// power is read by stopping the layer computation before the power/toughness
// modify sublayer (7c), where counters and temporary modifiers apply. A subject
// whose permanent has left the battlefield (a creature that dealt combat damage
// and died in the same step) falls back to its last-known snapshot, which
// records both its current and base power, so the trigger still fires; a card
// subject has no distinct base power and fails closed.
func (s *selectionSubject) powerAboveBase() bool {
	if s.kind == subjectPermanent {
		return s.permanent != nil && permanentPowerAboveBase(s.g, s.permanent)
	}
	if s.kind == subjectEventPermanent && s.event.PermanentID != 0 {
		if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
			return permanentPowerAboveBase(s.g, permanent)
		}
		if snapshot, ok := lastKnownObject(s.g, s.event.PermanentID); ok {
			return snapshot.Power.Exists && snapshot.BasePower.Exists &&
				snapshot.Power.Val > snapshot.BasePower.Val
		}
	}
	return false
}

// permanentPowerAboveBase reports whether a live battlefield permanent's current
// power exceeds its base power (before the counters/modify sublayer).
func permanentPowerAboveBase(g *game.Game, permanent *game.Permanent) bool {
	current := effectivePermanentValues(g, permanent)
	base := permanentValuesBeforeLayer(g, permanent, game.LayerPowerToughnessModify)
	return current.powerOK && base.powerOK && current.power > base.power
}

func (s *selectionSubject) toughness() (int, bool) {
	if s.kind == subjectEventPermanent {
		values, ok := s.eventPermanentValues()
		return values.toughness, ok && values.toughnessOK
	}
	if s.kind == subjectCard {
		return cardToughness(s.g, s.card)
	}
	if s.kind != subjectPermanent || s.useBase {
		return 0, false
	}
	return s.values.toughness, s.values.toughnessOK
}

// sourceToughness returns the toughness of the predicate's source for the
// source-relative "with toughness less than this creature's toughness" filter.
// While the source is on the battlefield it reads the live effective
// toughness; once it has left, it uses the last known toughness the source had
// on the battlefield (CR 608.2h), so a source removed before its ability
// resolves still bounds the selection. A missing source, one never seen on the
// battlefield, or one with no toughness yields no value.
func (s *selectionSubject) sourceToughness() (int, bool) {
	if s.sourceObjectID == 0 {
		return 0, false
	}
	if permanent, ok := permanentByObjectID(s.g, s.sourceObjectID); ok {
		values := effectivePermanentValues(s.g, permanent)
		return values.toughness, values.toughnessOK
	}
	snapshot, ok := lastKnownObject(s.g, s.sourceObjectID)
	if !ok || snapshot.FromZone != zone.Battlefield || !snapshot.Toughness.Exists {
		return 0, false
	}
	return snapshot.Toughness.Val, true
}

// cardFacePT reads the default face, applying a declared CDA with the card's
// owner as "you" (CR 108.4, 109.5, 208.2a). A zone card is not its former
// permanent, so it has no permanent-scoped state to pass to the evaluator.
func cardFacePT(g *game.Game, card *game.CardInstance, pick func(game.CardFace) (opt.V[game.PT], opt.V[game.DynamicValue])) (int, bool) {
	if card == nil || card.Def == nil {
		return 0, false
	}
	face := card.Def.DefaultFace()
	if g != nil && (slices.Contains(face.Types, types.Creature) || slices.Contains(face.Subtypes, types.Vehicle)) {
		placed := g.CardStickers[card.ID]
		for i := len(placed) - 1; i >= 0; i-- {
			sticker := placed[i].Sticker
			if sticker.Kind == game.StickerPowerToughness {
				face.Power = opt.Val(game.PT{Value: sticker.Power})
				face.Toughness = opt.Val(game.PT{Value: sticker.Toughness})
				break
			}
		}
	}
	pt, dynamic := pick(face)
	// A bare definition (used for some spell-face predicates) has no owner
	// context, even though its zero-value Owner is a valid player ID.
	if pt.Exists && pt.Val.IsStar && (g == nil || card.ID == 0) {
		return 0, false
	}
	return ptValue(g, nil, card.Owner, ptPtr(pt), dynamicValuePtr(dynamic))
}

func cardPower(g *game.Game, card *game.CardInstance) (int, bool) {
	value, ok := cardFacePT(g, card, func(face game.CardFace) (opt.V[game.PT], opt.V[game.DynamicValue]) {
		return face.Power, face.DynamicPower
	})
	if ok && g != nil {
		set := g.CardCounters[card.ID]
		power, _ := set.PowerToughnessDelta()
		value += power
	}
	return value, ok
}

func cardToughness(g *game.Game, card *game.CardInstance) (int, bool) {
	value, ok := cardFacePT(g, card, func(face game.CardFace) (opt.V[game.PT], opt.V[game.DynamicValue]) {
		return face.Toughness, face.DynamicToughness
	})
	if ok && g != nil {
		set := g.CardCounters[card.ID]
		_, toughness := set.PowerToughnessDelta()
		value += toughness
	}
	return value, ok
}

func (s *selectionSubject) eventPermanentValues() (permanentEffectiveValues, bool) {
	if s.snapshot != nil {
		return snapshotSelectionValues(*s.snapshot), true
	}
	if s.event.PermanentID == 0 {
		return permanentEffectiveValues{}, false
	}
	if permanent, ok := permanentByObjectID(s.g, s.event.PermanentID); ok {
		return effectivePermanentValues(s.g, permanent), true
	}
	snapshot, ok := lastKnownObject(s.g, s.event.PermanentID)
	if !ok {
		return permanentEffectiveValues{}, false
	}
	return snapshotSelectionValues(snapshot), true
}

func snapshotSelectionValues(snapshot game.ObjectSnapshot) permanentEffectiveValues {
	var keywords keywordSet
	for _, keyword := range snapshot.Keywords {
		keywords.set(keyword, true)
	}
	return permanentEffectiveValues{
		name:        snapshot.Name,
		colors:      snapshot.Colors,
		supertypes:  snapshot.Supertypes,
		types:       snapshot.Types,
		subtypes:    snapshot.Subtypes,
		controller:  snapshot.Controller,
		power:       snapshot.Power.Val,
		powerOK:     snapshot.Power.Exists,
		toughness:   snapshot.Toughness.Val,
		toughnessOK: snapshot.Toughness.Exists,
		keywords:    keywords,
	}
}

func (s *selectionSubject) eventPermanentCardDef() (*game.CardDef, bool) {
	if s.event.TokenDef != nil {
		return s.event.TokenDef.FaceDef(s.event.Face)
	}
	if s.event.CardID == 0 {
		return nil, false
	}
	card, ok := s.g.GetCardInstance(s.event.CardID)
	if !ok || card.Def == nil {
		return nil, false
	}
	return card.Def.FaceDef(s.event.Face)
}

// eventPermanentManaValue reads the mana value of the triggering event's
// permanent — the creature that died (Orah, Skyclave Hierophant) or the artifact
// put into a graveyard (Scrap Trawler) — from its card or token definition (CR
// 202.3, CR 608.2h). It backs the Selection.ManaValueLessThanEventPermanent
// bound. Outside a triggered resolution, or when the event names no permanent,
// it reports no value so the bound fails closed rather than matching every card.
func (s *selectionSubject) eventPermanentManaValue() (int, bool) {
	def, ok := s.eventPermanentCardDef()
	if !ok {
		return 0, false
	}
	return def.ManaValue(), true
}

func (s *selectionSubject) controllerMatches(relation game.ControllerRelation) bool {
	switch relation {
	case game.ControllerYou:
		return s.controller == s.viewer
	case game.ControllerOpponent, game.ControllerNotYou:
		return s.controller != s.viewer && isPlayerAlive(s.g, s.controller)
	default:
		return true
	}
}

// selectionReadsController reports whether matching sel reads the subject's
// controller, directly or through an AnyOf alternative ("target permanent you
// own or control"). Callers that resolve a permanent's controller only when it
// is needed use it so an alternative's controller relation sees the actual
// controller rather than an unset seat.
func selectionReadsController(sel *game.Selection) bool {
	if sel.Controller != game.ControllerAny {
		return true
	}
	return slices.ContainsFunc(sel.AnyOf, func(alternative game.Selection) bool {
		return selectionReadsController(&alternative)
	})
}

// ownerMatches applies the owner-relation portion of a Selection to the subject.
// Unlike controllerMatches, which compares the subject's resolved controller, it
// keys off the permanent's fixed owner, so a stolen commander (owned by the
// viewer, controlled by an opponent) still matches OwnerYou. A card in a
// non-battlefield zone matches by its card owner ("target card you own in
// exile", CR 108.3). Event and cast-spell subjects carry no owner here and fail
// a non-Any relation.
func (s *selectionSubject) ownerMatches(relation game.OwnerRelation) bool {
	if relation == game.OwnerAny {
		return true
	}
	var owner game.PlayerID
	switch {
	case s.kind == subjectPermanent && s.permanent != nil:
		owner = s.permanent.Owner
	case s.kind == subjectCard && s.card != nil:
		owner = s.card.Owner
	default:
		return false
	}
	switch relation {
	case game.OwnerYou:
		return owner == s.viewer
	case game.OwnerOpponent, game.OwnerNotYou:
		return owner != s.viewer && isPlayerAlive(s.g, owner)
	default:
		return true
	}
}

func (s *selectionSubject) isSource() bool {
	if s.sourceObjectID == 0 {
		return false
	}
	return s.kind == subjectPermanent && s.permanent != nil && s.permanent.ObjectID == s.sourceObjectID ||
		s.kind == subjectEventPermanent && s.snapshotObjectID == s.sourceObjectID
}

func (s *selectionSubject) isToken() bool {
	switch s.kind {
	case subjectPermanent:
		return s.permanent != nil && s.permanent.Token
	case subjectEventPermanent:
		return eventPermanentIsToken(s.g, s.event)
	default:
		return false
	}
}

// selectionPlayerRelationMatches applies the player-relation portion of a
// Selection to a player target. Player targets do not flow through
// matchSelection because they carry no characteristic data.
func selectionPlayerRelationMatches(relation game.PlayerRelation, playerID, viewer game.PlayerID) bool {
	switch relation {
	case game.PlayerYou:
		return playerID == viewer
	case game.PlayerOpponent, game.PlayerNotYou:
		return playerID != viewer
	default:
		return true
	}
}
