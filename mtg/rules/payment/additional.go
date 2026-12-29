package payment

import (
	"fmt"
	"slices"

	"github.com/natefinch/council4/mtg/game/zone"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
)

type additionalCostPlan struct {
	player          game.PlayerID
	sourceCardID    id.ID
	paid            []string
	sacrifices      []*game.Permanent
	permanentsToTap []*game.Permanent
	manaExcluded    []*game.Permanent
	returnsToHand   []returnToHand
	exilePermanents []*game.Permanent
	materialExiles  []materialExile
	exertSource     *game.Permanent
	millAmount      int
	discards        []id.ID
	// discardBatches partitions discards by cost component. Each component's
	// cards are discarded simultaneously, but separate costs remain separate
	// discard actions (CR 601.2h, CR 701.9a).
	discardBatches [][]id.ID
	// randomDiscardAmount totals the cards to discard at random for
	// AdditionalDiscard costs marked Random. The specific cards are not chosen
	// during planning; the rules layer selects them uniformly at random when
	// the plan is applied.
	randomDiscardAmount  int
	randomDiscardBatches [][]string
	exiles               []cardZoneSelection
	reveals              []cardZoneSelection
	chosenPermanents     []chosenPermanent
	evidence             []evidencePayment
	lifePaid             int
	opponentLifeGains    []int // one simultaneous batch per cost component
	energyPaid           int
	untapSource          *game.Permanent
	counterRemovals      []counterRemoval
	counterAdds          []counterPlacement
	subjects             []costSubjectSelection
}

type counterRemoval struct {
	source *game.Permanent
	kind   counter.Kind
	amount int
	// all removes every counter of kind the source has as the cost is paid,
	// which may differ from the planned amount and may be zero.
	all bool
	// chosen distinguishes a fixed payment selected by count from a printed
	// fixed amount or remove-all.
	chosen bool
	// key publishes the actually removed count as a PaidCostCounterRemoval.
	key string
}

func (r counterRemoval) subject(amount int) game.PaidCostSubject {
	return game.PaidCostSubject{Key: r.key, Kind: game.PaidCostCounterRemoval, Amount: amount}
}

type counterPlacement struct {
	recipient *game.Permanent
	kind      counter.Kind
	amount    int
	filter    *objectCostChoice // nil for source-bound costs
}

type returnToHand struct {
	permanent  *game.Permanent
	additional cost.Additional
}

type chosenPermanent struct {
	object id.ID
	filter objectCostChoice
}

type cardZoneSelection struct {
	cardID id.ID
	zone   zone.Type
}

type evidencePayment struct {
	cards     []cardZoneSelection
	threshold int
}

// preferenceFallbackAllowed reports whether an additional cost whose recorded
// preference is stale or now illegal may fall back to a deterministic legal
// selection instead of rejecting the payment. Fallback is permitted only when
// the player actually supplied a preference for this cost (hadPreference) — a
// player who supplied none already received the deterministic plan, so there is
// nothing to recover from — and only when strict replay is not demanded. Under
// strict replay an unsatisfiable preference rejects the payment so a recorded
// game replays exactly or not at all. This is the one invalid-preference policy
// applied uniformly across sacrifice, tap, return, discard, exile, reveal,
// evidence, and counter removal.
func preferenceFallbackAllowed(prefs *Preferences, hadPreference bool) bool {
	return hadPreference && !prefs.StrictReplay
}

// withCastingReserved adds the card being cast (castingCardID, or nothing when
// zero) to a card-cost's reserved set of already-committed cards, so a
// hand/graveyard card cost never selects it. A spell moves from its zone to the
// stack as the first step of being cast (CR 601.2a), before its costs are paid,
// so it cannot itself pay a card cost drawn from that zone — even though it is
// still in the zone when this plan is built to check the cast's legality. Passing
// zero (every ability activation, whose source object does not move) leaves the
// reserved set unchanged.
func withCastingReserved(reserved []id.ID, castingCardID id.ID) []id.ID {
	if castingCardID == 0 {
		return reserved
	}
	return append(append([]id.ID(nil), reserved...), castingCardID)
}

// withCastingReservedSelections is withCastingReserved for the card-zone
// selection form used by exile, evidence, and reveal costs.
func withCastingReservedSelections(reserved []cardZoneSelection, castingCardID id.ID, z zone.Type) []cardZoneSelection {
	if castingCardID == 0 {
		return reserved
	}
	return append(append([]cardZoneSelection(nil), reserved...), cardZoneSelection{cardID: castingCardID, zone: z})
}

