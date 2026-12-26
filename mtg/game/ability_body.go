package game

import (
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Ability is a sealed data-only variant for how an ability functions.
type Ability interface {
	isAbility()
}

// StaticRuleEffectProvider exposes immutable declarations on effective
// abilities without requiring rules consumers to dispatch ability variants.
type StaticRuleEffectProvider interface {
	StaticRuleEffectDeclarations() (zone.Type, opt.V[Condition], []RuleEffect)
}

// StaticRuleEffectDeclarations returns read-only static declarations.
func (a *StaticAbility) StaticRuleEffectDeclarations() (zone.Type, opt.V[Condition], []RuleEffect) {
	return a.ZoneOfFunction, a.Condition, a.RuleEffects
}

// AbilityContent is an ability's target and instruction content. Ordinary
// non-modal abilities contain one required mode; modal abilities contain a
// choice among multiple modes or use a mode range other than exactly one.
type AbilityContent struct {
	// LinkedProducers declares the original-source channels owned by this body.
	// Keys identify immutable producer abilities, not effective ability indices.
	LinkedProducers     []LinkedProducerKey
	SharedTargets       []TargetSpec
	Modes               []Mode
	MinModes            int
	MaxModes            int
	ModeChoiceBonus     ModeChoiceBonus
	AllowDuplicateModes bool
	// ModesUniquePerTurn requires each mode to be chosen at most once per turn
	// for each source object and triggered ability.
	ModesUniquePerTurn bool
	// MaxModesFromX limits "choose up to that many —" on a triggered ability to
	// the ability's X value as it is put on the stack (CR 603.3c, 700.2b), such
	// as a reflexive trigger carrying ReflexiveTriggerDef.X. MaxModes is the
	// declared ceiling; the effective maximum is min(MaxModes, X). MinModes
	// must be zero, so an X of zero allows no mode and removes the ability.
	MaxModesFromX bool
	// RandomModes reports that the single required mode is chosen at random
	// rather than by the controller ("Choose one at random —", CR 700.2). It is
	// set only on one/one modal content; mode resolution picks the mode with the
	// game's random source instead of prompting the controller.
	RandomModes bool
	// EscalateCost is the additional mana cost paid once for each mode chosen
	// beyond the first on an Escalate spell (CR 702.121). It is set only on the
	// spell ability of an Escalate modal spell; an empty value means the modal
	// has no escalate cost.
	EscalateCost opt.V[cost.Mana]
}

// ModeChoiceCondition identifies a cast-time condition that expands the
// available modal choice range.
type ModeChoiceCondition int

const (
	// ModeChoiceConditionNone marks content without a modal bonus.
	ModeChoiceConditionNone ModeChoiceCondition = iota
	// ModeChoiceConditionControlsCommander requires controlling a commander.
	ModeChoiceConditionControlsCommander
	// ModeChoiceConditionSpellKicked requires the spell's kicker cost to have been
	// paid.
	ModeChoiceConditionSpellKicked
)

// ModeChoiceBonus changes the mode range when its cast-time condition is true,
// either additively or by replacement. Chosen modes remain locked into the stack
// object after announcement.
type ModeChoiceBonus struct {
	Condition          ModeChoiceCondition
	AdditionalMaxModes int
	// ReplaceRange makes MinModes/MaxModes replace the ordinary range when the
	// condition is true.
	ReplaceRange bool
	MinModes     int
	MaxModes     int
}

// IsModal reports whether the content requires a mode choice. Exactly one mode
// with a minimum and maximum of one is ordinary non-modal content.
//
// The receiver is a pointer for consistency with isAbility (see the receiver
// rationale in this file); AbilityContent values are always addressable at call
// sites, so this does not change how IsModal is called.
func (m *AbilityContent) IsModal() bool {
	return len(m.Modes) != 1 || m.MinModes != 1 || m.MaxModes != 1
}

// ActivatedAbility is a non-mana, non-loyalty activated ability.
type ActivatedAbility struct {
	Text             string
	ManaCost         opt.V[cost.Mana]
	AdditionalCosts  []cost.Additional
	AlternativeCosts []cost.Alternative
	CostModifiers    []CostModifier
	ZoneOfFunction   zone.Type
	Timing           TimingRestriction
	// AnyPlayerMayActivate allows a player other than the permanent's
	// controller to activate this ability from the battlefield (CR 602.1b–2).
	// The activator must still meet timing and other restrictions and pay.
	AnyPlayerMayActivate bool
	// MaxActivationsPerTurn caps how many times this ability may be activated
	// each turn ("Activate no more than twice each turn."). Zero means no cap. It
	// is distinct from the Timing OncePerTurn restriction, which is recorded
	// separately; a positive cap is enforced against the per-ability activation
	// count regardless of timing.
	MaxActivationsPerTurn int
	// ActivateOnlyOnce restricts the ability to one activation per source object
	// for the whole game ("Activate only once."), independent of Timing and
	// ActivationCondition, which still apply. The use is recorded when the
	// activation completes, so countering the ability doesn't restore it. The
	// restriction follows the object through control changes (CR 602.5b) and a
	// permanent that changes zones is a new object with a fresh use (CR 400.7).
	// It is supported for abilities that function on the battlefield; activations
	// from other zones with this restriction are not legal.
	ActivateOnlyOnce bool
	// ReduceBySourceManaCostIfEnteredThisTurn gives a battlefield activation
	// the source permanent's own mana cost as a reduction on its entry turn.
	// Use with ActivateOnlyOnce for Power-up (CR 702.193). This supports
	// generic and ordinary single-color symbols in the source mana cost.
	ReduceBySourceManaCostIfEnteredThisTurn bool
	// CountsResolutionsThisTurn opts into actual resolution accounting, including
	// resolving copies, for SourceAbilityResolutionOrdinalThisTurn body gates.
	CountsResolutionsThisTurn bool
	// ManaCostRestrictedToEntryChosenColor marks an ability whose cost may be
	// paid only with mana of the source permanent's entry-time chosen color
	// ("Spend only mana of the chosen color to activate this ability." — Throne
	// of Eldraine). It is a faithful record of the printed restriction; like the
	// engine's other mana-spend restrictions it is not hard-enforced by the
	// fungible payment planner.
	ManaCostRestrictedToEntryChosenColor bool
	ActivationCondition                  opt.V[Condition]
	Content                              AbilityContent
	// KeywordAbilities lists keyword abilities carried by this activation, e.g.
	// EquipKeyword for equip activations. Rules use it for keyword dispatch and
	// cost routing without inspecting Content.
	KeywordAbilities []KeywordAbility
}

// ManaAbility is an activated mana ability.
type ManaAbility struct {
	Text                string
	ManaCost            opt.V[cost.Mana]
	AdditionalCosts     []cost.Additional
	ZoneOfFunction      zone.Type
	Timing              TimingRestriction
	ActivationCondition opt.V[Condition]
	// Content is the mana output.
	Content AbilityContent
}

// LoyaltyAbility is a planeswalker loyalty ability.
type LoyaltyAbility struct {
	Text                string
	LoyaltyCost         int
	ActivationCondition opt.V[Condition]
	Content             AbilityContent
}

// TriggeredAbility is an ability that triggers from a game event or state.
type TriggeredAbility struct {
	// ZoneOfFunction is an explicit off-battlefield source zone. None preserves
	// ordinary battlefield and event-specific discovery.
	ZoneOfFunction zone.Type
	Text           string
	Trigger        TriggerCondition
	Optional       bool
	// TargetsChosenByEventPlayer gives the player of the captured triggering
	// event the initial target choice. Use only for triggers with a living
	// event player at target announcement. The ability controller still controls
	// the trigger and remains the reference for controller-relative legality.
	TargetsChosenByEventPlayer bool
	// ResolveWithIllegalTargets preserves resolution after every chosen target
	// becomes illegal, while still rescreening those targets (Gilded Drake).
	ResolveWithIllegalTargets bool
	MaxTriggersPerTurn        int
	// CountsResolutionsThisTurn marks a triggered ability that tallies its own
	// per-turn resolution count so a consequence can gate on it ("if this is the
	// second time this ability has resolved this turn"; Prowl, Pursuit Vehicle).
	// When set, the ability increments Game.ResolvedTriggeredAbilitiesThisTurn as
	// it begins resolving. It is false for the abilities that never read the
	// tally, keeping the map empty for the common case.
	CountsResolutionsThisTurn bool
	// KeywordAbilities lists keyword abilities carried by this triggered ability,
	// e.g. WardKeyword for ward triggers. Rules use it for keyword dispatch without
	// inspecting Content.
	KeywordAbilities []KeywordAbility
	Content          AbilityContent
}

// ChapterAbility is a Saga chapter ability associated with one or more lore
// counter numbers.
type ChapterAbility struct {
	Text     string
	Chapters []int
	Content  AbilityContent
}

// StaticAbility is a static ability that functions from a zone.
type StaticAbility struct {
	Text string
	// CrewPowerBonus increases only this permanent's power contribution while
	// paying a Crew cost. Multiple effective abilities add together.
	CrewPowerBonus int
	// CastRestriction is a printed condition for casting this spell. The
	// context controller is the prospective caster, even if not the card's
	// owner. It applies to free and instructed casts as well as priority casts.
	// Condition below gates static effects, not this cast restriction.
	CastRestriction opt.V[Condition]
	// BeginsGameOnBattlefield marks the pregame static permission "If this card
	// is in your opening hand, you may begin the game with it on the
	// battlefield." (CR 103.6a, the Leyline cycle). It is honored only during the
	// pregame opening-hand action window (CR 103.6), before the first turn and
	// before any player receives priority; the card's owner may then put it onto
	// the battlefield from their opening hand. It is deliberately distinct from an
	// enters-the-battlefield replacement effect (ReplacementAbility): it changes
	// where the card starts the game, not how it enters during play, and it has no
	// effect once the game has begun.
	BeginsGameOnBattlefield bool
	// CastWhileSearchingOwnLibrary grants this card's library-only timing
	// permission before its owner finds any cards in a real library search.
	CastWhileSearchingOwnLibrary bool
	Condition                    opt.V[Condition]
	ZoneOfFunction               zone.Type
	KeywordAbilities             []KeywordAbility
	ContinuousEffects            []ContinuousEffect
	RuleEffects                  []RuleEffect
	ZoneTransitionPolicy         ZoneTransitionPolicy
	// ExertAsItAttacks declares "You may exert this creature as it attacks.",
	// an optional cost to attack chosen as the creature is declared as an
	// attacker (CR 508.1g, 701.43d). Condition, when set, limits the option to
	// declarations where it holds for the attacker as the source ("If this
	// creature hasn't been exerted this turn, you may exert it as it attacks.").
	ExertAsItAttacks opt.V[ExertAttackCost]
}

// ExertAttackCost is the static exert-as-it-attacks optional attack cost. Each
// time it is paid, the attacking player exerts the creature (CR 701.43a).
// WhenYouDo, when set, is the linked "When you do, ..." triggered ability
// printed in the same paragraph (CR 603.11, 607.2h); it triggers each time
// this instance is paid and is put on the stack with the attack triggers.
type ExertAttackCost struct {
	WhenYouDo opt.V[AbilityContent]
}

// ReplacementAbility is a replacement/prevention ability on a printed face.
type ReplacementAbility struct {
	Text        string
	Replacement ReplacementEffect
	UnlessPaid  opt.V[ResolutionPayment]
}

// ClassLevelGatedReplacement gates a replacement ability so it applies only
// while the source Class permanent has reached at least the given level (CR
// 716). The gate is an ordinary source-relative Condition, so it composes with
// any replacement category and is evaluated from the source permanent at
// replacement time; the effect disappears when the source leaves the
// battlefield or has not yet reached the level.
func ClassLevelGatedReplacement(ability ReplacementAbility, level int) ReplacementAbility {
	condition := ability.Replacement.Condition.Val
	condition.SourceClassLevelAtLeast = level
	ability.Replacement.Condition = opt.Val(condition)
	return ability
}

// EntersTappedReplacement creates a replacement ability for "enters tapped".
func EntersTappedReplacement(text string) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersTapped = true
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersTappedGroupReplacement creates a continuous static replacement that taps
// a group of OTHER permanents as they enter, as in "Creatures your opponents
// control enter tapped." (Authority of the Consuls). The controller filter is
// evaluated relative to the source's controller and cardTypes restricts the
// affected permanents (empty taps every entering permanent).
func EntersTappedGroupReplacement(text string, controller TriggerControllerFilter, cardTypes ...types.Card) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersTapped = true
	replacement.EntersTappedOthers = true
	replacement.ControllerFilter = controller
	if len(cardTypes) > 0 {
		replacement.EntersTappedSelection = &Selection{
			RequiredTypesAny: append([]types.Card(nil), cardTypes...),
		}
	}
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersUntappedGroupReplacement creates a continuous static replacement that
// makes a group of OTHER permanents enter untapped.
func EntersUntappedGroupReplacement(text string, controller TriggerControllerFilter, cardTypes ...types.Card) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersUntapped = true
	replacement.EntersUntappedOthers = true
	replacement.ControllerFilter = controller
	if len(cardTypes) > 0 {
		replacement.EntersTappedSelection = &Selection{
			RequiredTypesAny: append([]types.Card(nil), cardTypes...),
		}
	}
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersBecomesGroupParams describes the entrant filter and the characteristics
// gained by an EntersBecomesGroupReplacement. Controller scopes whose entering
// permanents are affected relative to the source's controller; Historic and
// SubjectTypes restrict which entrants qualify; and AddTypes, AddSubtypes,
// AddColors, BasePower, and BaseToughness describe the change applied "in
// addition to its other types".
type EntersBecomesGroupParams struct {
	Controller    TriggerControllerFilter
	Historic      bool
	SubjectTypes  []types.Card
	AddTypes      []types.Card
	AddSubtypes   []types.Sub
	AddColors     []color.Color
	BasePower     opt.V[int]
	BaseToughness opt.V[int]
}

// EntersBecomesGroupReplacement creates a continuous static group ETB
// characteristic replacement that changes the characteristics of a group of
// permanents as they enter, as in "As a historic permanent you control enters,
// it becomes a 7/7 Dinosaur creature in addition to its other types." (Displaced
// Dinosaurs). The controller filter is evaluated relative to the source's
// controller; the entrant filter is built from the Historic flag (the AnyOf of
// artifact, legendary, and Saga) and any SubjectTypes restriction. Unlike the
// enters-tapped group, the affected permanent may be the source itself if it
// qualifies, so no source exclusion is applied.
func EntersBecomesGroupReplacement(text string, params EntersBecomesGroupParams) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersBecomesCharacteristic = true
	replacement.ControllerFilter = params.Controller
	replacement.EntersBecomesSelection = entersBecomesSelection(params.Historic, params.SubjectTypes)
	replacement.EntersBecomesAddTypes = append([]types.Card(nil), params.AddTypes...)
	replacement.EntersBecomesAddSubtypes = append([]types.Sub(nil), params.AddSubtypes...)
	replacement.EntersBecomesAddColors = append([]color.Color(nil), params.AddColors...)
	replacement.EntersBecomesBasePower = params.BasePower
	replacement.EntersBecomesBaseToughness = params.BaseToughness
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// entersBecomesSelection builds the entrant filter for an
// EntersBecomesGroupReplacement. A historic subject matches artifacts,
// legendaries, or Sagas (CR 702.61b) through an AnyOf; SubjectTypes further
// requires all listed card types. A subject with neither restriction matches
// every entering permanent and yields a nil selection.
func entersBecomesSelection(historic bool, subjectTypes []types.Card) *Selection {
	var selection Selection
	empty := true
	if historic {
		selection.AnyOf = []Selection{
			{RequiredTypes: []types.Card{types.Artifact}},
			{Supertypes: []types.Super{types.Legendary}},
			{SubtypesAny: []types.Sub{types.Saga}},
		}
		empty = false
	}
	if len(subjectTypes) > 0 {
		selection.RequiredTypes = append(selection.RequiredTypes, subjectTypes...)
		empty = false
	}
	if empty {
		return nil
	}
	return &selection
}

// GraveyardRedirectReplacement creates a continuous static replacement that
// exiles a card (or permanent) that would be put into a watched graveyard
// instead (CR 614), as in "If a card would be put into a graveyard from
// anywhere, exile it instead." (Leyline of the Void). ownerFilter selects whose
// graveyard is watched relative to the source's controller; controlFilter
// selects who controls the dying permanent for "would die" forms ("an opponent
// controls"); cardTypes restricts the redirected cards to any of the listed
// types (empty redirects every card); fromBattlefieldOnly limits the redirect to
// cards leaving the battlefield ("a permanent").
func GraveyardRedirectReplacement(text string, ownerFilter, controlFilter TriggerControllerFilter, fromBattlefieldOnly bool, cardTypes ...types.Card) ReplacementAbility {
	replacement := ReplacementEffect{
		Description:            text,
		MatchEvent:             EventZoneChanged,
		MatchToZone:            true,
		ToZone:                 zone.Graveyard,
		ReplaceToZone:          zone.Exile,
		Duration:               DurationPermanent,
		ContinuousZoneRedirect: true,
		RedirectOwnerFilter:    ownerFilter,
		RedirectTypeFilter:     append([]types.Card(nil), cardTypes...),
		RedirectControlFilter:  controlFilter,
	}
	if fromBattlefieldOnly {
		replacement.MatchFromZone = true
		replacement.FromZone = zone.Battlefield
	}
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// DamagedCreatureDeathExileReplacement replaces a creature's death with exile
// if the permanent with this static ability dealt damage to it this turn.
func DamagedCreatureDeathExileReplacement(text string) ReplacementAbility {
	ability := GraveyardRedirectReplacement(text, TriggerControllerAny, TriggerControllerAny, true)
	ability.Replacement.RedirectCreatureDamagedBySourceThisTurn = true
	return ability
}

// GraveyardRedirectExileWithCounterReplacement is the named-counter variant of
// GraveyardRedirectReplacement: a card the redirect exiles is exiled with one
// counter of counterKind on it ("If a card would be put into an opponent's
// graveyard from anywhere, instead exile it with a void counter on it." —
// Dauthi Voidwalker). Every other parameter matches GraveyardRedirectReplacement.
func GraveyardRedirectExileWithCounterReplacement(text string, ownerFilter, controlFilter TriggerControllerFilter, fromBattlefieldOnly bool, counterKind counter.Kind, cardTypes ...types.Card) ReplacementAbility {
	ability := GraveyardRedirectReplacement(text, ownerFilter, controlFilter, fromBattlefieldOnly, cardTypes...)
	ability.Replacement.RedirectCounter = opt.Val(counterKind)
	return ability
}

// EntersTappedIfReplacement creates a conditional "enters tapped" replacement.
func EntersTappedIfReplacement(text string, condition *Condition) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.Condition = opt.Val(*condition)
	replacement.EntersTapped = true
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersTappedUnlessPaidReplacement creates an ETB payment replacement. If the
// payment is not paid, the permanent enters tapped.
func EntersTappedUnlessPaidReplacement(text string, payment ResolutionPayment) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersTapped = true
	return ReplacementAbility{
		Text:        text,
		Replacement: replacement,
		UnlessPaid:  opt.Val(payment),
	}
}

// EntersUnlessPaidElseZoneReplacement creates an optional self enters-the-
// battlefield replacement for "If this permanent would enter, you may <pay an
// alternative cost> instead. If you do, put it onto the battlefield. If you
// don't, put it into <zone>." (Mox Diamond). As the permanent would enter, its
// controller may pay the alternative cost to keep it on the battlefield; if the
// cost is not paid, the permanent is put into the destination zone instead of
// entering.
func EntersUnlessPaidElseZoneReplacement(text string, payment ResolutionPayment, destination zone.Type) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.ReplaceToZone = destination
	return ReplacementAbility{
		Text:        text,
		Replacement: replacement,
		UnlessPaid:  opt.Val(payment),
	}
}

