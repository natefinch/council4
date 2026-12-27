package rules

import (
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/zone"
)

// handleMovePermanent resolves the single "move a permanent to a zone"
// primitive. It replaces handleBounce, handleExile, and
// handlePutPermanentOnLibrary, which were the same three code paths (controlled
// choice, whole group, single object) written out once per destination zone.
//
// The destination now flows through as data, so a wording that combines an
// existing selection with a different zone resolves with no new runtime code.
func handleMovePermanent(r *effectResolver, prim game.MovePermanent) effectResolved {
	res := effectResolved{accepted: true}

	until, proceed := r.startUntilSourceLeaves(prim.UntilSourceLeaves)
	if !proceed {
		return res
	}
	defer until.commit(r.game)

	var linkedKey game.LinkedObjectKey
	if prim.PublishLinkedProducer != "" {
		linkedKey = r.originalProducerPublicationKey(prim.PublishLinkedProducer)
	}
	if prim.PublishLinked != "" {
		linkedKey = linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
		clearLinkedObjects(r.game, linkedKey)
	}

	if prim.ControlledChoice {
		chosen := r.chooseControlledMovePermanents(prim)
		for _, result := range r.movePermanentBatch(prim, chosen) {
			until.add(r.game, result)
			if result.moved {
				res.succeeded = true
				if result.destination == prim.Destination {
					r.rememberResultObject(permanentObjectBindingRef(result.permanent))
					if prim.PublishLinkedProducer != "" {
						r.publishProducerPermanent(linkedKey, result.permanent)
					}
				}
			}
		}
		return res
	}

	targets := r.resolveObjectGroup(prim.Object, prim.Group)
	if !targets.single {
		// A group move that carries a linked key (group blink) must remember
		// every permanent it moved under that key, capturing each link before
		// the move so a later linked return brings the whole group back
		// together.
		// Key the pre-move links by permanent rather than by position: the
		// batch drops permanents it cannot prepare, so result order is not
		// guaranteed to stay aligned with the input slice.
		refs := make(map[*game.Permanent]game.LinkedObjectRef, len(targets.permanents))
		for _, permanent := range targets.permanents {
			refs[permanent] = permanentLinkedObjectRef(permanent)
		}
		for _, result := range r.movePermanentBatch(prim, targets.permanents) {
			until.add(r.game, result)
			if !result.moved {
				continue
			}
			res.succeeded = true
			if result.destination == prim.Destination {
				r.rememberResultObject(permanentObjectBindingRef(result.permanent))
			}
			if prim.PublishLinkedProducer != "" && result.destination == prim.Destination {
				r.publishProducerPermanent(linkedKey, result.permanent)
			}
			if ref, ok := refs[result.permanent]; ok && prim.PublishLinked != "" && result.destination == prim.Destination {
				if card, ok := r.game.GetCardInstance(ref.CardID); ok {
					ref.CardZoneVersion = card.ZoneVersion
				}
				rememberLinkedObject(r.game, linkedKey, ref)
			}
		}
		return res
	}

	if targets.resolved {
		permanent := targets.permanents[0]
		linkedObjectRef := permanentLinkedObjectRef(permanent)
		reached := false
		for _, result := range r.movePermanentBatch(prim, targets.permanents) {
			until.add(r.game, result)
			if result.moved {
				res.succeeded = true
				if result.destination == prim.Destination {
					reached = true
					r.rememberResultObject(permanentObjectBindingRef(result.permanent))
					if prim.PublishLinkedProducer != "" {
						r.publishProducerPermanent(linkedKey, result.permanent)
					}
				}
			}
		}
		if prim.PublishLinked != "" && reached {
			if card, ok := r.game.GetCardInstance(linkedObjectRef.CardID); ok {
				linkedObjectRef.CardZoneVersion = card.ZoneVersion
			}
			// The source may itself have changed object identity during the
			// move (a permanent exiling itself), so re-derive the key and clear
			// the new one before publishing under it.
			postMoveKey := linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
			if postMoveKey != linkedKey {
				clearLinkedObjects(r.game, postMoveKey)
			}
			rememberLinkedObject(r.game, postMoveKey, linkedObjectRef)
		}
		return res
	}

	// An unresolved object reference may still name a spell on the stack, which
	// backs "return target spell to its owner's hand".
	if prim.Destination == zone.Hand {
		if resolved, ok := resolveObjectReference(r.game, r.obj, prim.Object); ok && resolved.stack != nil {
			res.succeeded = bounceStackSpellToHand(r.game, resolved.stack)
		}
	}
	return res
}

