package game

import (
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/opt"
)

// Clone returns a deep copy of the entire game state. Mutating the clone never
// affects the original, and vice versa, which makes Clone suitable for snapshot
// replay, scenario fixtures, and search techniques such as MCTS.
//
// Sharing rules:
//   - *CardDef values are immutable shared definitions and are deliberately kept
//     shared (never deep-copied). The same holds for ability values such as
//     TriggeredAbility/ActivatedAbility/LoyaltyAbility, which are immutable rules
//     data derived from card definitions.
//   - Every mutable container (slices, maps) is reallocated so no backing array
//     or map is shared between the original and the clone.
//
// RNG: rand/v2 does not expose its source, so the stream cannot be cloned
// bit-for-bit. The clone receives a fresh, independent, deterministic *rand.Rand
// seeded from the IDGen counter. This is intentional: two clones must not draw
// from a shared stream, and an independent reproducible stream suits MCTS
// determinization. The clone's random stream is NOT a continuation of the
// original's.
func (g *Game) Clone() *Game {
	clone := &Game{
		Execution:                          g.Execution,
		Mode:                               g.Mode,
		DrawParticipants:                   g.DrawParticipants,
		Battlefield:                        cloneSliceFunc(g.Battlefield, clonePermanent),
		CardInstances:                      clonePtrMap(g.CardInstances, cloneCardInstance),
		CardNameCatalog:                    cloneSliceMap(g.CardNameCatalog),
		CommanderIDs:                       cloneComparableMap(g.CommanderIDs),
		Stack:                              cloneStack(g.Stack),
		ContinuousEffects:                  cloneSlicePtr(g.ContinuousEffects, fixupContinuousEffect),
		DelayedTriggers:                    cloneDelayedTriggers(g.DelayedTriggers),
		PendingReflexiveTriggers:           cloneReflexiveTriggers(g.PendingReflexiveTriggers),
		PendingRoomAbilities:               cloneSlice(g.PendingRoomAbilities),
		PendingInitiativeVentures:          cloneSlice(g.PendingInitiativeVentures),
		PreventionShields:                  cloneSlice(g.PreventionShields),
		ReplacementDecisions:               cloneSliceFunc(g.ReplacementDecisions, cloneReplacementDecision),
		ReplacementEffects:                 cloneSlicePtr(g.ReplacementEffects, fixupReplacementEffect),
		SkippedSteps:                       cloneSkippedSteps(g.SkippedSteps),
		PlayerControlEffects:               cloneSlice(g.PlayerControlEffects),
		ControlGrantsEnded:                 g.ControlGrantsEnded,
		SearchControlScopes:                cloneSlice(g.SearchControlScopes),
		HiddenZoneSearchScopes:             cloneSlice(g.HiddenZoneSearchScopes),
		RevealedHands:                      cloneSlice(g.RevealedHands),
		MiracleRevealScopes:                cloneSlice(g.MiracleRevealScopes),
		ManaPaymentScopes:                  cloneSlice(g.ManaPaymentScopes),
		LibraryTopWindows:                  cloneSlice(g.LibraryTopWindows),
		ClashReveals:                       cloneSliceFunc(g.ClashReveals, cloneClashDecision),
		SkippedTurns:                       cloneComparableMap(g.SkippedTurns),
		CostModifiers:                      cloneSlice(g.CostModifiers),
		RuleEffects:                        cloneSlicePtr(g.RuleEffects, fixupRuleEffect),
		AdventureCards:                     cloneComparableMap(g.AdventureCards),
		PlottedCards:                       cloneComparableMap(g.PlottedCards),
		ForetoldCards:                      cloneComparableMap(g.ForetoldCards),
		CardCounters:                       cloneMapFunc(g.CardCounters, cloneCounterSet),
		CardStickers:                       cloneSliceMap(g.CardStickers),
		ExileCounterExiledBy:               cloneComparableMap(g.ExileCounterExiledBy),
		LastKnownInformation:               cloneMapFunc(g.LastKnownInformation, cloneObjectSnapshot),
		GraveyardLastKnownSubtypes:          cloneSliceMap(g.GraveyardLastKnownSubtypes),
		LinkedObjects:                      cloneLinkedObjects(g.LinkedObjects),
		UntilSourceLeavesExiles:            cloneSliceFunc(g.UntilSourceLeavesExiles, cloneUntilSourceLeavesExile),
		Turn:                               cloneTurnState(g.Turn),
		TurnOrder:                          cloneTurnOrder(g.TurnOrder),
		FailedDraws:                        cloneComparableMap(g.FailedDraws),
		MarkedToLoseGame:                   cloneComparableMap(g.MarkedToLoseGame),
		Combat:                             cloneCombatState(g.Combat),
		Emblems:                            cloneSliceFunc(g.Emblems, cloneEmblem),
		DayNight:                           cloneDayNight(g.DayNight),
		Events:                             cloneEvents(g.Events),
		EventTurnStarts:                    cloneSlice(g.EventTurnStarts),
		TriggerEventCursor:                 g.TriggerEventCursor,
		CommanderEventCursor:               g.CommanderEventCursor,
		StateTriggerLatches:                cloneComparableMap(g.StateTriggerLatches),
		FiredManaSpendRiders:               cloneSlice(g.FiredManaSpendRiders),
		ActivatedAbilitiesThisTurn:         cloneComparableMap(g.ActivatedAbilitiesThisTurn),
		AbilityActivationsThisTurn:         cloneComparableMap(g.AbilityActivationsThisTurn),
		ActivatedAbilitiesUsedOnce:         cloneComparableMap(g.ActivatedAbilitiesUsedOnce),
		ExilePlayPermissionUsedThisTurn:    cloneComparableMap(g.ExilePlayPermissionUsedThisTurn),
		PermanentTypePlayUsesThisTurn:      cloneComparableMap(g.PermanentTypePlayUsesThisTurn),
		TriggeredAbilitiesThisTurn:         cloneComparableMap(g.TriggeredAbilitiesThisTurn),
		ResolvedTriggeredAbilitiesThisTurn: cloneComparableMap(g.ResolvedTriggeredAbilitiesThisTurn),
		ResolvedActivatedAbilitiesThisTurn: cloneComparableMap(g.ResolvedActivatedAbilitiesThisTurn),
		ChosenModesThisTurn:                cloneComparableMap(g.ChosenModesThisTurn),
		attachedDeathDepartures:            cloneComparableMap(g.attachedDeathDepartures),
		triggerOriginUses:                  cloneComparableMap(g.triggerOriginUses),
		triggerOriginTurn:                  g.triggerOriginTurn,
	}
	clone.IDGen.Restore(g.IDGen.Current())

	for i := range g.Players {
		clone.Players[i] = clonePlayer(g.Players[i])
	}

	seed := g.IDGen.Current()
	clone.setRandom(rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)))

	return clone
}