// EntersWithCountersReplacement creates an ETB counter-placement replacement.
func EntersWithCountersReplacement(text string, placements ...CounterPlacement) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersWithCounters = append([]CounterPlacement(nil), placements...)
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersWithCountersGroupReplacement creates a continuous static replacement
// that adds the given counter placements to a group of OTHER permanents as they
// enter, as in "Each other creature you control enters with an additional
// vigilance counter on it." (Tayam, Luminous Enigma). recipient selects the
// entering permanents the replacement applies to, evaluated relative to the
// source's controller (its Controller scope handles "you control" and its
// ExcludeSource the "other" rider).
func EntersWithCountersGroupReplacement(text string, recipient *Selection, placements ...CounterPlacement) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersWithCounters = append([]CounterPlacement(nil), placements...)
	replacement.EntersWithCountersOthers = true
	replacement.EntersWithCountersRecipient = recipient
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersWithCountersIfReplacement creates a conditional ETB counter-placement
// replacement, as in "This creature enters with a +1/+1 counter on it if you
// attacked this turn." (Raid) or "... if a creature died this turn." (Morbid).
// The counters are placed only when the condition is satisfied as the permanent
// enters (CR 614).
func EntersWithCountersIfReplacement(text string, condition *Condition, placements ...CounterPlacement) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersWithCounters = append([]CounterPlacement(nil), placements...)
	replacement.Condition = opt.Val(*condition)
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// BloodthirstReplacement creates the conditional ETB counter-placement
// replacement for the Bloodthirst N keyword (CR 702.54): "If an opponent was
// dealt damage this turn, this creature enters with N +1/+1 counters on it."
// The intervening-if is an event-history condition matching any damage dealt to
// an opponent during the current turn.
func BloodthirstReplacement(text string, n int) ReplacementAbility {
	condition := Condition{
		EventHistory: opt.Val(EventHistoryCondition{
			Pattern: TriggerPattern{
				Event:           EventDamageDealt,
				DamageRecipient: DamageRecipientPlayer,
				Player:          TriggerPlayerOpponent,
			},
			Window: EventHistoryCurrentTurn,
		}),
	}
	return EntersWithCountersIfReplacement(text, &condition, CounterPlacement{
		Kind:   counter.PlusOnePlusOne,
		Amount: n,
	})
}

