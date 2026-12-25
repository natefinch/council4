package game

import (
	"fmt"

	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// ObjectReferenceKind identifies a runtime object binding used by declarative
// effects.
type ObjectReferenceKind int

// Object reference kind values identify supported object bindings.
const (
	ObjectReferenceNone ObjectReferenceKind = iota
	ObjectReferenceTargetPermanent
	ObjectReferenceTargetStackObject
	ObjectReferenceSourcePermanent
	ObjectReferenceSourceAttachedPermanent
	ObjectReferenceTargetAttachedPermanent
	ObjectReferenceLinkedObject
	ObjectReferenceEventPermanent
	ObjectReferenceSourceCard
	// ObjectReferenceCapturedTargetStackObject identifies a stack-object target
	// captured by an enclosing effect for use inside a delayed trigger.
	ObjectReferenceCapturedTargetStackObject
	// ObjectReferenceTargetObject references the object chosen for a target slot
	// without committing to its kind, resolving to whichever permanent or stack
	// object was selected. It backs combined targets that accept either a spell
	// on the stack or a permanent ("target spell or nonland permanent").
	ObjectReferenceTargetObject
	// ObjectReferenceSacrificedCost references the permanent sacrificed to pay
	// the resolving activated ability's cost, read from last-known information
	// once it has left the battlefield. It backs effects scaled by the
	// sacrificed permanent ("the sacrificed creature's power") on a
	// sacrifice-cost ability (Altar of Dementia).
	ObjectReferenceSacrificedCost
	// ObjectReferenceEventRelatedPermanent references the secondary permanent of
	// the triggering event (its RelatedPermanentID), such as the blocking
	// creature of a "becomes blocked by" event. It backs flanking's penalty on
	// the blocker (CR 702.25).
	ObjectReferenceEventRelatedPermanent
	// ObjectReferenceEventStackObject references the stack object named by the
	// triggering event (its StackObjectID), such as the spell that was cast for
	// a spell-cast trigger. It backs "Whenever you cast a spell ..., copy that
	// spell." copy-the-triggering-spell effects (Reflections of Littjara).
	ObjectReferenceEventStackObject
	// ObjectReferenceResolvingStackObject references the resolving stack object
	// itself — the spell or ability currently resolving. It backs "copy this
	// spell" self-copy effects (Sevinne's Reclamation, Chain Lightning), where
	// the resolving spell copies itself onto the stack.
	ObjectReferenceResolvingStackObject
	// ObjectReferenceAllTargetPermanents references every permanent chosen for a
	// single target spec at once, addressed by the spec's index. It backs the
	// "any number of target <permanent>s" blink family (Eerie Interlude), where
	// one exile must capture all chosen permanents under a single linked key so
	// one return brings the whole group back together.
	ObjectReferenceAllTargetPermanents
	// ObjectReferenceCapturedObject references the permanent captured at
	// schedule time by the delayed trigger this content belongs to, resolved
	// from the creating ability's context (its triggering event, or a linked
	// object an earlier clause published) and frozen to a concrete object ID. It
	// backs the "at end of combat" combat-creature disposal family (Tangle Asp,
	// Serpentine Basilisk), where "Whenever this creature blocks or becomes
	// blocked by a creature, destroy that creature at end of combat" must remember
	// the blocked creature across the delay because the original combat event is
	// gone when the trigger fires. It also backs delayed disposal of a single
	// permanent an earlier clause acted on and published under a linked key,
	// where per-activation capture keeps several same-turn activations from all
	// resolving one shared, source-scoped link key. Delayed disposal of created
	// tokens ("Create a token ... Sacrifice it at the beginning of the next end
	// step.", Feldon of the Third Path) uses CapturedObjectsGroup instead, since a
	// replacement effect can make that "it" several tokens (CR 608.2c, 616.1).
	ObjectReferenceCapturedObject
	// ObjectReferenceTargetCard references the card chosen for a card target
	// slot (a card in a zone such as a graveyard), addressed by the spec index.
	// Unlike ObjectReferenceTargetPermanent it resolves to a card object rather
	// than a battlefield permanent, so it can name a graveyard card as the
	// blueprint of a copy token ("Create a token that's a copy of target
	// creature card in your graveyard", Feldon of the Third Path).
	ObjectReferenceTargetCard
	// ObjectReferenceAllTargetStackObjects references every stack object chosen
	// for a single target spec at once, addressed by the spec's index. It backs
	// the "exile any number of target spells" group family (Mindbreak Trap),
	// where one effect must act on all chosen spells together over an unbounded
	// target count. It is the stack-object twin of ObjectReferenceAllTargetPermanents.
	ObjectReferenceAllTargetStackObjects
	ObjectReferencePaidCost
)

// ObjectReference describes how a rules effect finds an object at resolution.
type ObjectReference struct {
	kind ObjectReferenceKind

	// targetIndex indexes the stack object's selected targets for target-derived
	// references.
	targetIndex int

	// linkID identifies a linked object recorded by an earlier effect.
	linkID string

	costKey  string
	costKind PaidCostKind
	costNoun types.Card
}

// Kind reports the reference kind.
func (r ObjectReference) Kind() ObjectReferenceKind { return r.kind }

// TargetIndex reports the target slot index for target-derived references.
func (r ObjectReference) TargetIndex() int { return r.targetIndex }

// LinkID reports the linked-object identifier for linked references.
func (r ObjectReference) LinkID() string { return r.linkID }

// TargetPermanentReference references the permanent chosen for the target slot at
// targetIndex.
func TargetPermanentReference(targetIndex int) ObjectReference {
	return ObjectReference{kind: ObjectReferenceTargetPermanent, targetIndex: targetIndex}
}

// TargetStackObjectReference references the stack object chosen for the target
// slot at targetIndex.
func TargetStackObjectReference(targetIndex int) ObjectReference {
	return ObjectReference{kind: ObjectReferenceTargetStackObject, targetIndex: targetIndex}
}

// CapturedTargetStackObjectReference references the enclosing effect's
// stack-object target at targetIndex from inside a delayed trigger.
func CapturedTargetStackObjectReference(targetIndex int) ObjectReference {
	return ObjectReference{kind: ObjectReferenceCapturedTargetStackObject, targetIndex: targetIndex}
}

// TargetObjectReference references the object chosen for the target slot at
// targetIndex regardless of whether it is a permanent or a stack object. The
// AddCounter and RemoveCounter primitives also accept an exiled card chosen for
// that slot, as in "target permanent or suspended card".
func TargetObjectReference(targetIndex int) ObjectReference {
	return ObjectReference{kind: ObjectReferenceTargetObject, targetIndex: targetIndex}
}

// TargetCardReference references the card chosen for the card target slot at
// targetIndex (a card in a zone such as a graveyard). It resolves to that card
// object so a copy-token effect can use the chosen card as its blueprint.
func TargetCardReference(targetIndex int) ObjectReference {
	return ObjectReference{kind: ObjectReferenceTargetCard, targetIndex: targetIndex}
}

// SourcePermanentReference references the source permanent of the resolving stack
// object.
func SourcePermanentReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceSourcePermanent}
}