// restoreOpaquePaymentWorld consumes the selected opaque mana checkpoint after
// the Engine excluded CR 734.1's irreversible actions and repaired live pointers.
// Diagnostics, scopes, ID issuance, RNG and transient Engine contexts continue;
// this does not resume or clone a synchronous resolving call stack.
func (g *Game) restoreOpaquePaymentWorld(before *Game) {
	g.DrawParticipants = before.DrawParticipants
	g.Players = before.Players
	g.Battlefield = before.Battlefield
	g.CardInstances = before.CardInstances
	g.CardNameCatalog = before.CardNameCatalog
	g.CommanderIDs = before.CommanderIDs
	g.Stack = before.Stack
	g.ContinuousEffects = before.ContinuousEffects
	g.DelayedTriggers = before.DelayedTriggers
	g.PendingReflexiveTriggers = before.PendingReflexiveTriggers
	g.PendingRoomAbilities = before.PendingRoomAbilities
	g.PendingInitiativeVentures = before.PendingInitiativeVentures
	g.MiracleRevealScopes = before.MiracleRevealScopes
	g.PreventionShields = before.PreventionShields
	g.ReplacementDecisions = before.ReplacementDecisions
	g.ReplacementEffects = before.ReplacementEffects
	g.SkippedSteps = before.SkippedSteps
	g.PlayerControlEffects = before.PlayerControlEffects
	g.ControlGrantsEnded = before.ControlGrantsEnded
	g.SkippedTurns = before.SkippedTurns
	g.CostModifiers = before.CostModifiers
	g.RuleEffects = before.RuleEffects
	g.AdventureCards = before.AdventureCards
	g.PlottedCards = before.PlottedCards
	g.ForetoldCards = before.ForetoldCards
	g.CardCounters = before.CardCounters
	g.ExileCounterExiledBy = before.ExileCounterExiledBy
	g.LastKnownInformation = before.LastKnownInformation
	g.GraveyardLastKnownSubtypes = before.GraveyardLastKnownSubtypes
	g.LinkedObjects = before.LinkedObjects
	g.UntilSourceLeavesExiles = before.UntilSourceLeavesExiles
	g.Turn = before.Turn
	g.TurnOrder = before.TurnOrder
	g.FailedDraws = before.FailedDraws
	g.MarkedToLoseGame = before.MarkedToLoseGame
	g.Combat = before.Combat
	g.Emblems = before.Emblems
	g.DayNight = before.DayNight
	g.Events = before.Events
	g.EventTurnStarts = before.EventTurnStarts
	g.TriggerEventCursor = before.TriggerEventCursor
	g.CommanderEventCursor = before.CommanderEventCursor
	g.StateTriggerLatches = before.StateTriggerLatches
	g.FiredManaSpendRiders = before.FiredManaSpendRiders
	g.ActivatedAbilitiesThisTurn = before.ActivatedAbilitiesThisTurn
	g.AbilityActivationsThisTurn = before.AbilityActivationsThisTurn
	g.ActivatedAbilitiesUsedOnce = before.ActivatedAbilitiesUsedOnce
	g.ExilePlayPermissionUsedThisTurn = before.ExilePlayPermissionUsedThisTurn
	g.PermanentTypePlayUsesThisTurn = before.PermanentTypePlayUsesThisTurn
	g.TriggeredAbilitiesThisTurn = before.TriggeredAbilitiesThisTurn
	g.ResolvedTriggeredAbilitiesThisTurn = before.ResolvedTriggeredAbilitiesThisTurn
	g.ResolvedActivatedAbilitiesThisTurn = before.ResolvedActivatedAbilitiesThisTurn
	g.ChosenModesThisTurn = before.ChosenModesThisTurn
	g.attachedDeathDepartures = before.attachedDeathDepartures
	g.triggerOriginUses = before.triggerOriginUses
	g.triggerOriginTurn = before.triggerOriginTurn
}