// BloodthirstXReplacement creates the Bloodthirst X enters-with-counters
// replacement (CR 702.54b). X is the damage dealt to the entering permanent's
// controller's opponents this turn, not a value announced when casting.
func BloodthirstXReplacement(text string) ReplacementAbility {
	return EntersWithCountersReplacement(text, CounterPlacement{
		Kind:    counter.PlusOnePlusOne,
		Dynamic: opt.Val(&DynamicAmount{Kind: DynamicAmountOpponentsDamageTakenThisTurn}),
	})
}

// MaxSpeedActivationCondition creates the activation condition for the "Max
// speed" ability word (CR 702.179, the Start your engines! speed subsystem): the
// ability can be activated only while its controller has maximum speed (a speed
// of 4). The runtime evaluates ControllerHasMaxSpeed against the controller's
// current speed.
func MaxSpeedActivationCondition() Condition {
	return Condition{ControllerHasMaxSpeed: true}
}

// BoastActivationCondition creates the activation condition for the Boast keyword
// (CR 702.116): a Boast ability can be activated only if its source attacked this
// turn (and only once each turn, which is modeled separately as a OncePerTurn
// timing restriction). The condition matches the source permanent's own
// attacker-declaration event in the current turn's event history.
func BoastActivationCondition() Condition {
	return Condition{
		EventHistory: opt.Val(EventHistoryCondition{
			Pattern: TriggerPattern{
				Event:  EventAttackerDeclared,
				Source: TriggerSourceSelf,
			},
			Window: EventHistoryCurrentTurn,
		}),
	}
}

