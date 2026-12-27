package game

import (
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/opt"
)

// EffectDuration describes when a runtime continuous effect expires.
type EffectDuration int

// Effect duration values identify when runtime effects expire.
const (
	DurationPermanent EffectDuration = iota
	DurationUntilEndOfTurn
	DurationThisTurn
	DurationUntilYourNextTurn
	DurationNextTime
	DurationUntilEndOfYourNextTurn
	// DurationForAsLongAsSourceOnBattlefield expires when the source permanent
	// is no longer on the battlefield. Use object identity (SourceObjectID),
	// never card name, to identify the source.
	DurationForAsLongAsSourceOnBattlefield
	// DurationForAsLongAsYouControlSource expires when the effect controller no
	// longer controls the source permanent, or when the source permanent leaves
	// the battlefield. Use object identity (SourceObjectID), never card name.
	DurationForAsLongAsYouControlSource
	// DurationForAsLongAsControlledCreatureEnchanted expires when the affected
	// permanent is no longer enchanted (no Aura attached) or has left the
	// battlefield. It models attachment-dependent control durations such as
	// "for as long as that creature is enchanted". Use object identity
	// (AffectedObjectID), never card name.
	DurationForAsLongAsControlledCreatureEnchanted
	// DurationUntilYourNextEndStep expires at the controller's next end step
	// ("until your next end step", Inti, Seneschal of the Sun). It is removed at
	// the cleanup following that end step.
	DurationUntilYourNextEndStep
	// DurationUntilEndOfCombat expires when the combat phase ends ("this combat",
	// Canal Courier's "this creature can't be blocked this combat"). It is removed
	// as the combat phase is torn down, before the following phases. Added last so
	// existing durations keep their wire values.
	DurationUntilEndOfCombat
	// DurationForAsLongAsPlayerIsMonarch expires when the player bound in
	// ExpiresFor is no longer the monarch ("gain control of target creature that
	// player controls for as long as they're the monarch.", Garland, Royal
	// Kidnapper). The bound player is the one whose becoming the monarch created
	// the effect; when a different player takes the crown, or no player is the
	// monarch, the effect ends. Added last so existing durations keep their wire
	// values.
	DurationForAsLongAsPlayerIsMonarch
	// DurationUntilEndOfYourNextUpkeep expires as the next upkeep step of the
	// player bound in ExpiresFor ends ("until the end of your next upkeep",
	// Halfdane; CR 500.5, 503). An effect created during that player's upkeep
	// step survives that step and ends with their following one, so the
	// effect records the creating turn and upkeep-step ordinal (CreatedTurn,
	// CreatedUpkeepStep). Only continuous effects support it. Added last so
	// existing durations keep their wire values.
	DurationUntilEndOfYourNextUpkeep
	// DurationDuringExtraTurn applies only during the specific extra turn bound
	// in the effect's ExtraTurnID and ends when that turn ends or is never taken
	// ("Take an extra turn after this one. During that turn, damage can't be
	// prevented.", Alchemist's Gambit; CR 500.7). Only game.TakeExtraTurn
	// creates such effects. Added last so existing durations keep their wire
	// values.
	DurationDuringExtraTurn
	// DurationUntilSourceCastFromExile binds an ApplyContinuous effect to the
	// source card incarnation exiled to pay for its hand ability (CR 400.7j).
	// The effect ends on the completed cast of that incarnation from exile,
	// not on an ordinary departure from exile or on cast announcement.
	DurationUntilSourceCastFromExile
)

// DelayedTriggerTiming describes when a delayed triggered ability should fire.
type DelayedTriggerTiming int