func cloneSliceMap[K comparable, V any](source map[K][]V) map[K][]V {
	if source == nil {
		return nil
	}
	clone := make(map[K][]V, len(source))
	for key, values := range source {
		clone[key] = slices.Clone(values)
	}
	return clone
}

func cloneDelayedTriggers(triggers []DelayedTrigger) []DelayedTrigger {
	clone := slices.Clone(triggers)
	for i := range clone {
		clone[i].CapturedObjectIDs = cloneSlice(clone[i].CapturedObjectIDs)
		clone[i].CapturedTargetControllerLKI = cloneComparableMap(clone[i].CapturedTargetControllerLKI)
		clone[i].CapturedTargetManaValueLKI = cloneComparableMap(clone[i].CapturedTargetManaValueLKI)
	}
	return clone
}

func cloneReflexiveTriggers(triggers []ReflexiveTrigger) []ReflexiveTrigger {
	clone := slices.Clone(triggers)
	for i := range clone {
		clone[i].CapturedTargetControllerLKI = cloneComparableMap(clone[i].CapturedTargetControllerLKI)
		clone[i].CapturedTargetManaValueLKI = cloneComparableMap(clone[i].CapturedTargetManaValueLKI)
		clone[i].TriggerEvent = cloneEvent(clone[i].TriggerEvent)
	}
	return clone
}

// --- Generic container helpers ---

// cloneSlice returns a new slice with the same elements. It is a full deep copy
// for slices of value types, and a fresh backing array sharing immutable element
// values (such as Ability interfaces or *CardDef pointers) otherwise.
func cloneSlice[T any](s []T) []T {
	if s == nil {
		return nil
	}
	return slices.Clone(s)
}

// cloneSliceFunc returns a new slice whose elements are produced by clone.
func cloneSliceFunc[T any](s []T, clone func(T) T) []T {
	if s == nil {
		return nil
	}
	out := make([]T, len(s))
	for i := range s {
		out[i] = clone(s[i])
	}
	return out
}

// cloneSlicePtr returns a new slice whose elements are deep-copied in place by
// fix. It avoids passing large element structs by value.
func cloneSlicePtr[T any](s []T, fix func(*T)) []T {
	if s == nil {
		return nil
	}
	out := slices.Clone(s)
	for i := range out {
		fix(&out[i])
	}
	return out
}