// EntersTappedWithCountersReplacement creates a combined ETB replacement for
// "This permanent enters tapped with N <kind> counters on it." (the Vivid land
// cycle). The permanent enters tapped and with the listed counters.
func EntersTappedWithCountersReplacement(text string, placements ...CounterPlacement) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersTapped = true
	replacement.EntersWithCounters = append([]CounterPlacement(nil), placements...)
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntryColorChoiceReplacement creates an entry-time replacement for "As this
// permanent enters, choose a color." The controller chooses a color as the
// permanent enters and the result is stored on the permanent under
// EntryColorChoiceKey for later abilities to read (CR 614.12).
func EntryColorChoiceReplacement(text string) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntryColorChoice = true
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersTappedColorChoiceReplacement creates an entry-time replacement for the
// combined "This permanent enters tapped. As it enters, choose a color." The
// permanent enters tapped and the controller chooses a color as it enters; the
// result is stored on the permanent under EntryColorChoiceKey (CR 614.12).
func EntersTappedColorChoiceReplacement(text string) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersTapped = true
	replacement.EntryColorChoice = true
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntryColorChoiceExcludingReplacement creates an entry-time replacement for "As
// this permanent enters, choose a color other than <color>." The controller
// chooses a color other than the excluded one as the permanent enters; the
// result is stored on the permanent under EntryColorChoiceKey (CR 614.12).
func EntryColorChoiceExcludingReplacement(text string, exclude mana.Color) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntryColorChoice = true
	replacement.EntryColorChoiceExclude = exclude
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersTappedColorChoiceExcludingReplacement creates the combined "This land
// enters tapped. As it enters, choose a color other than <color>." entry
// replacement of the Gate/Thriving land cycle. The permanent enters tapped and
// the controller chooses a color other than the excluded one; the result is
// stored on the permanent under EntryColorChoiceKey (CR 614.12).
func EntersTappedColorChoiceExcludingReplacement(text string, exclude mana.Color) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersTapped = true
	replacement.EntryColorChoice = true
	replacement.EntryColorChoiceExclude = exclude
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntryTypeChoiceReplacement creates an entry-time replacement for "As this
// permanent enters, choose a creature type." The controller chooses a creature
// type as the permanent enters and the result is stored on the permanent under
// EntryTypeChoiceKey for later abilities to read (CR 614.12).
func EntryTypeChoiceReplacement(text string) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntryTypeChoice = true
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntryCardTypeChoiceReplacement creates Cloud Key's bounded card-type choice.
func EntryCardTypeChoiceReplacement(text string) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntryCardTypeChoice = true
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// AttachmentChoicesReplacement creates an attachment-time replacement that
// chooses a card name of nameType and a subtype of subtypeType as its source
// becomes attached. The latest choices replace prior choices on the attachment.
func AttachmentChoicesReplacement(text string, nameType, subtypeType types.Card) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:              text,
			AttachCardNameChoiceType: nameType,
			AttachSubtypeChoiceType:  subtypeType,
		},
	}
}

// DevourReplacement creates the as-enters replacement that the Devour keyword
// abbreviates (CR 702.81): as this creature enters, its controller may sacrifice
// any number of other creatures they control, and it enters with multiplier
// +1/+1 counters on it for each creature sacrificed this way. multiplier is the
// N of "Devour N" and must be positive.
func DevourReplacement(text string, multiplier int) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntryDevourMultiplier = multiplier
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// DevourTypeReplacement creates the typed Devour as-enters replacement (CR
// 702.81) whose controller may sacrifice any number of permanents of cardType
// they control (such as "Devour artifact N" or "Devour land N") instead of
// creatures, the permanent entering with multiplier +1/+1 counters on it for
// each one sacrificed. multiplier must be positive and cardType non-empty.
func DevourTypeReplacement(text string, multiplier int, cardType types.Card) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntryDevourMultiplier = multiplier
	replacement.EntryDevourType = cardType
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// DevourSubtypeReplacement creates the typed Devour as-enters replacement (CR
// 702.81) whose controller may sacrifice any number of permanents with subtype
// they control (such as "Devour Food N") instead of creatures, the permanent
// entering with multiplier +1/+1 counters on it for each one sacrificed.
// multiplier must be positive and subtype non-empty.
func DevourSubtypeReplacement(text string, multiplier int, subtype types.Sub) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntryDevourMultiplier = multiplier
	replacement.EntryDevourSubtype = subtype
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// TributeReplacement creates the as-enters replacement that the Tribute keyword
// abbreviates (CR 702.110): as this creature enters, an opponent of its
// controller's choice may put count +1/+1 counters on it. If they do, the
// permanent's TributePaid flag is set so a paired "if tribute wasn't paid"
// intervening-if can react. count is the N of "Tribute N" and must be positive.
func TributeReplacement(text string, count int) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntryTributeCount = count
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersAsCopyReplacement creates a self enters-the-battlefield replacement for
// "You may have this creature enter the battlefield as a copy of <filter>[,
// except <rider>]." (Clone, Clever Impersonator, Phyrexian Metamorph). As the
// permanent enters its controller chooses one permanent matching selection to
// copy; optional marks the "You may ..." form, notLegendary applies the "except
// it isn't legendary" rider, and addTypes applies the "except it's an <type> in
// addition to its other types" rider (CR 706, CR 614). addSubtypes applies the
// matching "except it's a <subtype> in addition to its other types" rider
// (Mockingbird's Bird, Synth Infiltrator's Synth).
func EntersAsCopyReplacement(text string, selection *Selection, optional, notLegendary bool, conditionalCounters []ConditionalCounterPlacement, untilEndOfTurn bool, addKeywords []Keyword, addSubtypes []types.Sub, addTypes ...types.Card) ReplacementAbility {
	replacement := etbReplacement(text)
	replacement.EntersAsCopy = true
	replacement.EntersAsCopyOptional = optional
	replacement.EntersAsCopySelection = selection
	replacement.EntersAsCopyNotLegendary = notLegendary
	replacement.EntersAsCopyAddTypes = append([]types.Card(nil), addTypes...)
	replacement.EntersAsCopyAddSubtypes = append([]types.Sub(nil), addSubtypes...)
	replacement.EntersAsCopyConditionalCounters = append([]ConditionalCounterPlacement(nil), conditionalCounters...)
	replacement.EntersAsCopyUntilEndOfTurn = untilEndOfTurn
	replacement.EntersAsCopyAddKeywords = append([]Keyword(nil), addKeywords...)
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// EntersTappedAsCopy marks an enters-as-copy replacement so the permanent also
// enters the battlefield tapped when it enters as its chosen copy (Vesuva's
// "enter tapped as a copy of any land on the battlefield"). It wraps an
// EntersAsCopyReplacement value rather than extending that constructor, so only
// the tapped form carries the flag.
func EntersTappedAsCopy(ability ReplacementAbility) ReplacementAbility {
	ability.Replacement.EntersAsCopyTapped = true
	return ability
}

// EntersAsCopyWithBasePowerToughness overrides an enters-as-copy replacement's
// copied power and toughness with a fixed N/N, backing the "except it's N/N"
// copiable rider (Quicksilver Gargantuan's "except it's 7/7"; CR 706.2). It
// wraps an EntersAsCopyReplacement value rather than extending that
// constructor, so only the size-override form carries the fixed base power and
// toughness.
func EntersAsCopyWithBasePowerToughness(ability ReplacementAbility, power, toughness int) ReplacementAbility {
	ability.Replacement.EntersAsCopyBasePower = opt.Val(power)
	ability.Replacement.EntersAsCopyBaseToughness = opt.Val(toughness)
	return ability
}

// EntersAsCopyWithManaSpentBound restricts an enters-as-copy replacement's
// copiable permanents to those whose mana value is at most the amount of mana
// spent to cast this permanent, backing Mockingbird's "with mana value less
// than or equal to the amount of mana spent to cast this creature" filter. It
// wraps an EntersAsCopyReplacement value rather than extending that
// constructor, so only the mana-spent form carries the bound.
func EntersAsCopyWithManaSpentBound(ability ReplacementAbility) ReplacementAbility {
	ability.Replacement.EntersAsCopyMaxManaValueFromManaSpent = true
	return ability
}

// EntersAsCopyWithAddedAbilities grants the copy the abilities of an
// enters-as-copy replacement's "except it has \"<quoted ability>\"" copiable
// rider (Estrid's Invocation's printed upkeep self-blink ability). The abilities
// are appended to the copy's copiable characteristics as it enters, so they
// themselves become copiable (CR 706.2). It wraps an EntersAsCopyReplacement
// value rather than extending that constructor, so only the granted-ability form
// carries the added abilities.
func EntersAsCopyWithAddedAbilities(ability ReplacementAbility, added ...Ability) ReplacementAbility {
	ability.Replacement.EntersAsCopyAddAbilities = append([]Ability(nil), added...)
	return ability
}

// EntersAsCopyWithRetainedName keeps the entering permanent's own defined name
// as a copiable exception rather than taking the copied permanent's name.
func EntersAsCopyWithRetainedName(ability ReplacementAbility) ReplacementAbility {
	ability.Replacement.EntersAsCopyRetainName = true
	return ability
}

// EntersAsCopyWithOtherAbilities adds the entering permanent's other defined
// abilities to the copied values, excluding enters-as-copy replacements.
func EntersAsCopyWithOtherAbilities(ability ReplacementAbility) ReplacementAbility {
	ability.Replacement.EntersAsCopyAddOtherAbilities = true
	return ability
}

// AdditionalSpellCopyReplacement creates a persistent replacement that adds
// copies whenever its controller would copy a spell one or more times.
func AdditionalSpellCopyReplacement(text string, addend int, mayChooseNewTargets bool) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:                            text,
			Duration:                               DurationPermanent,
			SpellCopyAddend:                        addend,
			SpellCopyAdditionalMayChooseNewTargets: mayChooseNewTargets,
		},
	}
}