//nolint:maintidx // Centralized cost dispatch keeps cross-cost reservation checks in one place.
func buildSelectedAdditionalCostPlan(s State, playerID game.PlayerID, costs []cost.Additional, xValue int, prefs *Preferences, source *game.Permanent, sourceCardID id.ID, sourceZone zone.Type, castingCardID id.ID, tapReservations ...*game.Permanent) (additionalCostPlan, bool) {
	if costsHaveChoiceGroup(costs) {
		concrete, ok := resolveAdditionalCostChoices(s, playerID, costs, xValue, prefs, source, sourceCardID, sourceZone, castingCardID, tapReservations...)
		if !ok {
			return additionalCostPlan{player: playerID, sourceCardID: sourceCardID}, false
		}
		return buildAdditionalCostPlanForCosts(s, playerID, concrete, xValue, prefs, source, sourceCardID, sourceZone, castingCardID, tapReservations...)
	}
	// Pay fixed removals before "remove all", which can legally remove zero.
	// Otherwise an earlier remove-all component can consume a later one's
	// required counters even though the complete payment exists (CR 601.2h).
	costs = slices.Clone(costs)
	slices.SortStableFunc(costs, func(a, b cost.Additional) int {
		if a.RemoveAll == b.RemoveAll {
			return 0
		}
		if a.RemoveAll {
			return 1
		}
		return -1
	})
	plan := additionalCostPlan{player: playerID, sourceCardID: sourceCardID}
	reservedTapPermanents := append([]*game.Permanent(nil), tapReservations...)
	if source != nil && hasTapCostOf(costs) {
		reservedTapPermanents = append(reservedTapPermanents, source)
	}
	// Each sacrifice, tap and return selection leaves the later ones payable
	// with distinct permanents instead of greedily taking a permanent only a
	// later cost can use (CR 601.2h).
	tapReserved := reservedPermanentIDs(reservedTapPermanents)
	laterPermanentCosts := func(i int) []permanentCostSlot {
		return permanentCostSlots(s, playerID, costs[i+1:], xValue, source, sourceCardID, tapReserved)
	}
	for i, additional := range costs {
		amount := additionalCostAmountIn(s, playerID, additional, xValue)
		if amount < 0 {
			return plan, false
		}
		switch additional.Kind {
		case cost.AdditionalUnknown:
			if additional.Text == "" {
				continue
			}
			return plan, false
		case cost.AdditionalTap:
			continue
		case cost.AdditionalUntap:
			if amount != 1 ||
				source == nil ||
				s.EffectiveController(source) != playerID ||
				!canUntapForAbility(s, source) ||
				plan.untapSource != nil {
				return plan, false
			}
			plan.untapSource = source
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalRemoveCounter:
			if source == nil || s.EffectiveController(source) != playerID ||
				additional.RemoveAll && additional.AnyCounterKind {
				return plan, false
			}
			if additional.AnyCounterKind {
				if amount == 0 && !additional.AmountAtLeastOne {
					plan.paid = append(plan.paid, AdditionalCostText(additional))
					continue
				}
				removals, ok := planRemoveAnyCounterFromSource(source, amount, plan.counterRemovals, prefs)
				if !ok {
					return plan, false
				}
				plan.counterRemovals = append(plan.counterRemovals, removals...)
				plan.paid = append(plan.paid, AdditionalCostText(additional))
				continue
			}
			if additional.RemoveAll && (!additional.CounterKind.Valid() || additional.CounterKind.PlayerOnly()) {
				return plan, false
			}
			planned := 0
			for _, removal := range plan.counterRemovals {
				if removal.source == source && removal.kind == additional.CounterKind {
					planned += removal.amount
				}
			}
			if additional.RemoveAll {
				amount = max(source.Counters.Get(additional.CounterKind)-planned, 0)
			} else if additional.ChooseCounterCount {
				// The completion search already selected this concrete amount.
				amount = additional.Amount
			}
			if amount > source.Counters.Get(additional.CounterKind)-planned {
				return plan, false
			}
			plan.counterRemovals = append(plan.counterRemovals, counterRemoval{
				source: source,
				kind:   additional.CounterKind,
				amount: amount,
				all:    additional.RemoveAll,
				chosen: additional.ChooseCounterCount,
				key:    additional.SubjectKey,
			})
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalRemoveCounterAmong:
			if amount == 0 && additional.AmountFromX && !additional.AmountAtLeastOne {
				plan.paid = append(plan.paid, AdditionalCostText(additional))
				continue
			}
			if amount <= 0 {
				return plan, false
			}
			removals, ok := planRemoveCounterAmong(s, playerID, additional, amount, plan.counterRemovals, prefs)
			if !ok {
				return plan, false
			}
			plan.counterRemovals = append(plan.counterRemovals, removals...)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalExert:
			if amount != 1 ||
				source == nil ||
				s.EffectiveController(source) != playerID ||
				plan.exertSource != nil {
				return plan, false
			}
			plan.exertSource = source
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalMill:
			plan.millAmount += amount
			player, ok := s.Player(playerID)
			if !ok || player.Library.Size() < plan.millAmount {
				return plan, false
			}
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalPutCounter, cost.AdditionalPutCounterOnPermanent:
			if amount <= 0 || !additional.CounterKind.Valid() || additional.CounterKind.PlayerOnly() {
				return plan, false
			}
			placement := counterPlacement{recipient: source, kind: additional.CounterKind, amount: amount}
			if additional.Kind == cost.AdditionalPutCounterOnPermanent {
				filter, ok := objectCostChoiceForCost(additional)
				if !ok {
					return plan, false
				}
				chosen := choosePermanentsForCost(s, playerID, filter, 1, source, prefs)
				if len(chosen) != 1 {
					return plan, false
				}
				placement.recipient, _ = s.PermanentByObjectID(chosen[0])
				placement.filter = &filter
			}
			if placement.recipient == nil || s.EffectiveController(placement.recipient) != playerID {
				return plan, false
			}
			plan.counterAdds = append(plan.counterAdds, placement)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalCollectEvidence:
			if amount <= 0 {
				return plan, false
			}
			hadPreference := prefs != nil && len(prefs.EvidenceChoices) > 0
			reserved := withCastingReservedSelections(plannedEvidenceCards(plan), castingCardID, sourceZone)
			chosen := preferredEvidenceCards(s, playerID, amount, reserved, costs[i+1:], xValue, sourceCardID, sourceZone, prefs)
			if len(chosen) == 0 && preferenceFallbackAllowed(prefs, hadPreference) {
				chosen = chooseEvidenceCards(s, playerID, amount, reserved, costs[i+1:], xValue, sourceCardID, sourceZone)
			}
			if len(chosen) == 0 {
				return plan, false
			}
			plan.evidence = append(plan.evidence, evidencePayment{cards: chosen, threshold: amount})
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalSacrifice:
			hadPreference := prefs != nil && len(prefs.SacrificeChoices) > 0
			later := laterPermanentCosts(i)
			chosen := preferredSacrificePermanents(s, playerID, additional, amount, plannedBattlefieldCosts(plan), prefs, source, later...)
			if len(chosen) != amount && preferenceFallbackAllowed(prefs, hadPreference) {
				chosen = chooseSacrificePermanents(s, playerID, additional, amount, plannedBattlefieldCosts(plan), source, later...)
			}
			if len(chosen) != amount {
				return plan, false
			}
			plan.sacrifices = append(plan.sacrifices, chosen...)
			plan.recordSacrificeSubjects(additional.SubjectKey, chosen)
			excludeStateConstrainedManaSources(&plan, additional, chosen...)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalTapPermanents:
			if additional.TotalPowerAtLeast > 0 {
				hadPreference := prefs != nil && len(prefs.TapChoices) > 0
				chosen := preferredTapPermanentsTotalPower(s, playerID, additional, reservedTapPermanents, source, prefs)
				if len(chosen) == 0 && preferenceFallbackAllowed(prefs, hadPreference) {
					chosen = chooseTapPermanentsTotalPower(s, playerID, additional, reservedTapPermanents, source)
				}
				if len(chosen) == 0 {
					return plan, false
				}
				plan.permanentsToTap = append(plan.permanentsToTap, chosen...)
				reservedTapPermanents = append(reservedTapPermanents, chosen...)
				plan.paid = append(plan.paid, AdditionalCostText(additional))
				continue
			}
			hadPreference := prefs != nil && len(prefs.TapChoices) > 0
			later := laterPermanentCosts(i)
			chosen := preferredTapPermanents(s, playerID, additional, amount, reservedTapPermanents, prefs, later...)
			if len(chosen) != amount && preferenceFallbackAllowed(prefs, hadPreference) {
				chosen = chooseTapPermanents(s, playerID, additional, amount, reservedTapPermanents, later...)
			}
			if len(chosen) != amount {
				return plan, false
			}
			plan.permanentsToTap = append(plan.permanentsToTap, chosen...)
			reservedTapPermanents = append(reservedTapPermanents, chosen...)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalReturnToHand, cost.AdditionalReturnUnblockedAttacker:
			// A source-excluding ("another") return cost drops the ability's own
			// source permanent. Activated-ability payments carry the source
			// directly; resolution payments (GenericRequest) carry only the source
			// card ID, so resolve it to the source's battlefield permanent when
			// needed so ExcludeSource can match by object ID.
			returnSource := returnCostSource(s, additional, source, sourceCardID)
			hadPreference := prefs != nil && len(prefs.ReturnChoices) > 0
			later := laterPermanentCosts(i)
			chosen := preferredReturnPermanents(s, playerID, additional, amount, plannedBattlefieldCosts(plan), prefs, returnSource, later...)
			if len(chosen) != amount && preferenceFallbackAllowed(prefs, hadPreference) {
				chosen = chooseReturnPermanents(s, playerID, additional, amount, plannedBattlefieldCosts(plan), returnSource, later...)
			}
			if len(chosen) != amount {
				return plan, false
			}
			for _, permanent := range chosen {
				plan.returnsToHand = append(plan.returnsToHand, returnToHand{
					permanent:  permanent,
					additional: additional,
				})
			}
			excludeStateConstrainedManaSources(&plan, additional, chosen...)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalSacrificeSource:
			sacrificeSource := source
			if amount != 1 ||
				sacrificeSource == nil ||
				!permanentIsCurrent(s, sacrificeSource) ||
				permanentsInclude(plannedBattlefieldCosts(plan), sacrificeSource) ||
				s.EffectiveController(sacrificeSource) != playerID ||
				!additionalCostMatchesPermanent(s, sacrificeSource, additional) {
				return plan, false
			}
			plan.sacrifices = append(plan.sacrifices, sacrificeSource)
			plan.recordSacrificeSubjects(additional.SubjectKey, []*game.Permanent{sacrificeSource})
			excludeStateConstrainedManaSources(&plan, additional, sacrificeSource)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalDiscard:
			if additional.Random {
				player, ok := s.Player(playerID)
				if !ok {
					return plan, false
				}
				available := player.Hand.Size() - len(plan.discards) - plan.randomDiscardAmount
				if castingCardID != 0 && player.Hand.Contains(castingCardID) {
					// A spell being cast has left the hand for the stack (CR 601.2a),
					// so it is not among the cards available to discard at random.
					available--
				}
				if available < amount {
					return plan, false
				}
				plan.randomDiscardAmount += amount
				keys := make([]string, amount)
				for i := range keys {
					keys[i] = additional.SubjectKey
				}
				plan.randomDiscardBatches = append(plan.randomDiscardBatches, keys)
				plan.subjects = append(plan.subjects, costSubjectSelection{
					key: additional.SubjectKey, kind: game.PaidCostDiscard, random: true, amount: amount,
				})
				plan.paid = append(plan.paid, AdditionalCostText(additional))
				continue
			}
			hadPreference := prefs != nil && len(prefs.DiscardChoices) > 0
			reserved := withCastingReserved(plan.discards, castingCardID)
			chosen := preferredDiscardCards(s, playerID, additional, amount, reserved, prefs)
			if len(chosen) != amount && preferenceFallbackAllowed(prefs, hadPreference) {
				chosen = chooseDiscardCards(s, playerID, additional, amount, reserved)
			}
			if len(chosen) != amount {
				return plan, false
			}
			plan.discards = append(plan.discards, chosen...)
			plan.discardBatches = append(plan.discardBatches, chosen)
			plan.recordDiscardSubjects(additional.SubjectKey, chosen)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalPayLife:
			player, ok := s.Player(playerID)
			if !ok || amount > 0 && !s.CanPayLife(playerID) || player.Life < plan.lifePaid+amount {
				return plan, false
			}
			plan.lifePaid += amount
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalOpponentsGainLife:
			if amount > 0 {
				if !s.CanHaveOpponentsGainLife(playerID) {
					return plan, false
				}
				plan.opponentLifeGains = append(plan.opponentLifeGains, amount)
			}
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalEnergy:
			player, ok := s.Player(playerID)
			if !ok || player.EnergyCounters < plan.energyPaid+amount {
				return plan, false
			}
			plan.energyPaid += amount
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalExile:
			if additional.Source == zone.Battlefield {
				if !planMaterialExile(s, &plan, additional, amount, source, prefs) {
					return plan, false
				}
				plan.paid = append(plan.paid, AdditionalCostText(additional))
				continue
			}
			hadPreference := prefs != nil && len(prefs.ExileChoices) > 0
			reserved := withCastingReservedSelections(plannedEvidenceCards(plan), castingCardID, sourceZone)
			if additional.TotalManaValueAtLeast > 0 {
				chosen := preferredThresholdExileCards(s, playerID, additional, reserved, costs[i+1:], xValue, sourceCardID, sourceZone, prefs)
				if len(chosen) == 0 && preferenceFallbackAllowed(prefs, hadPreference) {
					chosen = chooseThresholdExileCards(s, playerID, additional, reserved, costs[i+1:], xValue, sourceCardID, sourceZone)
				}
				if len(chosen) == 0 {
					return plan, false
				}
				plan.exiles = append(plan.exiles, chosen...)
				plan.paid = append(plan.paid, AdditionalCostText(additional))
				continue
			}
			chosen := preferredExileCards(s, playerID, additional, amount, reserved, costs[i+1:], xValue, sourceCardID, sourceZone, prefs)
			if len(chosen) != amount && preferenceFallbackAllowed(prefs, hadPreference) {
				chosen = chooseExileCards(s, playerID, additional, amount, reserved, costs[i+1:], xValue, sourceCardID, sourceZone)
			}
			if len(chosen) != amount {
				return plan, false
			}
			plan.exiles = append(plan.exiles, chosen...)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalReveal:
			if amount == 0 {
				plan.paid = append(plan.paid, AdditionalCostText(additional))
				continue
			}
			hadPreference := prefs != nil && len(prefs.RevealChoices) > 0
			reserved := withCastingReservedSelections(nil, castingCardID, sourceZone)
			chosen := preferredRevealCards(s, playerID, additional, amount, reserved, prefs)
			if len(chosen) != amount && preferenceFallbackAllowed(prefs, hadPreference) {
				chosen = chooseRevealCards(s, playerID, additional, amount, reserved)
			}
			if len(chosen) != amount {
				return plan, false
			}
			plan.reveals = append(plan.reveals, chosen...)
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalChoosePermanent:
			filter, ok := objectCostChoiceForCost(additional)
			if !ok {
				return plan, false
			}
			chosen := choosePermanentsForCost(s, playerID, filter, amount, source, prefs)
			if len(chosen) != amount {
				return plan, false
			}
			for _, object := range chosen {
				plan.chosenPermanents = append(plan.chosenPermanents, chosenPermanent{object: object, filter: filter})
			}
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		case cost.AdditionalExileSource:
			if sourceZone == zone.Battlefield {
				if amount != 1 ||
					source == nil ||
					permanentsInclude(plannedBattlefieldCosts(plan), source) ||
					s.EffectiveController(source) != playerID ||
					!additionalCostMatchesPermanent(s, source, additional) {
					return plan, false
				}
				plan.exilePermanents = append(plan.exilePermanents, source)
				excludeStateConstrainedManaSources(&plan, additional, source)
				plan.paid = append(plan.paid, AdditionalCostText(additional))
				continue
			}
			if amount != 1 || sourceCardID == 0 || sourceZone == zone.None || !zoneContainsCard(s, playerID, sourceZone, sourceCardID) {
				return plan, false
			}
			if cardZoneSelectionsInclude(plannedEvidenceCards(plan), sourceCardID) {
				return plan, false
			}
			card, ok := s.CardInstance(sourceCardID)
			if !ok || !additionalCostMatchesCard(s, card, additional) {
				return plan, false
			}
			plan.exiles = append(plan.exiles, cardZoneSelection{cardID: sourceCardID, zone: sourceZone})
			plan.paid = append(plan.paid, AdditionalCostText(additional))
		default:
			return plan, false
		}
	}

	return plan, true
}