// cloneComparableMap returns a shallow copy of a map with value (non-container)
// values. The values must not themselves contain shared mutable containers.
func cloneComparableMap[K comparable, V any](m map[K]V) map[K]V {
	return maps.Clone(m)
}

// cloneMapFunc returns a new map whose values are produced by clone.
func cloneMapFunc[K comparable, V any](m map[K]V, clone func(V) V) map[K]V {
	if m == nil {
		return nil
	}
	out := make(map[K]V, len(m))
	for k, v := range m {
		out[k] = clone(v)
	}
	return out
}

// cloneCounterSet deep-copies a counter set value so the cloned game shares no
// counter map state with the original.
func cloneCounterSet(s counter.Set) counter.Set {
	return s.Clone()
}

// clonePtrMap returns a new map whose pointer values are deep-copied by clone.
func clonePtrMap[K comparable, V any](m map[K]*V, clone func(*V) *V) map[K]*V {
	if m == nil {
		return nil
	}
	out := make(map[K]*V, len(m))
	for k, v := range m {
		out[k] = clone(v)
	}
	return out
}

// --- Per-type clone functions ---

func clonePlayer(p *Player) *Player {
	clone := *p
	clone.CommanderDamage = cloneComparableMap(p.CommanderDamage)
	clone.CommanderCastCounts = cloneComparableMap(p.CommanderCastCounts)
	clone.ManaPool = p.ManaPool.Clone()
	clone.ManaRiders = cloneSlice(p.ManaRiders)
	clone.StickerSheets = cloneSlice(p.StickerSheets)
	for i := range clone.StickerSheets {
		clone.StickerSheets[i].Stickers = cloneSlice(p.StickerSheets[i].Stickers)
	}
	clone.Library = p.Library.Clone()
	clone.Hand = p.Hand.Clone()
	clone.Graveyard = p.Graveyard.Clone()
	clone.Exile = p.Exile.Clone()
	clone.CommandZone = p.CommandZone.Clone()
	return &clone
}

// cloneCardInstance copies the instance but shares the immutable *CardDef.
func cloneCardInstance(ci *CardInstance) *CardInstance {
	clone := *ci
	return &clone
}

func clonePermanent(p *Permanent) *Permanent {
	clone := *p
	clone.MergedCards = cloneSlice(p.MergedCards)
	clone.Stickers = cloneSlice(p.Stickers)
	clone.Counters = p.Counters.Clone()
	clone.CounterTimestamps = maps.Clone(p.CounterTimestamps)
	clone.Attachments = cloneSlice(p.Attachments)
	clone.SaddleContributorIDs = cloneSlice(p.SaddleContributorIDs)
	clone.Goaded = cloneComparableMap(p.Goaded)
	clone.EntryChoices = cloneComparableMap(p.EntryChoices)
	// TokenDef is an immutable shared definition and is intentionally shared.
	return &clone
}

func cloneStack(s Stack) Stack {
	return Stack{objects: cloneSliceFunc(s.objects, cloneStackObject)}
}

// NewStackObjectCopy returns a copy of o as a new stack object on the stack
// (CR 707) with a fresh ID and Copy set. The copy is not cast (CR 707.10), even
// when o is a cast copy. The copy owns its own mutable target and resolution
// state while sharing immutable rules data (the inline ability bodies and source
// token definition), so re-choosing the copy's targets never disturbs the
// original.
func NewStackObjectCopy(o *StackObject, newID id.ID) *StackObject {
	if slots := o.copyTargetSlots; slots != nil {
		original := *o
		original.Targets, original.TargetCounts, original.DamageAllocations = slots.targets, slots.counts, slots.allocations
		original.copyTargetSlots = nil
		o = &original
	}
	clone := cloneStackObject(o)
	clone.ID = newID
	clone.Copy = true
	clone.CastCopy = false
	clone.Casting = false
	clone.Escaped = false
	clone.CopyOwner = opt.Val(o.Controller)
	clone.AbilityOwner = opt.V[PlayerID]{}
	clone.Caster = opt.V[PlayerID]{}
	clone.ResolutionOrdinalThisTurn = 0
	// A mana-spend keyword rider is an effect on the original spell, not a
	// copiable value, and a copy put onto the stack spent no mana (CR 707.2,
	// 707.10).
	clone.GainsKeywordsUntilEndOfTurn = nil
	clone.CastPermissionEntryCounters = nil
	return clone
}