// TokenCreationReplacement creates a persistent replacement that multiplies
// token creation events matching controller.
func TokenCreationReplacement(text string, multiplier int, filter TriggerControllerFilter) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:      text,
			MatchEvent:       EventTokenCreated,
			ControllerFilter: filter,
			TokenMultiplier:  multiplier,
			Duration:         DurationPermanent,
		},
	}
}

// TokenCreationReplacementSpec parameterizes a token-creation value-modifying
// replacement (CR 614). Multiplier multiplies the created token count (1 leaves
// it unchanged) and Addend then adds a fixed number of extra tokens. Subtypes,
// when non-empty, restricts the replacement to tokens carrying all listed
// subtypes; Types, when non-empty, additionally restricts it to tokens carrying
// all listed card types ("one or more artifact tokens", Worldwalker Helm).
// Filter scopes which player's creations are affected. AddendDef, when non-nil,
// makes the Addend create copies of that predefined token rather than of the
// triggering token (Tippy-Toe's additional Food token).
type TokenCreationReplacementSpec struct {
	Multiplier int
	Addend     int
	Subtypes   []types.Sub
	Types      []types.Card
	Filter     TriggerControllerFilter
	AddendDef  *CardDef
	// ReplaceDef, when non-nil, replaces each created token matched by the
	// Types/Subtypes filter with one copy of this definition (Divine Visitation's
	// 4/4 Angel). A spec with ReplaceDef carries Multiplier 1 and no addend; the
	// original would-create count is preserved as the substitute count.
	ReplaceDef *CardDef
}

// TokenCreationReplacementFiltered creates a persistent replacement that
// multiplies and/or augments token creation events, optionally restricted to a
// token subtype and scoped by player. It backs the token-doubling family
// (Doubling Season, Primal Vigor) and the additive variant (Xorn).
func TokenCreationReplacementFiltered(text string, spec *TokenCreationReplacementSpec) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:           text,
			MatchEvent:            EventTokenCreated,
			ControllerFilter:      spec.Filter,
			TokenMultiplier:       spec.Multiplier,
			TokenAddend:           spec.Addend,
			TokenRequiredSubtypes: append([]types.Sub(nil), spec.Subtypes...),
			TokenRequiredTypes:    append([]types.Card(nil), spec.Types...),
			TokenAddendDef:        spec.AddendDef,
			TokenReplaceDef:       spec.ReplaceDef,
			Duration:              DurationPermanent,
		},
	}
}

// NamedTokenSetReplacement creates a persistent replacement that, when the
// controller would create a token whose name matches one of defs, instead
// creates one of each token in defs (Academy Manufactor). The defs double as
// both the trigger set (matched by name) and the tokens created instead.
func NamedTokenSetReplacement(text string, defs []*CardDef, filter TriggerControllerFilter) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:           text,
			MatchEvent:            EventTokenCreated,
			ControllerFilter:      filter,
			CreateOneOfEachTokens: defs,
			Duration:              DurationPermanent,
		},
	}
}

// DrawFromEmptyLibraryWinReplacement creates a persistent replacement that, when
// the controller would draw a card from an empty library, instead causes that
// controller to win the game (Laboratory Maniac, Jace, Wielder of Mysteries). It
// is registered while its source is on the battlefield.
func DrawFromEmptyLibraryWinReplacement(text string) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:              text,
			MatchEvent:               EventCardDrawn,
			ControllerFilter:         TriggerControllerYou,
			DrawFromEmptyLibraryWins: true,
			Duration:                 DurationPermanent,
		},
	}
}

// DrawCardMultiplierReplacement builds the draw-doubling replacement "If you
// would draw a card[ except the first one you draw in each of your draw steps],
// draw <multiplier> cards instead." (Teferi's Ageless Insight, Thought
// Reflection). When exceptFirstInDrawStep is set, the controller's first draw in
// each of their own draw steps is not multiplied.
func DrawCardMultiplierReplacement(text string, multiplier int, exceptFirstInDrawStep bool) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:                   text,
			MatchEvent:                    EventCardDrawn,
			ControllerFilter:              TriggerControllerYou,
			DrawCardMultiplier:            multiplier,
			DrawCardExceptFirstInDrawStep: exceptFirstInDrawStep,
			Duration:                      DurationPermanent,
		},
	}
}

// MaxSpeedDrawCardMultiplierReplacement builds the "Max speed —" gated
// draw-doubling replacement "Max speed — If you would draw a card, draw
// <multiplier> cards instead." (Vnwxt, Verbose Host). It is a
// DrawCardMultiplierReplacement whose effect applies only while the controller
// has maximum speed (CR 702.179); the runtime evaluates ControllerHasMaxSpeed
// against each in-flight draw event.
func MaxSpeedDrawCardMultiplierReplacement(text string, multiplier int, exceptFirstInDrawStep bool) ReplacementAbility {
	ability := DrawCardMultiplierReplacement(text, multiplier, exceptFirstInDrawStep)
	ability.Replacement.Condition = opt.Val(MaxSpeedActivationCondition())
	return ability
}

