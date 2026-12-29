package payment

import (
	"slices"

	"github.com/natefinch/council4/mtg/game/zone"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
)

func additionalCostPlanStillValid(s State, player *game.Player, plan additionalCostPlan) bool {
	if !additionalLibraryReservationsValid(s, plan) || !additionalResourcesDisjoint(plan) {
		return false
	}
	if plan.untapSource != nil {
		current, ok := s.PermanentByObjectID(plan.untapSource.ObjectID)
		if !ok ||
			current != plan.untapSource ||
			s.EffectiveController(current) != player.ID ||
			!canUntapForAbility(s, current) {
			return false
		}
	}
	plannedCounters := make(map[*game.Permanent]map[counter.Kind]int)
	for _, removal := range plan.counterRemovals {
		current, ok := s.PermanentByObjectID(removal.source.ObjectID)
		if !ok || current != removal.source || s.EffectiveController(current) != player.ID {
			return false
		}
		if removal.all {
			continue
		}
		if plannedCounters[current] == nil {
			plannedCounters[current] = make(map[counter.Kind]int)
		}
		plannedCounters[current][removal.kind] += removal.amount
		if current.Counters.Get(removal.kind) < plannedCounters[current][removal.kind] {
			return false
		}
	}
	for _, sacrifice := range plan.sacrifices {
		permanent, ok := s.PermanentByObjectID(sacrifice.ObjectID)
		if !ok || s.EffectiveController(permanent) != player.ID || permanent != sacrifice {
			return false
		}
	}
	for _, permanentToTap := range plan.permanentsToTap {
		permanent, ok := s.PermanentByObjectID(permanentToTap.ObjectID)
		if !ok ||
			s.EffectiveController(permanent) != player.ID ||
			permanent != permanentToTap ||
			permanent.Tapped {
			return false
		}
	}
	for _, returned := range plan.returnsToHand {
		permanent, ok := s.PermanentByObjectID(returned.permanent.ObjectID)
		if !ok ||
			s.EffectiveController(permanent) != player.ID ||
			permanent != returned.permanent ||
			!additionalCostMatchesPermanent(s, permanent, returned.additional) {
			return false
		}
	}
	for _, permanent := range plan.exilePermanents {
		current, ok := s.PermanentByObjectID(permanent.ObjectID)
		if !ok || s.EffectiveController(current) != player.ID || current != permanent {
			return false
		}
	}
	for _, batch := range plan.materialExiles {
		for _, permanent := range batch.permanents {
			if !permanentIsCurrent(s, permanent) || !permanentSatisfiesObjectCost(s, player.ID, permanent, batch.filter, nil) {
				return false
			}
		}
		for _, card := range batch.graveyard {
			if !player.Graveyard.Contains(card) || !cardSatisfiesObjectCost(s, card, batch.cardFilter) {
				return false
			}
		}
	}
	if plan.exertSource != nil {
		current, ok := s.PermanentByObjectID(plan.exertSource.ObjectID)
		if !ok ||
			current != plan.exertSource ||
			s.EffectiveController(current) != player.ID {
			return false
		}
	}
	for _, placement := range plan.counterAdds {
		current, ok := s.PermanentByObjectID(placement.recipient.ObjectID)
		if !ok || current != placement.recipient || s.EffectiveController(current) != player.ID {
			return false
		}
		// Mana abilities can change the chosen permanent's characteristics.
		// ExcludeSource was already checked for this same object identity.
		if placement.filter != nil && !permanentSatisfiesObjectCost(s, player.ID, current, *placement.filter, nil) {
			return false
		}
	}
	for _, cardID := range plan.discards {
		if !player.Hand.Contains(cardID) {
			return false
		}
	}
	if plan.randomDiscardAmount > 0 && player.Hand.Size()-len(plan.discards) < plan.randomDiscardAmount {
		return false
	}
	for _, exile := range plan.exiles {
		if !zoneContainsCard(s, player.ID, exile.zone, exile.cardID) {
			return false
		}
	}
	if hasDuplicateCardZoneSelections(plannedEvidenceCards(plan)) {
		return false
	}
	for _, reveal := range plan.reveals {
		if !zoneContainsCard(s, player.ID, reveal.zone, reveal.cardID) {
			return false
		}
	}
	// Mana abilities can remove a candidate or change what it is. The payer
	// must still control a matching permanent when the cost is actually paid.
	for _, chosen := range plan.chosenPermanents {
		permanent, ok := s.PermanentByObjectID(chosen.object)
		if !ok || !permanentSatisfiesObjectCost(s, player.ID, permanent, chosen.filter, nil) {
			return false
		}
	}
	for _, evidence := range plan.evidence {
		if !evidenceCardsMeetThreshold(s, player.ID, evidence.cards, evidence.threshold) {
			return false
		}
	}
	if plan.lifePaid > 0 && (player.Life < plan.lifePaid || !s.CanPayLife(player.ID)) {
		return false
	}
	if len(plan.opponentLifeGains) != 0 && !s.CanHaveOpponentsGainLife(plan.player) {
		return false
	}
	if plan.energyPaid > 0 && player.EnergyCounters < plan.energyPaid {
		return false
	}
	return true
}