// SourceCardPermanentReference references the battlefield permanent represented
// by the resolving stack object's source card. It may find a later object for
// that card, so delayed-trigger content that acts on its own source instead
// captures SourcePermanentReference through DelayedTriggerDef.CapturedObject
// and references CapturedObjectReference (CR 603.7c). It finds nothing while
// that permanent is phased out (CR 702.26b, 702.26d).
func SourceCardPermanentReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceSourceCard}
}

// SacrificedCostReference references the permanent sacrificed to pay the
// resolving activated ability's cost.
func SacrificedCostReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceSacrificedCost}
}

// SourceAttachedPermanentReference references the permanent that the source permanent
// is attached to, such as the creature an Aura or Equipment is attached to.
func SourceAttachedPermanentReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceSourceAttachedPermanent}
}

// TargetAttachedPermanentReference references the permanent that the targeted
// permanent at targetIndex is attached to.
func TargetAttachedPermanentReference(targetIndex int) ObjectReference {
	return ObjectReference{kind: ObjectReferenceTargetAttachedPermanent, targetIndex: targetIndex}
}

// LinkedObjectReference references a linked object recorded by an earlier effect
// under linkID.
func LinkedObjectReference(linkID string) ObjectReference {
	return ObjectReference{kind: ObjectReferenceLinkedObject, linkID: linkID}
}

// EventPermanentReference references the permanent named by the triggering event of
// the resolving stack object.
func EventPermanentReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceEventPermanent}
}

// EventRelatedPermanentReference references the secondary permanent of the
// resolving stack object's triggering event (its RelatedPermanentID), such as
// the blocking creature of a "becomes blocked by" event (CR 702.25 flanking).
func EventRelatedPermanentReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceEventRelatedPermanent}
}