// DrawCardDigReplacement builds the draw-replacement dig "If you would draw a
// card, instead look at the top <look> cards of your library, then put <take>
// into your hand and the rest into your <remainder>." (Underrealm Lich). Each
// time the controller would draw a card, they instead look at the top look cards
// of their library, put take of them into their hand, and route the rest to
// remainder. It is registered while its source is on the battlefield.
func DrawCardDigReplacement(text string, look, take int, remainder DigRemainder) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:          text,
			MatchEvent:           EventCardDrawn,
			ControllerFilter:     TriggerControllerYou,
			DrawCardDigLook:      look,
			DrawCardDigTake:      take,
			DrawCardDigRemainder: remainder,
			Duration:             DurationPermanent,
		},
	}
}

// SelfCounterPlacementReplacement creates a persistent replacement that modifies
// placement of one specific counter kind on the source permanent itself by
// multiplying the count and then adding a fixed amount, as in Mowu, Loyal
// Companion ("If one or more +1/+1 counters would be put on Mowu, that many plus
// one +1/+1 counters are put on it instead.", CR 614). Registration binds the
// replacement to the source's object ID so it matches only that one permanent.
func SelfCounterPlacementReplacement(text string, multiplier, addend int, kindFilter counter.Kind) ReplacementAbility {
	replacement := AnyCounterPlacementReplacement(text, multiplier, addend, TriggerControllerAny)
	replacement.Replacement.MatchCounterKind = true
	replacement.Replacement.CounterKindFilter = kindFilter
	replacement.Replacement.CounterRecipientSelf = true
	return replacement
}

// CounterPlacementReplacement creates a persistent replacement that modifies
// placement of one specific counter kind by multiplying the count and then
// adding a fixed amount (CR 614).
func CounterPlacementReplacement(text string, multiplier, addend int, kindFilter counter.Kind, filter TriggerControllerFilter) ReplacementAbility {
	replacement := AnyCounterPlacementReplacement(text, multiplier, addend, filter)
	replacement.Replacement.MatchCounterKind = true
	replacement.Replacement.CounterKindFilter = kindFilter
	replacement.Replacement.CounterRecipientSelection = &Selection{RequiredTypes: []types.Card{types.Creature}}
	replacement.Replacement.CounterUseRecipientController = true
	return replacement
}

// AnyCounterPlacementReplacement creates a persistent replacement that modifies
// placement of any counter kind by multiplying the count and then adding a
// fixed amount (CR 614).
func AnyCounterPlacementReplacement(text string, multiplier, addend int, filter TriggerControllerFilter) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:       text,
			MatchEvent:        EventCountersAdded,
			ControllerFilter:  filter,
			CounterMultiplier: multiplier,
			CounterAddend:     addend,
			Duration:          DurationPermanent,
		},
	}
}

// ControlledPermanentCounterPlacementReplacement creates a persistent
// replacement that modifies placement of any counter kind on a permanent the
// controller controls, as in Doubling Season (CR 614).
func ControlledPermanentCounterPlacementReplacement(text string, multiplier, addend int, filter TriggerControllerFilter) ReplacementAbility {
	replacement := AnyCounterPlacementReplacement(text, multiplier, addend, filter)
	replacement.Replacement.CounterUseRecipientController = true
	replacement.Replacement.CounterRecipientAnyPermanent = true
	return replacement
}

// ControlledPermanentCounterKindPlacementReplacement creates a persistent
// replacement that modifies placement of one specific counter kind on a
// permanent the controller controls, as in Kami of Whispered Hopes (CR 614).
func ControlledPermanentCounterKindPlacementReplacement(text string, multiplier, addend int, kindFilter counter.Kind, filter TriggerControllerFilter) ReplacementAbility {
	replacement := ControlledPermanentCounterPlacementReplacement(text, multiplier, addend, filter)
	replacement.Replacement.MatchCounterKind = true
	replacement.Replacement.CounterKindFilter = kindFilter
	return replacement
}

// ControlledPermanentTypesCounterPlacementReplacement creates a persistent
// replacement that modifies placement of any counter kind on a permanent the
// controller controls whose card types include at least one of recipientTypesAny
// (a type-union filter, CR 614).
func ControlledPermanentTypesCounterPlacementReplacement(text string, multiplier, addend int, recipientTypesAny []types.Card, filter TriggerControllerFilter) ReplacementAbility {
	replacement := AnyCounterPlacementReplacement(text, multiplier, addend, filter)
	replacement.Replacement.CounterUseRecipientController = true
	replacement.Replacement.CounterRecipientSelection = &Selection{
		RequiredTypesAny: append([]types.Card(nil), recipientTypesAny...),
	}
	return replacement
}

// ControlledPermanentTypesCounterKindPlacementReplacement creates a persistent
// replacement that modifies placement of one specific counter kind on a
// permanent the controller controls whose card types include at least one of
// recipientTypesAny ("If one or more +1/+1 counters would be put on an artifact
// or creature you control, ...", Ozolith, the Shattered Spire, CR 614).
func ControlledPermanentTypesCounterKindPlacementReplacement(text string, multiplier, addend int, kindFilter counter.Kind, recipientTypesAny []types.Card, filter TriggerControllerFilter) ReplacementAbility {
	replacement := ControlledPermanentTypesCounterPlacementReplacement(text, multiplier, addend, recipientTypesAny, filter)
	replacement.Replacement.MatchCounterKind = true
	replacement.Replacement.CounterKindFilter = kindFilter
	return replacement
}

// ControlledPermanentSelectionCounterPlacementReplacement creates a persistent
// replacement that modifies placement of any counter kind on a permanent the
// controller controls that matches recipient, a characteristic filter carrying
// the recipient's subtype-union ("an Army, Goblin, or Orc you control", Mauhúr,
// Uruk-hai Captain) or source-exclusion ("another creature you control",
// Benevolent Hydra) qualifiers (CR 614).
func ControlledPermanentSelectionCounterPlacementReplacement(text string, multiplier, addend int, recipient Selection, filter TriggerControllerFilter) ReplacementAbility {
	replacement := AnyCounterPlacementReplacement(text, multiplier, addend, filter)
	replacement.Replacement.CounterUseRecipientController = true
	replacement.Replacement.CounterRecipientSelection = &recipient
	return replacement
}

// ControlledPermanentSelectionCounterKindPlacementReplacement creates a
// persistent replacement that modifies placement of one specific counter kind on
// a permanent the controller controls that matches recipient ("another creature
// you control", Benevolent Hydra, CR 614).
func ControlledPermanentSelectionCounterKindPlacementReplacement(text string, multiplier, addend int, kindFilter counter.Kind, recipient Selection, filter TriggerControllerFilter) ReplacementAbility {
	replacement := ControlledPermanentSelectionCounterPlacementReplacement(text, multiplier, addend, recipient, filter)
	replacement.Replacement.MatchCounterKind = true
	replacement.Replacement.CounterKindFilter = kindFilter
	return replacement
}

// ControlledPermanentTypesOrControllerCounterPlacementReplacement creates a
// persistent replacement that modifies placement of any counter kind on a
// permanent the controller controls whose card types include at least one of
// recipientTypesAny, or on the controller as a player ("If you would put one or
// more counters on a creature or planeswalker you control or on yourself, put
// that many plus one of each of those kinds of counters on that permanent or
// player instead.", Lae'zel, Vlaakith's Champion, CR 614). The recipient's
// "you control"/"yourself" scope is enforced by the shared
// CounterUseRecipientController and ControllerFilter "you" gate.
func ControlledPermanentTypesOrControllerCounterPlacementReplacement(text string, multiplier, addend int, recipientTypesAny []types.Card, filter TriggerControllerFilter) ReplacementAbility {
	replacement := ControlledPermanentTypesCounterPlacementReplacement(text, multiplier, addend, recipientTypesAny, filter)
	replacement.Replacement.CounterRecipientControllerPlayer = true
	return replacement
}