func cloneStackObject(o *StackObject) *StackObject {
	clone := *o
	clone.TriggerEvent = cloneEvent(o.TriggerEvent)
	clone.Targets = cloneSlice(o.Targets)
	clone.TargetCounts = cloneSlice(o.TargetCounts)
	clone.DamageAllocations = cloneSliceFunc(o.DamageAllocations, cloneSlice[int])
	if slots := o.copyTargetSlots; slots != nil {
		clone.copyTargetSlots = &stackTargetSlots{
			targets: cloneSlice(slots.targets), counts: cloneSlice(slots.counts),
			allocations: cloneSliceFunc(slots.allocations, cloneSlice[int]),
		}
	}
	clone.SplicedContent = cloneSliceFunc(o.SplicedContent, cloneAbilityContent)
	clone.SplicedTargets = cloneSliceFunc(o.SplicedTargets, cloneSlice[Target])
	clone.SplicedTargetCounts = cloneSliceFunc(o.SplicedTargetCounts, cloneSlice[int])
	clone.ChosenModes = cloneSlice(o.ChosenModes)
	clone.ReplicateCounts = cloneSlice(o.ReplicateCounts)
	clone.SquadCounts = cloneSlice(o.SquadCounts)
	clone.GrantedAlternativeCost = cloneSlice(o.GrantedAlternativeCost)
	clone.ManaSpentByColorToCast = cloneComparableMap(o.ManaSpentByColorToCast)
	clone.RuleEffects = cloneSliceFunc(o.RuleEffects, func(effect RuleEffect) RuleEffect {
		fixupRuleEffect(&effect)
		return effect
	})
	clone.AdditionalCostsPaid = cloneSlice(o.AdditionalCostsPaid)
	clone.CastPermissionEntryCounters = cloneSlice(o.CastPermissionEntryCounters)
	clone.SacrificedAsCostIDs = cloneSlice(o.SacrificedAsCostIDs)
	clone.PaidCostSubjects = ClonePaidCostSubjects(o.PaidCostSubjects)
	clone.TappedAsCostIDs = cloneSlice(o.TappedAsCostIDs)
	clone.ExiledAsCostIDs = cloneSlice(o.ExiledAsCostIDs)
	clone.CapturedObjectIDs = cloneSlice(o.CapturedObjectIDs)
	clone.BoundEventObjectIDs = cloneSlice(o.BoundEventObjectIDs)
	clone.GainsKeywordsUntilEndOfTurn = cloneSlice(o.GainsKeywordsUntilEndOfTurn)
	clone.ResolvedAmounts = cloneComparableMap(o.ResolvedAmounts)
	clone.ResolvedExcessDamage = cloneComparableMap(o.ResolvedExcessDamage)
	clone.ResolutionResults = cloneComparableMap(o.ResolutionResults)
	clone.LocalLinkedProducts = cloneComparableMap(o.LocalLinkedProducts)
	clone.ResolvingLinkedProducers = cloneSlice(o.ResolvingLinkedProducers)
	clone.ResolutionResultObjects = cloneMapFunc(o.ResolutionResultObjects, func(objects []ObjectSnapshot) []ObjectSnapshot {
		return cloneSliceFunc(objects, cloneObjectSnapshot)
	})
	clone.ResolutionChoices = cloneComparableMap(o.ResolutionChoices)
	clone.TargetControllerLKI = cloneComparableMap(o.TargetControllerLKI)
	clone.TargetManaValueLKI = cloneComparableMap(o.TargetManaValueLKI)
	clone.TargetManaValueLKIObjectIDs = cloneComparableMap(o.TargetManaValueLKIObjectIDs)
	clone.TargetNameLKI = cloneComparableMap(o.TargetNameLKI)
	clone.CapturedTargetControllerLKI = cloneComparableMap(o.CapturedTargetControllerLKI)
	clone.CapturedTargetManaValueLKI = cloneComparableMap(o.CapturedTargetManaValueLKI)
	if o.CopyValues.Exists {
		clone.CopyValues = opt.Val(cloneCopyableValues(o.CopyValues.Val))
	}
	if o.TriggerSpellLKI != nil {
		clone.TriggerSpellLKI = cloneStackObject(o.TriggerSpellLKI)
	}
	// InlineTrigger/InlineActivated/InlineLoyalty and SourceTokenDef are
	// immutable rules data and are intentionally shared.
	return &clone
}