// EventStackObjectReference references the stack object named by the resolving
// stack object's triggering event (its StackObjectID), such as the spell cast
// for a spell-cast trigger ("copy that spell").
func EventStackObjectReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceEventStackObject}
}

// ResolvingStackObjectReference references the resolving stack object itself,
// the spell or ability currently resolving ("copy this spell").
func ResolvingStackObjectReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceResolvingStackObject}
}

// AllTargetPermanentsReference references every permanent chosen for the target
// spec at specIndex at once. It backs group blink over an unbounded target count
// ("any number of target creatures you control"), where one exile must remember
// the whole chosen group under a single linked key.
func AllTargetPermanentsReference(specIndex int) ObjectReference {
	return ObjectReference{kind: ObjectReferenceAllTargetPermanents, targetIndex: specIndex}
}

// AllTargetStackObjectsReference references every stack object chosen for the
// target spec at specIndex at once. It backs a group effect over an unbounded
// spell target count ("exile any number of target spells", Mindbreak Trap),
// where one effect acts on all chosen spells together.
func AllTargetStackObjectsReference(specIndex int) ObjectReference {
	return ObjectReference{kind: ObjectReferenceAllTargetStackObjects, targetIndex: specIndex}
}

// CapturedObjectReference references the permanent captured at schedule time by
// the enclosing delayed trigger, frozen to a concrete object ID from the
// creating ability's context (its triggering event, or a linked object an
// earlier clause published). It backs delayed "at end of combat" disposal of the
// creature involved in combat ("destroy that creature at end of combat") and
// delayed disposal of a single per-activation acted-on permanent. Created tokens
// use CapturedObjectsGroup, since a replacement can multiply them.
func CapturedObjectReference() ObjectReference {
	return ObjectReference{kind: ObjectReferenceCapturedObject}
}

// Validate reports structural problems with an ObjectReference that represent
// card-definition bugs. It checks kind/field consistency only; target-index
// bounds depend on the surrounding TargetSpec list and are checked by
// ValidateCardDef.
func (r ObjectReference) Validate() []string {
	if r.kind != ObjectReferencePaidCost && (r.costKey != "" || r.costKind != PaidCostUnknown || r.costNoun != "") {
		return []string{"only a paid cost reference may set CostKey or CostKind"}
	}
	switch r.kind {
	case ObjectReferencePaidCost:
		if r.costKey == "" || (r.costKind != PaidCostSacrifice && r.costKind != PaidCostDiscard) ||
			r.targetIndex != 0 || r.linkID != "" ||
			r.costNoun != "" && (r.costKind != PaidCostSacrifice || !r.costNoun.IsPermanent()) {
			return []string{"paid cost reference requires CostKey and sacrifice/discard CostKind, without TargetIndex or LinkID"}
		}
	case ObjectReferenceTargetPermanent:
		if r.linkID != "" {
			return []string{"target permanent reference must not set LinkID"}
		}
		if r.targetIndex < 0 {
			return []string{"target permanent reference must not use a negative TargetIndex"}
		}
	case ObjectReferenceTargetStackObject:
		if r.linkID != "" {
			return []string{"target stack object reference must not set LinkID"}
		}
		if r.targetIndex < 0 {
			return []string{"target stack object reference must not use a negative TargetIndex"}
		}
	case ObjectReferenceSourcePermanent:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"source permanent reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceSourceAttachedPermanent:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"source-attached permanent reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceTargetAttachedPermanent:
		if r.linkID != "" {
			return []string{"target-attached permanent reference must not set LinkID"}
		}
		if r.targetIndex < 0 {
			return []string{"target-attached permanent reference must not use a negative TargetIndex"}
		}
	case ObjectReferenceLinkedObject:
		if r.linkID == "" {
			return []string{"linked object reference requires LinkID"}
		}
		if r.targetIndex != 0 {
			return []string{"linked object reference must not set TargetIndex"}
		}
	case ObjectReferenceEventPermanent:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"event permanent reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceSourceCard:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"source card permanent reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceCapturedTargetStackObject:
		if r.linkID != "" {
			return []string{"captured target stack object reference must not set LinkID"}
		}
		if r.targetIndex < 0 {
			return []string{"captured target stack object reference must not use a negative TargetIndex"}
		}
	case ObjectReferenceTargetObject:
		if r.linkID != "" {
			return []string{"target object reference must not set LinkID"}
		}
		if r.targetIndex < 0 {
			return []string{"target object reference must not use a negative TargetIndex"}
		}
	case ObjectReferenceTargetCard:
		if r.linkID != "" {
			return []string{"target card reference must not set LinkID"}
		}
		if r.targetIndex < 0 {
			return []string{"target card reference must not use a negative TargetIndex"}
		}
	case ObjectReferenceSacrificedCost:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"sacrificed cost reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceEventRelatedPermanent:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"event related permanent reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceEventStackObject:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"event stack object reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceResolvingStackObject:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"resolving stack object reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceAllTargetPermanents:
		if r.linkID != "" {
			return []string{"all target permanents reference must not set LinkID"}
		}
		if r.targetIndex < 0 {
			return []string{"all target permanents reference must not use a negative TargetIndex"}
		}
	case ObjectReferenceAllTargetStackObjects:
		if r.linkID != "" {
			return []string{"all target stack objects reference must not set LinkID"}
		}
		if r.targetIndex < 0 {
			return []string{"all target stack objects reference must not use a negative TargetIndex"}
		}
	case ObjectReferenceCapturedObject:
		if r.targetIndex != 0 || r.linkID != "" {
			return []string{"captured object reference must not set TargetIndex or LinkID"}
		}
	case ObjectReferenceNone:
		return []string{"object reference has no kind"}
	default:
		return []string{fmt.Sprintf("unknown object reference kind %d", r.kind)}
	}
	return nil
}