// DamageReplacement creates a persistent replacement that modifies damage from
// matching sources before it is dealt.
func DamageReplacement(text string, multiplier, addend int, sourceColors []color.Color, filter TriggerControllerFilter) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:        text,
			MatchEvent:         EventDamageDealt,
			ControllerFilter:   filter,
			DamageMultiplier:   multiplier,
			DamageAddend:       addend,
			DamageSourceColors: append([]color.Color(nil), sourceColors...),
			Duration:           DurationPermanent,
		},
	}
}

// DamageReplacementExcludingSource creates a damage replacement that does not
// apply to damage from the permanent carrying the replacement ability.
func DamageReplacementExcludingSource(text string, multiplier, addend int, sourceColors []color.Color, filter TriggerControllerFilter) ReplacementAbility {
	replacement := DamageReplacement(text, multiplier, addend, sourceColors, filter)
	replacement.Replacement.DamageExcludeSource = true
	return replacement
}

// DamageReplacementSpec parameterizes a filtered damage replacement: the
// multiplier and additive bonus applied to the damage, the source's color and
// card-type filters, whether the source belongs to the replacement's controller
// (Controller) or any player, whether the replacement excludes its own source,
// whether it applies only to opponent recipients, and whether it applies only
// to noncombat damage.
type DamageReplacementSpec struct {
	Multiplier                  int
	Addend                      int
	SourceColors                []color.Color
	SourceTypes                 []types.Card
	ExcludeSource               bool
	RecipientOpponent           bool
	RecipientOpponentPlayerOnly bool
	NoncombatOnly               bool
	Controller                  TriggerControllerFilter
}

// DamageReplacementFiltered creates a persistent damage replacement (CR 614)
// from a spec, supporting opponent-only recipients, noncombat-only damage, and
// card-type source filters in addition to the color and source-exclusion
// filters of DamageReplacement.
func DamageReplacementFiltered(text string, spec *DamageReplacementSpec) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:                       text,
			MatchEvent:                        EventDamageDealt,
			ControllerFilter:                  spec.Controller,
			DamageMultiplier:                  spec.Multiplier,
			DamageAddend:                      spec.Addend,
			DamageSourceColors:                append([]color.Color(nil), spec.SourceColors...),
			DamageSourceTypes:                 append([]types.Card(nil), spec.SourceTypes...),
			DamageExcludeSource:               spec.ExcludeSource,
			DamageRecipientOpponent:           spec.RecipientOpponent,
			DamageRecipientOpponentPlayerOnly: spec.RecipientOpponentPlayerOnly,
			DamageNoncombatOnly:               spec.NoncombatOnly,
			Duration:                          DurationPermanent,
		},
	}
}

// DamagePreventionSpec parameterizes a continuous static damage prevention: the
// fixed amount capped from each matching event, the source's color and card-type
// filters, and whether the source must be controlled by an opponent. The
// prevented damage is always dealt to the replacement's controller ("you").
type DamagePreventionSpec struct {
	Amount                   int
	SourceColors             []color.Color
	SourceTypes              []types.Card
	SourceControllerOpponent bool
}

// DamagePreventionReplacement creates a persistent prevention replacement
// (CR 615) that caps each qualifying damage event dealt to the controller by up
// to Amount, backing the continuous static "If a <source> would deal damage to
// you, prevent N of that damage." statics (Sphere of Law, Urza's Armor,
// Protection of the Hekma).
func DamagePreventionReplacement(text string, spec *DamagePreventionSpec) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:                    text,
			MatchEvent:                     EventDamageDealt,
			ControllerFilter:               TriggerControllerAny,
			DamagePreventAmount:            spec.Amount,
			DamageRecipientController:      true,
			DamageSourceColors:             append([]color.Color(nil), spec.SourceColors...),
			DamageSourceTypes:              append([]types.Card(nil), spec.SourceTypes...),
			DamageSourceControllerOpponent: spec.SourceControllerOpponent,
			Duration:                       DurationPermanent,
		},
	}
}

// CombatDamagePreventionToGroupReplacement builds the continuous static
// prevention "Prevent all combat damage that would be dealt to <group>."
// (Goldbug, Humanity's Ally). The recipient group is described by a canonical
// Selection matched relative to the replacement's controller, so a "you control"
// filter resolves against the controller. It prevents the whole matching combat
// damage event rather than a fixed amount.
func CombatDamagePreventionToGroupReplacement(text string, recipient Selection) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:              text,
			MatchEvent:               EventDamageDealt,
			ControllerFilter:         TriggerControllerAny,
			DamagePreventAll:         true,
			DamageCombatOnly:         true,
			DamageRecipientSelection: &recipient,
			Duration:                 DurationPermanent,
		},
	}
}

// CombatDamagePreventionToOrByAttachedReplacement builds the continuous static
// prevention "Prevent all combat damage that would be dealt to and dealt by
// enchanted creature." It follows the replacement source's current attachment.
func CombatDamagePreventionToOrByAttachedReplacement(text string) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:                     text,
			MatchEvent:                      EventDamageDealt,
			ControllerFilter:                TriggerControllerAny,
			DamagePreventAll:                true,
			DamageCombatOnly:                true,
			DamageSourceOrRecipientAttached: true,
			Duration:                        DurationPermanent,
		},
	}
}

// DamagePreventionToPlusOneCountersReplacement builds the continuous static
// replacement "If damage would be dealt to <recipient>, prevent that damage and
// put that many +1/+1 counters on it." (Jared Carthalion, Panther Habit,
// Anti-Venom). The recipient is the replacement's own source permanent when
// recipientAttached is false, or the permanent it is attached to (equipped or
// enchanted creature) when true. condition gates the prevention (e.g.
// "while you're the monarch"); pass an empty opt.V for an ungated prevention.
func DamagePreventionToPlusOneCountersReplacement(text string, recipientAttached bool, condition opt.V[Condition]) ReplacementAbility {
	replacement := ReplacementEffect{
		Description:                           text,
		MatchEvent:                            EventDamageDealt,
		ControllerFilter:                      TriggerControllerAny,
		DamagePreventAll:                      true,
		DamagePreventedBecomesPlusOneCounters: true,
		Duration:                              DurationPermanent,
		Condition:                             condition,
	}
	if recipientAttached {
		replacement.DamageRecipientAttached = true
	} else {
		replacement.DamageRecipientSelf = true
	}
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// DamagePreventionRemovesCounterReplacement builds the continuous static
// replacement "If damage would be dealt to <recipient>, prevent that damage.
// Remove a +1/+1 counter from this creature." (the Phantom mechanic: Phantom
// Nantuko, Phantom Tiger, Phantom Centaur). A single +1/+1 counter is removed
// per prevented damage event, independent of the damage amount. The recipient is
// the replacement's own source permanent when recipientAttached is false, or the
// permanent it is attached to when true. condition gates the prevention; pass an
// empty opt.V for an ungated prevention.
func DamagePreventionRemovesCounterReplacement(text string, recipientAttached bool, condition opt.V[Condition]) ReplacementAbility {
	replacement := ReplacementEffect{
		Description:                          text,
		MatchEvent:                           EventDamageDealt,
		ControllerFilter:                     TriggerControllerAny,
		DamagePreventAll:                     true,
		DamagePreventedRemovesPlusOneCounter: true,
		Duration:                             DurationPermanent,
		Condition:                            condition,
	}
	if recipientAttached {
		replacement.DamageRecipientAttached = true
	} else {
		replacement.DamageRecipientSelf = true
	}
	return ReplacementAbility{Text: text, Replacement: replacement}
}

// LifeGainReplacement creates a persistent replacement that modifies life the
// controller would gain by multiplying it and then adding a fixed amount (CR
// 614), backing wordings such as "you gain twice that much life instead" and
// "you gain that much life plus N instead".
func LifeGainReplacement(text string, multiplier, addend int) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:        text,
			MatchEvent:         EventLifeGained,
			ControllerFilter:   TriggerControllerYou,
			LifeGainMultiplier: multiplier,
			LifeGainAddend:     addend,
			Duration:           DurationPermanent,
		},
	}
}