func excludeStateConstrainedManaSources(plan *additionalCostPlan, additional cost.Additional, permanents ...*game.Permanent) {
	if !additional.RequireTapped && !additional.RequireUntapped {
		return
	}
	plan.manaExcluded = append(plan.manaExcluded, permanents...)
}

func permanentIsCurrent(s State, permanent *game.Permanent) bool {
	current, ok := s.PermanentByObjectID(permanent.ObjectID)
	return ok && current == permanent
}

// costsHaveChoiceGroup reports whether any cost belongs to a printed "or" choice
// group whose alternatives must be resolved to a single concrete cost before
// planning.
func costsHaveChoiceGroup(costs []cost.Additional) bool {
	for _, additional := range costs {
		if additional.ChoiceGroup != 0 {
			return true
		}
	}
	return false
}

// resolveAdditionalCostChoices collapses each printed "or" choice group into one
// payable alternative, returning the concrete cost list to plan. Mandatory costs
// (ChoiceGroup zero) are kept; for each choice group the first alternative that
// is payable in context is selected. It fails closed when any group has no
// payable alternative.
func resolveAdditionalCostChoices(s State, playerID game.PlayerID, costs []cost.Additional, xValue int, prefs *Preferences, source *game.Permanent, sourceCardID id.ID, sourceZone zone.Type, castingCardID id.ID, tapReservations ...*game.Permanent) ([]cost.Additional, bool) {
	concrete := make([]cost.Additional, 0, len(costs))
	var groups []uint8
	for _, additional := range costs {
		if additional.ChoiceGroup == 0 {
			concrete = append(concrete, additional)
			continue
		}
		if !slices.Contains(groups, additional.ChoiceGroup) {
			groups = append(groups, additional.ChoiceGroup)
		}
	}
	for _, group := range groups {
		picked := false
		for _, additional := range costs {
			if additional.ChoiceGroup != group {
				continue
			}
			member := additional
			member.ChoiceGroup = 0
			trial := append(append([]cost.Additional(nil), concrete...), member)
			if _, ok := buildAdditionalCostPlanForCosts(s, playerID, trial, xValue, clonePreferences(prefs), source, sourceCardID, sourceZone, castingCardID, tapReservations...); ok {
				concrete = append(concrete, member)
				picked = true
				break
			}
		}
		if !picked {
			return nil, false
		}
	}
	return concrete, true
}