// Delayed trigger timing values identify supported delayed trigger windows.
const (
	DelayedAtBeginningOfNextEndStep DelayedTriggerTiming = iota + 1
	DelayedAtBeginningOfNextUpkeep
	DelayedAtBeginningOfNextMainPhase
	DelayedAtEndOfCombat
	// DelayedAtBeginningOfYourNextEndStep fires at the beginning of the delayed
	// trigger's controller's next end step ("at the beginning of your next end
	// step", Necropotence). Unlike DelayedAtBeginningOfNextEndStep, which fires
	// at the very next end step regardless of whose turn it is (Unearth, Dash),
	// it is keyed to the controller: it is skipped at other players' end steps
	// and fires only when the controller is the active player. Because a delayed
	// trigger is always created after the current step's beginning event has
	// passed, activating during the controller's own end step schedules the
	// return for their following end step (CR 603.7c). Added last so existing
	// timings keep their wire values.
	DelayedAtBeginningOfYourNextEndStep
	// DelayedAtBeginningOfYourNextUpkeep fires at the beginning of the delayed
	// trigger's controller's next upkeep ("at the beginning of your next
	// upkeep", rebound CR 702.88a). Like DelayedAtBeginningOfYourNextEndStep it
	// is skipped at other players' upkeeps and fires only when the controller is
	// the active player; because it is always created after the current step's
	// beginning event has passed, one created during the controller's own upkeep
	// waits for their next upkeep step.
	DelayedAtBeginningOfYourNextUpkeep
)

// DelayedTriggerWindow bounds the lifetime of an event-based delayed trigger.
type DelayedTriggerWindow int

// Delayed trigger window values identify supported event-trigger windows.
const (
	// DelayedWindowNone is the zero value for fixed-phase delayed triggers.
	DelayedWindowNone DelayedTriggerWindow = iota
	// DelayedWindowThisTurn bounds an event-based delayed trigger to the turn it
	// was created on ("... this turn"). It still sees events during that turn's
	// cleanup steps, including cleanup state-based actions and spells cast in
	// cleanup priority (CR 514.3a), and is removed when the turn ends.
	DelayedWindowThisTurn
	// DelayedWindowUntilFires bounds an event-based delayed trigger to its own
	// firing: it persists across turns until a matching event occurs, then a
	// OneShot trigger removes itself. It is never removed at turn cleanup, backing
	// return conditions with no turn bound ("until an opponent becomes the
	// monarch", Palace Jailer). It is only valid with OneShot set.
	DelayedWindowUntilFires
)