func cloneCopyableValues(values CopyableValues) CopyableValues {
	values.ManaCost = cloneOptionalManaCost(values.ManaCost)
	values.Colors = cloneSlice(values.Colors)
	values.Supertypes = cloneSlice(values.Supertypes)
	values.Types = cloneSlice(values.Types)
	values.Subtypes = cloneSlice(values.Subtypes)
	values.Abilities = cloneSlice(values.Abilities)
	return values
}

func cloneOptionalManaCost(value opt.V[cost.Mana]) opt.V[cost.Mana] {
	if !value.Exists {
		return opt.V[cost.Mana]{}
	}
	return opt.Val(cost.Mana(cloneSlice(value.Val)))
}

func fixupContinuousEffect(e *ContinuousEffect) {
	e.DependsOn = cloneSlice(e.DependsOn)
	e.PaidEndCost = cloneOptionalManaCost(e.PaidEndCost)
	e.SetSupertypes = cloneSlice(e.SetSupertypes)
	e.AddSupertypes = cloneSlice(e.AddSupertypes)
	e.RemoveSupertypes = cloneSlice(e.RemoveSupertypes)
	e.SetTypes = cloneSlice(e.SetTypes)
	e.AddTypes = cloneSlice(e.AddTypes)
	e.RemoveTypes = cloneSlice(e.RemoveTypes)
	e.SetSubtypes = cloneSlice(e.SetSubtypes)
	e.AddSubtypes = cloneSlice(e.AddSubtypes)
	e.RemoveSubtypes = cloneSlice(e.RemoveSubtypes)
	e.SetColors = cloneSlice(e.SetColors)
	e.AddColors = cloneSlice(e.AddColors)
	e.RemoveColors = cloneSlice(e.RemoveColors)
	e.AddKeywords = cloneSlice(e.AddKeywords)
	e.RemoveKeywords = cloneSlice(e.RemoveKeywords)
	// AddAbilities holds immutable Ability values; a fresh backing array is
	// enough. Group, CardSelection, SpellSelection, OwnedCardSelection, CopyValues, and the dynamic deltas are immutable rules
	// configuration and are copied by value with the surrounding struct.
	e.AddAbilities = cloneSlice(e.AddAbilities)
}

func cloneReplacementDecision(d ReplacementDecision) ReplacementDecision {
	d.Options = cloneSlice(d.Options)
	d.Selected = cloneSlice(d.Selected)
	return d
}

func fixupReplacementEffect(e *ReplacementEffect) {
	e.AffectedObjectIDs = cloneSlice(e.AffectedObjectIDs)
	e.DamageSourceColors = cloneSlice(e.DamageSourceColors)
	e.EntersWithCounters = cloneSlice(e.EntersWithCounters)
	e.EntersBecomesAddTypes = cloneSlice(e.EntersBecomesAddTypes)
	e.EntersBecomesAddSubtypes = cloneSlice(e.EntersBecomesAddSubtypes)
	e.EntersBecomesAddColors = cloneSlice(e.EntersBecomesAddColors)
	// Condition, Selection, EntersAsCopySelection, EntersWithCountersRecipient,
	// CounterRecipientSelection, EntersTappedSelection, and EntersBecomesSelection
	// are immutable rules data and are copied by value or shared pointer.
}

func fixupRuleEffect(e *RuleEffect) {
	e.PermanentTypes = cloneSlice(e.PermanentTypes)
	e.SpellTypes = cloneSlice(e.SpellTypes)
	e.SpellSubtypes = cloneSlice(e.SpellSubtypes)
	e.SpellCharacteristicFilters = cloneCharacteristicFilters(e.SpellCharacteristicFilters)
	e.TriggerCausePermanentFilters = cloneCharacteristicFilters(e.TriggerCausePermanentFilters)
	e.CantCastFromZones = cloneSlice(e.CantCastFromZones)
	e.CastEntryCounters = cloneSlice(e.CastEntryCounters)
	e.GrantedAlternativeManaCost = cloneSlice(e.GrantedAlternativeManaCost)
	e.EnterFromZones = cloneSlice(e.EnterFromZones)
	e.Protection.FromColors = cloneSlice(e.Protection.FromColors)
	e.Protection.FromTypes = cloneSlice(e.Protection.FromTypes)
	e.Protection.FromSubtypes = cloneSlice(e.Protection.FromSubtypes)
	// CostModifier, CardSelection, and GrantedAbility are immutable rules data
	// copied by value.
}