// PlayerReferenceKind identifies a runtime player binding used by declarative
// effects.
type PlayerReferenceKind int

// Player reference kind values identify supported player bindings.
const (
	PlayerReferenceNone PlayerReferenceKind = iota
	PlayerReferenceController
	PlayerReferenceTargetPlayer
	PlayerReferenceObjectController
	PlayerReferenceObjectOwner
	// PlayerReferenceEventPlayer references the player identified by the
	// triggering event, such as the player who drew, discarded, or cast a card.
	// It is only valid for event kinds with a well-defined player subject.
	PlayerReferenceEventPlayer
	// PlayerReferenceCapturedTargetController reads a target stack object's
	// controller captured by the effect that created a delayed trigger.
	PlayerReferenceCapturedTargetController
	// PlayerReferenceDefendingPlayer references the defending player of the
	// triggering attack event ("defending player sacrifices N permanents" in the
	// Annihilator keyword). It is valid only inside triggered abilities whose
	// event is an attacker declaration.
	PlayerReferenceDefendingPlayer
	// PlayerReferenceGroupOfferMember references the player currently being
	// offered an OptionalActorGroup instruction (the "them" of "Any player may
	// have <source> deal N damage to them"). It is valid only inside the
	// primitive of an instruction whose OptionalActorGroup is set, where it
	// resolves to each accepting player in turn.
	PlayerReferenceGroupOfferMember
	// PlayerReferenceAffectedTargetController references the player affected by a
	// target slot, resolving a player target to that player and any other target
	// (a permanent, including a planeswalker) to that object's controller. It
	// models the "that player or that permanent's controller" and "that
	// creature's controller" payer/chooser of the copy-chain family (Chain
	// Lightning, Chain Stasis, String of Disappearances), where the affected
	// target's controller may pay and copy the spell.
	PlayerReferenceAffectedTargetController
	// PlayerReferenceGiftRecipient references the opponent promised a gift by the
	// resolving spell's Gift keyword action (CR 702.171). It is valid only in a
	// gift delivery effect and resolves to the resolving stack object's captured
	// GiftRecipient when GiftPromised is set.
	PlayerReferenceGiftRecipient
	// PlayerReferenceCaptured retains a concrete seat identity, not its controller.
	PlayerReferenceCaptured
	PlayerReferenceUniqueLeader
)

// PlayerReference describes how a rules effect finds a player at resolution.
type PlayerReference struct {
	kind PlayerReferenceKind

	// targetIndex indexes the stack object's selected targets for target-player
	// references.
	targetIndex int

	// object binds controller/owner lookups to a reusable object reference.
	object     opt.V[ObjectReference]
	captured   opt.V[PlayerID]
	comparison PlayerComparison
}

// Kind reports the reference kind.
func (r PlayerReference) Kind() PlayerReferenceKind { return r.kind }