// DelayedTriggerDef is the card-definition-side data for creating a delayed
// triggered ability.
type DelayedTriggerDef struct {
	Timing   DelayedTriggerTiming
	Optional bool
	// Text is the public rules text of the delayed triggered ability ("Sacrifice
	// it at the beginning of the next end step."). The scheduled ability and the
	// stack object it later becomes carry it (CR 603.3, 603.7), so observers can
	// tell pending delayed triggers apart. When empty, the scheduled ability
	// carries its own wording singled out of the creating spell's or ability's
	// public text (the sentence stating its timing or event, without the
	// creator's cost, trigger condition or conditions, through the later
	// sentences that depend on it), or that whole text when the wording cannot
	// be singled out. Set Text when the wording cannot be singled out: a later
	// sentence that may be either ability's ("If it would leave the
	// battlefield, exile it instead ..."), two delayed triggers stating the
	// same timing, a timing that ends an instruction coordinated with the
	// creator's ("you gain 2 life, and you return this card ... at the
	// beginning of the next end step"), or a granted ability without its own
	// text. Recorded Text is hidden with the creating text when that is hidden,
	// a face-down spell's (CR 708.4, 708.5); an ability's text stays public
	// even if its source is turned face down after the ability was put on the
	// stack (CR 113.7a, 405.4).
	Text    string
	Content AbilityContent
	// EventPattern, when present, makes this an event-based delayed trigger that
	// fires when a matching game event occurs within its window, reusing the
	// ordinary triggered-ability event matcher. Timing must be zero when
	// EventPattern is present, and Window must be non-zero.
	EventPattern opt.V[TriggerPattern]
	// OneShot, valid only with EventPattern, removes the delayed trigger after it
	// fires once ("the next time you cast ..."). When false the trigger fires on
	// every matching event until its window ends ("whenever you cast ... this
	// turn").
	OneShot bool
	// Window bounds an EventPattern delayed trigger's lifetime. It must be
	// non-zero when EventPattern is present and zero otherwise.
	Window DelayedTriggerWindow
	// DamageSourceObject, when present, binds an EventPattern combat-damage
	// delayed trigger to the specific permanent this object reference resolves
	// to at schedule time (the creature an earlier clause in the same resolution
	// targeted and published as a linked object). The scheduled trigger fires
	// only on combat damage dealt by that captured permanent ("... target
	// creature ... Whenever that creature deals combat damage to a player this
	// turn, ..."). It is only valid with EventPattern whose DamageSourceCaptured
	// flag is set.
	DamageSourceObject opt.V[ObjectReference]
	// EventPlayer, when present, binds an EventPattern delayed trigger to the
	// specific player this reference resolves to when the trigger is created. The
	// delayed trigger then matches only events whose affected player is that
	// captured player ("Choose target opponent. Whenever ... deals combat damage
	// to that player this turn, ..."). It is valid only with EventPattern.
	EventPlayer opt.V[PlayerReference]
	// CapturedAttackerObject, when present, binds an EventPattern
	// attacker-declared delayed trigger to the specific permanent this object
	// reference resolves to at schedule time (the creature an earlier clause in
	// the same resolution targeted and published as a linked object). The
	// scheduled trigger fires only when that captured permanent is declared as an
	// attacker ("... target creature ... Whenever that creature attacks the
	// monarch this turn, ..."). It is the attack analog of DamageSourceObject and
	// is only valid with an EventPattern whose AttackerCaptured flag is set.
	CapturedAttackerObject opt.V[ObjectReference]
	// CapturedDyingObject, when present, binds an EventPattern permanent-died
	// delayed trigger to the specific permanent this object reference resolves to
	// at schedule time (the creature an earlier clause in the same resolution
	// targeted). The scheduled trigger fires only when that captured permanent
	// dies ("... target creature an opponent controls ... When the creature an
	// opponent controls dies this turn, ..."). It is the death analog of
	// DamageSourceObject and CapturedAttackerObject and is only valid with an
	// EventPattern whose DyingObjectCaptured flag is set.
	CapturedDyingObject opt.V[ObjectReference]
	// InterveningCondition, when present, gates an EventPattern delayed trigger on
	// an intervening-if condition re-checked both when the captured event fires
	// and when the scheduled ability resolves ("... When the creature an opponent
	// controls dies this turn, if you control your commander, you become the
	// monarch."). The condition is carried onto the scheduled ability's trigger so
	// the ordinary intervening-if machinery evaluates it against the delayed
	// trigger's controller. It is only valid with an EventPattern.
	InterveningCondition opt.V[Condition]
	// CapturedObject, when present, freezes the permanent this object reference
	// resolves to at schedule time, storing its object ID on the scheduled
	// trigger so the trigger's content can act on it once the reference's basis
	// is gone. In delayed "at end of combat" disposal of the creature involved
	// in combat ("destroy that creature at end of combat"), CapturedObject is
	// the event or event-related permanent, resolved against the creating
	// ability's triggering event. In delayed disposal of a single permanent an
	// earlier clause in the same resolution acted on and published under a
	// linked key, CapturedObject is a linked-object reference, so each
	// activation captures the object it published rather than re-resolving one
	// shared, source-scoped link key when the trigger fires. Delayed disposal of
	// created tokens uses CapturedObjectGroup instead (see below). A delayed
	// trigger that acts on its own source ("sacrifice this creature at end of
	// combat", "transform Optimus Prime" after a captured damage event) or
	// otherwise refers to it ("each creature other than Massacre Girl")
	// captures SourcePermanentReference, binding that permanent object rather
	// than whichever permanent the source card later becomes (CR 603.7c) and
	// keeping the binding observable after the source leaves the battlefield. In each case the content references
	// ObjectReferenceCapturedObject. It is valid with a fixed-phase Timing or an
	// EventPattern.
	CapturedObject opt.V[ObjectReference]
	// CapturedObjectGroup, when present, freezes every permanent published under
	// the linked-object key this reference names at schedule time, storing their
	// object IDs on the scheduled trigger so the trigger's content can act on the
	// whole set once the reference's basis is gone. It is the multi-object analog
	// of CapturedObject and backs delayed disposal of several permanents an
	// earlier clause in the same resolution created and published under one
	// linked key ("... create a token that's a copy of this creature ... Exile
	// the tokens at end of combat.", the myriad keyword CR 702.116, which creates
	// one token per other opponent). It also backs a singular "it" for a created
	// token ("Create a ... token ... Exile it at the beginning of the next end
	// step.", Zektar Shrine Expedition; Feldon of the Third Path), because a
	// replacement effect such as Ojer Taq's can make that one token several and
	// the delayed trigger must act on each of them (CR 608.2c, 616.1). The
	// content references GroupDomainCapturedObjects via CapturedObjectsGroup().
	// It is only valid with a fixed-phase Timing and a linked-object reference.
	CapturedObjectGroup opt.V[ObjectReference]
	// CapturedCard, when present, freezes the card an earlier clause in the same
	// resolution moved to a non-battlefield zone and published under a linked
	// key, storing its card ID on the scheduled trigger so the trigger's content
	// can act on that exact card once the shared link key may have been reused.
	// It is the card analog of CapturedObject: where CapturedObject freezes a
	// permanent by object ID (for battlefield disposal), CapturedCard freezes a
	// card by card ID (for zones such as exile, where a card has no permanent
	// object ID). It backs delayed exile-until-next-end-step returns ("Exile the
	// top card of your library face down. Put that card into your hand at the
	// beginning of your next end step.", Necropotence), where per-activation
	// capture keeps several same-turn activations from all resolving one shared,
	// source-scoped link key when the triggers fire. The content references
	// CardReferenceCaptured. Source/event references also freeze a card's current
	// zone incarnation after a modeled zone transition. It is only valid with a
	// fixed-phase Timing and a linked-object, source, or event reference.
	CapturedCard opt.V[ObjectReference]
	// InterveningIfCapturedCardNotCast is the intervening "if you haven't cast
	// the card" of a fixed-phase delayed trigger bound to a captured card ("At
	// the beginning of the next end step, if you haven't cast the card, return
	// it to its owner's hand.", Psychic Theft). The condition is checked when
	// the trigger would trigger and again as it resolves (CR 603.4): it fails
	// once the delayed trigger's controller has cast that exact captured card
	// incarnation, even if the spell is still on the stack. It requires a
	// fixed-phase timing and a captured card.
	InterveningIfCapturedCardNotCast bool
}