func plannedBattlefieldCosts(plan additionalCostPlan) []*game.Permanent {
	permanents := make([]*game.Permanent, 0, len(plan.sacrifices)+len(plan.permanentsToTap)+len(plan.returnsToHand)+len(plan.exilePermanents)+1)
	permanents = append(permanents, plan.sacrifices...)
	for _, returned := range plan.returnsToHand {
		permanents = append(permanents, returned.permanent)
	}
	permanents = append(permanents, plan.exilePermanents...)
	for _, batch := range plan.materialExiles {
		permanents = append(permanents, batch.permanents...)
	}
	return permanents
}

func plannedEvidenceCards(plan additionalCostPlan) []cardZoneSelection {
	var cards []cardZoneSelection
	cards = append(cards, plan.exiles...)
	for _, batch := range plan.materialExiles {
		for _, card := range batch.graveyard {
			cards = append(cards, cardZoneSelection{cardID: card, zone: zone.Graveyard})
		}
	}
	for _, evidence := range plan.evidence {
		cards = append(cards, evidence.cards...)
	}
	return cards
}

func permanentsInclude(permanents []*game.Permanent, target *game.Permanent) bool {
	return slices.Contains(permanents, target)
}

func additionalCostMatchesPermanent(s State, permanent *game.Permanent, additional cost.Additional) bool {
	sel, ok := SelectionForAdditionalCost(additional)
	if !ok {
		return false
	}
	return s.PermanentMatchesSelection(permanent, sel)
}