// TargetIndex reports the target slot index for target-player references.
func (r PlayerReference) TargetIndex() int { return r.targetIndex }

// Object reports the nested object reference for controller/owner lookups.
func (r PlayerReference) Object() (ObjectReference, bool) {
	return r.object.Val, r.object.Exists
}

// CapturedPlayer reports the concrete seat retained by a captured reference.
func (r PlayerReference) CapturedPlayer() (PlayerID, bool) {
	return r.captured.Val, r.captured.Exists
}

// CapturedPlayerReference references an already resolved player identity.
func CapturedPlayerReference(player PlayerID) PlayerReference {
	return PlayerReference{kind: PlayerReferenceCaptured, captured: opt.Val(player)}
}

// ControllerReference references the controller of the resolving stack object.
func ControllerReference() PlayerReference {
	return PlayerReference{kind: PlayerReferenceController}
}

// TargetPlayerReference references the player chosen for the target slot at
// targetIndex.
func TargetPlayerReference(targetIndex int) PlayerReference {
	return PlayerReference{kind: PlayerReferenceTargetPlayer, targetIndex: targetIndex}
}

// ObjectControllerReference references the controller of the object identified by
// object.
func ObjectControllerReference(object ObjectReference) PlayerReference {
	return PlayerReference{kind: PlayerReferenceObjectController, object: opt.Val(object)}
}

// ObjectOwnerReference references the owner of the object identified by object.
func ObjectOwnerReference(object ObjectReference) PlayerReference {
	return PlayerReference{kind: PlayerReferenceObjectOwner, object: opt.Val(object)}
}

// EventPlayerReference references the player identified by the triggering event.
// It is valid only inside triggered abilities whose event kind has a
// well-defined player subject.
func EventPlayerReference() PlayerReference {
	return PlayerReference{kind: PlayerReferenceEventPlayer}
}

// CapturedTargetControllerReference references the controller captured for the
// targeted stack object at targetIndex when a delayed trigger was created.
func CapturedTargetControllerReference(targetIndex int) PlayerReference {
	return PlayerReference{kind: PlayerReferenceCapturedTargetController, targetIndex: targetIndex}
}

// DefendingPlayerReference references the defending player of the triggering
// attack event. It is valid only inside triggered abilities whose event is an
// attacker declaration (the Annihilator keyword's combat trigger).
func DefendingPlayerReference() PlayerReference {
	return PlayerReference{kind: PlayerReferenceDefendingPlayer}
}

// GroupOfferMemberReference references the player currently being offered an
// OptionalActorGroup instruction. It is valid only inside that instruction's
// primitive, where it resolves to each accepting player in turn.
func GroupOfferMemberReference() PlayerReference {
	return PlayerReference{kind: PlayerReferenceGroupOfferMember}
}

// AffectedTargetControllerReference references the player affected by the target
// slot at targetIndex: a player target resolves to that player, while any other
// target resolves to that object's controller. It models the "that player or
// that permanent's controller" / "that creature's controller" payer and copier
// of the copy-chain family.
func AffectedTargetControllerReference(targetIndex int) PlayerReference {
	return PlayerReference{kind: PlayerReferenceAffectedTargetController, targetIndex: targetIndex}
}

// GiftRecipientReference references the opponent promised a gift by the
// resolving spell's Gift keyword action (CR 702.171). At runtime it resolves to
// the resolving stack object's captured GiftRecipient when the gift was
// promised.
func GiftRecipientReference() PlayerReference {
	return PlayerReference{kind: PlayerReferenceGiftRecipient}
}

