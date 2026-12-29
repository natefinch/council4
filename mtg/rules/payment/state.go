// Package payment contains the payment planner — the rules logic for
// building, validating, and applying spell, ability, and generic mana costs.
// It is a deep module under mtg/rules that holds all payment behavior while
// keeping mana-source selection, additional-cost matching, and plan application
// private. Callers in mtg/rules access it through mtg/rules/payment_orchestrator.go.
package payment

import (
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// State is the adapter interface that the payment planner requires from the
// rules engine. It exposes the game queries and mutations that involve
// rules-specific logic (continuous effects, event emission, zone transitions).
// Implementations in mtg/rules wrap *game.Game and the relevant rules helpers.
// An adapter may implement BeginPaymentRead() func() to scope derived read
// caches to Complete/Options. Its closer runs before Apply mutates the world.
type State interface {
	stateQueries
	statePermanentQueries
	stateAbilityQueries
	stateMutations
}

//nolint:interfacebloat // The payment planner needs one read-only adapter surface for all rules-derived game-state queries.
type stateQueries interface {
	// Player returns the payment-eligible player, or false if the player is
	// invalid or eliminated.
	Player(playerID game.PlayerID) (*game.Player, bool)

	// CanPayLife reports whether the player may currently pay life.
	CanPayLife(playerID game.PlayerID) bool

	// CanHaveOpponentsGainLife reports whether all remaining opponents can
	// gain life, before any replacement effects are applied.
	CanHaveOpponentsGainLife(playerID game.PlayerID) bool

	// PayLifeForManaColor reports whether an active rule effect lets the player
	// pay 2 life rather than a mana of color c for each such colored symbol in a
	// cost ("For each {B} in a cost, you may pay 2 life rather than pay that
	// mana.", K'rrik). It makes matching colored symbols payable like Phyrexian
	// symbols of that color.
	PayLifeForManaColor(playerID game.PlayerID, c mana.Color) bool

	// ManaProductionMultiplier returns the factor by which mana produced when
	// playerID taps a permanent for mana is scaled, the product of all active
	// RuleEffectManaProductionMultiplier effects the player controls ("If you tap
	// a permanent for mana, it produces twice as much of that mana instead.", Mana
	// Reflection; Nyxbloom Ancient). It returns 1 when no such effect applies.
	ManaProductionMultiplier(playerID game.PlayerID) int

	// ActivateAbilitiesAsThoughHaste reports whether an active rule effect lets
	// playerID activate abilities of creatures they control as though those
	// creatures had haste ("You may activate abilities of creatures you control as
	// though those creatures had haste.", Thousand-Year Elixir). When it does, a
	// summoning-sick creature the player controls may still pay a {T} or {Q} cost
	// in one of its own activated abilities (CR 302.6, 702.10c).
	ActivateAbilitiesAsThoughHaste(playerID game.PlayerID) bool

	// ActivePlayer returns the player whose turn it currently is.
	ActivePlayer() game.PlayerID

	// OpponentLostLifeThisTurn reports whether any opponent of playerID has lost
	// life so far this turn, backing the Spectacle alternative-cost condition.
	OpponentLostLifeThisTurn(playerID game.PlayerID) bool

	// OpponentGainedLifeThisTurn reports whether any opponent of playerID has
	// gained life so far this turn, backing the "If an opponent gained life this
	// turn," mana-only alternative-cost condition (Needlebite Trap).
	OpponentGainedLifeThisTurn(playerID game.PlayerID) bool

	// AttackingCreatureCount returns the number of creatures currently declared
	// as attackers, backing the "If N or more creatures are attacking," mana-only
	// alternative-cost condition (Lethargy Trap, Arrow Volley Trap, Pitfall Trap).
	AttackingCreatureCount() int

	// OpponentCastSpellsThisTurn reports whether some single opponent of playerID
	// has cast at least count spells so far this turn, backing the "If an opponent
	// cast three or more spells this turn," mana-only alternative-cost condition
	// (Mindbreak Trap). The threshold is met per opponent — never by summing casts
	// across opponents — so it holds only when one opponent's own current-turn
	// cast count reaches count.
	OpponentCastSpellsThisTurn(playerID game.PlayerID, count int) bool

	// YourTeamCastSpellThisTurn reports whether playerID or a teammate has
	// already cast a spell this turn, backing the Surge alternative cost.
	YourTeamCastSpellThisTurn(playerID game.PlayerID) bool

	// FreerunningAvailable reports whether a creature dealt qualifying combat
	// damage to a player while under playerID's control this turn.
	FreerunningAvailable(playerID game.PlayerID) bool

	// AdditionalDynamicAmountValue resolves a rules-derived additional-cost
	// amount against live game state.
	AdditionalDynamicAmountValue(playerID game.PlayerID, kind cost.AdditionalDynamicAmount) int

	// Battlefield returns all permanents in deterministic iteration order.
	Battlefield() []*game.Permanent

	// EffectiveController returns the player who controls the permanent,
	// accounting for continuous-effect control changes.
	EffectiveController(p *game.Permanent) game.PlayerID

	// PermanentCantBeSacrificed checks live prohibitions on choosing p for a
	// sacrifice cost.
	PermanentCantBeSacrificed(p *game.Permanent) bool

	// PermanentCardDef returns the card definition for a permanent.
	PermanentCardDef(p *game.Permanent) (*game.CardDef, bool)

	// PermanentByObjectID looks up a permanent by its object ID.
	PermanentByObjectID(objectID id.ID) (*game.Permanent, bool)

	// PermanentPower returns the permanent's effective power, accounting for
	// counters and continuous power-modifying effects.
	PermanentPower(p *game.Permanent) int

	// IsCommanderPermanent reports whether a permanent contains a modeled
	// commander card.
	IsCommanderPermanent(p *game.Permanent) bool

	// CardInstance returns the card instance for a card ID.
	CardInstance(cardID id.ID) (*game.CardInstance, bool)

	// CardFace returns the requested face of a card instance, falling back to
	// the base definition when the face does not exist.
	CardFace(card *game.CardInstance, face game.FaceIndex) *game.CardDef

	// SpellCharacteristics returns card as the spell playerID is casting
	// presents itself while its costs are paid (CR 601.2h): its own
	// characteristic-defining abilities, a bestowed cast (CR 702.103b) and
	// type-changing effects that apply to that player's spells and, when the
	// spell is the card cardID, to cards its owner owns that aren't on the
	// battlefield (CR 112.1). cardID is 0 for a copy, which isn't a card
	// (CR 707.10). Restricted mana tests these effective characteristics. card
	// is never mutated.
	SpellCharacteristics(playerID game.PlayerID, cardID id.ID, card *game.CardDef, bestowed bool) *game.CardDef

	// CardMatchesSelection reports whether the card instance, read as the card
	// it is in its current zone, satisfies the selection. The read is of the real
	// instance, so the card's own characteristic-defining abilities, its
	// counters and type-changing effects that apply to cards its owner owns
	// outside the battlefield ("creature cards you own that aren't on the
	// battlefield are the chosen type") count. The planner uses it so an
	// additional card cost (discard/exile/reveal) tests the same eligibility
	// predicate as the choice layer.
	CardMatchesSelection(card *game.CardInstance, sel game.Selection) bool

	// GraveyardCastGrantedAlternatives returns the alternative costs that active
	// rule effects grant for casting cardID as the given card face from
	// playerID's graveyard. The planner merges them with the card's printed
	// alternatives so a granted graveyard cast enumerates and pays exactly like
	// a native one; it returns nil when no grant applies.
	GraveyardCastGrantedAlternatives(playerID game.PlayerID, cardID id.ID, card *game.CardDef) []cost.Alternative

	// StaticSpellAlternativeManaCosts returns the fixed mana alternatives
	// granted to the caster by effective battlefield static abilities.
	StaticSpellAlternativeManaCosts(playerID game.PlayerID) []cost.Mana
}

type statePermanentQueries interface {
	// PermanentHasKeyword reads the final keyword state after all layers.
	PermanentHasKeyword(p *game.Permanent, keyword game.Keyword) bool

	// PermanentHasType reports whether the permanent currently has the given
	// card type, accounting for continuous type-changing effects.
	PermanentHasType(p *game.Permanent, t types.Card) bool

	// PermanentSummoningSick reports whether the permanent's current controller
	// has not controlled it continuously since their most recent turn began
	// (CR 302.6), including an unsettled control change.
	PermanentSummoningSick(p *game.Permanent) bool

	// PermanentHasSupertype reports whether the permanent has the given supertype.
	PermanentHasSupertype(p *game.Permanent, s types.Super) bool

	// PermanentHasSubtype reports whether the permanent currently has the given subtype.
	PermanentHasSubtype(p *game.Permanent, s types.Sub) bool

	// PermanentEffectiveColors returns the effective colors of the permanent.
	PermanentEffectiveColors(p *game.Permanent) []color.Color

	// PermanentMatchesSelection reports whether the permanent satisfies the
	// selection's characteristic predicates, evaluated against live continuous
	// effects. The planner uses it so additional-cost candidate filtering matches
	// the choice layer's eligible set exactly.
	PermanentMatchesSelection(p *game.Permanent, sel game.Selection) bool
}

type stateAbilityQueries interface {
	// PermanentEffectiveAbilities returns the permanent's abilities in canonical
	// index order, including abilities from merged components.
	PermanentEffectiveAbilities(p *game.Permanent) []game.Ability

	// ActivationConditionSatisfied reports whether an activated ability's
	// non-timing activation restriction is satisfied.
	ActivationConditionSatisfied(playerID game.PlayerID, permanent *game.Permanent, condition opt.V[game.Condition]) bool

	// ManaAbilityTimingAllowed reports whether timing and per-turn restrictions
	// allow the mana ability to be activated.
	ManaAbilityTimingAllowed(playerID game.PlayerID, permanent *game.Permanent, abilityIndex int, timing game.TimingRestriction) bool

	// CostModifiersForSpell returns all applicable cost modifiers for a spell
	// being cast by the given player from the given zone. This includes global
	// game modifiers, commander tax, and static rule-effect modifiers. targets
	// carries the spell's chosen targets so target-dependent modifiers ("Spells
	// that target this creature cost {N} more to cast.") can match. bargained
	// reports whether the cast is on the spell's Bargain branch (CR 702.166), so
	// a "this spell costs {N} less to cast if it's bargained" self reduction can
	// apply on that branch alone. bestowed marks a Bestow cast (CR 702.103b) so
	// type/subtype-filtered modifiers match on the spell's transformed Aura
	// characteristics rather than its printed ones.
	CostModifiersForSpell(playerID game.PlayerID, card *game.CardDef, cardID id.ID, sourceZone zone.Type, targets []game.Target, bargained, bestowed bool) []game.CostModifier

	// SpellHasGrantedKeyword reports whether an active rule effect grants keyword
	// to the spell playerID is casting from sourceZone, in addition to any
	// keyword the card carries natively ("Nonartifact spells you cast have
	// improvise.", Inspiring Statuary; "The next spell you cast this turn has
	// improvise.", Archway of Innovation). It lets the payment planner honor a
	// granted cost-affecting keyword (Improvise) while building cost options,
	// before costs are paid. The one-shot next-spell grant stays active here and
	// is consumed only when a matching spell is actually cast.
	SpellHasGrantedKeyword(playerID game.PlayerID, card *game.CardDef, cardID id.ID, sourceZone zone.Type, keyword game.Keyword) bool
}

//nolint:interfacebloat // Payment plans need one adapter surface for all atomic game-state mutations.
type stateMutations interface {
	// PaySacrificeSubject performs the same actual payment as SacrificePermanent,
	// capturing characteristics immediately before the move.
	// PayRandomDiscardSubjects captures the actual random selection.
	PaySacrificeSubject(p *game.Permanent, key string) (game.PaidCostSubject, bool)
	PayRandomDiscardSubjects(playerID game.PlayerID, keys []string) ([]game.PaidCostSubject, bool)

	// PayDiscards discards every chosen card of one discard cost component from
	// the player's hand as a single simultaneous discard (CR 101.4, CR 701.9a);
	// separate cost components are separate discards (CR 601.2h). Each card's
	// replacement or commander choice is decided while every card is still in
	// hand, then all move sharing one simultaneous cohort. keys parallels cardIDs;
	// a nonempty key captures that card's paid-cost subject before any card moves.
	// It returns the captured subjects in cardIDs order and whether every card
	// was discarded.
	PayDiscards(playerID game.PlayerID, cardIDs []id.ID, keys []string) ([]game.PaidCostSubject, bool)

	// SetTapped sets the tapped state of a permanent and emits the appropriate
	// tapped/untapped event.
	SetTapped(p *game.Permanent, tapped bool)

	// SetTappedForMana taps a permanent to pay a mana ability's cost, recording
	// tapped-for-mana provenance on the emitted event.
	SetTappedForMana(p *game.Permanent)

	// RecordManaProduced emits the authoritative "an ability added mana" event
	// (EventManaProduced) for a mana ability activated during payment that added
	// amount mana of color c to recipient's pool. isLand is captured before any
	// sacrifice so a sacrifice-for-mana land still reports it was a land, and
	// tappedForMana records whether the source tapped to produce the mana.
	RecordManaProduced(source *game.Permanent, recipient game.PlayerID, isLand bool, c mana.Color, amount int, tappedForMana bool)

	// RecordManaAbilityUse records a restricted mana ability activation.
	RecordManaAbilityUse(p *game.Permanent, abilityIndex int, timing game.TimingRestriction)

	// RemoveCounters has playerID remove exactly amount counters of kind from a
	// permanent, publishing the removal.
	RemoveCounters(playerID game.PlayerID, p *game.Permanent, kind counter.Kind, amount int) bool

	// AddCounters pays a counter placement cost. A replacement can change the
	// amount, including reducing it to zero without making payment fail.
	AddCounters(playerID game.PlayerID, p *game.Permanent, kind counter.Kind, amount int) bool

	// ExertPermanent has playerID exert a permanent: it won't untap during that
	// player's next untap step (CR 701.43a).
	ExertPermanent(playerID game.PlayerID, p *game.Permanent) bool

	// MillCards moves up to amount cards from the player's library to their graveyard.
	MillCards(playerID game.PlayerID, amount int)

	// LoseLife applies life loss to a player, including any applicable
	// replacement effects.
	LoseLife(playerID game.PlayerID, amount int)

	// HaveOpponentsGainLife applies one simultaneous life-gain payment.
	HaveOpponentsGainLife(playerID game.PlayerID, amount int)

	// SetPlayerEnergyCounters sets a player's energy counter total.
	SetPlayerEnergyCounters(playerID game.PlayerID, amount int) bool

	// ExileForDelve moves a graveyard card to exile as part of paying delve.
	ExileForDelve(playerID game.PlayerID, cardID id.ID) bool

	// EmitCardReveal records that a card was revealed from a zone while paying a cost.
	EmitCardReveal(playerID game.PlayerID, sourceCardID, cardID id.ID, from zone.Type)

	// MovePermanentToZone moves a permanent to the destination zone,
	// handling detach, zone-change events, and token cleanup.
	MovePermanentToZone(p *game.Permanent, dest zone.Type) bool

	// ExileMaterials moves one prevalidated additional-cost selection as a
	// batch, even when it contains both permanents and graveyard cards.
	ExileMaterials(playerID game.PlayerID, permanents []*game.Permanent, graveyardCards []id.ID)

	// SacrificePermanent moves a permanent to its graveyard as a sacrifice and
	// emits the corresponding sacrifice and zone-change events.
	SacrificePermanent(p *game.Permanent) bool

	// DiscardAtRandom discards exactly amount cards chosen uniformly at random
	// from the player's hand as a single simultaneous batch (CR 701.9a),
	// emitting the appropriate discard and zone-change events. It returns false
	// when the player's hand holds fewer than amount cards.
	DiscardAtRandom(playerID game.PlayerID, amount int) bool

	// MoveCard moves a non-battlefield card between zones and emits a zone-change event.
	MoveCard(playerID game.PlayerID, cardID id.ID, from zone.Type, to zone.Type) bool
}