func additionalCostMatchesCard(s State, card *game.CardInstance, additional cost.Additional) bool {
	sel, ok := SelectionForAdditionalCost(additional)
	if !ok {
		return false
	}
	return s.CardMatchesSelection(card, sel)
}

// SelectionForAdditionalCost converts an additional cost's object constraint
// into a game.Selection so the choice layer and the payment planner evaluate one
// eligibility predicate over the same objects (CR 601.2b). It maps only the
// object-filter fields; cost-specific concerns (ExcludeSource, source-only
// kinds, the required amount/threshold, and the tapped-for-tap-cost dedup) stay
// with the planner where they already live. The bool reports whether the
// constraint is representable as a Selection; callers must fail closed when it
// is false so an unmodeled filter never silently widens the eligible set.
func SelectionForAdditionalCost(additional cost.Additional) (game.Selection, bool) {
	var sel game.Selection
	if additional.MatchPermanentType {
		sel.RequiredTypesAny = append(sel.RequiredTypesAny, additional.PermanentType)
		if additional.PermanentTypeAlt != "" {
			sel.RequiredTypesAny = append(sel.RequiredTypesAny, additional.PermanentTypeAlt)
		}
		if additional.PermanentTypeAlt2 != "" {
			sel.RequiredTypesAny = append(sel.RequiredTypesAny, additional.PermanentTypeAlt2)
		}
	}
	if additional.MatchCardType {
		sel.RequiredTypes = append(sel.RequiredTypes, additional.CardType)
	}
	if additional.ExcludePermanentType != "" {
		sel.ExcludedTypes = append(sel.ExcludedTypes, additional.ExcludePermanentType)
	}
	if additional.ExcludeSubtype != "" {
		sel.ExcludedSubtype = additional.ExcludeSubtype
	}
	if additional.RequireSupertype != "" {
		sel.Supertypes = append(sel.Supertypes, additional.RequireSupertype)
	}
	if additional.MatchCardColor {
		sel.ColorsAny = append(sel.ColorsAny, additional.CardColor)
	}
	for _, c := range additional.ColorsAny {
		if c != "" {
			sel.ColorsAny = append(sel.ColorsAny, c)
		}
	}
	for _, subtype := range additional.SubtypesAny {
		if subtype != "" {
			sel.SubtypesAny = append(sel.SubtypesAny, subtype)
		}
	}
	if additional.RequireTapped {
		sel.Tapped = game.TriTrue
	}
	if additional.RequireToken {
		sel.TokenOnly = true
	}
	if additional.RequireNonToken {
		sel.NonToken = true
	}
	if additional.MatchHistoric {
		sel.AnyOf = []game.Selection{
			{RequiredTypes: []types.Card{types.Artifact}},
			{Supertypes: []types.Super{types.Legendary}},
			{SubtypesAny: []types.Sub{types.Saga}},
		}
	}
	if additional.Kind == cost.AdditionalReturnUnblockedAttacker {
		// "Return an unblocked attacker you control" (Sneak, CR 702.190a;
		// Ninjutsu, CR 702.49a) needs an attacking creature that became
		// unblocked after blockers were declared (CR 506.4, 509.1h).
		sel.RequiredTypes = append(sel.RequiredTypes, types.Creature)
		sel.CombatState = game.CombatStateUnblocked
	}
	if additional.MatchArtifactEnchantmentOrToken {
		sel.AnyOf = append(sel.AnyOf,
			game.Selection{RequiredTypes: []types.Card{types.Artifact}},
			game.Selection{RequiredTypes: []types.Card{types.Enchantment}},
			game.Selection{TokenOnly: true},
		)
	}
	return sel, true
}

