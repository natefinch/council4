package game

import (
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// EventKind identifies a rules-relevant fact that occurred during a game.
type EventKind int

// Event kind values enumerate rules-relevant game facts.
const (
	EventUnknown EventKind = iota
	EventSpellCast
	EventSpellResolved
	EventPermanentEnteredBattlefield
	EventPermanentDied
	EventCountersAdded
	EventDamageDealt
	EventCardDrawn
	EventZoneChanged
	EventAttackerDeclared
	EventBlockerDeclared
	EventCardDiscarded
	EventCycled
	EventDamagePrevented
	EventDestroyReplaced
	EventBeginningOfStep
	EventLifeGained
	EventLifeLost
	EventPermanentTapped
	EventPermanentUntapped
	EventObjectBecameTarget
	EventCardRevealed
	EventPermanentTurnedFaceUp
	EventPermanentSacrificed
	EventScry
	EventSurveil
	EventAbilityActivated
	EventFight
	EventPermanentMutated
	EventAttackerBecameBlocked
	EventTokenCreated
	// EventSpellCopied marks a spell copy created on the stack (CR 707). It is
	// distinct from EventSpellCast so cast-only triggers and cast counts ignore
	// copies, while "cast or copy" (magecraft) triggers can opt in.
	EventSpellCopied
	EventPermanentPhasedOut
	EventPermanentPhasedIn
	// EventLibrarySearched marks a player searching their library (CR 701.19).
	// It is emitted once per search instruction regardless of whether a card is
	// found, so "whenever a player/an opponent/you searches their library"
	// triggers fire. Event.Player is the searching player.
	EventLibrarySearched
	// EventAttackerBecameUnblocked marks an attacker that remained unblocked
	// after the declare-blockers step completed (CR 509.1h). It is emitted once
	// per unblocked attacker so "whenever this creature attacks and isn't
	// blocked" triggers fire. SourceObjectID/PermanentID identify the attacker.
	EventAttackerBecameUnblocked
	// EventClassLevelGained marks a Class permanent's level rising to a new
	// value (CR 716). It is emitted once for each level passed through so
	// "When this Class becomes level N" triggers fire. SourceObjectID/PermanentID
	// identify the Class, Controller is its controller, and Amount is the new
	// level reached.
	EventClassLevelGained
	// EventCrimeCommitted marks a player committing a crime (CR 700.13): they
	// put a spell or ability on the stack that targets one or more opponents,
	// objects an opponent controls, or cards in an opponent's graveyard. It is
	// emitted once per spell or ability put on the stack, regardless of how many
	// such targets it has. Controller and Player identify the player who
	// committed the crime, and StackObjectID identifies the spell or ability.
	EventCrimeCommitted
	// EventBecameMonarch marks a player becoming the monarch (CR 725.3). It is
	// emitted once each time a player who was not already the monarch takes the
	// crown as a BecomeMonarch instruction resolves, including the inherent
	// combat-damage trigger, so "whenever you/an opponent become(s) the monarch"
	// triggers fire. Controller and Player identify the new monarch.
	EventBecameMonarch
	// EventCardPlayedFromExile marks a player playing a card (casting it as a
	// spell or playing it as a land) from exile. It is emitted once per card
	// played from exile so "whenever a player plays a card exiled with this"
	// triggers can fire when the played card belongs to their source-keyed
	// linked-exile pool (Prowl, Stoic Strategist). Player identifies the player
	// who played the card and CardID identifies the card.
	EventCardPlayedFromExile
	// EventLandPlayed marks a player playing a land as the land-play special
	// action (CR 305, CR 505.5b), whether the normal land drop for the turn or
	// an additional land play granted by another effect, and regardless of which
	// zone the land was played from. It is emitted once each time a land is
	// played so "whenever a player/an opponent/you play(s) a land" triggers
	// (Burgeoning, Dirtcowl Wurm, Horn of Greed) fire. It is deliberately not
	// emitted when an effect puts a land onto the battlefield without playing it.
	// Controller and Player identify the player who played the land and CardID
	// identifies the land card.
	EventLandPlayed
	// EventGotCityBlessing marks a player getting the city's blessing (CR
	// 702.131 ascend). It is emitted once each time a player who did not already
	// have the city's blessing gets it, whether from a permanent's ascend static
	// ability reaching ten permanents or from resolving an ascend spell, so
	// "whenever you get the city's blessing" triggers could fire. The blessing is
	// never removed, so this event is emitted at most once per player per game.
	// Controller and Player identify the player who got the city's blessing.
	EventGotCityBlessing
	// EventManaProduced is the authoritative "an ability added mana" event
	// (CR 106.1, CR 605): it is emitted whenever an activated mana ability
	// actually adds one or more mana to a player's pool, independent of whether
	// the source tapped. It covers ordinary tap-for-mana land abilities as well
	// as non-tap land mana abilities (sacrifice-for-mana, pay-life-for-mana), so
	// "Whenever a land's ability causes you to add ... mana" (Caged Sun) and
	// "Whenever a player taps an Island for mana" (High Tide) match the actual
	// production rather than inferring it from a tap. SourceObjectID/PermanentID
	// and SourceID identify the producing permanent/card, Controller is that
	// source's controller and Player is the player who added the mana, Amount is
	// the total mana added, ProducedManaColors lists the distinct types added
	// after replacements, ManaSourceIsLand records whether the source was a land
	// (last-known, so a sacrifice-for-mana land still matches after it is gone),
	// and TappedForMana records whether the source tapped as part of the
	// production. Additional-mana triggered abilities (Caged Sun, High Tide)
	// resolve on the stack rather than as activated mana abilities, so they never
	// emit this event and cannot recursively retrigger themselves.
	EventManaProduced
	// EventVenturedIntoDungeon marks a player venturing into the dungeon (CR
	// 309.6): they entered a room, whether the first room of a dungeon they just
	// entered or a later room they advanced to. Controller and Player identify
	// the venturing player. It backs "whenever you venture into the dungeon"
	// triggers and is the triggering event of the entered room's ability.
	EventVenturedIntoDungeon
	// EventCompletedDungeon marks a player completing a dungeon (CR 309.7): it is
	// emitted after the ability of a dungeon's final room resolves, as the
	// player's DungeonsCompleted count increases. Controller and Player identify
	// the player who completed the dungeon. It backs "whenever you complete a
	// dungeon" triggers.
	EventCompletedDungeon
	// EventTookInitiative marks a player taking the initiative (CR 720): it is
	// emitted each time a player takes the initiative, including when a player who
	// already has the initiative takes it again. Controller and Player identify
	// the player who took the initiative. It backs "whenever you take the
	// initiative" triggers and the initiative's venture-into-Undercity follow-up.
	EventTookInitiative
	// EventPermanentBecameMonstrous marks a permanent becoming monstrous.
	// SourceObjectID/PermanentID identify the permanent, Controller is its
	// controller at event time, XValue is the announced value of X, and Amount is
	// the actual number of +1/+1 counters placed after replacements.
	EventPermanentBecameMonstrous
	// EventObjectLeftGame is not a zone change. A phased-in permanent leaving
	// with its owner can still trigger leaves-the-battlefield abilities.
	EventObjectLeftGame
	// EventCountersRemoved marks counters being removed from a permanent, a
	// card in exile, or a player (Player identifies the player bearing them).
	// PermanentID and CardID identify the permanent, Controller is the player
	// whose effect, cost or damage source removed them, CounterKind is the kind
	// removed, PreviousCounterAmount is how many of that kind it had
	// immediately before, and Amount is how many were actually removed.
	// Damage dealt to a planeswalker or battle removes loyalty or defense
	// counters this way (CR 120.3c, 120.3h, 310.6), as do "remove counter"
	// effects and costs and the source side of a counter move (CR 122.5).
	// Simultaneous removals from several permanents or of several kinds share
	// a SimultaneousID.
	EventCountersRemoved
	// EventClashed marks a player having clashed (CR 701.30). It is emitted
	// once per clashing player only after the whole clash ends, so "whenever
	// you clash" abilities trigger after the clash (CR 701.30b-d). Player and
	// Controller are the clashing player, ClashOpponent is the other player in
	// that clash, and ClashWon reports whether Player won it (CR 701.30d).
	// Both players' events from one clash share a SimultaneousID.
	EventClashed
	// EventActionCostAnnounced publicly discloses a special action's cost.
	// CardID is present only when the rules also require showing the card.
	EventActionCostAnnounced
	// EventPermanentExerted marks a player exerting a permanent (CR 701.43a),
	// whether by an exert-as-it-attacks choice (CR 508.1g) or an exert cost
	// (CR 601.2h). Player and Controller are the exerting player, and
	// PermanentID and SourceObjectID are the exerted object, so "that creature"
	// names it. Exertions made while declaring attackers share the attack
	// declaration's SimultaneousID. A "doesn't untap during its controller's
	// next untap step" effect is not exerting and never emits it.
	EventPermanentExerted
)

// EventKindCount is the number of EventKind values, including EventUnknown. It
// is appended at the end of the const block so existing wire values are
// preserved; new kinds must be added immediately before this sentinel.
const EventKindCount = int(EventPermanentExerted) + 1

// DamageRecipientKind identifies what received damage. Values are flags so a
// trigger pattern can match either kind.
type DamageRecipientKind int

// Damage recipient values identify what received damage.
const (
	DamageRecipientNone DamageRecipientKind = iota
	DamageRecipientPlayer
	DamageRecipientPermanent
)

// EventTriggeredAbility preserves a triggered ability and its source/controller
// identity at the moment an event occurs. Trigger processing may be deferred
// until a player would receive priority, after the source has left the
// battlefield or changed controller.
type EventTriggeredAbility struct {
	triggerOrigin             TriggerOrigin
	SourceZone                zone.Type
	SourceZoneVersion         uint64
	Controller                PlayerID
	SourceID                  id.ID
	SourceCardID              id.ID
	SourceTokenDef            *CardDef
	Face                      FaceIndex
	AbilityIndex              int
	Ability                   *TriggeredAbility
	AdditionalTriggers        int
	TriggerMultiplierCaptured bool
	OrdinaryTrigger           bool
	SagaChapter               bool
	SiegeDefeat               bool
	SuspendCast               bool
	SuspendUpkeep             bool
	Miracle                   bool
	EntryChoices              map[ChoiceKey]ResolutionChoiceResult
}

// ChosenTypeTriggerDoubler is the event-time snapshot of one active
// chosen-creature-type trigger doubler (CR 603.3; Roaming Throne). It records
// the doubler source, its controller, and the chosen subtype as they were when
// an event was emitted, so chosen-type trigger multiplication reflects the
// doubler set, controller, and chosen type at the moment a triggered ability
// triggers rather than at resolution time, even if the doubler later changes
// controller or chosen type or leaves the battlefield.
type ChosenTypeTriggerDoubler struct {
	SourceID   id.ID
	Controller PlayerID
	Subtype    types.Sub
}

// ChosenTypeTriggerDoublerSnapshot holds the active chosen-creature-type trigger
// doublers captured when an event was emitted. It is referenced by pointer from
// Event so events without doublers (the common case) add no storage and keep the
// Event value small enough to pass by value cheaply.
type ChosenTypeTriggerDoublerSnapshot struct {
	Doublers []ChosenTypeTriggerDoubler
}

// ControlledTriggerDoubler captures an event-caused controlled-permanent trigger
// multiplier at event time.
type ControlledTriggerDoubler struct {
	SourceID        id.ID
	Controller      PlayerID
	PermanentFilter []CharacteristicFilter
	Enters          bool
	Leaves          bool
}

// PermanentControllerSnapshot records a battlefield permanent's controller when
// an event occurred.
type PermanentControllerSnapshot struct {
	SourceID   id.ID
	Controller PlayerID
}

// ControlledTriggerDoublerSnapshot is the event-time set of causal controlled
// trigger doublers and battlefield permanent controllers needed to match them.
type ControlledTriggerDoublerSnapshot struct {
	Doublers             []ControlledTriggerDoubler
	PermanentControllers []PermanentControllerSnapshot
}

// Event records a rules-relevant fact emitted by rules helpers as state
// changes happen. Events are data, not behavior: card definitions and reports
// may refer to this vocabulary, while mtg/rules owns emission and consumers.
type Event struct {
	AnnouncedManaCost string
	// Announcement marks a hidden-zone card disclosed to every player for the
	// rest of the game's public record: an activation or splice announcement,
	// or a card in a hand an effect reveals (CR 701.20a).
	Announcement bool
	// Unidentified marks an Announcement that discloses the card's
	// characteristics but not its identity to players who can't see its zone,
	// so the card can't be tracked into a later hidden object (CR 406.3), such
	// as a card of a revealed hand later foretold face down.
	Unidentified bool
	// RevealedCardDef can freeze an announcement's public characteristics
	// without consulting the identity of a subsequent hidden object.
	RevealedCardDef *CardDef `json:",omitempty"`
	// ManaTriggersResolved keeps immediately resolved CR 605.1b abilities out
	// of the later ordinary-trigger stack-placement pass.
	ManaTriggersResolved bool
	Kind                 EventKind

	// SourceID is the source card instance ID when there is one.
	SourceID id.ID

	// SourceObjectID is the source permanent object ID when there is one.
	SourceObjectID id.ID

	// StackObjectID is set for spell or ability cast/resolution events.
	StackObjectID id.ID

	// SimultaneousID groups events that happened simultaneously. A cohort can
	// hold several players' actions: a group discard ("Each player discards a
	// card.") shares one SimultaneousID, and each EventCardDiscarded's Player
	// distinguishes that player's own discard occurrence within it
	// (TriggerPattern.OneOrMorePerPlayer).
	SimultaneousID id.ID

	// AbilityIndex identifies an activated or triggered ability on its source.
	AbilityIndex int

	// ManaAbility is true when EventAbilityActivated describes a mana ability.
	ManaAbility bool

	// Controller is the player who controlled the source spell, ability, or permanent.
	// For a discard caused by a resolving spell or ability, this is its controller;
	// Player still identifies the discarder.
	Controller PlayerID

	// Player is the affected player for draw, discard, sacrifice, player-damage,
	// and player-counter events, or the player in whose direction an attacker
	// was declared.
	Player PlayerID

	// CardID identifies the card that moved, was drawn, discarded, or became a permanent.
	CardID id.ID

	// CardZoneVersion identifies the incarnation of CardID involved in this
	// zone-change event.
	CardZoneVersion uint64

	// Face records the visible/chosen face at the time this event happened.
	// If a card moved to a non-stack, non-battlefield zone, that destination
	// card still uses front-face characteristics even when this records the
	// face it had while leaving the stack or battlefield.
	Face FaceIndex

	// FaceDown records whether the moving object had hidden face-down
	// characteristics at event time. Printed abilities do not apply while this
	// is true.
	FaceDown bool

	// KickerPaid records whether a spell-cast or entering-permanent spell's
	// kicker cost was paid. It is false for objects that were not kicked.
	KickerPaid bool

	// KickerCount snapshots the number of kicker payments on EventSpellCast.
	// Unlike a lookup on the stack, it remains available to the trigger even
	// after the spell leaves the stack.
	KickerCount int
	// ReplicateCounts snapshots the payments of each instance on EventSpellCast.
	ReplicateCounts []int `json:",omitempty"`
	// EnterSquadCounts records the paid choices from the spell that became
	// this permanent. Later entries, including the created tokens, have none.
	EnterSquadCounts []int `json:",omitempty"`

	// Bargained records whether a spell-cast or entering-permanent spell's
	// Bargain additional cost was paid as it was cast (CR 702.166b). It is false
	// for objects that were not bargained. It feeds the "if it was bargained"
	// enter-trigger intervening-if and the entering permanent's captured state.
	Bargained bool

	// OffspringPaid records whether a spell-cast or entering-permanent spell's
	// Offspring additional mana cost was paid as it was cast (CR 702.171b). It is
	// false for objects without that paid spell decision; spell copies inherit it. It feeds the
	// Offspring enter trigger's "if it was offspring" intervening-if.
	OffspringPaid bool

	// EnterEvoked records whether an entering permanent resulted from a spell
	// cast for its Evoke alternative cost (CR 702.74). It feeds the evoke
	// sacrifice trigger's intervening "if its evoke cost was paid" condition.
	EnterEvoked bool

	// EnterDashed records whether an entering permanent resulted from a spell
	// cast for its Dash alternative cost (CR 702.109). It feeds the Dash
	// trigger's intervening "if its dash cost was paid" condition.
	EnterDashed bool

	// EnterBlitzed records the resolving spell's Blitz payment decision,
	// including when the permanent resulted from an uncast spell copy.
	EnterBlitzed bool

	// EnterSneaked records whether an entering permanent resulted from a spell
	// whose sneak cost was paid (CR 702.190b). It feeds "when ~ enters, if its
	// sneak cost was paid" intervening-if conditions.
	EnterSneaked bool

	// EnterWasCast records whether a permanent entered from resolving a cast
	// spell: a non-copy spell or a copy that was itself cast (CR 707.12).
	EnterWasCast bool
	// EnterEscaped is true if the spell that became the entering permanent
	// was cast using an Escape ability (CR 702.138b–c).
	EnterEscaped bool
	// EnterHasSpellAnnouncement includes copied spell decisions without implying
	// an actual cast or any mana spent.
	EnterHasSpellAnnouncement bool
	// EnterCastController is the player who cast the spell that became the
	// entering permanent. EnterHasCastController distinguishes player zero from
	// an entry that did not result from a cast.
	EnterCastController    PlayerID
	EnterHasCastController bool

	// EnterCastFromZone is the zone the spell was cast from when an entering
	// permanent resulted from resolving a cast. It is only meaningful when
	// EnterWasCast is true; it feeds the "was cast from a graveyard" intervening
	// condition (CR 603.4).
	EnterCastFromZone zone.Type

	// EnterXValue is announced X for the spell (including a copy) that became
	// the permanent. Ordinary token creation and non-spell entries have X=0.
	EnterXValue int

	// EnterPutByAbilitySource is the object identity of the ability source that
	// put this permanent onto the battlefield from a choose-from-zone effect (the
	// resolving ability's source permanent, CR 113.7). It is zero for a permanent
	// that entered any other way — cast, token, or a put not tagged with an origin
	// ability. It backs the "if it wasn't put onto the battlefield with this
	// ability" enter-trigger intervening-if (Kodama of the East Tree): a trigger
	// whose source object matches this value did the putting, so it must not
	// re-fire, while any other source object still sees the entry.
	EnterPutByAbilitySource id.ID

	// CardTypes records the relevant card types at event time for spell-cast
	// filters such as "noncreature spell" or "artifact spell"; cast triggers
	// look at the spell as cast on the stack (CR 601.2, CR 603.2).
	CardTypes []types.Card

	// CardSupertypes and CardSubtypes record spell characteristics at cast time
	// for spell-cast filters such as "historic spell" or "Spirit or Arcane spell".
	CardSupertypes []types.Super
	CardSubtypes   []types.Sub

	// Colors records the colors of the spell as cast on the stack for
	// color-filtered cast triggers such as "a blue spell". Populated at every
	// EventSpellCast emission site from the effective face being cast.
	Colors []color.Color

	// CardCharacteristicsKnown marks CardTypes, CardSupertypes, CardSubtypes,
	// and Colors as an authoritative snapshot of the spell as it exists on the
	// stack, including legitimately empty fields (a face without subtypes or
	// supertypes, a colorless face, a face-down spell). Event publication and
	// matching must not backfill such a snapshot from the card's front face or
	// from a prepared spell's originating permanent. It is set at every
	// EventSpellCast and EventSpellCopied emission site that records the
	// spell's characteristics, and on the zone change of a face-down cast,
	// whose card is turned face down before it moves (CR 708.4).
	CardCharacteristicsKnown bool

	// ManaValue records the mana value of the spell as cast on the stack for
	// mana-value-filtered cast triggers.
	ManaValue opt.V[int]

	// CascadeInstances records how many instances of cascade the spell had at
	// the moment it became cast (CR 601.2i, 702.85a/c): printed cascade, cascade
	// statics that function on the stack and whose condition held, and active
	// "spells you cast have cascade" grants that matched it. It is set when an
	// EventSpellCast is emitted and is the only input to the spell's cascade
	// triggers and to "whenever you cast a spell with cascade" matching, so a
	// grant gained or lost afterwards changes neither. It is never copied onto
	// the stack object, so stack copies do not inherit it.
	CascadeInstances opt.V[int]

	// SpellsCastBeforeThisTurn records, on an EventSpellCast, how many other
	// spells any player had cast earlier this turn as the spell became cast
	// (CR 601.2i). The spell's storm triggers copy it this many times (CR
	// 702.40a); copies put directly onto the stack were never cast and are not
	// counted.
	SpellsCastBeforeThisTurn opt.V[int]

	// StormInstances records, on an EventSpellCast, how many storm instances
	// the spell had as it became cast (CR 702.40b), like CascadeInstances.
	StormInstances opt.V[int]

	// ManaSpentToCast records the total amount of mana spent to cast the spell
	// for spell-cast triggers whose intervening-if reads the mana actually paid
	// ("if no mana was spent to cast it", "if at least four mana was spent to
	// cast it"). It is set at every EventSpellCast emission site, including free
	// casts (where it is zero), so the condition reads the same value as the
	// event triggers and as the ability resolves (CR 603.4).
	ManaSpentToCast opt.V[int]

	// ManaFromCreaturesSpentToCast records the portion of ManaSpentToCast that
	// was produced by creature permanents, for spell-cast triggers whose
	// intervening-if reads the creature mana actually paid ("if three or more
	// mana from creatures was spent to cast it", Inga and Esika). It is set at
	// every EventSpellCast emission site, including free casts (where it is
	// zero), so the condition reads the same value as the event triggers.
	ManaFromCreaturesSpentToCast opt.V[int]

	// PermanentID identifies the permanent that entered, left, was damaged, attacked, or blocked.
	PermanentID id.ID

	// SubjectGoaded records whether PermanentID was goaded when the event happened.
	// SubjectGoadedKnown distinguishes an authoritative false snapshot from events
	// that do not capture goad status. Attack and leave-the-battlefield events
	// capture it while the permanent and every continuous goad source are present.
	SubjectGoaded      bool
	SubjectGoadedKnown bool

	// RelatedPermanentID identifies a secondary permanent for paired events such
	// as fights, or the other combatant for block declarations.
	RelatedPermanentID id.ID

	// TokenName gives token events a stable human-readable identity when CardID is zero.
	TokenName string

	// TokenDef preserves last-known card definition data for token events.
	// CardDef values are shared immutable definitions; event consumers must not
	// mutate data reachable through this pointer.
	TokenDef *CardDef

	// FromZone and ToZone describe a zone transition. zone.Battlefield is the
	// battlefield side of permanent enter/leave events.
	FromZone zone.Type
	ToZone   zone.Type

	// Amount is the number of damage dealt, cards drawn, cards discarded,
	// counters added, or cards instructed to be scried or surveilled.
	Amount int

	// ClashOpponent is, for EventClashed, the other player who clashed with
	// Player in the same clash (CR 701.30b).
	ClashOpponent PlayerID
	// ClashWon reports, for EventClashed, whether Player won the clash
	// (CR 701.30d).
	ClashWon bool

	// XValue is the value of X associated with an event-producing instruction
	// or announced and paid as part of a morph special action (CR 702.37f).
	// It is distinct from Amount when replacement effects change the result.
	XValue int

	// PlayerEventOrdinalThisTurn is this player's ordinal occurrence of Kind
	// during the current turn. It is populated only for events with supported
	// ordinal trigger semantics.
	PlayerEventOrdinalThisTurn int

	// FirstInDrawStep marks an EventCardDrawn as the player's first draw during
	// their own draw step (the turn-based draw). Triggers carrying
	// ExcludeFirstDrawInDrawStep ignore such a draw ("except the first one they
	// draw in each of their draw steps", Orcish Bowmasters, Xyris).
	FirstInDrawStep bool

	// CounterKind and PreviousCounterAmount describe EventCountersAdded for
	// the affected permanent, card, or player, for counter events.
	CounterKind           counter.Kind
	PreviousCounterAmount int

	// DamageRecipient describes whether damage was dealt to a player or permanent.
	DamageRecipient DamageRecipientKind

	// CombatDamage is true when EventDamageDealt came from combat damage.
	CombatDamage bool
	// DamageSourceName records the effective name of the damage source when the
	// event occurred, so whole-game history checks remain stable if the source
	// later changes names or zones.
	DamageSourceName string
	// DamageSourceHadTrample records whether the damage source had trample when
	// the event occurred, for combat-damage batch triggers that bind that
	// characteristic at trigger time.
	DamageSourceHadTrample bool
	// DamageSourceWasEnchanted records whether at least one Aura was attached to
	// the damage source when the event occurred.
	DamageSourceWasEnchanted bool
	// DamageSourceWasAssassinOrCommander snapshots the source creature's
	// qualification for Freerunning when it dealt combat damage to a player.
	DamageSourceWasAssassinOrCommander bool `json:",omitempty"`

	// TappedForMana is true when EventPermanentTapped recorded a tap that paid a
	// mana ability's cost ("tapped for mana"), CR 106.11a / 605.
	TappedForMana bool

	// ProducedManaColors lists, in production order, the distinct types of mana
	// the tap recorded by EventPermanentTapped added (its color, with colorless
	// {C} included). It is populated only for tapped-for-mana taps and backs the
	// "add one mana of any type that land produced" mana-doubler trigger
	// (Mirari's Wake), which mirrors one of these types. It is also populated on
	// EventManaProduced with the types that ability added.
	ProducedManaColors []mana.Color

	// ManaSourceIsLand records, on an EventManaProduced event, whether the
	// producing permanent was a land when it added the mana. It is captured at
	// emission time (last-known information) so a land that sacrificed itself to
	// produce mana still satisfies a "a land's ability causes you to add mana"
	// filter after it has left the battlefield (CR 603.10). It is false for
	// non-land mana sources, which such land-restricted triggers must ignore.
	ManaSourceIsLand bool

	// AttackTarget is set for the EventAttackerDeclared, EventAttackerBecameBlocked,
	// and EventAttackerBecameUnblocked combat events, recording what the attacker
	// was declared against (player, planeswalker, or battle).
	AttackTarget AttackTarget

	// BlockedAttackerID is set for EventBlockerDeclared.
	BlockedAttackerID id.ID

	// BlockerBecameBlocking marks the EventBlockerDeclared for a blocker's first
	// block in its declaration when it was not already a blocking creature, the
	// one event a "Whenever [a creature] blocks" trigger matches (CR 509.3a).
	BlockerBecameBlocking bool

	// AttackerAlreadyBlocked marks an EventAttackerBecameBlocked for a blocker
	// of an attacker that was already a blocked creature. The engine emits one
	// such event per blocking creature (CR 509.3d); a "Whenever [a creature]
	// becomes blocked" trigger matches only the one without this mark
	// (CR 509.3c).
	AttackerAlreadyBlocked bool

	// Step identifies the turn step for EventBeginningOfStep triggers
	// (CR 603.6c).
	Step Step

	// PreviousUpkeeps is the active player's upkeep count before this upkeep
	// began. It preserves Echo's "last upkeep" boundary through resolution.
	PreviousUpkeeps uint64 `json:",omitempty"`

	// Target records the object or player that became a target.
	Target Target

	// TriggeredAbilitiesCaptured distinguishes an event whose battlefield
	// triggers were checked at event time, including when none matched.
	TriggeredAbilitiesCaptured bool
	// CreatureEntryTriggersSuppressed records that the arrival could not cause
	// abilities to trigger. The same zone change may still cause departure
	// triggers. Delayed triggers use this decision rather than rechecking at priority.
	CreatureEntryTriggersSuppressed bool
	// Exact event-card sources may be captured while the battlefield scan is deferred.
	TriggeredAbilities []EventTriggeredAbility

	// ChosenTypeTriggerDoublers snapshots the active chosen-creature-type
	// trigger doublers at event emission, so ordinary triggered abilities this
	// event produces are multiplied by the event-time doubler set, controller,
	// and chosen type rather than by state observed later at resolution. It is
	// nil when no doublers were active.
	ChosenTypeTriggerDoublers *ChosenTypeTriggerDoublerSnapshot

	// ControlledTriggerDoublers snapshots event-caused trigger multipliers before
	// battlefield state can change, preserving source control and simultaneous
	// enter/leave behavior.
	ControlledTriggerDoublers *ControlledTriggerDoublerSnapshot

	// EnteredPermanent snapshots an EventPermanentEnteredBattlefield subject's
	// controller and characteristics immediately after it entered, as trigger
	// conditions see it (CR 110.2, 603.6a, 603.10). Later history checks such as
	// "if an artifact entered the battlefield under your control this turn" read
	// it, so a later control change, type change or departure cannot rewrite
	// what entered. Its characteristics are computed with this entry and any
	// simultaneous entries visible to current-turn history conditions. It is nil
	// for other events and for raw events that bypass rules emission.
	EnteredPermanent *ObjectSnapshot
}

// AppendEvent records a rules event. Unknown events are ignored.
func (g *Game) AppendEvent(event Event) {
	if event.Kind == EventUnknown {
		return
	}
	g.Events = append(g.Events, cloneEvent(event))
}

// EventsForTurn returns the rules events emitted during the requested turn.
func (g *Game) EventsForTurn(turnNumber int) []Event {
	return cloneEvents(g.eventsForTurn(turnNumber))
}

func (g *Game) eventsForTurn(turnNumber int) []Event {
	if turnNumber <= 0 {
		return nil
	}
	index := turnNumber - 1
	if index < 0 || index >= len(g.EventTurnStarts) {
		return nil
	}
	start := g.EventTurnStarts[index]
	end := len(g.Events)
	if index+1 < len(g.EventTurnStarts) {
		end = g.EventTurnStarts[index+1]
	}
	if start < 0 || start > end || end > len(g.Events) {
		return nil
	}
	return g.Events[start:end]
}

// EventsThisTurn returns the rules events emitted during the current turn.
func (g *Game) EventsThisTurn() []Event {
	return g.EventsForTurn(g.Turn.TurnNumber)
}

// PermanentDamagedBySourceThisTurn checks actual damage to and from the given
// object IDs, not their card identities or the damage currently marked.
func (g *Game) PermanentDamagedBySourceThisTurn(permanentID, sourceID id.ID) bool {
	if permanentID == 0 || sourceID == 0 {
		return false
	}
	events := g.eventsForTurn(g.Turn.TurnNumber)
	for i := len(events) - 1; i >= 0; i-- {
		event := &events[i]
		if event.Kind == EventDamageDealt && event.DamageRecipient == DamageRecipientPermanent &&
			event.Amount > 0 && event.PermanentID == permanentID && event.SourceObjectID == sourceID {
			return true
		}
	}
	return false
}

// EventsPreviousTurn returns the rules events emitted during the previous turn.
func (g *Game) EventsPreviousTurn() []Event {
	return g.EventsForTurn(g.Turn.TurnNumber - 1)
}

func cloneEvents(events []Event) []Event {
	if len(events) == 0 {
		return nil
	}
	cloned := make([]Event, len(events))
	for i, event := range events {
		cloned[i] = cloneEvent(event)
	}
	return cloned
}

func cloneEvent(event Event) Event {
	event.ReplicateCounts = cloneSlice(event.ReplicateCounts)
	event.EnterSquadCounts = cloneSlice(event.EnterSquadCounts)
	event.CardTypes = append([]types.Card(nil), event.CardTypes...)
	event.CardSupertypes = append([]types.Super(nil), event.CardSupertypes...)
	event.CardSubtypes = append([]types.Sub(nil), event.CardSubtypes...)
	event.Colors = append([]color.Color(nil), event.Colors...)
	event.ProducedManaColors = append([]mana.Color(nil), event.ProducedManaColors...)
	event.TriggeredAbilities = append([]EventTriggeredAbility(nil), event.TriggeredAbilities...)
	for i := range event.TriggeredAbilities {
		event.TriggeredAbilities[i].EntryChoices = cloneComparableMap(event.TriggeredAbilities[i].EntryChoices)
	}

	if event.ChosenTypeTriggerDoublers != nil {
		snapshot := ChosenTypeTriggerDoublerSnapshot{
			Doublers: append([]ChosenTypeTriggerDoubler(nil), event.ChosenTypeTriggerDoublers.Doublers...),
		}
		event.ChosenTypeTriggerDoublers = &snapshot
	}
	if event.ControlledTriggerDoublers != nil {
		snapshot := ControlledTriggerDoublerSnapshot{
			Doublers: append([]ControlledTriggerDoubler(nil), event.ControlledTriggerDoublers.Doublers...),
			PermanentControllers: append(
				[]PermanentControllerSnapshot(nil),
				event.ControlledTriggerDoublers.PermanentControllers...,
			),
		}
		for i := range snapshot.Doublers {
			snapshot.Doublers[i].PermanentFilter = cloneCharacteristicFilters(snapshot.Doublers[i].PermanentFilter)
		}
		event.ControlledTriggerDoublers = &snapshot
	}
	if event.EnteredPermanent != nil {
		snapshot := cloneObjectSnapshot(*event.EnteredPermanent)
		event.EnteredPermanent = &snapshot
	}
	return event
}

// Copy returns an independent event record, retaining immutable card definitions.
func (event Event) Copy() Event { return cloneEvent(event) }