func (r *effectResolver) movePermanentBatch(prim game.MovePermanent, permanents []*game.Permanent) []permanentZoneMoveResult {
	if prim.LibraryBottom {
		// Don't expose a provisional new top to another chooser, including
		// when an empty library is filled by this batch and plays with its
		// top card revealed.
		defer r.game.OpenLibraryTopWindow()()
	}
	results := movePermanentsToZoneSimultaneouslyWithResults(r.game, permanents, prim.Destination)
	if prim.LibraryBottom {
		r.placeMovedOnLibraryBottom(results)
	}
	return results
}

// The batch places arrivals on top. Bottom them in its stable commit order
// before asking owners to arrange their actual arrivals (CR 401.4). Use the
// post-move card incarnations so redirected cards and tokens are not offered,
// and each physical component of a merged permanent can be ordered. The
// private permutation never changes the order of the zone-change events.
func (r *effectResolver) placeMovedOnLibraryBottom(results []permanentZoneMoveResult) {
	var byOwner [game.NumPlayers][]id.ID
	for _, result := range results {
		for _, arrival := range result.arrivals {
			card, ok := r.game.GetCardInstance(arrival.CardID)
			if !ok || card.ZoneVersion != arrival.ZoneVersion {
				continue
			}
			library := &r.game.Players[card.Owner].Library
			if library.Remove(card.ID) {
				library.AddToBottom(card.ID)
				byOwner[card.Owner] = append(byOwner[card.Owner], card.ID)
			}
		}
	}
	arrange := r.ownerOrdersLibraryArrivals(true)
	for _, owner := range triggerAPNAPPlayers(r.game) {
		if arrivals := byOwner[owner]; len(arrivals) > 1 {
			rearrangeLibraryArrivals(&r.game.Players[owner].Library, arrivals, func(placed []id.ID) []id.ID {
				return arrange(owner, placed)
			})
		}
	}
}

// chooseControlledMovePermanents has the resolving controller choose prim.Amount
// permanents from prim.Group's candidate pool, for "Return a creature you
// control to its owner's hand." style effects. When the candidate pool holds no
// more permanents than the requested amount, every candidate is chosen without a
// prompt.
func (r *effectResolver) chooseControlledMovePermanents(prim game.MovePermanent) []*game.Permanent {
	amount := r.quantity(prim.Amount)
	if amount <= 0 {
		return nil
	}
	candidates := r.groupPermanents(prim.Group)
	if len(candidates) == 0 {
		return nil
	}
	if len(candidates) <= amount {
		return candidates
	}
	options := make([]game.ChoiceOption, len(candidates))
	for i, permanent := range candidates {
		options[i] = game.ChoiceOption{Index: i, Label: permanentChoiceLabel(r.game, permanent), Card: permanentChoiceInfo(r.game, permanent)}
	}
	request := game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           r.obj.Controller,
		Prompt:           movePermanentChoicePrompt(prim.Destination),
		Options:          options,
		MinChoices:       amount,
		MaxChoices:       amount,
		DefaultSelection: firstChoiceIndices(amount),
	}
	selected := r.engine.chooseChoice(r.game, r.agents, request, r.log)
	chosen := make([]*game.Permanent, 0, len(selected))
	for _, idx := range selected {
		if idx >= 0 && idx < len(candidates) {
			chosen = append(chosen, candidates[idx])
		}
	}
	return chosen
}

// movePermanentChoicePrompt names the destination in the chooser's prompt so a
// generalized move reads like the card that produced it.
func movePermanentChoicePrompt(destination zone.Type) string {
	switch destination {
	case zone.Hand:
		return "Choose a permanent to return to its owner's hand"
	case zone.Exile:
		return "Choose a permanent to exile"
	case zone.Library:
		return "Choose a permanent to put into its owner's library"
	case zone.Graveyard:
		return "Choose a permanent to put into its owner's graveyard"
	default:
		return "Choose a permanent to move"
	}
}

// handleMoveResolvingSpell redirects the resolving spell away from its owner's
// graveyard. It replaces handleExile's SourceSpell branch and
// handleShuffleSpellIntoLibrary, which set two different StackObject flags from
// two different primitives.
func handleMoveResolvingSpell(r *effectResolver, prim game.MoveResolvingSpell) effectResolved {
	res := effectResolved{accepted: true}
	if r.obj == nil {
		return res
	}
	switch prim.Destination {
	case zone.Exile:
		r.obj.ExileOnResolution = true
	case zone.Library:
		r.obj.ShuffleIntoLibraryOnResolution = true
	case zone.Hand:
		if r.obj.Kind != game.StackSpell || r.obj.ID == 0 {
			return res
		}
		r.obj.ReturnToHandOnResolution = true
	default:
		// Unreachable: validatePrimitive rejects every other destination.
		return res
	}
	res.succeeded = true
	return res
}