func evidenceCardManaValue(s State, cardID id.ID) (int, bool) {
	card, ok := s.CardInstance(cardID)
	if !ok {
		return 0, false
	}
	face := s.CardFace(card, game.FaceFront)
	if face == nil {
		return 0, false
	}
	if !face.ManaCost.Exists {
		return 0, true
	}
	for _, symbol := range face.ManaCost.Val {
		if symbol.Kind == cost.VariableSymbol {
			return 0, false
		}
	}
	return face.ManaValue(), true
}

func evidenceCardsMeetThreshold(s State, playerID game.PlayerID, cards []cardZoneSelection, threshold int) bool {
	total := 0
	for _, selection := range cards {
		if selection.zone != zone.Graveyard || !zoneContainsCard(s, playerID, zone.Graveyard, selection.cardID) {
			return false
		}
		manaValue, ok := evidenceCardManaValue(s, selection.cardID)
		if !ok {
			return false
		}
		total += manaValue
	}
	return total >= threshold
}

// AdditionalCostAmount returns the effective amount for an additional cost.
func AdditionalCostAmount(additional cost.Additional) int {
	return AdditionalCostAmountFor(additional, 0)
}

// AdditionalCostAmountFor returns the effective amount for an additional cost
// using the announced X value when the cost is variable.
func AdditionalCostAmountFor(additional cost.Additional, xValue int) int {
	if additional.ManaValueEqualsX {
		if xValue < 0 || additional.Kind != cost.AdditionalExile || additional.Source != zone.Hand ||
			additional.Amount < 0 || additional.Amount > 1 || additional.AmountFromX ||
			additional.AmountDynamic != cost.AdditionalDynamicAmountNone || additional.ChooseCounterCount ||
			additional.TotalManaValueAtLeast != 0 || additional.Random {
			return -1
		}
		return 1
	}
	if additional.ChooseCounterCount {
		return 0 // minimum until the payment component fixes the count
	}
	if additional.AmountFromX {
		return xValue
	}
	if additional.Amount > 0 {
		return additional.Amount
	}
	return 1
}

