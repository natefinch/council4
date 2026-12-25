package game

import (
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// ObjectSnapshot is last-known information for an object that changed zones.
type ObjectSnapshot struct {
	ObjectID  id.ID
	CardID    id.ID
	TokenName string
	TokenDef  *CardDef
	// CopiableDef preserves the object's exact copiable values as it last existed,
	// including copy effects and merged-permanent abilities. It is immutable rules
	// data used when a later effect creates a token copy from last-known information.
	CopiableDef *CardDef
	// ZoneCards identifies the exact physical card objects this permanent became
	// when it left the battlefield. A merged permanent contributes every
	// nontoken component, each with the post-move zone version that distinguishes
	// that incarnation from a card that later leaves and reenters the zone.
	ZoneCards []ZoneCardSnapshot
	// TargetCardZoneVersion identifies the original selected card incarnation
	// when this snapshot publishes a successful targeted-card move.
	TargetCardZoneVersion opt.V[uint64]
	Face                  FaceIndex
	FaceDown              bool
	FaceDownFace          FaceIndex
	FaceDownKind          FaceDownKind
	MergedCards           []MergedCard
	Name                  string
	Owner                 PlayerID
	Controller            PlayerID
	FromZone              zone.Type
	Tapped                bool
	Prepared              bool `json:",omitempty"`
	Attacking             bool
	Blocking              bool
	Colors                []color.Color
	Supertypes            []types.Super
	Types                 []types.Card
	Subtypes              []types.Sub
	Power                 opt.V[int]
	BasePower             opt.V[int]
	Toughness             opt.V[int]
	ManaValue             opt.V[int]
	Keywords              []Keyword
	Counters              counter.Set
	EntryChoices          map[ChoiceKey]ResolutionChoiceResult
	RuleEffectKinds       []RuleEffectKind
	MarkedDamage          int
	Attachments           []id.ID
	// SaddleContributorIDs preserves the exact creature objects that saddled this
	// permanent this turn so a triggered ability can resolve after its source
	// leaves the battlefield.
	SaddleContributorIDs []id.ID
	// BlitzDeathTrigger is present only if the granted dies ability was
	// effective before departure (CR 603.10a).
	BlitzDeathTrigger opt.V[TriggerOrigin]
	// StickeredAbilities preserves the layer-six result before a stickered
	// permanent left, including abilities it had lost. Never used for copies.
	StickeredAbilities []Ability             `json:"-"`
	StickeredOrigins   map[int]TriggerOrigin `json:"-"`
	// SneakPaid and SneakPaidTurn preserve the permanent's sneak-paid state
	// (CR 702.190b) for an ability that resolves after it leaves.
	SneakPaid        bool
	SneakPaidTurn    int
	AttachedTo       opt.V[id.ID]
	AttachedToPlayer opt.V[PlayerID]
	ZoneOrderIndex   int
}

// ZoneCardSnapshot identifies one exact card incarnation produced when a
// permanent leaves the battlefield.
type ZoneCardSnapshot struct {
	CardID      id.ID
	ZoneVersion uint64
}

// LinkedObjectKey identifies objects exiled or otherwise tracked by one linked
// ability pair on one source.
type LinkedObjectKey struct {
	SourceID        id.ID
	LinkID          string
	ResolutionScope id.ID
	// Producer selects the declared original-source namespace, separate from
	// legacy card-scoped, imprint and resolution-local links.
	Producer LinkedProducerKey
}

// LinkedObjectRef records an object/card pair or a card-only reference tracked
// by a linked ability.
type LinkedObjectRef struct {
	ObjectID        id.ID
	CardID          id.ID
	CardZoneVersion uint64
	// CardZoneVersionSet distinguishes a captured initial version zero from a
	// legacy reference without an incarnation snapshot.
	CardZoneVersionSet bool
	// CorrelatedPlayer records the player whose per-player choice produced this
	// linked object. It lets later per-player instructions recover the specific
	// object chosen by that player without relying on record order.
	CorrelatedPlayer opt.V[PlayerID]
}