// LifeLossReplacement creates a persistent replacement that modifies life a
// player would lose by multiplying it and then adding a fixed amount (CR 614),
// backing "they lose twice that much life instead." (Bloodletter of Aclazotz).
// recipientOpponent restricts it to opponents of the controller (false matches
// any player); duringControllerTurn restricts it to the controller's own turn.
func LifeLossReplacement(text string, multiplier, addend int, recipientOpponent, duringControllerTurn bool) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:                  text,
			MatchEvent:                   EventLifeLost,
			ControllerFilter:             TriggerControllerYou,
			LifeLossMultiplier:           multiplier,
			LifeLossAddend:               addend,
			LifeLossRecipientOpponent:    recipientOpponent,
			LifeLossDuringControllerTurn: duringControllerTurn,
			Duration:                     DurationPermanent,
		},
	}
}

// DamageLifeFloorReplacement builds "Damage that would reduce your life total
// to less than 1 reduces it to 1 instead." It replaces the life-total result
// of damage to the source's controller, not the damage dealt (CR 120.4c).
func DamageLifeFloorReplacement(text string) ReplacementAbility {
	return ReplacementAbility{
		Text: text,
		Replacement: ReplacementEffect{
			Description:      text,
			MatchEvent:       EventLifeLost,
			ControllerFilter: TriggerControllerYou,
			DamageLifeFloor:  true,
			Duration:         DurationPermanent,
		},
	}
}

func etbReplacement(text string) ReplacementEffect {
	return ReplacementEffect{
		Description: text,
		MatchEvent:  EventPermanentEnteredBattlefield,
		MatchToZone: true,
		ToZone:      zone.Battlefield,
		Duration:    DurationPermanent,
	}
}

// The Ability marker is implemented on POINTER receivers, and the ability
// accessors (CardFace.BodyAt and friends) hand back the address of the slice
// element rather than the element itself.
//
// Why pointers: an Ability is an interface, so returning a concrete ability
// VALUE as an Ability boxes a heap copy of the (large) ability struct on every
// call. CardFace.BodyAt is called for every ability of every permanent on every
// effective-value computation, so in long games that boxing dominated
// allocation (billions of allocations / hundreds of GB in a profiled game).
// With pointer receivers, BodyAt returns &face.Slice[i]: the interface wraps the
// existing, addressable element and allocates nothing.
//
// This is safe only because a *CardDef is treated as immutable once a card
// instance references it (all modifications go through copyCardDef on a fresh
// copy; Game.Clone deliberately shares *CardDef). The returned pointer aliases
// into the def's ability slice, so callers must treat it as read-only and must
// not retain it across a mutation of that def. See docs/adr/0010 (abilities
// addressed, not copied).
func (*AbilityContent) isAbility()     {}
func (*ActivatedAbility) isAbility()   {}
func (*ManaAbility) isAbility()        {}
func (*LoyaltyAbility) isAbility()     {}
func (*TriggeredAbility) isAbility()   {}
func (*ChapterAbility) isAbility()     {}
func (*ReplacementAbility) isAbility() {}
func (*StaticAbility) isAbility()      {}

// BodyContent returns the content of a sealed ability body.
func BodyContent(body Ability) AbilityContent {
	switch b := body.(type) {
	case *AbilityContent:
		if b == nil {
			return AbilityContent{}
		}
		return *b
	case *ActivatedAbility:
		if b == nil {
			return AbilityContent{}
		}
		return b.Content
	case *ManaAbility:
		if b == nil {
			return AbilityContent{}
		}
		return b.Content
	case *LoyaltyAbility:
		if b == nil {
			return AbilityContent{}
		}
		return b.Content
	case *TriggeredAbility:
		if b == nil {
			return AbilityContent{}
		}
		return b.Content
	case *ChapterAbility:
		if b == nil {
			return AbilityContent{}
		}
		return b.Content
	default:
		return AbilityContent{}
	}
}

// BodyText returns the printed rules text of a sealed ability body, or "" for
// variants that carry none (AbilityContent).
func BodyText(body Ability) string {
	switch b := body.(type) {
	case *ActivatedAbility:
		if b == nil {
			return ""
		}
		return b.Text
	case *ManaAbility:
		if b == nil {
			return ""
		}
		return b.Text
	case *LoyaltyAbility:
		if b == nil {
			return ""
		}
		return b.Text
	case *TriggeredAbility:
		if b == nil {
			return ""
		}
		return b.Text
	case *ChapterAbility:
		if b == nil {
			return ""
		}
		return b.Text
	case *ReplacementAbility:
		if b == nil {
			return ""
		}
		return b.Text
	case *StaticAbility:
		if b == nil {
			return ""
		}
		return b.Text
	default:
		return ""
	}
}

// BodyTargets returns the target specs for a sealed ability body's content.
// Non-modal content uses its sole mode's targets; modal content uses shared targets.
func BodyTargets(body Ability) []TargetSpec {
	content := BodyContent(body)
	if len(content.Modes) == 1 && !content.IsModal() {
		targets := append([]TargetSpec(nil), content.SharedTargets...)
		return append(targets, content.Modes[0].Targets...)
	}
	return content.SharedTargets
}

// BodyFunctionZone returns the zone where the body functions, if it has one.
func BodyFunctionZone(body Ability) zone.Type {
	switch b := body.(type) {
	case *StaticAbility:
		if b == nil {
			return zone.None
		}
		return b.ZoneOfFunction
	case *ActivatedAbility:
		if b == nil {
			return zone.None
		}
		return b.ZoneOfFunction
	case *ManaAbility:
		if b == nil {
			return zone.None
		}
		return b.ZoneOfFunction
	default:
		return zone.None
	}
}

// BodyAdditionalCosts returns the non-mana additional costs paid to use the
// body (sacrifice, pay life, discard, exile, tap), or nil for bodies that have
// none.
func BodyAdditionalCosts(body Ability) []cost.Additional {
	switch b := body.(type) {
	case *ActivatedAbility:
		if b == nil {
			return nil
		}
		return b.AdditionalCosts
	case *ManaAbility:
		if b == nil {
			return nil
		}
		return b.AdditionalCosts
	default:
		return nil
	}
}

// BodyTimingRestriction returns the timing restriction for the body, if any.
func BodyTimingRestriction(body Ability) TimingRestriction {
	switch b := body.(type) {
	case *ActivatedAbility:
		if b == nil {
			return NoTimingRestriction
		}
		return b.Timing
	case *ManaAbility:
		if b == nil {
			return NoTimingRestriction
		}
		return b.Timing
	default:
		return NoTimingRestriction
	}
}

// BodyActivationCondition returns the activation condition for the body, if any.
func BodyActivationCondition(body Ability) opt.V[Condition] {
	switch b := body.(type) {
	case *ActivatedAbility:
		if b == nil {
			return opt.V[Condition]{}
		}
		return b.ActivationCondition
	case *ManaAbility:
		if b == nil {
			return opt.V[Condition]{}
		}
		return b.ActivationCondition
	case *LoyaltyAbility:
		if b == nil {
			return opt.V[Condition]{}
		}
		return b.ActivationCondition
	default:
		return opt.V[Condition]{}
	}
}

// BodyLoyaltyCost returns the loyalty cost for the body, if any.
func BodyLoyaltyCost(body Ability) int {
	if loyalty, ok := body.(*LoyaltyAbility); ok && loyalty != nil {
		return loyalty.LoyaltyCost
	}
	return 0
}