// DelayedTrigger is a runtime delayed triggered ability waiting for its timing
// condition.
type DelayedTrigger struct {
	ID             id.ID
	SourceID       id.ID
	SourceObjectID id.ID
	SourceTokenDef *CardDef
	Controller     PlayerID
	CreatedTurn    int
	Timing         DelayedTriggerTiming
	Ability        TriggeredAbility
	// ExtraTurnID, when non-zero, binds a fixed-phase delayed trigger to the
	// extra turn with this identity (TurnState.ExtraTurnID): it fires only at
	// that turn's boundary and is removed when that turn ends or is never taken
	// ("At the beginning of that turn's end step, ...").
	ExtraTurnID id.ID
	// EventPattern, OneShot, and Window mirror the same fields on
	// DelayedTriggerDef for an event-based delayed trigger. EventPattern is
	// absent for fixed-phase delayed triggers, which fire on a step boundary via
	// Timing instead.
	EventPattern opt.V[TriggerPattern]
	OneShot      bool
	Window       DelayedTriggerWindow
	// CapturedTargetControllerLKI preserves target-derived player references
	// captured from the spell or ability that created this delayed trigger.
	CapturedTargetControllerLKI map[int]PlayerID
	// CapturedTargetManaValueLKI preserves target spell mana values captured
	// from the spell or ability that created this delayed trigger.
	CapturedTargetManaValueLKI map[int]int
	// BoundDamageSourceObjectID restricts an EventPattern combat-damage delayed
	// trigger whose pattern sets DamageSourceCaptured to events whose damage
	// source is this captured permanent. It is resolved from the creating
	// ability's DamageSourceObject reference when the trigger is scheduled. Zero
	// means the captured permanent was already gone, so the trigger never fires.
	BoundDamageSourceObjectID id.ID
	// BoundEventPlayer restricts an EventPattern delayed trigger to events whose
	// affected player is the player captured from DelayedTriggerDef.EventPlayer
	// when the trigger was created.
	BoundEventPlayer opt.V[PlayerID]
	// BoundAttackerObjectID restricts an EventPattern attacker-declared delayed
	// trigger whose pattern sets AttackerCaptured to events whose attacker is
	// this captured permanent. It is resolved from the creating ability's
	// CapturedAttackerObject reference when the trigger is scheduled. Zero means
	// the captured permanent was already gone, so the trigger never fires.
	BoundAttackerObjectID id.ID
	// BoundDyingObjectID restricts an EventPattern permanent-died delayed trigger
	// whose pattern sets DyingObjectCaptured to events whose dying permanent is
	// this captured permanent. It is resolved from the creating ability's
	// CapturedDyingObject reference when the trigger is scheduled. Zero means the
	// captured permanent was already gone, so the trigger never fires.
	BoundDyingObjectID id.ID
	// CapturedObjectID is the concrete permanent frozen from the creating
	// ability's CapturedObject reference at schedule time, carried into the
	// fired trigger's content so it can act on the combat creature after the
	// original event is gone ("destroy that creature at end of combat"). Zero
	// means no object was captured, so content that references
	// ObjectReferenceCapturedObject finds nothing and does nothing.
	CapturedObjectID id.ID
	// CapturedObjectIDs are the concrete permanents frozen from the creating
	// ability's CapturedObjectGroup reference at schedule time, carried into the
	// fired trigger's content so it can act on the whole set after the linked
	// key that named them may have been reused ("Exile the tokens at end of
	// combat.", the myriad keyword). Empty means no objects were captured, so
	// content referencing GroupDomainCapturedObjects finds nothing and does
	// nothing.
	CapturedObjectIDs []id.ID
	// CapturedCardID and CapturedCardZoneVersion identify the specific zone
	// incarnation frozen from the creating ability's CapturedCard reference at
	// schedule time. The version prevents the delayed effect from following that
	// card after it changes zones and later returns to the expected zone. A zero ID
	// means no card was captured, so CardReferenceCaptured finds nothing.
	CapturedCardID          id.ID
	CapturedCardZoneVersion uint64
	// Rebound marks rebound's delayed triggered ability (CR 702.88a), "at the
	// beginning of your next upkeep, you may cast this card from exile without
	// paying its mana cost." The captured card is the rebounded card; the
	// ability's behavior is rules-owned and selected by StackObject.Rebound.
	Rebound bool
}