func cloneCharacteristicFilters(filters []CharacteristicFilter) []CharacteristicFilter {
	filters = cloneSlice(filters)
	for i := range filters {
		filters[i].Types = cloneSlice(filters[i].Types)
		filters[i].Supertypes = cloneSlice(filters[i].Supertypes)
		filters[i].Subtypes = cloneSlice(filters[i].Subtypes)
	}
	return filters
}

func cloneEmblem(e Emblem) Emblem {
	// Abilities are immutable rules data; a fresh backing array is enough.
	e.Abilities = cloneSlice(e.Abilities)
	return e
}

func cloneObjectSnapshot(s ObjectSnapshot) ObjectSnapshot {
	s.MergedCards = cloneSlice(s.MergedCards)
	s.StickeredAbilities = cloneSlice(s.StickeredAbilities)
	s.StickeredOrigins = cloneComparableMap(s.StickeredOrigins)
	s.ZoneCards = cloneSlice(s.ZoneCards)
	s.Colors = cloneSlice(s.Colors)
	s.Supertypes = cloneSlice(s.Supertypes)
	s.Types = cloneSlice(s.Types)
	s.Subtypes = cloneSlice(s.Subtypes)
	s.Keywords = cloneSlice(s.Keywords)
	s.Attachments = cloneSlice(s.Attachments)
	s.SaddleContributorIDs = cloneSlice(s.SaddleContributorIDs)
	s.Counters = s.Counters.Clone()
	s.EntryChoices = cloneComparableMap(s.EntryChoices)
	s.RuleEffectKinds = cloneSlice(s.RuleEffectKinds)
	// TokenDef and CopiableDef are immutable shared definitions.
	return s
}

func cloneCombatState(c *CombatState) *CombatState {
	if c == nil {
		return nil
	}
	clone := *c
	clone.FirstStrikeEligible = cloneComparableMap(c.FirstStrikeEligible)
	clone.Attackers = cloneSlice(c.Attackers)
	clone.Bands = CloneAttackingBands(c.Bands)
	clone.PlayersAttacked = cloneComparableMap(c.PlayersAttacked)
	clone.Blockers = cloneSlice(c.Blockers)
	clone.BlockersOfRemovedAttackers = cloneComparableMap(c.BlockersOfRemovedAttackers)
	clone.BlockedAttackers = cloneComparableMap(c.BlockedAttackers)
	clone.CombatantControllers = cloneComparableMap(c.CombatantControllers)
	clone.DamageAssignment = cloneComparableMap(c.DamageAssignment)
	clone.BlockerOrder = cloneBlockerOrder(c.BlockerOrder)
	return &clone
}

func cloneBlockerOrder(m map[id.ID][]id.ID) map[id.ID][]id.ID {
	if m == nil {
		return nil
	}
	out := make(map[id.ID][]id.ID, len(m))
	for k, v := range m {
		out[k] = cloneSlice(v)
	}
	return out
}

func cloneTurnState(t TurnState) TurnState {
	t.ExtraTurns = cloneSlice(t.ExtraTurns)
	t.ExtraPhases = cloneSlice(t.ExtraPhases)
	return t
}

func cloneTurnOrder(t TurnOrder) TurnOrder {
	t.Eliminated = cloneComparableMap(t.Eliminated)
	return t
}

func cloneDayNight(d *DayNightState) *DayNightState {
	if d == nil {
		return nil
	}
	clone := *d
	return &clone
}

func cloneSkippedSteps(m map[PlayerID]map[Step]int) map[PlayerID]map[Step]int {
	if m == nil {
		return nil
	}
	out := make(map[PlayerID]map[Step]int, len(m))
	for k, v := range m {
		out[k] = cloneComparableMap(v)
	}
	return out
}

func cloneLinkedObjects(m map[LinkedObjectKey][]LinkedObjectRef) map[LinkedObjectKey][]LinkedObjectRef {
	if m == nil {
		return nil
	}
	out := make(map[LinkedObjectKey][]LinkedObjectRef, len(m))
	for k, v := range m {
		out[k] = cloneSlice(v)
	}
	return out
}
