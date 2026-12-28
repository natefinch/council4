package payment

import (
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// SpellCastPermission identifies the permission selected to cast a spell.
type SpellCastPermission uint8

const (
	// SpellCastPermissionDefault is the ordinary permission for the card's zone.
	SpellCastPermissionDefault SpellCastPermission = iota
	// SpellCastPermissionRuleEffect is an independent permission granted by a rule effect.
	SpellCastPermissionRuleEffect
	// SpellCastPermissionFlashback is the permission supplied by flashback.
	SpellCastPermissionFlashback
	// SpellCastPermissionEscape is the permission supplied by escape. Like
	// flashback it authorizes casting only from the graveyard via the escape
	// alternative cost, but the spell is not exiled afterward so it can be
	// escaped again.
	SpellCastPermissionEscape
	// SpellCastPermissionAftermath is the permission an Aftermath half gives
	// to cast it from its owner's graveyard (CR 702.127a). Unlike flashback
	// and escape it is not an alternative cost: the half's normal cost is
	// paid.
	SpellCastPermissionAftermath
	// SpellCastPermissionSneak is a permission to cast a spell from its
	// owner's graveyard only by paying one of its sneak costs ("You may cast
	// creature spells from your graveyard using their sneak abilities.", Ninja
	// Teen). Like flashback and escape it authorizes only that alternative
	// cost; sneak's timing and returned attacker still apply (CR 702.190a).
	SpellCastPermissionSneak
	// SpellCastPermissionHarmonize authorizes only the Harmonize alternative
	// cost from the caster's graveyard (CR 702.180a).
	SpellCastPermissionHarmonize
	// SpellCastPermissionMayhem authorizes only the Mayhem alternative cost
	// for a card the caster discarded to their graveyard this turn (CR 702.187b).
	SpellCastPermissionMayhem
	// SpellCastPermissionRetrace authorizes a graveyard cast by adding a land
	// discard to its other costs, not by replacing its mana cost (CR 702.81a).
	SpellCastPermissionRetrace
)

// SpellRequest bundles all parameters needed to check or pay spell costs.
type SpellRequest struct {
	PlayerID    game.PlayerID
	CardID      id.ID
	SourceZone  zone.Type
	Card        *game.CardDef
	XValue      int
	KickerPaid  bool
	KickerCount int
	// PayFlashSurcharge adds the announced flash cost to the total (CR 601.2f).
	PayFlashSurcharge bool
	// ReplicateCounts requests the independently announced Replicate payments.
	ReplicateCounts []int
	// SquadCounts requests the independently announced Squad payments.
	SquadCounts []int
	// Bargained requests the bargained cast (CR 702.166b): the spell's Bargain
	// additional cost — sacrifice one artifact, enchantment, or token — is added
	// to every cost option so the cast is legal only when the caster can pay it.
	Bargained bool
	// Offspring requests the offspring cast (CR 702.171): the spell's Offspring
	// additional mana cost is added to every cost option so the cast is legal
	// only when the caster can pay it. When paid, the entering creature creates a
	// 1/1 token copy of itself via its linked ETB trigger.
	Offspring       bool
	ChosenModes     []int
	Alternative     opt.V[cost.Alternative]
	CastPermissions []SpellCastPermission
	Prefs           *Preferences
	// PreparedCost retains the total determined before mana abilities (601.2f).
	PreparedCost *PreparedSpellCost
	// Bestowed marks a cast made for the spell's Bestow alternative cost
	// (CR 702.103b). While bestowed the spell is an Aura spell and not a creature
	// spell, so cost modifiers that filter by card type or subtype match it on the
	// transformed characteristics during cost determination (CR 601.2f).
	Bestowed bool
	// Targets are the spell's chosen targets, supplied so target-dependent cost
	// modifiers ("Spells your opponents cast that target this creature cost {N}
	// more to cast.") can match. It is empty when the spell has no targets or is
	// being cost-checked before targets are announced.
	Targets []game.Target
	// SpliceManaCosts are the mana splice costs of cards spliced onto this Arcane
	// spell (CR 702.47), each paid as an additional cost of casting it. They are
	// added to every payable cost option. It is empty for spells with no splices.
	SpliceManaCosts []cost.Mana
	// SpendAnyMana is the spending permission the caster may use for this cast
	// (CR 118.14, 609.4b), such as the "spend mana as though it were mana of any
	// color to cast it" rider of the permission authorizing a cast from exile.
	// It applies to every cost option's total mana cost, including alternative,
	// additional, kicker and splice mana, and never adds or removes an option.
	SpendAnyMana game.ManaSpendPermission
	// Sneak is this cast's Sneak permission (CR 702.190a). Only a cast the
	// caster begins with priority in their declare blockers step may offer it.
	Sneak SneakCast
	// FaceDown marks a face-down cast (CR 702.37c, 702.168b, 708.4). Mana
	// restricted to face-down creature spells (Qarsi Deceiver) may pay its total
	// cost only when this is set.
	FaceDown bool
}

// SneakCast is whether a cast may be made for its Sneak alternative cost
// (CR 702.190a): from hand, the command zone or, under a graveyard sneak-cast
// permission, its owner's graveyard, any time its caster could cast an instant during
// their declare blockers step while controlling an unblocked attacker.
type SneakCast uint8

const (
	// SneakUnavailable leaves out every Sneak alternative cost.
	SneakUnavailable SneakCast = iota
	// SneakAvailable offers a Sneak alternative cost with the spell's other
	// cost options.
	SneakAvailable
	// SneakRequired offers only a Sneak alternative cost, because Sneak's
	// timing permission is the only one letting the spell be cast now. Every
	// other cost option, including a forced alternative, is unavailable.
	SneakRequired
)

// allows reports whether a cost option, which is a Sneak alternative cost when
// sneak is set, may be offered for a cast with this permission.
func (c SneakCast) allows(sneak bool) bool {
	switch c {
	case SneakAvailable:
		return true
	case SneakRequired:
		return sneak
	default:
		return !sneak
	}
}

// SpellManaRequest describes a mana cost to check as the total mana cost of
// casting Card (card CardID from SourceZone). Cost has its X symbols resolved;
// SpendAs is the spending permission (CR 609.4b) the cast pays under.
// Bestowed marks a cast for the spell's Bestow cost (CR 702.103b); with the
// type-changing effects that apply to the caster's spells, it decides the
// effective characteristics restricted mana tests.
type SpellManaRequest struct {
	PlayerID   game.PlayerID
	CardID     id.ID
	SourceZone zone.Type
	Card       *game.CardDef
	SpendAs    game.ManaSpendPermission
	Bestowed   bool
	Cost       *cost.Mana
}

// AbilityRequest bundles all parameters needed to check or pay activated
// ability costs.
type AbilityRequest struct {
	PlayerID         game.PlayerID
	Source           *game.Permanent
	SourceCardID     id.ID
	SourceZone       zone.Type
	ManaCost         opt.V[cost.Mana]
	CostModifiers    []game.CostModifier
	AdditionalCosts  []cost.Additional
	AlternativeCosts []cost.Alternative
	XValue           int
	Prefs            *Preferences
	// AnyPlayerMayActivate carries the declared exception to the activation
	// source's control check. PlayerID is still the payer.
	AnyPlayerMayActivate bool
	// ForMana marks the {T} cost of a mana ability so the source's tap records
	// tapped-for-mana provenance.
	ForMana bool
}

// GenericRequest bundles parameters for a generic mana payment. Spell is set
// only when the payment is part of casting a spell outside the normal spell
// planner, such as a madness cost; it selects the spell's mana-spending context.
type GenericRequest struct {
	PlayerID     game.PlayerID
	Source       *game.Permanent
	SourceCardID id.ID
	// SourceZone requires a special-action card to remain in this zone until
	// payment. None leaves ordinary effect/ability source semantics unchanged.
	SourceZone      zone.Type
	Spell           *game.CardDef
	Cost            *cost.Mana
	XValue          int
	Exclude         map[id.ID]bool
	AdditionalCosts []cost.Additional
	Prefs           *Preferences
	// TurnFaceUp identifies the turn-face-up cost this payment pays, if it is
	// the special action of turning a face-down permanent face up (CR 116.2b).
	TurnFaceUp TurnFaceUpCost
}

// TurnFaceUpCost identifies the rule whose cost a turn-face-up special action
// pays. Restricted mana reads it: mana spendable only to pay a morph cost or a
// manifested creature's mana cost (Qarsi Deceiver) can pay only those, and a
// turn-face-up payment is never an activated ability's cost.
type TurnFaceUpCost uint8

const (
	// NotTurningFaceUp is any payment other than turning a permanent face up.
	NotTurningFaceUp TurnFaceUpCost = iota
	// TurnFaceUpMorphCost is a morph cost, including a megamorph cost
	// (CR 702.37b, 702.37e), whatever made the permanent face down.
	TurnFaceUpMorphCost
	// TurnFaceUpManifestedManaCost is the mana cost of a manifested creature
	// card (CR 701.40b), including one manifested by manifest dread.
	TurnFaceUpManifestedManaCost
	// TurnFaceUpCloakedManaCost is the mana cost of a cloaked creature card
	// (CR 701.58c). A cloaked permanent is not a manifested permanent.
	TurnFaceUpCloakedManaCost
	// TurnFaceUpDisguiseCost is a disguise cost (CR 702.168d).
	TurnFaceUpDisguiseCost
)

// MorphOrManifestedManaCost reports whether c is a morph cost or a manifested
// creature's mana cost.
func (c TurnFaceUpCost) MorphOrManifestedManaCost() bool {
	return c == TurnFaceUpMorphCost || c == TurnFaceUpManifestedManaCost
}

// Preferences records the player's choices about how to pay optional or
// alternative cost components. It is produced by the Engine's choice layer
// before payment execution and consumed by the planner as a preference hint.
type Preferences struct {
	AlternativeIndex     int
	PhyrexianLifeChoices []bool
	phyrexianIndex       int
	// Threshold component lengths keep flattened selections exact at application.
	tapComponentCounts      []int
	exileComponentCounts    []int
	evidenceComponentCounts []int
	choosePermanentChoices  []id.ID
	SacrificeChoices        []id.ID
	TapChoices              []id.ID
	ReturnChoices           []id.ID
	DiscardChoices          []id.ID
	ExileChoices            []id.ID
	RevealChoices           []id.ID
	EvidenceChoices         []id.ID
	// RemoveCounterChoices lists the counters chosen for an
	// AdditionalRemoveCounterAmong cost, one entry per counter removed, each
	// naming both the permanent and the counter kind. The same permanent and
	// kind may appear multiple times when several such counters are removed.
	RemoveCounterChoices []CounterRemovalChoice
	// SourceCounterKindChoices lists the kinds chosen, one entry per counter
	// removed, for the source's any-kind AdditionalRemoveCounter costs ("remove
	// a counter from this creature"), in cost order.
	SourceCounterKindChoices []counter.Kind
	// StrictReplay selects the strict invalid-preference policy. By default an
	// additional cost whose recorded preference is stale or now illegal falls
	// back to a deterministic legal selection so play continues; under strict
	// replay that fallback is disabled and an unsatisfiable preference rejects
	// the whole payment, so a recorded game replays exactly or not at all. The
	// policy applies uniformly to sacrifice, tap, return, discard, exile,
	// reveal, evidence, and counter-removal preferences.
	StrictReplay bool
	// PhyrexianManaOnly parallels PhyrexianLifeChoices. A true entry marks a
	// Phyrexian symbol the caster announced as a mana payment (CR 601.2b) that
	// no effect lets them pay with life, so it can't be paid with 2 life.
	PhyrexianManaOnly []bool
}

// CounterRemovalChoice names one counter the payer chose to remove for a
// counter-removal cost: a counter of Kind on the permanent with object ID
// Permanent. Recording the kind keeps an any-kind cost's choice exact when the
// permanent carries several kinds (CR 601.2h).
type CounterRemovalChoice struct {
	Permanent id.ID
	Kind      counter.Kind
}

// SpellOptionSummary is a summary of one payable spell cost option for choice presentation.
type SpellOptionSummary struct {
	Index int
	// DeclaredAlternative is the original face's index, not the expanded
	// payment option Index or the index of an alternative granted by a route.
	DeclaredAlternative cost.AlternativeIndex
	Label               string
	ManaCost            *cost.Mana
	AdditionalCosts     []cost.Additional
	CastPermission      SpellCastPermission
	// HarmonizeCreature is present for a Harmonize option; zero means decline.
	HarmonizeCreature opt.V[id.ID]
}

// PreparedSpellCost is an invocation-local immutable total, not a payment plan.
// Resources are selected and checked against live state when it is paid.
type PreparedSpellCost struct {
	Summary SpellOptionSummary
	option  spellCostOption
}

// SpellPaymentResult records the paid costs and casting permission selected by
// the payment plan.
type SpellPaymentResult struct {
	// AlternativeIndex retains the original alternative-cost identity even when
	// optional additional costs expand the presented payment option indices.
	AlternativeIndex       int
	GrantedAlternativeCost cost.Mana
	BuybackPaid            bool
	ConspirePaid           int
	AdditionalCostsPaid    []string
	PaidCostSubjects       []game.PaidCostSubject
	// SacrificedIDs are the object IDs of permanents sacrificed to pay the
	// spell's additional costs, in plan order, so a resolution effect can read a
	// sacrificed permanent's last-known information ("the sacrificed creature's
	// mana value" — Eldritch Evolution, "add mana equal to its mana value" —
	// Burnt Offering). It mirrors AbilityCostPayment.SacrificedIDs.
	SacrificedIDs []id.ID
	// ReturnedAttackerIDs are the object IDs of the unblocked attackers
	// returned to hand to pay a Sneak cost, in plan order, so a sneaked
	// permanent spell can enter attacking the defender a returned attacker
	// was attacking (CR 702.190b).
	ReturnedAttackerIDs []id.ID
	PoolSpend           map[mana.Unit]int
	CastPermission      SpellCastPermission
	HarmonizeCreature   opt.V[id.ID]
	// Sneaked reports that the paid option was a Sneak alternative cost,
	// printed or granted (CR 702.190a).
	Sneaked bool
}

// NextPhyrexianChoice returns the next Phyrexian payment preference, advancing
// the internal cursor. payLife pays 2 life. Otherwise the symbol is paid with
// mana, or with 2 life when no mana can pay it unless manaOnly is set. With no
// preference recorded, or the list exhausted, it prefers mana without manaOnly.
func (p *Preferences) NextPhyrexianChoice() (payLife, manaOnly bool) {
	payLife, manaOnly = p.phyrexianChoiceAt(0)
	if p != nil {
		p.phyrexianIndex++
	}
	return payLife, manaOnly
}

// phyrexianChoiceAt returns the Phyrexian payment preference offset symbols
// after the next one, without advancing the cursor.
func (p *Preferences) phyrexianChoiceAt(offset int) (payLife, manaOnly bool) {
	if p == nil {
		return false, false
	}
	index := p.phyrexianIndex + offset
	if index >= len(p.PhyrexianLifeChoices) {
		return false, false
	}
	return p.PhyrexianLifeChoices[index], index < len(p.PhyrexianManaOnly) && p.PhyrexianManaOnly[index]
}

// withPhyrexianChoices returns a copy of p whose Phyrexian payment preferences
// are only those at the given offsets after the next one, in order, for a cost
// from which the other Phyrexian symbols were removed.
func (p *Preferences) withPhyrexianChoices(offsets []int) *Preferences {
	clone := clonePreferences(p)
	if clone == nil {
		return nil
	}
	clone.PhyrexianLifeChoices = nil
	clone.PhyrexianManaOnly = nil
	clone.phyrexianIndex = 0
	for _, offset := range offsets {
		index := p.phyrexianIndex + offset
		if index >= len(p.PhyrexianLifeChoices) {
			break
		}
		clone.PhyrexianLifeChoices = append(clone.PhyrexianLifeChoices, p.PhyrexianLifeChoices[index])
		clone.PhyrexianManaOnly = append(clone.PhyrexianManaOnly, index < len(p.PhyrexianManaOnly) && p.PhyrexianManaOnly[index])
	}
	return clone
}

func clonePreferences(prefs *Preferences) *Preferences {
	if prefs == nil {
		return nil
	}
	return &Preferences{
		AlternativeIndex:         prefs.AlternativeIndex,
		PhyrexianLifeChoices:     append([]bool(nil), prefs.PhyrexianLifeChoices...),
		PhyrexianManaOnly:        append([]bool(nil), prefs.PhyrexianManaOnly...),
		phyrexianIndex:           prefs.phyrexianIndex,
		tapComponentCounts:       append([]int(nil), prefs.tapComponentCounts...),
		exileComponentCounts:     append([]int(nil), prefs.exileComponentCounts...),
		evidenceComponentCounts:  append([]int(nil), prefs.evidenceComponentCounts...),
		choosePermanentChoices:   append([]id.ID(nil), prefs.choosePermanentChoices...),
		SacrificeChoices:         append([]id.ID(nil), prefs.SacrificeChoices...),
		TapChoices:               append([]id.ID(nil), prefs.TapChoices...),
		ReturnChoices:            append([]id.ID(nil), prefs.ReturnChoices...),
		DiscardChoices:           append([]id.ID(nil), prefs.DiscardChoices...),
		ExileChoices:             append([]id.ID(nil), prefs.ExileChoices...),
		RevealChoices:            append([]id.ID(nil), prefs.RevealChoices...),
		EvidenceChoices:          append([]id.ID(nil), prefs.EvidenceChoices...),
		RemoveCounterChoices:     append([]CounterRemovalChoice(nil), prefs.RemoveCounterChoices...),
		SourceCounterKindChoices: append([]counter.Kind(nil), prefs.SourceCounterKindChoices...),
		StrictReplay:             prefs.StrictReplay,
	}
}