// applyAdditionalCostPlan applies a prevalidated additional cost plan. As with
// applyPaymentPlan the caller MUST confirm the plan against current state
// (paymentApplicationReady / additionalCostPlanStillValid) first; every failure
// here therefore denotes an internal invariant violation and panics rather than
// returning after partial mutation, so a clean payment failure is atomic.
func applyAdditionalCostPlan(s State, plan additionalCostPlan) []game.PaidCostSubject {
	var subjects []game.PaidCostSubject
	if plan.lifePaid > 0 {
		player, ok := s.Player(plan.player)
		if !ok || player.Life < plan.lifePaid || !s.CanPayLife(plan.player) {
			panic("additional cost plan life payment was not prevalidated before application")
		}
	}
	// Pay the life-gain components before other non-mana costs can change
	// the battlefield. CR 601.2h allows this order.
	for _, amount := range plan.opponentLifeGains {
		s.HaveOpponentsGainLife(plan.player, amount)
	}
	for _, removal := range plan.counterRemovals {
		amount := removal.amount
		if removal.all {
			// "Remove all" removes the count present as the cost is paid; zero is a
			// legal payment that removes nothing (CR 118.3, 602.2b).
			amount = removal.source.Counters.Get(removal.kind)
		}
		if amount > 0 && !s.RemoveCounters(plan.player, removal.source, removal.kind, amount) {
			panic("additional cost plan became invalid while removing counters")
		}
		if removal.key != "" {
			subjects = append(subjects, removal.subject(amount))
		}
	}
	// Pay reserved counter removals before stun can replace the untap (CR 601.2h).
	if plan.untapSource != nil {
		s.SetTapped(plan.untapSource, false)
	}
	if plan.exertSource != nil && !s.ExertPermanent(plan.player, plan.exertSource) {
		panic("additional cost plan became invalid while exerting source")
	}
	for _, placement := range plan.counterAdds {
		if !s.AddCounters(plan.player, placement.recipient, placement.kind, placement.amount) {
			panic("additional cost plan became invalid while placing counters")
		}
	}
	for _, reveal := range plan.reveals {
		s.EmitCardReveal(plan.player, plan.sourceCardID, reveal.cardID, reveal.zone)
	}
	// A permanent can be tapped and then sacrificed/returned for distinct
	// costs, but it cannot leave the battlefield twice (CR 601.2h).
	for _, permanentToTap := range plan.permanentsToTap {
		s.SetTapped(permanentToTap, true)
	}
	for _, sacrifice := range plan.sacrifices {
		key := plan.sacrificeSubjectKey(sacrifice.ObjectID)
		if key != "" {
			subject, ok := s.PaySacrificeSubject(sacrifice, key)
			if !ok {
				panic("additional cost plan became invalid while capturing sacrificed subject")
			}
			subjects = append(subjects, subject)
		} else if !s.SacrificePermanent(sacrifice) {
			panic("additional cost plan became invalid while sacrificing permanents")
		}
	}
	for _, returned := range plan.returnsToHand {
		if !s.MovePermanentToZone(returned.permanent, zone.Hand) {
			panic("additional cost plan became invalid while returning permanents")
		}
	}
	for _, batch := range plan.materialExiles {
		s.ExileMaterials(plan.player, batch.permanents, batch.graveyard)
	}
	for _, permanent := range plan.exilePermanents {
		if !s.MovePermanentToZone(permanent, zone.Exile) {
			panic("additional cost plan became invalid while exiling permanents")
		}
	}
	for _, batch := range plan.discardBatches {
		if len(batch) == 0 {
			continue
		}
		keys := make([]string, len(batch))
		for i, cardID := range batch {
			keys[i] = plan.discardSubjectKey(cardID)
		}
		paid, ok := s.PayDiscards(plan.player, batch, keys)
		if !ok {
			panic("additional cost plan became invalid while discarding cards")
		}
		subjects = append(subjects, paid...)
	}
	for _, exile := range plan.exiles {
		if exile.zone == zone.Library {
			continue
		}
		if !s.MoveCard(plan.player, exile.cardID, exile.zone, zone.Exile) {
			panic("additional cost plan became invalid while exiling cards")
		}
	}
	for _, evidence := range plan.evidence {
		for _, card := range evidence.cards {
			if !s.MoveCard(plan.player, card.cardID, zone.Graveyard, zone.Exile) {
				panic("additional cost plan became invalid while collecting evidence")
			}
		}
	}
	if plan.lifePaid > 0 {
		s.LoseLife(plan.player, plan.lifePaid)
	}
	if plan.energyPaid > 0 {
		player, ok := s.Player(plan.player)
		if !ok || player.EnergyCounters < plan.energyPaid {
			panic("additional cost plan became invalid while paying energy")
		}
		if !s.SetPlayerEnergyCounters(plan.player, player.EnergyCounters-plan.energyPaid) {
			panic("additional cost plan failed to set energy counters")
		}
	}
	// Random costs and library-to-public-zone costs are paid last (CR 601.2h).
	for _, keys := range plan.randomDiscardBatches {
		bound := slices.ContainsFunc(keys, func(key string) bool { return key != "" })
		if bound {
			paid, ok := s.PayRandomDiscardSubjects(plan.player, keys)
			if !ok {
				panic("additional cost plan became invalid while capturing random discarded subjects")
			}
			subjects = append(subjects, paid...)
		} else if !s.DiscardAtRandom(plan.player, len(keys)) {
			panic("additional cost plan became invalid while discarding cards at random")
		}
	}
	for _, exile := range plan.exiles {
		if exile.zone == zone.Library && !s.MoveCard(plan.player, exile.cardID, zone.Library, zone.Exile) {
			panic("additional cost plan became invalid while exiling library cards")
		}
	}
	if plan.millAmount > 0 {
		s.MillCards(plan.player, plan.millAmount)
	}
	return subjects
}

func zoneContainsCard(s State, playerID game.PlayerID, zoneType zone.Type, cardID id.ID) bool {
	player, ok := s.Player(playerID)
	if !ok {
		return false
	}
	return slices.Contains(cardIDsInZone(player, zoneType), cardID)
}

func cardIDsInZone(player *game.Player, zoneType zone.Type) []id.ID {
	switch zoneType {
	case zone.Library:
		return player.Library.All()
	case zone.Hand:
		return player.Hand.All()
	case zone.Graveyard:
		return player.Graveyard.All()
	case zone.Exile:
		return player.Exile.All()
	case zone.Command:
		return player.CommandZone.All()
	default:
		return nil
	}
}