// AdditionalCostText returns display text for an additional cost.
func AdditionalCostText(additional cost.Additional) string {
	if additional.Text != "" {
		return additional.Text
	}
	switch additional.Kind {
	case cost.AdditionalSacrifice:
		return "Sacrifice a permanent"
	case cost.AdditionalSacrificeSource:
		return "Sacrifice this permanent"
	case cost.AdditionalDiscard:
		return "Discard a card"
	case cost.AdditionalPayLife:
		return "Pay life"
	case cost.AdditionalOpponentsGainLife:
		return fmt.Sprintf("Have each other player gain %d life", AdditionalCostAmount(additional))
	case cost.AdditionalEnergy:
		return fmt.Sprintf("Pay {E}x%d", AdditionalCostAmount(additional))
	case cost.AdditionalReturnToHand:
		return fmt.Sprintf("Return %d permanents to hand", AdditionalCostAmount(additional))
	case cost.AdditionalReturnUnblockedAttacker:
		return "Return an unblocked attacker you control to its owner's hand"
	case cost.AdditionalExert:
		return "Exert this permanent"
	case cost.AdditionalMill:
		return fmt.Sprintf("Mill %d cards", AdditionalCostAmount(additional))
	case cost.AdditionalPutCounter:
		return fmt.Sprintf("Put %d %s counters on source", AdditionalCostAmount(additional), additional.CounterKind)
	case cost.AdditionalPutCounterOnPermanent:
		return fmt.Sprintf("Put %d %s counters on a permanent you control", AdditionalCostAmount(additional), additional.CounterKind)
	case cost.AdditionalCollectEvidence:
		return fmt.Sprintf("Collect evidence %d", AdditionalCostAmount(additional))
	case cost.AdditionalExile:
		if additional.Source == zone.Battlefield {
			if additional.IncludeGraveyard {
				return "Choose materials to exile from your battlefield or graveyard"
			}
			return "Choose permanents you control to exile"
		}
		return "Exile a card"
	case cost.AdditionalExileSource:
		return "Exile this card"
	case cost.AdditionalReveal:
		return "Reveal a card"
	case cost.AdditionalChoosePermanent:
		return "Choose a permanent you control"
	case cost.AdditionalTap:
		return "{T}"
	case cost.AdditionalTapPermanents:
		if additional.TotalPowerAtLeast > 0 {
			if additional.Text != "" {
				return additional.Text
			}
			return fmt.Sprintf("Tap creatures with total power %d", additional.TotalPowerAtLeast)
		}
		return fmt.Sprintf("Tap %d permanents", AdditionalCostAmount(additional))
	case cost.AdditionalUntap:
		return "{Q}"
	case cost.AdditionalRemoveCounter:
		if additional.ChooseCounterCount {
			return fmt.Sprintf("Choose how many %s counters to remove from this permanent", additional.CounterKind)
		}
		if additional.RemoveAll && !additional.AnyCounterKind {
			return fmt.Sprintf("Remove all %s counters", additional.CounterKind)
		}
		return "Remove a counter"
	case cost.AdditionalRemoveCounterAmong:
		if additional.AnyCounterKind {
			return fmt.Sprintf("Remove %d counters from among permanents you control", AdditionalCostAmount(additional))
		}
		return fmt.Sprintf("Remove %d %s counters from among permanents you control", AdditionalCostAmount(additional), additional.CounterKind)
	default:
		return "Additional cost"
	}
}
