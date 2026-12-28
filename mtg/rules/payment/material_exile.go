package payment

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/zone"
)

// materialExile is one additional cost, possibly drawing from both origins.
// Permanent selections use battlefield object IDs; graveyard selections use
// card IDs, whose zone incarnations are locked by the payment plan.
type materialExile struct {
	permanents []*game.Permanent
	graveyard  []id.ID
	filter     objectCostChoice
	cardFilter cardCostChoice
}

func isMaterialExile(additional cost.Additional) bool {
	return additional.Kind == cost.AdditionalExile && additional.Source == zone.Battlefield
}

func materialExileSupported(additional cost.Additional, source *game.Permanent) bool {
	return source != nil && !additional.Random && additional.TotalManaValueAtLeast == 0 &&
		!additional.ManaValueEqualsX && !additional.RequireSource
}

func materialExileCardFilter(additional cost.Additional, source *game.Permanent) (cardCostChoice, bool) {
	additional.Source = zone.Graveyard
	return cardCostChoiceForCost(additional, source.CardInstanceID, 0)
}

func additionalExileCandidates(s State, player game.PlayerID, additional cost.Additional, x int, source *game.Permanent, sourceCardID, castingCardID id.ID) []id.ID {
	if additional.Source != zone.Battlefield {
		return CandidateCardsForCost(s, player, additional, x, sourceCardID, castingCardID)
	}
	if !materialExileSupported(additional, source) {
		return nil
	}
	candidates := permanentIDs(CandidatePermanentsForCost(s, player, additional, source))
	if additional.IncludeGraveyard {
		if filter, ok := materialExileCardFilter(additional, source); ok {
			candidates = append(candidates, candidateCardsForObjectCost(s, player, filter, nil)...)
		}
	}
	return candidates
}

// Completion has already selected a full component. Consume exactly that
// selection, without substituting a different object or changing its origin.
func planMaterialExile(s State, plan *additionalCostPlan, additional cost.Additional, amount int, source *game.Permanent, prefs *Preferences) bool {
	if !materialExileSupported(additional, source) {
		return false
	}
	if amount == 0 {
		return true
	}
	if prefs == nil || len(prefs.ExileChoices) < amount {
		return false
	}
	filter, ok := objectCostChoiceForCost(additional)
	if !ok {
		return false
	}
	batch := materialExile{filter: filter}
	if additional.IncludeGraveyard {
		batch.cardFilter, ok = materialExileCardFilter(additional, source)
		if !ok {
			return false
		}
	}
	reserved := reservedPermanentIDs(plannedBattlefieldCosts(*plan))
	cards := reservedFromSelections(plannedEvidenceCards(*plan))
	for _, object := range prefs.ExileChoices[:amount] {
		if permanent, ok := s.PermanentByObjectID(object); ok {
			if reserved[object] || !permanentSatisfiesObjectCost(s, plan.player, permanent, filter, source) {
				return false
			}
			batch.permanents = append(batch.permanents, permanent)
			reserved[object] = true
			continue
		}
		if !additional.IncludeGraveyard || cards[object] || slices.Contains(plan.discards, object) ||
			!zoneContainsCard(s, plan.player, zone.Graveyard, object) || !cardSatisfiesObjectCost(s, object, batch.cardFilter) {
			return false
		}
		batch.graveyard = append(batch.graveyard, object)
		cards[object] = true
	}
	prefs.ExileChoices = prefs.ExileChoices[amount:]
	plan.materialExiles = append(plan.materialExiles, batch)
	excludeStateConstrainedManaSources(plan, additional, batch.permanents...)
	return true
}