// Validate reports structural problems with a PlayerReference that represent
// card-definition bugs. It checks player-level kind/field consistency and the
// structure of any nested object reference; target-index bounds depend on the
// surrounding TargetSpec list and are checked by ValidateCardDef.
func (r PlayerReference) Validate() []string {
	if r.kind != PlayerReferenceCaptured && r.captured.Exists {
		return []string{"only a captured player reference may set CapturedPlayer"}
	}
	switch r.kind {
	case PlayerReferenceUniqueLeader:
		if r.targetIndex != 0 || r.object.Exists {
			return []string{"unique leader reference must not set TargetIndex or Object"}
		}
		if err := r.comparison.Validate(); err != nil {
			return []string{err.Error()}
		}
	case PlayerReferenceCaptured:
		if !r.captured.Exists || r.captured.Val < 0 || int(r.captured.Val) >= NumPlayers || r.targetIndex != 0 || r.object.Exists {
			return []string{"captured player reference requires a valid seat and no TargetIndex or Object"}
		}
	case PlayerReferenceController:
		if r.targetIndex != 0 || r.object.Exists {
			return []string{"controller reference must not set TargetIndex or Object"}
		}
	case PlayerReferenceTargetPlayer:
		if r.object.Exists {
			return []string{"target player reference must not set Object"}
		}
		if r.targetIndex < 0 {
			return []string{"target player reference must not use a negative TargetIndex"}
		}
	case PlayerReferenceObjectController, PlayerReferenceObjectOwner:
		if !r.object.Exists {
			return []string{"object controller/owner reference requires Object"}
		}
		if r.targetIndex != 0 {
			return []string{"object controller/owner reference must not set TargetIndex"}
		}
		if problems := appendPrefixed(nil, "object", r.object.Val.Validate()); len(problems) > 0 {
			return problems
		}
	case PlayerReferenceNone:
		return []string{"player reference has no kind"}
	case PlayerReferenceEventPlayer:
		if r.targetIndex != 0 || r.object.Exists {
			return []string{"event player reference must not set TargetIndex or Object"}
		}
	case PlayerReferenceCapturedTargetController:
		if r.object.Exists {
			return []string{"captured target controller reference must not set Object"}
		}
		if r.targetIndex < 0 {
			return []string{"captured target controller reference must not use a negative TargetIndex"}
		}
	case PlayerReferenceDefendingPlayer:
		if r.targetIndex != 0 || r.object.Exists {
			return []string{"defending player reference must not set TargetIndex or Object"}
		}
	case PlayerReferenceGroupOfferMember:
		if r.targetIndex != 0 || r.object.Exists {
			return []string{"group offer member reference must not set TargetIndex or Object"}
		}
	case PlayerReferenceAffectedTargetController:
		if r.object.Exists {
			return []string{"affected target controller reference must not set Object"}
		}
		if r.targetIndex < 0 {
			return []string{"affected target controller reference must not use a negative TargetIndex"}
		}
	case PlayerReferenceGiftRecipient:
		if r.targetIndex != 0 || r.object.Exists {
			return []string{"gift recipient reference must not set TargetIndex or Object"}
		}
	default:
		return []string{fmt.Sprintf("unknown player reference kind %d", r.kind)}
	}
	return nil
}

// CardReferenceKind identifies a runtime card binding used by declarative
// effects.
type CardReferenceKind int

// Card reference kind values identify supported card bindings.
const (
	CardReferenceNone CardReferenceKind = iota
	CardReferenceLinked
	CardReferenceSource
	CardReferenceEvent
	CardReferenceTarget
	// CardReferenceCaptured references the card frozen at schedule time by the
	// delayed trigger this content belongs to, read from the fired trigger's
	// CapturedCardID. It backs "Put that card into your hand at the beginning of
	// your next end step." (Necropotence): the exiled card must be remembered
	// across the delay because the shared link key that named it may have been
	// reused by a later activation before the trigger fires. Added last so
	// existing card reference kinds keep their wire values.
	CardReferenceCaptured
)

// CardReference describes how a rules effect finds a card at resolution.
type CardReference struct {
	Kind CardReferenceKind

	// TargetIndex identifies which card target slot to read when Kind is
	// CardReferenceTarget. The zero value preserves the first target.
	TargetIndex int

	// LinkID identifies a linked card recorded by an earlier effect.
	LinkID string
}

// CapturedCardReference references the card a delayed trigger froze at schedule
// time from its DelayedTriggerDef.CapturedCard reference, resolved from the fired
// trigger's CapturedCardID.
func CapturedCardReference() CardReference {
	return CardReference{Kind: CardReferenceCaptured}
}

// CardSelection gates an effect on a referenced card matching a Selection. It is
// the successor to the former CardCondition shadow filter, whose duplicated
// characteristic fields (Types/Supertypes/SubtypesAny) plus its
// RequirePermanentCard and ChosenSubtypeFrom per-card predicates now live on
// Selection, the single matcher description.
type CardSelection struct {
	// Card identifies which card the gate inspects. It is a candidate-domain
	// concern (where the card comes from), not a per-card predicate, so it stays
	// out of Selection, mirroring how SelectionCount keeps its counting fields
	// beside an embedded Selection.
	Card CardReference

	// Selection is the per-card predicate the referenced card must satisfy.
	Selection Selection
}