// ReflexiveTrigger is a runtime reflexive triggered ability (CR 603.11) queued
// when an enabling action was performed. It is put on the stack the next time a
// player would receive priority, with its targets chosen then. Unlike a
// DelayedTrigger it has no timing or event window: it is always ready to be put
// on the stack the first time triggered abilities are gathered after it is
// queued (which is immediately after the enabling ability finishes resolving).
type ReflexiveTrigger struct {
	SourceID       id.ID
	SourceObjectID id.ID
	SourceTokenDef *CardDef
	Controller     PlayerID
	Ability        TriggeredAbility
	// CapturedTargetControllerLKI and CapturedTargetManaValueLKI preserve
	// target-derived player and mana-value references captured from the spell or
	// ability that created this reflexive trigger, mirroring DelayedTrigger.
	CapturedTargetControllerLKI map[int]PlayerID
	CapturedTargetManaValueLKI  map[int]int
	// CapturedObjectID carries a permanent frozen from the creating ability so
	// the reflexive content can act on it after the creating resolution ends.
	CapturedObjectID id.ID
	// TriggerEvent and HasTriggerEvent carry the triggering event of the ability
	// that created this reflexive trigger, so the reflexive content can resolve
	// event-relative references ("that creature", "that card") and event-derived
	// amounts against the same event once the reflexive ability is put on the
	// stack, exactly as the creating triggered ability would have inline.
	TriggerEvent    Event
	HasTriggerEvent bool
	// XValue is the value of X captured from the creating spell or ability by
	// ReflexiveTriggerDef.X when the trigger was created. It becomes the
	// reflexive ability's StackObject.XValue.
	XValue opt.V[int]
}
