package rules

import (
	"fmt"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func handleDraw(r *effectResolver, prim game.Draw) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	if res.amount <= 0 {
		return res
	}
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		for _, playerID := range playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup)) {
			res.succeeded = r.engine.drawCards(r.game, playerID, res.amount, r.agents, r.log) || res.succeeded
		}
		return res
	}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		before := handCardSet(r.game, playerID, prim.PublishLinked)
		res.succeeded = r.engine.drawCards(r.game, playerID, res.amount, r.agents, r.log)
		publishDrawnCards(r, playerID, prim.PublishLinked, before)
	}
	return res
}

// handCardSet snapshots the ids of the cards in playerID's hand, or nil when no
// link key is set, so publishDrawnCards can identify the newly drawn cards.
func handCardSet(g *game.Game, playerID game.PlayerID, key game.LinkedKey) map[id.ID]bool {
	if key == "" {
		return nil
	}
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil
	}
	set := make(map[id.ID]bool, player.Hand.Size())
	for _, cardID := range player.Hand.All() {
		set[cardID] = true
	}
	return set
}

// publishDrawnCards records every card now in playerID's hand that was not in the
// pre-draw snapshot under the source-scoped linked key, so a following
// CastLinkedCardForFree can cast one of exactly those drawn cards.
func publishDrawnCards(r *effectResolver, playerID game.PlayerID, key game.LinkedKey, before map[id.ID]bool) {
	if key == "" {
		return
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return
	}
	srcKey := linkedObjectSourceKey(r.game, r.obj, string(key))
	clearLinkedObjects(r.game, srcKey)
	for _, cardID := range player.Hand.All() {
		if !before[cardID] {
			rememberLinkedObject(r.game, srcKey, game.LinkedObjectRef{CardID: cardID})
		}
	}
}

func handleReorderLibraryTop(r *effectResolver, prim game.ReorderLibraryTop) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	cards := peekLibrary(player, r.quantity(prim.Amount))
	res.amount = len(cards)
	if len(cards) == 0 {
		return res
	}
	options := make([]game.ChoiceOption, len(cards))
	defaultOrder := make([]int, len(cards))
	for i, cardID := range cards {
		options[i] = game.ChoiceOption{
			Index: i,
			Label: cardChoiceLabel(r.game, cardID),
			Card:  cardChoiceInfo(r.game, cardID),
		}
		defaultOrder[i] = i
	}
	selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:             game.ChoiceOrder,
		Player:           playerID,
		Prompt:           "Put the looked-at cards back in order, top card first",
		Options:          options,
		MinChoices:       len(cards),
		MaxChoices:       len(cards),
		DefaultSelection: defaultOrder,
	}, r.log)
	ordered := make([]id.ID, len(selected))
	for i, index := range selected {
		ordered[i] = cards[index]
	}
	reorderLibraryTop(player, ordered)
	res.succeeded = true
	return res
}

func handleLookAtLibraryTop(r *effectResolver, prim game.LookAtLibraryTop) effectResolved {
	res := effectResolved{accepted: true}
	r.clearLibraryCardPublication(prim.PublishLinked)
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	cards := peekLibrary(player, 1)
	if len(cards) == 0 {
		return res
	}
	cardID := cards[0]
	if !r.publishObservedCard(prim.PublishLinked, cardID) {
		return res
	}
	r.publishLibraryCardScalars(prim.PublishLinked, prim.PublishCharacteristics)
	r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:       game.ChoiceResolution,
		Player:     r.obj.Controller,
		Prompt:     "Look at the top card of the library",
		Subject:    cardChoiceInfo(r.game, cardID),
		MinChoices: 0,
		MaxChoices: 0,
	}, r.log)
	res.amount = 1
	res.succeeded = true
	return res
}

func handleShuffleLibrary(r *effectResolver, prim game.ShuffleLibrary) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	player.Library.Shuffle(r.engine.rng)
	res.succeeded = true
	return res
}

// handleShuffleGraveyardIntoLibrary moves every card in the referenced player's
// graveyard into that player's library, then shuffles the library. Per the
// shuffle rules the library is shuffled even when no cards moved.
func handleShuffleGraveyardIntoLibrary(r *effectResolver, prim game.ShuffleGraveyardIntoLibrary) effectResolved {
	res := effectResolved{accepted: true}
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		for _, playerID := range playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup)) {
			shufflePlayerGraveyardIntoLibrary(r, playerID, prim.IncludeHand)
		}
		res.succeeded = true
		return res
	}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	res.succeeded = shufflePlayerGraveyardIntoLibrary(r, playerID, prim.IncludeHand)
	return res
}

func shufflePlayerGraveyardIntoLibrary(r *effectResolver, playerID game.PlayerID, includeHand bool) bool {
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return false
	}
	if includeHand {
		for _, cardID := range player.Hand.All() {
			moveCardBetweenZones(r.game, playerID, cardID, zone.Hand, zone.Library)
		}
	}
	for _, cardID := range player.Graveyard.All() {
		moveCardBetweenZones(r.game, playerID, cardID, zone.Graveyard, zone.Library)
	}
	player.Library.Shuffle(r.engine.rng)
	return true
}

// handleLookAtHand resolves a "look at target player's hand" effect. Looking at
// a hand reveals hidden information to the source's controller but does not
// change game state, so the handler resolves the player and succeeds.
func handleLookAtHand(r *effectResolver, prim game.LookAtHand) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	if _, ok := playerByID(r.game, playerID); !ok {
		return res
	}
	res.succeeded = true
	return res
}

// handleChooseDiscardFromHand resolves the targeted hand-disruption family
// (Coercion / Duress / Thoughtseize / Inquisition of Kozilek): the resolving
// controller looks at the referenced player's hand, chooses one card matching
// the filter, and that player discards it. The hand is revealed even when no
// card matches, so the effect succeeds whenever the player resolves.
func handleChooseDiscardFromHand(r *effectResolver, prim game.ChooseDiscardFromHand) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	res.succeeded = true
	var candidates []id.ID
	for _, cardID := range player.Hand.All() {
		card, ok := r.game.GetCardInstance(cardID)
		if !ok {
			continue
		}
		if prim.ExcludeCreature && card.Def.HasType(types.Creature) {
			continue
		}
		if prim.ExcludeLand && card.Def.HasType(types.Land) {
			continue
		}
		if prim.MaxManaValue.Exists && card.Def.ManaValue() > prim.MaxManaValue.Val {
			continue
		}
		if !handCardMatchesSelection(r.game, card, prim.Selection, playerID) {
			continue
		}
		candidates = append(candidates, cardID)
	}
	if len(candidates) == 0 {
		return res
	}
	options := make([]game.ChoiceOption, len(candidates))
	for i, cardID := range candidates {
		options[i] = game.ChoiceOption{
			Index: i,
			Label: cardChoiceLabel(r.game, cardID),
			Card:  cardChoiceInfo(r.game, cardID),
		}
	}
	selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           r.obj.Controller,
		Prompt:           "Choose a card for that player to discard",
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: firstChoiceIndices(1),
	}, r.log)
	r.discardChosenCards(playerID, selectedCandidates(candidates, selected))
	return res
}

// selectedCandidates returns the candidates named by the in-range choice
// indices in selected, in selection order.
func selectedCandidates(candidates []id.ID, selected []int) []id.ID {
	var chosen []id.ID
	for _, idx := range selected {
		if idx >= 0 && idx < len(candidates) {
			chosen = append(chosen, candidates[idx])
		}
	}
	return chosen
}

func handleDiscard(r *effectResolver, prim game.Discard) effectResolved {
	start := len(r.game.Events)
	defer func() { r.rememberDiscardResultEvents(start) }()
	if prim.EntireHand {
		return handleDiscardEntireHand(r, prim)
	}
	if prim.KeepInHand {
		return handleDiscardKeepInHand(r, prim)
	}
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		players := playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup))
		chosen := make([][]id.ID, len(players))
		for i, playerID := range players {
			if prim.AtRandom {
				chosen[i] = chooseRandomHandCards(r.game, playerID, res.amount)
			} else {
				chosen[i] = r.chooseCardsToDiscard(playerID, res.amount)
			}
		}
		for _, discarded := range r.discardGroupSimultaneously(players, chosen) {
			res.succeeded = len(discarded) > 0 || res.succeeded
		}
		return res
	}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		var publishKey game.LinkedObjectKey
		if prim.PublishLinked != "" {
			publishKey = linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
			clearLinkedObjects(r.game, publishKey)
		}
		if prim.AtRandom {
			res.succeeded = r.discardCardsAtRandom(playerID, res.amount, publishKey)
		} else {
			res.succeeded = r.discardCardsWithChoices(playerID, res.amount, publishKey)
		}
	}
	return res
}

// handleDiscardKeepInHand resolves a hand-equalizing discard (Balance:
// "Players discard cards the same way"): each affected player keeps Amount
// cards and discards the rest. Players choose in APNAP order with private
// requests that reveal no other player's choice (Balance ruling 2016-06-08),
// then every chosen card is discarded in one simultaneous batch (CR 101.4b,
// 701.9b). A player already at or below Amount is not asked. res.amount is the
// total number of cards discarded.
func handleDiscardKeepInHand(r *effectResolver, prim game.Discard) effectResolved {
	res := effectResolved{accepted: true}
	keep := max(r.quantity(prim.Amount), 0)
	var players []game.PlayerID
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		players = playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup))
	} else if playerID, ok := r.resolvePlayer(prim.Player); ok {
		players = []game.PlayerID{playerID}
	}
	chosen := make([][]id.ID, len(players))
	for i, playerID := range players {
		if player, ok := playerByID(r.game, playerID); ok {
			chosen[i] = r.chooseCardsToDiscard(playerID, len(player.Hand.All())-keep)
		}
	}
	for _, discarded := range r.discardGroupSimultaneously(players, chosen) {
		res.amount += len(discarded)
		res.succeeded = len(discarded) > 0 || res.succeeded
	}
	return res
}

// handleDiscardEntireHand resolves a "discard their hand" effect: each affected
// player discards every card in hand. res.amount carries the count discarded by
// a single player, or the greatest count across a player group.
func handleDiscardEntireHand(r *effectResolver, prim game.Discard) effectResolved {
	res := effectResolved{accepted: true}
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		players := playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup))
		hands := make([][]id.ID, len(players))
		for i, playerID := range players {
			if player, ok := playerByID(r.game, playerID); ok {
				hands[i] = player.Hand.All()
			}
		}
		for _, discarded := range r.discardGroupSimultaneously(players, hands) {
			res.amount = max(res.amount, len(discarded))
			res.succeeded = len(discarded) > 0 || res.succeeded
		}
		return res
	}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		if player, found := playerByID(r.game, playerID); found {
			res.amount = len(r.discardChosenCards(playerID, player.Hand.All()))
			res.succeeded = res.amount > 0
		}
	}
	return res
}

func (r *effectResolver) discardCardsWithChoices(playerID game.PlayerID, amount int, publishKey game.LinkedObjectKey) bool {
	chosen := r.chooseCardsToDiscard(playerID, amount)
	if len(chosen) == 0 {
		return false
	}
	discarded := r.discardChosenCards(playerID, chosen)
	if publishKey != (game.LinkedObjectKey{}) {
		for _, cardID := range discarded {
			rememberLinkedObject(r.game, publishKey, game.LinkedObjectRef{CardID: cardID})
		}
	}
	return len(discarded) > 0
}

// discardGroupSimultaneously discards the cards chosen for each affected player
// of a player-group discard ("Each player discards a card."). Every affected
// player has already chosen (CR 101.4, CR 701.9b) or had cards chosen at random;
// all chosen cards are then discarded at the same time as one simultaneous
// cohort (one SimultaneousID) whose replacement decisions are all made before
// any card moves (discardCardsSimultaneously). Each discard event keeps its
// discarding Player, so a per-player one-or-more trigger ("Whenever a player
// discards one or more cards", TriggerPattern.OneOrMorePerPlayer) still sees
// each player's discard as its own occurrence (CR 603.2c). It returns the cards
// each player actually discarded, parallel to players.
func (r *effectResolver) discardGroupSimultaneously(players []game.PlayerID, chosen [][]id.ID) [][]id.ID {
	if !slices.ContainsFunc(chosen, func(cards []id.ID) bool { return len(cards) > 0 }) {
		return make([][]id.ID, len(players))
	}
	ctx := discardContext{engine: r.engine, agents: r.agents, log: r.log}
	if r.obj != nil {
		ctx.cause = opt.Val(r.obj.Controller)
	}
	return discardCardsSimultaneously(r.game, players, chosen, r.game.IDGen.Next(), ctx)
}

func (r *effectResolver) discardChosenCards(playerID game.PlayerID, chosen []id.ID) []id.ID {
	return r.discardGroupSimultaneously([]game.PlayerID{playerID}, [][]id.ID{chosen})[0]
}

// chooseCardsToDiscard asks playerID to choose min(amount, hand size) cards from
// their own hand to discard and returns the chosen cards without moving them.
// The request is private: the chooser sees their hand, but the log must not
// reveal undiscarded hand cards to other players.
func (r *effectResolver) chooseCardsToDiscard(playerID game.PlayerID, amount int) []id.ID {
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return nil
	}
	candidates := player.Hand.All()
	amount = min(amount, len(candidates))
	if amount <= 0 {
		return nil
	}
	options := make([]game.ChoiceOption, len(candidates))
	for i, cardID := range candidates {
		options[i] = game.ChoiceOption{
			Index: i,
			Label: cardChoiceLabel(r.game, cardID),
			Card:  cardChoiceInfo(r.game, cardID),
		}
	}
	selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           playerID,
		Prompt:           "Choose cards to discard",
		Options:          options,
		MinChoices:       amount,
		MaxChoices:       amount,
		DefaultSelection: firstChoiceIndices(amount),
		Private:          true,
	}, r.log)
	chosen := make([]id.ID, 0, len(selected))
	for _, idx := range selected {
		if idx < 0 || idx >= len(candidates) || slices.Contains(chosen, candidates[idx]) {
			continue
		}
		chosen = append(chosen, candidates[idx])
	}
	return chosen
}

// discardCardsAtRandom discards up to amount cards chosen uniformly at random
// from the player's hand, as one simultaneous batch ("Discard a card at
// random."). It returns whether any card was discarded.
func (r *effectResolver) discardCardsAtRandom(playerID game.PlayerID, amount int, publishKey game.LinkedObjectKey) bool {
	discarded := r.discardChosenCards(playerID, chooseRandomHandCards(r.game, playerID, amount))
	for _, cardID := range discarded {
		if publishKey != (game.LinkedObjectKey{}) {
			rememberLinkedObject(r.game, publishKey, game.LinkedObjectRef{CardID: cardID})
		}
	}
	return len(discarded) > 0
}

func handleSearch(r *effectResolver, prim game.Search) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	if prim.Spec.NameFromChoice != "" {
		choice, ok := linkedResolutionChoice(r.obj, string(prim.Spec.NameFromChoice))
		if !ok || choice.Kind != game.ResolutionChoicePermanent || choice.CardName == "" {
			return res
		}
		prim.Spec.Name = choice.CardName
		prim.Spec.NameFromChoice = ""
	}
	if !searchSpecSupported(prim.Spec) {
		return res
	}
	if prim.Spec.RevealOnly {
		return handleSearchRevealOnly(r, prim)
	}
	if prim.Spec.ExileFaceDown {
		return handleSearchExileFaceDown(r, prim)
	}
	if prim.Spec.AlsoGraveyard {
		playerID, ok := r.resolvePlayer(prim.Player)
		if !ok {
			return res
		}
		if prim.Spec.ConditionalShuffle {
			// "Search your library and/or graveyard ... and put it onto the
			// battlefield." The searcher chooses the zones; whether the library
			// was searched is published so a following ShuffleLibrary gated on
			// that result performs the conditional shuffle.
			res.succeeded, res.searchedLibrary = r.engine.searchLibraryAndGraveyardChoice(r.game, r.obj, r.agents, r.log, playerID, playerID, prim.Spec)
			return res
		}
		res.succeeded = r.engine.searchLibraryAndGraveyard(r.game, r.obj, r.agents, r.log, playerID, prim.Spec)
		return res
	}
	limit := max(res.amount, 0)
	if !prim.Amount.IsDynamic() && limit == 0 {
		limit = 1
	}
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		// "Each player searches their library ..." — every member searches their
		// own library and any found permanent enters under that searcher's
		// control (no Controller rider applies to a group search).
		for _, playerID := range playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup)) {
			succeeded, _ := r.engine.searchLibrary(r.game, r.obj, r.agents, r.log, playerID, playerID, prim.Spec, limit)
			res.succeeded = succeeded || res.succeeded
		}
		return res
	}
	playerID, ok := r.resolvePlayer(prim.Player)
	controllerID := playerID
	if prim.Controller.Exists {
		// "under target player's control" routes the found permanent to a named
		// player; an unresolvable controller leaves it under the searcher's.
		if resolved, controllerOK := r.resolvePlayer(prim.Controller.Val); controllerOK {
			controllerID = resolved
		}
	}
	var key game.LinkedObjectKey
	if prim.PublishLinked != "" {
		key = linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
		clearLinkedObjects(r.game, key)
	}
	if ok {
		var permanent *game.Permanent
		res.succeeded, permanent = r.engine.searchLibrary(r.game, r.obj, r.agents, r.log, playerID, controllerID, prim.Spec, limit)
		if prim.PublishLinked != "" && permanent != nil {
			rememberLinkedObject(r.game, key, permanentLinkedObjectRef(permanent))
		}
	}
	return res
}

func handleSearchRevealOnly(r *effectResolver, prim game.Search) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	var key game.LinkedObjectKey
	if prim.PublishLinked != "" {
		key = linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
		clearLinkedObjects(r.game, key)
	}
	found := r.engine.searchLibraryRevealOnlyCards(r.game, r.obj, r.agents, r.log, playerID, prim.Spec, res.amount)
	if len(found) == 0 {
		return res
	}
	res.succeeded = true
	res.amount = len(found)
	if prim.PublishLinked != "" {
		for _, cardID := range found {
			rememberLinkedObject(r.game, key, game.LinkedObjectRef{CardID: cardID})
		}
	}
	return res
}

func handleReveal(r *effectResolver, prim game.Reveal) effectResolved {
	res := effectResolved{accepted: true}
	if prim.Card.Kind != game.CardReferenceNone {
		cardID, fromZone, ok := resolveCardReference(r.game, r.obj, prim.Card)
		r.clearLibraryCardPublication(prim.PublishLinked)
		if !ok || fromZone != zone.Library {
			return res
		}
		card, ok := r.game.GetCardInstance(cardID)
		if !ok {
			return res
		}
		emitCardRevealEvent(r.game, r.obj, card.Owner, cardID, fromZone)
		if !r.publishObservedCard(prim.PublishLinked, cardID) {
			return res
		}
		r.rememberResultCard(cardID)
		r.publishLibraryCardScalars(prim.PublishLinked, prim.PublishCharacteristics)
		res.amount = 1
		res.succeeded = true
		return res
	}
	r.clearLibraryCardPublication(prim.PublishLinked)
	playerRef := prim.Player
	if prim.Recipient.Exists {
		playerRef = prim.Recipient.Val
	}
	playerID, ok := r.resolvePlayer(playerRef)
	if !ok {
		return res
	}
	revealed := revealCardIDs(r.game, r.obj, playerID, zone.Library, r.quantity(prim.Amount))
	for _, cardID := range revealed {
		if r.publishObservedCard(prim.PublishLinked, cardID) {
			res.amount++
			r.rememberResultCard(cardID)
		}
	}
	res.succeeded = res.amount > 0
	if res.amount == 1 {
		r.publishLibraryCardScalars(prim.PublishLinked, prim.PublishCharacteristics)
	}
	return res
}

func handlePutOnBattlefield(r *effectResolver, prim game.PutOnBattlefield) effectResolved {
	entered := r.putOnBattlefieldEntered(prim)
	if prim.EntryAttacking {
		r.declareEnteredPermanentsAttacking(entered)
	}
	r.publishEnteredPermanents(prim.PublishLinked, entered...)
	return effectResolved{accepted: true, succeeded: len(entered) > 0}
}

// putOnBattlefieldEntered moves the PutOnBattlefield sources onto the
// battlefield and returns the permanents that entered.
func (r *effectResolver) putOnBattlefieldEntered(prim game.PutOnBattlefield) []*game.Permanent {
	producerSources := prim.Sources
	if prim.Source.Valid() {
		producerSources = []game.BattlefieldSource{prim.Source}
	}
	if len(producerSources) > 0 {
		if _, originalProducer := producerSources[0].LinkedProducer(); originalProducer {
			return r.returnOriginalProducerCards(prim)
		}
	}
	var recipient game.PlayerReference
	if prim.Recipient.Exists {
		recipient = prim.Recipient.Val
	}
	if len(prim.Sources) > 0 {
		refs := make([]game.CardReference, 0, len(prim.Sources))
		for _, source := range prim.Sources {
			ref, ok := source.CardRef()
			if !ok {
				return nil
			}
			refs = append(refs, ref)
		}
		return r.putReferencedCardsOnBattlefieldCollecting(
			refs,
			recipient,
			prim.ContinuousEffects,
			battlefieldEntryOptions(prim),
		)
	}
	if card, ok := prim.Source.CardRef(); ok {
		if len(prim.LinkedReturnZones) > 0 {
			_, fromZone, resolved := resolveCardReference(r.game, r.obj, card)
			if !resolved || !slices.Contains(prim.LinkedReturnZones, fromZone) {
				return nil
			}
		}
		ownerControl := !prim.Recipient.Exists &&
			(card.Kind == game.CardReferenceEvent || card.Kind == game.CardReferenceCaptured)
		options := battlefieldEntryOptions(prim)
		if prim.EntryAttachedTo.Exists {
			host, ok := resolveObjectReference(r.game, r.obj, prim.EntryAttachedTo.Val)
			if !ok || !activeBattlefieldPermanent(host.permanent) {
				return nil
			}
			options.auraAttachment = opt.Val(game.PermanentTarget(host.permanent.ObjectID))
		}
		permanent, succeeded := r.putReferencedCardOnBattlefieldValue(
			card,
			recipient,
			prim.ContinuousEffects,
			options,
			ownerControl,
		)
		if !succeeded {
			return nil
		}
		return []*game.Permanent{permanent}
	}
	key, ok := prim.Source.LinkedKey()
	if !ok {
		return nil
	}
	if permanent, entered := r.putLinkedCardOnBattlefieldValue(key, recipient, battlefieldEntryOptions(prim)); entered {
		return []*game.Permanent{permanent}
	}
	var controllerOverride opt.V[game.PlayerID]
	if prim.Recipient.Exists {
		if controller, ok := r.recipientController(recipient); ok {
			controllerOverride = opt.Val(controller)
		}
	}
	return r.returnLinkedNonBattlefieldPermanents(string(key), prim.LinkedReturnZonesOrExile(), controllerOverride, battlefieldEntryOptions(prim))
}

// declareEnteredPermanentsAttacking puts each permanent that just entered the
// battlefield into combat attacking, through the same entry-attack choice as a
// created attacking token (CR 508.4). Each one's controller chooses what it
// attacks; a noncreature, or a creature not controlled by the attacking player
// or entering outside combat, stays on the battlefield without attacking (CR
// 506.3a-b). No attack event is emitted, so it never "attacked".
func (r *effectResolver) declareEnteredPermanentsAttacking(permanents []*game.Permanent) {
	for _, permanent := range permanents {
		if permanent == nil {
			continue
		}
		controller := effectiveController(r.game, permanent)
		declareCreatedTokensAttacking(r.engine, r.game, controller, []*game.Permanent{permanent}, r.agents, r.log)
	}
}

// tokenAmountUnset reports whether a CreateToken's Amount is the zero/unset
// Quantity — a plain "create a token" with no explicit or dynamic count. Only
// that unset default is floored up to a single token; an explicit fixed amount
// or a dynamic amount that resolves to <= 0 honors the 0 and creates no tokens.
func tokenAmountUnset(q game.Quantity) bool {
	return !q.IsDynamic() && q.Value() == 0
}

func handleCreateToken(r *effectResolver, prim game.CreateToken) effectResolved {
	amount := r.quantity(prim.Amount)
	if amount < 1 {
		// A plain "create a token" carries no explicit or dynamic count (the
		// zero-value Quantity); default it to a single token. But a dynamic or
		// explicit amount that legitimately resolves to <= 0 must honor that and
		// create no tokens — Curious Herd ("create X 3/3 Beasts, where X is the
		// number of artifacts that player controls") targeting a player with 0
		// artifacts, or Tempt with Vengeance at X=0, create zero, not one.
		if tokenAmountUnset(prim.Amount) {
			amount = 1
		} else {
			amount = 0
		}
	}
	res := effectResolved{accepted: true, amount: amount}
	if prim.PublishLinked != "" {
		clearLinkedObjects(r.game, linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked)))
	}
	if prim.AttackEachOtherOpponent {
		return r.createTokensAttackingEachOtherOpponent(prim)
	}
	if prim.MustAttackEachOpponentThisTurn {
		return r.createTokensRequiredToAttackEachOpponent(prim, res.amount)
	}
	if prim.RecipientGroup.Kind != game.PlayerGroupReferenceNone {
		return r.createTokenForGroup(prim, res.amount)
	}
	var recipientRef game.PlayerReference
	if prim.Recipient.Exists {
		recipientRef = prim.Recipient.Val
	}
	recipient, ok := r.recipientController(recipientRef)
	if !ok {
		return res
	}
	var attackingDefender game.PlayerID
	if prim.EntryAttackingDefender.Exists {
		var defenderOK bool
		attackingDefender, defenderOK = r.resolvePlayer(prim.EntryAttackingDefender.Val)
		if !defenderOK {
			return res
		}
	}
	if spec, ok := prim.Source.TokenCopy(); ok && spec.Source == game.TokenCopySourceEachInGroup {
		return r.createCopyTokensForEach(prim, spec, recipient)
	}
	if spec, ok := prim.Source.TokenCopy(); ok && spec.Source == game.TokenCopySourceChosenFromTriggerBatch {
		return r.createCopyTokenFromTriggerBatch(prim, spec, recipient)
	}
	if spec, ok := prim.Source.TokenCopy(); ok && spec.Source == game.TokenCopySourceChosenControlledCreatureToken {
		return r.populate(prim, spec, recipient)
	}
	if spec, ok := prim.Source.TokenCopy(); ok && spec.Source == game.TokenCopySourceChosenFromGroup {
		return r.createCopyTokenFromChosenGroup(prim, spec, recipient, res.amount)
	}
	if prim.PublishCountGroup != "" {
		r.publishCountGroup(prim)
	}
	token, ok := r.typedTokenDefinition(prim.Source)
	if !ok {
		return res
	}
	entryFace := game.FaceFront
	if spec, copied := prim.Source.TokenCopy(); copied && spec.Source == game.TokenCopySourceObject && token.Back.Exists {
		if source, available := resolveObjectReference(r.game, r.obj, spec.Object); available {
			if source.permanent != nil {
				entryFace = source.permanent.Face
			} else {
				entryFace = source.snapshot.Face
			}
		}
	}
	var attachedTo *game.Permanent
	if prim.EntryAttachedTo.Exists {
		resolved, resolvedOK := resolveObjectReference(r.game, r.obj, prim.EntryAttachedTo.Val)
		if !resolvedOK || resolved.permanent == nil {
			return res
		}
		attachedTo = resolved.permanent
	}

	if prim.Power.Exists && prim.Toughness.Exists {
		sized := *token
		sized.Power = opt.Val(game.PT{Value: r.quantity(prim.Power.Val)})
		sized.Toughness = opt.Val(game.PT{Value: r.quantity(prim.Toughness.Val)})
		token = &sized
	}
	var created []*game.Permanent
	if attachedTo != nil {
		created, ok = createTokenPermanentsCollectingAttachedWithChoices(r.engine, r.game, recipient, token, res.amount, prim.EntryTapped, attachedTo, r.agents, r.log, entryFace)
	} else {
		created, ok = createTokenPermanentsCollectingWithChoices(r.engine, r.game, recipient, token, res.amount, prim.EntryTapped, r.agents, r.log, entryFace)
	}
	if !ok {
		return res
	}

	if prim.EntryAttacking {
		declareCreatedTokensAttacking(r.engine, r.game, recipient, created, r.agents, r.log)
	}
	if prim.EntryAttackingDefender.Exists {
		for _, token := range created {
			declareTokenAttackingDefender(r.game, recipient, token, attackingDefender)
		}
	}
	if prim.AttackSameAsSource {
		r.declareTokensAttackingSameAsSource(created)
	}
	if prim.AttackSameAsObject.Exists {
		r.declareTokensAttackingSameAsObject(created, prim.AttackSameAsObject.Val)
	}
	if prim.EntryBlocking.Exists {
		r.putEnteredPermanentsBlocking(created, prim.EntryBlocking.Val)
	}
	r.publishEnteredPermanents(prim.PublishLinked, created...)
	res.amount = len(created)
	res.succeeded = res.amount > 0
	return res
}

// publishCountGroup snapshots the permanents that a DynamicAmountCountSelector
// amount counted into an object-scoped linked group, so a later CorrelatedFight
// (or any consumer of the group) can pair against the exact set of permanents
// whose count produced the tokens. The snapshot is taken before the tokens are
// created so the freshly created tokens can never be mistaken for members of the
// counted set. Members are recorded in board order by object ID, and departed or
// control-changed permanents are re-resolved by ID at consumption time, so the
// group preserves the one-to-one correspondence that "Each of those tokens
// fights a different one of those creatures" (Ezuri's Predation) requires.
func (r *effectResolver) publishCountGroup(prim game.CreateToken) {
	dynamic := prim.Amount.DynamicAmount()
	if !dynamic.Exists {
		return
	}
	members := r.groupPermanents(dynamic.Val.Group)
	key := linkedObjectSourceKey(r.game, r.obj, string(prim.PublishCountGroup))
	clearLinkedObjects(r.game, key)
	for _, permanent := range members {
		rememberLinkedObject(r.game, key, game.LinkedObjectRef{ObjectID: permanent.ObjectID, CardID: permanent.CardInstanceID})
	}
}

func (r *effectResolver) populate(prim game.CreateToken, spec game.TokenCopySpec, recipient game.PlayerID) effectResolved {
	res := effectResolved{accepted: true}
	var candidates []*game.Permanent
	for _, permanent := range r.game.Battlefield {
		if permanent == nil || permanent.PhasedOut || !permanent.Token ||
			effectiveController(r.game, permanent) != recipient ||
			!permanentHasType(r.game, permanent, types.Creature) {
			continue
		}
		candidates = append(candidates, permanent)
	}
	chosen, ok := r.chooseOnePermanentAmong(candidates, "Choose a creature token to populate")
	if !ok {
		return res
	}
	source, ok := permanentCopyDef(r.game, chosen)
	if !ok {
		return res
	}
	def, ok := applyTokenCopyOverrides(source, spec)
	if !ok {
		return res
	}
	created, ok := createTokenPermanentsCollectingWithChoices(r.engine, r.game, recipient, def, 1, prim.EntryTapped, r.agents, r.log)
	if ok {
		if prim.EntryBlocking.Exists {
			r.putEnteredPermanentsBlocking(created, prim.EntryBlocking.Val)
		}
		r.publishEnteredPermanents(prim.PublishLinked, created...)
	}
	res.succeeded = ok
	return res
}

// createCopyTokenFromChosenGroup has the resolving controller choose one live
// permanent from an arbitrary GroupReference and creates the requested number of
// copies. The created batch participates in the ordinary attack-entry and linked
// capture machinery, including token-creation replacement effects.
func (r *effectResolver) createCopyTokenFromChosenGroup(
	prim game.CreateToken,
	spec game.TokenCopySpec,
	recipient game.PlayerID,
	amount int,
) effectResolved {
	res := effectResolved{accepted: true}
	if spec.Group == nil {
		return res
	}
	chosen, ok := r.chooseOnePermanentAmong(r.groupPermanents(*spec.Group), "Choose a permanent to copy")
	if !ok {
		return res
	}
	source, ok := permanentCopyDef(r.game, chosen)
	if !ok {
		return res
	}
	def, ok := applyTokenCopyOverrides(source, spec)
	if !ok {
		return res
	}
	created, ok := createTokenPermanentsCollectingWithChoices(
		r.engine,
		r.game,
		recipient,
		def,
		amount,
		prim.EntryTapped,
		r.agents,
		r.log,
	)
	if !ok {
		return res
	}
	switch {
	case prim.EntryAttacking:
		declareCreatedTokensAttacking(r.engine, r.game, recipient, created, r.agents, r.log)
	case prim.EntryAttackingDefender.Exists:
		defender, defenderOK := r.resolvePlayer(prim.EntryAttackingDefender.Val)
		if defenderOK {
			for _, token := range created {
				declareTokenAttackingDefender(r.game, recipient, token, defender)
			}
		}
	case prim.AttackSameAsSource:
		r.declareTokensAttackingSameAsSource(created)
	case prim.AttackSameAsObject.Exists:
		r.declareTokensAttackingSameAsObject(created, prim.AttackSameAsObject.Val)
	case prim.EntryBlocking.Exists:
		r.putEnteredPermanentsBlocking(created, prim.EntryBlocking.Val)
	default:
	}
	r.publishEnteredPermanents(prim.PublishLinked, created...)
	res.amount = len(created)
	res.succeeded = len(created) > 0
	return res
}

// createTokensAttackingEachOtherOpponent creates one token per opponent of the
// ability's controller other than the defending player of the attack that
// triggered the ability, offering a separate "you may" for each and putting each
// accepted token onto the battlefield tapped and attacking that opponent
// (CR 508.4). It backs the myriad keyword (CR 702.116): "for each opponent other
// than the defending player, you may create a token that's a copy of this
// creature that's tapped and attacking that player." The controller owns every
// token regardless of which opponent it attacks; opponents are visited in APNAP
// order for determinism. When PublishLinked is set, every created token is
// remembered under that key so a paired end-of-combat delayed trigger can exile
// the whole set. The reported amount is the number of tokens created.
func (r *effectResolver) createTokensAttackingEachOtherOpponent(prim game.CreateToken) effectResolved {
	res := effectResolved{accepted: true}
	controller := r.obj.Controller
	defender, hasDefender := r.triggerEventDefendingPlayer()
	opponents := playersInAPNAPOrder(r.game, aliveOpponents(r.game, controller))
	var created []*game.Permanent
	for _, opponent := range opponents {
		if hasDefender && opponent == defender {
			continue
		}
		if !isPlayerAlive(r.game, opponent) {
			continue
		}
		if !r.engine.chooseMay(r.game, r.agents, controller, "Create a token copy attacking another opponent?", r.log) {
			continue
		}
		token, ok := r.typedTokenDefinition(prim.Source)
		if !ok {
			continue
		}
		tokens, ok := createTokenPermanentsCollectingWithChoices(r.engine, r.game, controller, token, 1, prim.EntryTapped, r.agents, r.log)
		if !ok {
			continue
		}
		for _, permanent := range tokens {
			declareTokenAttackingDefender(r.game, controller, permanent, opponent)
		}
		created = append(created, tokens...)
		res.amount += len(tokens)
	}
	r.publishEnteredPermanents(prim.PublishLinked, created...)
	res.succeeded = res.amount > 0
	return res
}

// createTokensRequiredToAttackEachOpponent creates amount tokens for each living
// opponent of the ability's controller in one simultaneous creation and binds
// each created token to one opponent with its own directed must-attack
// requirement for this turn (CR 702.141a, CR 508.1d): "For each opponent, create
// a token copy that attacks that opponent this turn if able." Tokens are
// assigned to opponents in APNAP order, round-robin in creation order, so a
// token-creation replacement that adds tokens still leaves each one bound to a
// single opponent. When PublishLinked is set the whole cohort is remembered
// under that key for follow-up instructions such as granted haste and a delayed
// sacrifice. The reported amount is the number of tokens created.
func (r *effectResolver) createTokensRequiredToAttackEachOpponent(prim game.CreateToken, amount int) effectResolved {
	res := effectResolved{accepted: true}
	controller := r.obj.Controller
	opponents := playersInAPNAPOrder(r.game, aliveOpponents(r.game, controller))
	if amount < 1 || len(opponents) == 0 {
		return res
	}
	token, ok := r.typedTokenDefinition(prim.Source)
	if !ok {
		return res
	}
	if prim.Power.Exists && prim.Toughness.Exists {
		sized := *token
		sized.Power = opt.Val(game.PT{Value: r.quantity(prim.Power.Val)})
		sized.Toughness = opt.Val(game.PT{Value: r.quantity(prim.Toughness.Val)})
		token = &sized
	}
	created, ok := createTokenPermanentsCollectingWithChoices(r.engine, r.game, controller, token, amount*len(opponents), prim.EntryTapped, r.agents, r.log)
	if !ok {
		return res
	}
	requirements := make([]game.RuleEffect, 0, len(created))
	for i, permanent := range created {
		requirements = append(requirements, game.RuleEffect{
			Kind:                 game.RuleEffectMustAttack,
			AffectedObjectID:     permanent.ObjectID,
			RequiredAttackTarget: opt.Val(opponents[i%len(opponents)]),
		})
	}
	createRuleEffectTemplates(r.game, r.obj, opt.V[game.ObjectReference]{}, requirements, game.DurationThisTurn)
	r.publishEnteredPermanents(prim.PublishLinked, created...)
	res.amount = len(created)
	res.succeeded = res.amount > 0
	return res
}

// triggerEventDefendingPlayer reports the defending player of the attack that
// triggered the resolving ability, when the trigger event carries one (an
// attacker-declared or becomes-blocked/unblocked event). It backs "other than
// the defending player" iteration over the myriad creature's opponents.
func (r *effectResolver) triggerEventDefendingPlayer() (game.PlayerID, bool) {
	if r.obj == nil || !r.obj.HasTriggerEvent || !defendingPlayerEvent(r.obj.TriggerEvent.Kind) {
		return 0, false
	}
	return r.obj.TriggerEvent.Player, true
}

// declareTokensAttackingSameAsSource puts each created token onto the
// battlefield attacking the same player, planeswalker, or battle the resolving
// ability's source creature is attacking. It backs effects such as mobilize and
// Saddle-contributor copy tokens. It prefers the source's live attack declaration
// so a planeswalker or battle
// target carries over, and falls back to the defending player recorded on the
// trigger event when the source has already left combat, so token creation still
// joins the correct player's combat. With no attack to join, the tokens stay on
// the battlefield without attacking.
func (r *effectResolver) declareTokensAttackingSameAsSource(tokens []*game.Permanent) {
	target, ok := r.sourceAttackTarget()
	if !ok {
		return
	}
	controller := r.obj.Controller
	for _, token := range tokens {
		declareTokenAttackingTarget(r.game, controller, token, target)
	}
}

// declareTokensAttackingSameAsObject puts each created token into combat against
// the same player, planeswalker, or battle as the referenced attacking permanent.
// A reference that no longer resolves to a live attacker leaves the tokens on the
// battlefield without attacking.
func (r *effectResolver) declareTokensAttackingSameAsObject(tokens []*game.Permanent, ref game.ObjectReference) {
	resolved, ok := resolveObjectReference(r.game, r.obj, ref)
	if !ok || resolved.permanent == nil {
		return
	}
	declaration, ok := attackDeclarationForAttacker(r.game, resolved.permanent.ObjectID)
	if !ok {
		return
	}
	for _, token := range tokens {
		declareTokenAttackingTarget(r.game, r.obj.Controller, token, declaration.Target)
	}
}

// sourceAttackTarget resolves the target a source creature's created tokens
// attack: the source's live attack declaration target when it is still attacking,
// otherwise the exact permanent attack target or defending player recorded on the
// trigger event.
func (r *effectResolver) sourceAttackTarget() (game.AttackTarget, bool) {
	if r.obj != nil {
		if declaration, ok := attackDeclarationForAttacker(r.game, r.obj.SourceID); ok {
			return declaration.Target, true
		}
		if r.obj.HasTriggerEvent && defendingPlayerEvent(r.obj.TriggerEvent.Kind) {
			target := r.obj.TriggerEvent.AttackTarget
			if !target.NoTarget && isPlayerAlive(r.game, target.Player) {
				switch {
				case target.PlaneswalkerID != 0:
					if _, ok := permanentByObjectID(r.game, target.PlaneswalkerID); ok {
						return target, true
					}
				case target.BattleID != 0:
					if _, ok := permanentByObjectID(r.game, target.BattleID); ok {
						return target, true
					}
				default:
				}
			}
		}
	}
	if defender, ok := r.triggerEventDefendingPlayer(); ok {
		return game.AttackTarget{Player: defender}, true
	}
	return game.AttackTarget{}, false
}

// createTokenForGroup creates the token for every player in the primitive's
// recipient group ("Each player creates a 1/1 white Soldier creature token.",
// "Each opponent creates a Treasure token."). Members are resolved in APNAP
// order so the created tokens enter in the correct turn-based sequence, and each
// member receives the full token amount. The reported amount is the total number
// of tokens created across the group.
func (r *effectResolver) createTokenForGroup(prim game.CreateToken, amount int) effectResolved {
	res := effectResolved{accepted: true}
	token, ok := r.typedTokenDefinition(prim.Source)
	if !ok {
		return res
	}
	if prim.Power.Exists && prim.Toughness.Exists {
		sized := *token
		sized.Power = opt.Val(game.PT{Value: r.quantity(prim.Power.Val)})
		sized.Toughness = opt.Val(game.PT{Value: r.quantity(prim.Toughness.Val)})
		token = &sized
	}
	members := playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.RecipientGroup))
	var plans []tokenCreationPlan
	total := 0
	for _, member := range members {
		for _, plan := range planTokenCreation(r.game, member, token, amount) {
			plans = append(plans, plan)
			total += plan.count
		}
	}
	if total == 0 {
		return res
	}
	created, ok := createPlannedTokenEntries(r.engine, r.game, plans, tokenCreationSimultaneousID(r.game, total),
		prim.EntryTapped, nil, r.agents, r.log)
	if !ok {
		return res
	}
	for _, member := range members {
		if prim.EntryAttacking {
			var tokens []*game.Permanent
			for _, permanent := range created {
				if permanent.Owner == member {
					tokens = append(tokens, permanent)
				}
			}
			declareCreatedTokensAttacking(r.engine, r.game, member, tokens, r.agents, r.log)
		}
	}
	res.amount = len(created)
	res.succeeded = res.amount > 0
	r.publishEnteredPermanents(prim.PublishLinked, created...)
	return res
}

// createCopyTokensForEach creates one token copying each member of the spec's
// controlled battlefield group ("For each token you control, create a token
// that's a copy of that permanent." — Second Harvest). It snapshots the group
// and builds every copy definition before creating any token so the new tokens
// are not themselves copied (the copies are created simultaneously, CR 707).
func (r *effectResolver) createCopyTokensForEach(prim game.CreateToken, spec game.TokenCopySpec, recipient game.PlayerID) effectResolved {
	res := effectResolved{accepted: true}
	members := r.groupPermanents(*spec.Group)
	type memberCopy struct {
		member id.ID
		def    *game.CardDef
	}
	copies := make([]memberCopy, 0, len(members))
	for _, member := range members {
		source, ok := permanentCopyDef(r.game, member)
		if !ok {
			continue
		}
		def, ok := applyTokenCopyOverrides(source, spec)
		if !ok {
			continue
		}
		copies = append(copies, memberCopy{member: member.ObjectID, def: def})
	}
	blockBatchID := id.ID(0)
	if prim.EntryBlockingCopySource || prim.EntryBlocking.Exists {
		blockBatchID = r.game.IDGen.Next()
	}
	var blockingAttacker id.ID
	if prim.EntryBlocking.Exists {
		if resolved, ok := resolveObjectReference(r.game, r.obj, prim.EntryBlocking.Val); ok && resolved.permanent != nil {
			blockingAttacker = resolved.permanent.ObjectID
		}
	}
	for _, copied := range copies {
		created, ok := createTokenPermanentsCollectingWithChoices(r.engine, r.game, recipient, copied.def, 1, prim.EntryTapped, r.agents, r.log)
		if !ok {
			continue
		}
		if prim.EntryAttacking {
			declareCreatedTokensAttacking(r.engine, r.game, recipient, created, r.agents, r.log)
		}
		attacker := blockingAttacker
		if prim.EntryBlockingCopySource {
			attacker = copied.member
		}
		if attacker != 0 {
			for _, token := range created {
				putEnteredBlocking(r.game, token, attacker, blockBatchID)
			}
		}
		r.publishEnteredPermanents(prim.PublishLinked, created...)
		res.amount++
		res.succeeded = true
	}
	return res
}

// createCopyTokenFromTriggerBatch creates one token copying a controller-chosen
// member of the resolving ability's triggering event batch ("create a token
// that's a copy of one of them.", Twilight Diviner). The candidate set is the
// permanents that triggered the resolving ability and are still on the
// battlefield; the controller chooses one and the token starts as a copy of it,
// applying the spec's copy modifiers. No candidates yields no token.
func (r *effectResolver) createCopyTokenFromTriggerBatch(prim game.CreateToken, spec game.TokenCopySpec, recipient game.PlayerID) effectResolved {
	res := effectResolved{accepted: true}
	candidates := r.triggeringBatchPermanents()
	chosen := r.chooseTriggeringBatchMember(recipient, candidates)
	if chosen == nil {
		return res
	}
	source, ok := permanentCopyDef(r.game, chosen)
	if !ok {
		return res
	}
	def, ok := applyTokenCopyOverrides(source, spec)
	if !ok {
		return res
	}
	created, ok := createTokenPermanentsCollectingWithChoices(r.engine, r.game, recipient, def, 1, prim.EntryTapped, r.agents, r.log)
	if !ok {
		return res
	}
	if prim.EntryAttacking {
		declareCreatedTokensAttacking(r.engine, r.game, recipient, created, r.agents, r.log)
	}
	if prim.EntryBlocking.Exists {
		r.putEnteredPermanentsBlocking(created, prim.EntryBlocking.Val)
	}
	r.publishEnteredPermanents(prim.PublishLinked, created...)
	res.amount = 1
	res.succeeded = true
	return res
}

// triggeringBatchPermanents returns the battlefield permanents that triggered
// the resolving ability: the entering permanents of its triggering event batch
// (the primary event plus every event sharing its simultaneous batch) that still
// match the ability's own trigger pattern and remain on the battlefield. The
// list is deduplicated and order-stable in event order.
func (r *effectResolver) triggeringBatchPermanents() []*game.Permanent {
	obj := r.obj
	if obj == nil || !obj.HasTriggerEvent {
		return nil
	}
	pattern, ok := resolvingTriggerPattern(r.game, obj)
	if !ok {
		return nil
	}
	source, _ := permanentByObjectID(r.game, obj.SourceID)
	batchID := obj.TriggerEvent.SimultaneousID
	seen := make(map[id.ID]bool)
	var members []*game.Permanent
	consider := func(event game.Event) {
		if event.PermanentID == 0 || seen[event.PermanentID] {
			return
		}
		if !triggerMatchesEvent(r.game, source, pattern, event) {
			return
		}
		permanent, ok := permanentByObjectID(r.game, event.PermanentID)
		if !ok || !activeBattlefieldPermanent(permanent) {
			return
		}
		seen[event.PermanentID] = true
		members = append(members, permanent)
	}
	consider(obj.TriggerEvent)
	if batchID != 0 {
		for _, event := range r.game.Events {
			if event.SimultaneousID == batchID {
				consider(event)
			}
		}
	}
	return members
}

// chooseTriggeringBatchMember asks chooser to pick one of the triggering-batch
// candidates to copy. A single candidate is chosen automatically; an empty set
// yields nil.
func (r *effectResolver) chooseTriggeringBatchMember(chooser game.PlayerID, candidates []*game.Permanent) *game.Permanent {
	if len(candidates) == 0 {
		return nil
	}
	if len(candidates) == 1 {
		return candidates[0]
	}
	options := make([]game.ChoiceOption, 0, len(candidates))
	for i, candidate := range candidates {
		options = append(options, game.ChoiceOption{Index: i, Label: permanentChoiceLabel(r.game, candidate)})
	}
	selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           chooser,
		Prompt:           "Choose a creature to copy",
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}, r.log)
	if len(selected) != 1 || selected[0] < 0 || selected[0] >= len(candidates) {
		return candidates[0]
	}
	return candidates[selected[0]]
}

// resolvingTriggerPattern returns the trigger pattern of the triggered ability
// represented by obj, whether it is an inline-generated trigger or an ability
// addressable on the source definition by AbilityIndex.
func resolvingTriggerPattern(g *game.Game, obj *game.StackObject) (*game.TriggerPattern, bool) {
	if obj.InlineTrigger != nil {
		return &obj.InlineTrigger.Trigger.Pattern, true
	}
	def, ok := stackObjectSourceDef(g, obj)
	if !ok {
		return nil, false
	}
	body, ok := def.BodyAt(obj.AbilityIndex).(*game.TriggeredAbility)
	if !ok {
		return nil, false
	}
	return &body.Trigger.Pattern, true
}

func handleShufflePermanentIntoLibrary(r *effectResolver, prim game.ShufflePermanentIntoLibrary) effectResolved {
	res := effectResolved{accepted: true}
	resolved, ok := resolveObjectReference(r.game, r.obj, prim.Object)
	if !ok {
		return res
	}
	if resolved.permanent != nil {
		owner := resolved.permanent.Owner
		if !movePermanentToZone(r.game, resolved.permanent, zone.Library) {
			return res
		}
		if player, ok := playerByID(r.game, owner); ok {
			player.Library.Shuffle(r.engine.rng)
		}
		res.succeeded = true
		return res
	}
	// The permanent has left the battlefield: a dies / put-into-graveyard
	// trigger's "Shuffle it into its owner's library." resolves after the object
	// became a card in the graveyard, so its last-known snapshot names the card
	// to move. Shuffle that card from wherever it now is into its owner's
	// library. A token snapshot carries no card and ceases to exist, so it moves
	// nothing (CR 111.7).
	cardID := resolved.snapshot.CardID
	if cardID == 0 {
		return res
	}
	owner := resolved.snapshot.Owner
	current, ok := cardZone(r.game, cardID)
	if !ok || current != zone.Graveyard {
		// The card only remains this ability's object while it stays in the
		// graveyard it went to on death (CR 400.7). If it left in response to the
		// trigger — an opponent exiling it, the owner returning it to hand — it is
		// a new object the ability no longer tracks, so shuffle nothing rather
		// than dragging it out of its new zone. This lets the documented response
		// (exile it from the graveyard before it is shuffled) work.
		return res
	}
	if !moveCardBetweenZones(r.game, owner, cardID, current, zone.Library) {
		return res
	}
	if player, ok := playerByID(r.game, owner); ok {
		player.Library.Shuffle(r.engine.rng)
	}
	res.succeeded = true
	return res
}

func handleDiscoverCards(r *effectResolver, prim game.DiscoverCards) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	res.succeeded = r.engine.resolveDiscover(r.game, r.obj, res.amount, r.agents, r.log)
	return res
}

// handleChooseFromZone resolves the canonical choose-from-zone primitive: the
// resolving player chooses cards from prim.SourceZone matching prim.Filter, and
// each chosen card moves to prim.Destination with prim.Riders applied. It is the
// single runtime handler for the retired per-family wrappers (exile from hand /
// graveyard, put from hand, return from graveyard), all of which now lower to a
// game.ChooseFromZone envelope. res.amount preserves the requested quantity (the
// historical resolution reported the requested amount rather than the number
// chosen).
func handleChooseFromZone(r *effectResolver, prim game.ChooseFromZone) effectResolved {
	res := r.resolveChooseFromZone(prim)
	res.amount = r.quantity(prim.Quantity)
	return res
}

// handleCastForFree has the resolving player cast one card matching the
// selection from prim.Zone without paying its mana cost. It offers only cards
// with a legal cast choice; the enclosing instruction's Optional flag already
// gathered "you may" consent, so here the player picks which eligible spell to
// cast, casting nothing when none qualify.
//
// DO-NOT-COPY(zone-choice): the chosen card is cast (put on the stack) rather
// than moved to a destination zone, so it has no game.ChooseFromZone movement to
// reuse; prefer game.ChooseFromZone. (retire: #1396)
func handleCastForFree(r *effectResolver, prim game.CastForFree) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	if prim.Card.Kind != game.CardReferenceNone {
		cardID, fromZone, ok := resolveCardReference(r.game, r.obj, prim.Card)
		if !ok || fromZone != prim.Zone {
			return res
		}
		if prim.PayManaCost {
			if r.engine.castPaidTargetedSpell(r.game, playerID, cardID, prim.Zone, r.agents, r.log) {
				res.succeeded = true
			}
			return res
		}
		if r.engine.castFreeTargetedSpell(r.game, playerID, cardID, prim.Zone, prim.ExileOnResolution, r.agents, r.log) {
			res.succeeded = true
		}
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	maxManaValue := opt.V[int]{}
	if prim.MaxManaValueFromX {
		maxManaValue = opt.Val(r.obj.XValue)
	}
	var candidates []id.ID
	for _, cardID := range castSourceZoneCards(player, prim.Zone) {
		card, cardOK := r.game.GetCardInstance(cardID)
		if !cardOK {
			continue
		}
		if len(r.engine.freeCastOptionsForCard(
			r.game,
			playerID,
			card,
			prim.Zone,
			prim.Selection,
			maxManaValue,
		)) == 0 {
			continue
		}
		candidates = append(candidates, cardID)
	}
	if len(candidates) > 0 {
		options := make([]game.ChoiceOption, len(candidates))
		for i, cardID := range candidates {
			options[i] = game.ChoiceOption{
				Index: i,
				Label: cardChoiceLabel(r.game, cardID),
				Card:  cardChoiceInfo(r.game, cardID),
			}
		}
		selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
			Kind:             game.ChoiceResolution,
			Player:           playerID,
			Prompt:           "Choose a spell to cast without paying its mana cost",
			Options:          options,
			MinChoices:       1,
			MaxChoices:       1,
			DefaultSelection: firstChoiceIndices(1),
		}, r.log)
		if len(selected) != 1 || selected[0] < 0 || selected[0] >= len(candidates) {
			return res
		}
		idx := selected[0]
		if r.engine.chooseAndCastFreeSpellFromSource(
			r.game,
			player,
			playerID,
			candidates[idx],
			prim.Zone,
			prim.Selection,
			maxManaValue,
			false,
			r.agents,
			r.log,
		) {
			res.succeeded = true
			return res
		}
	}
	return res
}

// handleMassReturnFromGraveyard returns every matching graveyard card at once
// with no player choice, optionally scanning multiple players' graveyards
// (SourceGroup) and entering cards under their owners' control (ControlledByOwner).
//
// DO-NOT-COPY(zone-choice): the player makes no choice (all matching cards move)
// and the candidate pool spans several players' graveyards, neither of which the
// single-zone, choice-issuing game.ChooseFromZone envelope models; prefer
// game.ChooseFromZone. (retire: #1396)
func handleMassReturnFromGraveyard(r *effectResolver, prim game.MassReturnFromGraveyard) effectResolved {
	res := effectResolved{accepted: true}
	controllerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	var sources []game.PlayerID
	if prim.SourceGroup.Kind != game.PlayerGroupReferenceNone {
		sources = playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.SourceGroup))
	} else {
		sources = []game.PlayerID{controllerID}
	}
	type graveyardCandidate struct {
		cardID id.ID
		owner  game.PlayerID
	}
	var candidates []graveyardCandidate
	for _, owner := range sources {
		player, playerOK := playerByID(r.game, owner)
		if !playerOK {
			continue
		}
		for _, cardID := range player.Graveyard.All() {
			card, cardOK := r.game.GetCardInstance(cardID)
			if !cardOK {
				continue
			}
			if matchSelection(&selectionSubject{
				kind:              subjectCard,
				g:                 r.game,
				card:              card,
				viewer:            owner,
				resolutionChoices: r.obj.ResolutionChoices,
			}, &prim.Selection) {
				candidates = append(candidates, graveyardCandidate{cardID: cardID, owner: owner})
			}
		}
	}
	if prim.FromTriggerBatch {
		batch := triggerBatchCardIDs(r.game, r.obj)
		filtered := candidates[:0]
		for _, candidate := range candidates {
			if batch[candidate.cardID] {
				filtered = append(filtered, candidate)
			}
		}
		candidates = filtered
	}
	if len(candidates) == 0 {
		return res
	}
	if prim.Destination == zone.Battlefield {
		resolved := make([]resolvedBattlefieldCard, 0, len(candidates))
		for _, candidate := range candidates {
			card, cardOK := r.game.GetCardInstance(candidate.cardID)
			if !cardOK {
				continue
			}
			controller := controllerID
			if prim.ControlledByOwner {
				controller = candidate.owner
			}
			resolved = append(resolved, resolvedBattlefieldCard{
				card:       card,
				fromZone:   zone.Graveyard,
				controller: controller,
			})
		}
		res.succeeded = r.putResolvedCardsOnBattlefieldValue(resolved, nil, permanentCreationOptions{ForceTapped: prim.EntryTapped})
		return res
	}
	for _, candidate := range candidates {
		card, cardOK := r.game.GetCardInstance(candidate.cardID)
		if !cardOK {
			continue
		}
		if moveCardBetweenZonesWithPlacement(r.game, card.Owner, candidate.cardID, zone.Graveyard, prim.Destination, false) {
			res.succeeded = true
		}
	}
	return res
}

// triggerBatchCardIDs returns the card IDs that triggered the resolving
// one-or-more zone-change ability: the cards whose simultaneous zone-change
// events (the retained trigger event plus every event of the same one-or-more
// occurrence, sameOneOrMoreOccurrence) match the resolving trigger's pattern. Filtering by the
// pattern keeps "put them onto the battlefield" restricted to the cards the
// trigger actually fired for (e.g. only the land cards of "one or more land
// cards"), mirroring triggeringBatchPermanents for graveyard-bound cards.
func triggerBatchCardIDs(g *game.Game, obj *game.StackObject) map[id.ID]bool {
	if obj == nil || !obj.HasTriggerEvent {
		return nil
	}
	pattern, ok := resolvingTriggerPattern(g, obj)
	if !ok {
		return nil
	}
	source, _ := permanentByObjectID(g, obj.SourceID)
	ids := make(map[id.ID]bool)
	consider := func(event game.Event) {
		if event.CardID == 0 || ids[event.CardID] {
			return
		}
		if !triggerMatchesEvent(g, source, pattern, event) {
			return
		}
		ids[event.CardID] = true
	}
	consider(obj.TriggerEvent)
	for i := range g.Events {
		if sameOneOrMoreOccurrence(pattern, &obj.TriggerEvent, &g.Events[i]) {
			consider(g.Events[i])
		}
	}
	return ids
}

// handleMassReanimationExchange resolves "Each player exiles all <type> cards
// from their graveyard, then sacrifices all <type> they control, then puts all
// cards they exiled this way onto the battlefield." For every player it exiles
// the matching graveyard cards first, then sacrifices the matching battlefield
// permanents, then returns the just-exiled cards to the battlefield under their
// owners' control. Exiling before sacrificing keeps the freshly sacrificed
// permanents out of the returned set, realizing the "cards they exiled this way"
// back-reference.
func handleMassReanimationExchange(r *effectResolver, prim game.MassReanimationExchange) effectResolved {
	res := effectResolved{accepted: true}
	players := playersInAPNAPOrder(r.game, r.playerGroupMembers(game.AllPlayersReference()))
	resolver := newReferenceResolver(r.game, r.obj)
	type exiledCard struct {
		cardID id.ID
		owner  game.PlayerID
	}
	var exiled []exiledCard
	for _, owner := range players {
		player, ok := playerByID(r.game, owner)
		if !ok {
			continue
		}
		for _, cardID := range player.Graveyard.All() {
			card, cardOK := r.game.GetCardInstance(cardID)
			if !cardOK {
				continue
			}
			if handCardMatchesSelection(r.game, card, prim.Selection, owner) {
				exiled = append(exiled, exiledCard{cardID: cardID, owner: owner})
			}
		}
	}
	for _, candidate := range exiled {
		moveCardBetweenZonesWithPlacement(r.game, candidate.owner, candidate.cardID, zone.Graveyard, zone.Exile, false)
	}
	var sacrificed []*game.Permanent
	for _, permanent := range r.game.Battlefield {
		if permanentCantBeSacrificed(r.game, permanent) {
			continue
		}
		if resolver.permanentMatchesGroupSelection(&prim.Selection, nil, permanent) {
			sacrificed = append(sacrificed, permanent)
		}
	}
	if len(sacrificed) > 0 {
		sacrificePermanentsSimultaneously(r.game, sacrificed)
	}
	resolved := make([]resolvedBattlefieldCard, 0, len(exiled))
	for _, candidate := range exiled {
		card, cardOK := r.game.GetCardInstance(candidate.cardID)
		if !cardOK {
			continue
		}
		resolved = append(resolved, resolvedBattlefieldCard{
			card:       card,
			fromZone:   zone.Exile,
			controller: candidate.owner,
		})
	}
	res.succeeded = r.putResolvedCardsOnBattlefieldValue(resolved, nil, permanentCreationOptions{})
	return res
}

func handleMoveCard(r *effectResolver, prim game.MoveCard) effectResolved {
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		return handleMoveCardPlayerGroup(r, prim)
	}
	if prim.Player.Kind() != game.PlayerReferenceNone {
		return handleMoveCardZoneGroup(r, prim)
	}
	res := effectResolved{accepted: true}
	var publishKey game.LinkedObjectKey
	if prim.PublishLinkedProducer != "" {
		publishKey = r.originalProducerPublicationKey(prim.PublishLinkedProducer)
	}
	if prim.PublishLinked != "" {
		publishKey = linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
		if prim.PublishLinkedObjectScoped {
			publishKey = linkedObjectByObjectKey(r.game, r.obj, string(prim.PublishLinked))
		}
		if prim.ReplacePublishedLinked {
			clearLinkedObjects(r.game, publishKey)
		}
	}
	if prim.IncludeEventPermanentComponents {
		return handleMoveEventPermanentCards(r, prim, publishKey)
	}
	cardID, fromZone, ok := resolveCardReference(r.game, r.obj, prim.Card)
	if !ok || fromZone != prim.FromZone {
		return res
	}

	card, ok := r.game.GetCardInstance(cardID)
	if !ok {
		return res
	}
	if fromZone == zone.Library && prim.Destination == zone.Library {
		return r.placeObservedLibraryCard(card, prim.DestinationBottom)
	}
	originalZoneVersion := card.ZoneVersion
	r.publishCardScalars(card, prim.PublishDepartureCharacteristics, true)
	moved := moveCardBetweenZonesWithPlacement(r.game, card.Owner, cardID, fromZone, prim.Destination, prim.DestinationBottom)
	destinationCards, destinationOK := destinationZone(r.game, card.Owner, prim.Destination)
	reachedDestination := moved && destinationOK && destinationCards.Contains(cardID)
	res.succeeded = reachedDestination
	if reachedDestination {
		r.rememberResultCard(cardID)
		if prim.Card.Kind == game.CardReferenceTarget && len(r.resultObjects) > 0 {
			r.resultObjects[len(r.resultObjects)-1].TargetCardZoneVersion = opt.Val(originalZoneVersion)
		}
	}
	// Place the named exile counter only if the card actually landed in exile: a
	// CR 614/903.9 replacement or commander redirect can send an exile-bound move
	// elsewhere while still succeeding, and gating on the intended Destination
	// would orphan a counter on a card that never reached exile.
	if reachedDestination && prim.Counter.Exists && r.game.Players[card.Owner].Exile.Contains(cardID) {
		r.game.AddExileCounter(cardID, prim.Counter.Val, 1)
	}
	if reachedDestination && (prim.PublishLinked != "" || prim.PublishLinkedProducer != "") && r.game.Players[card.Owner].Exile.Contains(cardID) {
		var objectID id.ID
		if prim.Card.Kind == game.CardReferenceEvent &&
			r.obj != nil && r.obj.HasTriggerEvent &&
			r.obj.TriggerEvent.CardID == cardID {
			objectID = r.obj.TriggerEvent.PermanentID
		}
		rememberLinkedObject(
			r.game,
			publishKey,
			game.LinkedObjectRef{ObjectID: objectID, CardID: cardID, CardZoneVersion: card.ZoneVersion, CardZoneVersionSet: prim.PublishLinkedProducer != ""},
		)
	}
	return res
}

// handleMoveEventPermanentCards moves every exact card incarnation produced by
// the triggering permanent's battlefield departure. It is the merged-permanent
// form of MoveCard: each component is independently checked for the expected
// zone version, moved through replacement effects, and published only if it
// reaches the requested destination. The instruction succeeds when at least one
// tracked card reaches that destination.
func handleMoveEventPermanentCards(
	r *effectResolver,
	prim game.MoveCard,
	publishKey game.LinkedObjectKey,
) effectResolved {
	res := effectResolved{accepted: true}
	if r.obj == nil || !r.obj.HasTriggerEvent || r.obj.TriggerEvent.PermanentID == 0 {
		return res
	}
	snapshot, ok := lastKnownObject(r.game, r.obj.TriggerEvent.PermanentID)
	if !ok {
		return res
	}
	simultaneousID := r.game.IDGen.Next()
	for _, zoneCard := range snapshot.ZoneCards {
		card, ok := r.game.GetCardInstance(zoneCard.CardID)
		if !ok || card.ZoneVersion != zoneCard.ZoneVersion {
			continue
		}
		currentZone, ok := cardZone(r.game, card.ID)
		if !ok || currentZone != prim.FromZone {
			continue
		}
		moved := moveCardBetweenZonesInBatch(
			r.game,
			card.Owner,
			card.ID,
			currentZone,
			prim.Destination,
			prim.DestinationBottom,
			simultaneousID,
		)
		destinationCards, destinationOK := destinationZone(r.game, card.Owner, prim.Destination)
		reachedDestination := moved && destinationOK && destinationCards.Contains(card.ID)
		if !reachedDestination {
			continue
		}
		res.succeeded = true
		r.rememberResultCard(card.ID)
		if prim.Counter.Exists && prim.Destination == zone.Exile {
			r.game.AddExileCounter(card.ID, prim.Counter.Val, 1)
		}
		if (prim.PublishLinked != "" || prim.PublishLinkedProducer != "") && prim.Destination == zone.Exile {
			rememberLinkedObject(r.game, publishKey, game.LinkedObjectRef{
				ObjectID:           snapshot.ObjectID,
				CardID:             card.ID,
				CardZoneVersion:    card.ZoneVersion,
				CardZoneVersionSet: prim.PublishLinkedProducer != "",
			})
		}
	}
	return res
}

// handleMoveCardPlayerGroup resolves the player-group zone form of MoveCard,
// moving every card in each affected player's source zone to the destination at
// once ("Exile all graveyards."). All moves across all players share one
// SimultaneousID so they emit as a single zone-change batch. Empty source zones
// are legal no-ops.
func handleMoveCardPlayerGroup(r *effectResolver, prim game.MoveCard) effectResolved {
	res := effectResolved{accepted: true}
	simultaneousID := r.game.IDGen.Next()
	for _, playerID := range playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup)) {
		from, ok := destinationZone(r.game, playerID, prim.FromZone)
		if !ok {
			continue
		}
		for _, cardID := range from.All() {
			card, ok := r.game.GetCardInstance(cardID)
			if !ok {
				continue
			}
			moved := moveCardBetweenZonesInBatch(r.game, card.Owner, cardID, prim.FromZone, prim.Destination, false, simultaneousID)
			res.succeeded = moved || res.succeeded
			if moved {
				r.rememberMovedResultCard(cardID, prim.Destination)
			}
		}
	}
	return res
}

// handleMoveCardZoneGroup resolves the player-zone group form of MoveCard,
// moving every card currently in the chosen player's source zone to the
// destination at once ("Exile target player's graveyard."). All cards share one
// SimultaneousID so the moves emit as a single zone-change batch. An empty
// source zone is a legal no-op.
func handleMoveCardZoneGroup(r *effectResolver, prim game.MoveCard) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	if prim.Amount.IsDynamic() || prim.Amount.Value() != 0 {
		return handleMoveChosenHandCards(r, prim, playerID)
	}
	from, ok := destinationZone(r.game, playerID, prim.FromZone)
	if !ok {
		return res
	}
	cardIDs := from.All()
	if len(cardIDs) == 0 {
		return res
	}
	simultaneousID := r.game.IDGen.Next()
	for _, cardID := range cardIDs {
		card, ok := r.game.GetCardInstance(cardID)
		if !ok {
			continue
		}
		moved := moveCardBetweenZonesInBatch(r.game, card.Owner, cardID, prim.FromZone, prim.Destination, false, simultaneousID)
		res.succeeded = moved || res.succeeded
		if moved {
			r.rememberMovedResultCard(cardID, prim.Destination)
		}
	}
	return res
}

// handleMoveChosenHandCards prompts the player to choose amount cards from
// their hand and moves them to the destination library position as one
// simultaneous batch (CR 401.4: since multiple cards go to the same library
// position at once, the owner may arrange them in any order — the choice
// order below realizes that arrangement).
//
// The two destinations use opposite processing orders to give both the same
// "first choice ends up soonest-drawn among the group" meaning despite Zone's
// opposite Add/AddToBottom insertion points: for the top, each subsequent Add
// prepends (CR 401.4 order), so processing selections in reverse makes the
// first-chosen card the last one prepended, landing it at the very top
// (soonest drawn). For the bottom, each subsequent AddToBottom appends, so
// processing selections forward makes the first-chosen card the first one
// appended, landing it shallowest among the newly-placed group -- still
// behind the entire remainder of the library, but soonest-drawn relative to
// the other chosen cards, matching the top case's meaning.
func handleMoveChosenHandCards(r *effectResolver, prim game.MoveCard, playerID game.PlayerID) effectResolved {
	res := effectResolved{accepted: true}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	candidates := player.Hand.All()
	amount := min(r.quantity(prim.Amount), len(candidates))
	res.amount = amount
	if amount <= 0 {
		return res
	}
	options := make([]game.ChoiceOption, len(candidates))
	for i, cardID := range candidates {
		options[i] = game.ChoiceOption{
			Index: i,
			Label: cardChoiceLabel(r.game, cardID),
			Card:  cardChoiceInfo(r.game, cardID),
		}
	}
	prompt := "Choose cards to put on top of your library, top card first"
	if prim.DestinationBottom {
		prompt = "Choose cards to put on the bottom of your library, first card drawn first"
	}
	selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           playerID,
		Prompt:           prompt,
		Options:          options,
		MinChoices:       amount,
		MaxChoices:       amount,
		DefaultSelection: firstChoiceIndices(amount),
	}, r.log)
	simultaneousID := r.game.IDGen.Next()
	moveSelected := func(idx int) {
		if idx < 0 || idx >= len(candidates) {
			return
		}
		if moveCardBetweenZonesInBatch(
			r.game,
			playerID,
			candidates[idx],
			zone.Hand,
			zone.Library,
			prim.DestinationBottom,
			simultaneousID,
		) {
			res.succeeded = true
			r.rememberMovedResultCard(candidates[idx], prim.Destination)
		}
	}
	if prim.DestinationBottom {
		for i := range selected {
			moveSelected(selected[i])
		}
	} else {
		for i := len(selected) - 1; i >= 0; i-- {
			moveSelected(selected[i])
		}
	}
	return res
}

// handleMoveCommander moves the resolved player's own commander cards from the
// command zone to the primitive's destination. It bypasses the commander-zone
// replacement (CR 903.9) by moving each card directly to the destination, since
// the effect explicitly relocates the commander. All moves share one
// SimultaneousID so they emit as a single zone-change batch.
func handleMoveCommander(r *effectResolver, prim game.MoveCommander) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	simultaneousID := r.game.IDGen.Next()
	for _, cardID := range player.CommandZone.All() {
		if !isCommanderCardID(r.game, cardID) {
			continue
		}
		card, ok := r.game.GetCardInstance(cardID)
		if !ok || card.Owner != playerID {
			continue
		}
		if moveCommanderToZone(r.game, playerID, cardID, prim.Destination, simultaneousID) {
			res.succeeded = true
		}
	}
	return res
}

// moveCommanderToZone relocates one commander card from the command zone to
// destination without applying the commander-zone replacement, while still
// honoring other zone-change replacements.
func moveCommanderToZone(g *game.Game, playerID game.PlayerID, cardID id.ID, destination zone.Type, simultaneousID id.ID) bool {
	event := game.Event{
		Kind:       game.EventZoneChanged,
		Controller: playerID,
		Player:     playerID,
		CardID:     cardID,
		FromZone:   zone.Command,
		ToZone:     destination,
	}
	replacement := replacementZoneChange(g, event)
	return moveCardBetweenZonesAfterReplacement(g, playerID, cardID, zone.Command, replacement, event, zoneMoveOptions{}, simultaneousID)
}

func handleGrantCastPermission(r *effectResolver, prim game.GrantCastPermission) effectResolved {
	res := effectResolved{accepted: true}
	cardID, fromZone, ok := resolveCardReference(r.game, r.obj, prim.Card)
	if !ok || fromZone != prim.FromZone {
		return res
	}
	card, ok := r.game.GetCardInstance(cardID)
	if !ok {
		return res
	}
	if _, ok := cardFaceDef(card, prim.Face); !ok {
		return res
	}
	r.game.RuleEffects = append(r.game.RuleEffects, game.RuleEffect{
		ID:             r.game.IDGen.Next(),
		Kind:           game.RuleEffectCastFromZone,
		Controller:     r.obj.Controller,
		SourceCardID:   r.obj.SourceCardID,
		SourceObjectID: r.obj.SourceID,
		AffectedPlayer: game.PlayerYou,
		Duration:       prim.Duration,
		CreatedTurn:    r.game.Turn.TurnNumber,
		CastFromZone:   prim.FromZone,
		AffectedCardID: cardID,
		CastFace:       opt.Val(prim.Face),
		ExpiresFor:     r.obj.Controller,
	})
	res.succeeded = true
	return res
}

func handleExileForPlay(r *effectResolver, prim game.ExileForPlay) effectResolved {
	res := effectResolved{accepted: true}
	cardID, ok := exileForPlayCardID(r, prim)
	if !ok {
		return res
	}
	card, ok := r.game.GetCardInstance(cardID)
	if !ok {
		return res
	}
	simultaneousID := r.game.IDGen.Next()
	if !moveCardBetweenZonesInBatch(r.game, card.Owner, cardID, prim.FromZone, zone.Exile, false, simultaneousID) {
		return res
	}
	kind := game.RuleEffectPlayFromZone
	if prim.Cast {
		kind = game.RuleEffectCastFromZone
	}
	r.game.RuleEffects = append(r.game.RuleEffects, game.RuleEffect{
		ID:             r.game.IDGen.Next(),
		Kind:           kind,
		Controller:     r.obj.Controller,
		SourceCardID:   r.obj.SourceCardID,
		SourceObjectID: r.obj.SourceID,
		AffectedPlayer: game.PlayerYou,
		Duration:       prim.Duration,
		CreatedTurn:    r.game.Turn.TurnNumber,
		CastFromZone:   zone.Exile,
		AffectedCardID: cardID,
		ExpiresFor:     r.obj.Controller,
	})
	res.succeeded = true
	return res
}

// handleExilePermanentForPlay exiles the target permanent from the battlefield
// and grants that card's owner permission to play it from exile for as long as
// it remains exiled (Prowl, Stoic Strategist), or to cast it on a later turn
// (Warp). The permission persists independently of its source and is cleared
// when the card leaves exile. When LinkedKey is set the exiled card is also
// remembered under the source-keyed linked set for paired triggers.
func handleExilePermanentForPlay(r *effectResolver, prim game.ExilePermanentForPlay) effectResolved {
	res := effectResolved{accepted: true}
	targets := r.resolveObjectGroup(prim.Object, game.GroupReference{})
	if !targets.resolved || len(targets.permanents) == 0 {
		return res
	}
	permanent := targets.permanents[0]
	cardID := permanent.CardInstanceID
	owner := permanent.Owner
	if !movePermanentToZone(r.game, permanent, zone.Exile) {
		return res
	}
	res.succeeded = true
	ownerState, ok := playerByID(r.game, owner)
	if cardID == 0 || !ok || !ownerState.Exile.Contains(cardID) {
		return res
	}
	kind := game.RuleEffectPlayFromZone
	if prim.CastOnLaterTurns {
		kind = game.RuleEffectCastFromZone
	}
	r.game.RuleEffects = append(r.game.RuleEffects, game.RuleEffect{
		ID:               r.game.IDGen.Next(),
		Kind:             kind,
		Controller:       r.obj.Controller,
		SourceCardID:     r.obj.SourceCardID,
		SourceObjectID:   r.obj.SourceID,
		AffectedPlayer:   game.PlayerYou,
		AffectToOwner:    true,
		Duration:         game.DurationPermanent,
		CreatedTurn:      r.game.Turn.TurnNumber,
		CastOnLaterTurns: prim.CastOnLaterTurns,
		CastFromZone:     zone.Exile,
		AffectedCardID:   cardID,
		ExpiresFor:       owner,
	})
	if prim.LinkedKey != "" {
		rememberLinkedObject(r.game, linkedObjectSourceKey(r.game, r.obj, string(prim.LinkedKey)), game.LinkedObjectRef{CardID: cardID})
	}
	return res
}

// handlePlayChosenExiledCard has the resolving controller choose one card in
// exile owned by a player matching OwnerScope (evaluated relative to the
// controller) and, when Counter is set, bearing that named exile marker counter,
// then grants the controller a per-card RuleEffectPlayFromZone so it may play the
// chosen card for prim.Duration (Dauthi Voidwalker: "Choose an exiled card an
// opponent owns with a void counter on it. You may play it this turn without
// paying its mana cost."). The chosen card commonly rests in an opponent's exile
// bucket; foreignExileCastableCards surfaces it to the controller and
// castSourcePlayer keeps zone containment pointed at the owner. When
// WithoutPayingManaCost is set the granted permission casts the chosen card's
// spell for free; a played land has no mana cost regardless. With no eligible
// card the effect is a legal no-op.
func handlePlayChosenExiledCard(r *effectResolver, prim game.PlayChosenExiledCard) effectResolved {
	res := effectResolved{accepted: true}
	you, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	var candidates []id.ID
	for pid := game.PlayerID(0); int(pid) < game.NumPlayers; pid++ {
		if !playerRelationMatches(you, pid, prim.OwnerScope) {
			continue
		}
		owner, ok := playerByID(r.game, pid)
		if !ok {
			continue
		}
		for _, cardID := range owner.Exile.All() {
			if prim.Counter.Exists && !r.game.HasExileCounter(cardID, prim.Counter.Val) {
				continue
			}
			candidates = append(candidates, cardID)
		}
	}
	if len(candidates) == 0 {
		return res
	}
	chosen, ok := r.choosePlayChosenExiledCard(candidates)
	if !ok {
		return res
	}
	r.game.RuleEffects = append(r.game.RuleEffects, game.RuleEffect{
		ID:                    r.game.IDGen.Next(),
		Kind:                  game.RuleEffectPlayFromZone,
		Controller:            r.obj.Controller,
		SourceCardID:          r.obj.SourceCardID,
		SourceObjectID:        r.obj.SourceID,
		AffectedPlayer:        game.PlayerYou,
		Duration:              prim.Duration,
		CreatedTurn:           r.game.Turn.TurnNumber,
		CastFromZone:          prim.Zone,
		AffectedCardID:        chosen,
		WithoutPayingManaCost: prim.WithoutPayingManaCost,
		ExpiresFor:            r.obj.Controller,
	})
	res.succeeded = true
	return res
}

// choosePlayChosenExiledCard asks the resolving controller which eligible exiled
// card to play. The choice is mandatory once at least one card qualifies.
func (r *effectResolver) choosePlayChosenExiledCard(candidates []id.ID) (id.ID, bool) {
	selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           r.obj.Controller,
		Prompt:           "Choose an exiled card to play",
		Options:          chooseFromZoneOptions(r.game, candidates),
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}, r.log)
	if len(selected) == 1 && selected[0] >= 0 && selected[0] < len(candidates) {
		return candidates[selected[0]], true
	}
	return 0, false
}

// handleReturnExiledCardsWithCounter moves every card the resolving player owns
// in exile that bears prim.Counter to that player's hand ("Put all exiled cards
// you own with intel counters on them into your hand.", Flamewar, Brash
// Veteran). Exile is stored per owner, so iterating the resolved player's own
// exile zone yields exactly the cards they own; the named marker counter
// recorded when each card was exiled selects which of those return. Cards owned
// by other players and cards without the counter are left untouched, and an
// empty result is a legal no-op. Each returned card's exile counters are cleared
// as it leaves exile.
func handleReturnExiledCardsWithCounter(r *effectResolver, prim game.ReturnExiledCardsWithCounter) effectResolved {
	res := effectResolved{accepted: true}
	you, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	owner, ok := playerByID(r.game, you)
	if !ok {
		return res
	}
	var candidates []id.ID
	for _, cardID := range owner.Exile.All() {
		if r.game.HasExileCounter(cardID, prim.Counter) {
			candidates = append(candidates, cardID)
		}
	}
	for _, cardID := range candidates {
		if moveCardBetweenZonesWithPlacement(r.game, you, cardID, zone.Exile, zone.Hand, false) {
			res.succeeded = true
		}
	}
	return res
}

// mode it reads prim.Card and confirms it rests in FromZone. In SelectFromBatch
// mode it gathers the triggering batch's cards still in FromZone ("one of them"
// over a "discard one or more cards" batch) and has the resolving controller
// choose one; with a single eligible card the choice is made automatically.
func exileForPlayCardID(r *effectResolver, prim game.ExileForPlay) (id.ID, bool) {
	if !prim.SelectFromBatch {
		cardID, fromZone, ok := resolveCardReference(r.game, r.obj, prim.Card)
		if !ok || fromZone != prim.FromZone {
			return 0, false
		}
		return cardID, true
	}
	pool := exileForPlayBatchCards(r.game, r.obj, prim.FromZone)
	switch len(pool) {
	case 0:
		return 0, false
	case 1:
		return pool[0], true
	default:
		return r.chooseExileForPlayBatchCard(pool)
	}
}

// exileForPlayBatchCards returns the cards from the resolving object's triggering
// batch event that currently rest in fromZone, in event order with duplicates
// removed. A "discard one or more cards" trigger coalesces its simultaneous batch
// into one trigger and retains the first matching event, so the batch is the set
// of events sharing the trigger event's SimultaneousID, Kind, and affected player
// (CR 603.3a). A trigger with no batch (SimultaneousID zero) yields the lone
// triggering card.
func exileForPlayBatchCards(g *game.Game, obj *game.StackObject, fromZone zone.Type) []id.ID {
	if obj == nil || !obj.HasTriggerEvent {
		return nil
	}
	trigger := obj.TriggerEvent
	var pool []id.ID
	seen := make(map[id.ID]bool)
	consider := func(cardID id.ID) {
		if cardID == 0 || seen[cardID] {
			return
		}
		if cardZoneType, ok := cardZone(g, cardID); !ok || cardZoneType != fromZone {
			return
		}
		seen[cardID] = true
		pool = append(pool, cardID)
	}
	if trigger.SimultaneousID == 0 {
		consider(trigger.CardID)
		return pool
	}
	for _, event := range g.Events {
		if event.SimultaneousID == trigger.SimultaneousID &&
			event.Kind == trigger.Kind &&
			event.Player == trigger.Player {
			consider(event.CardID)
		}
	}
	return pool
}

// chooseExileForPlayBatchCard asks the resolving controller which of the batch's
// eligible cards to exile. The caller has already accepted the optional "you may
// exile" offer, so the selection itself is mandatory.
func (r *effectResolver) chooseExileForPlayBatchCard(pool []id.ID) (id.ID, bool) {
	selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           r.obj.Controller,
		Prompt:           "Choose a card to exile",
		Options:          chooseFromZoneOptions(r.game, pool),
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}, r.log)
	if len(selected) == 1 && selected[0] >= 0 && selected[0] < len(pool) {
		return pool[selected[0]], true
	}
	return 0, false
}

func handleSacrifice(r *effectResolver, prim game.Sacrifice) effectResolved {
	res := effectResolved{accepted: true}
	if prim.Group.Valid() {
		targets := r.resolveObjectGroup(prim.Object, prim.Group)
		var sacrificed []*game.Permanent
		for _, permanent := range targets.permanents {
			if effectiveController(r.game, permanent) != r.obj.Controller ||
				permanentCantBeSacrificed(r.game, permanent) {
				continue
			}
			sacrificed = append(sacrificed, permanent)
		}
		res.succeeded = sacrificePermanentsSimultaneously(r.game, sacrificed)
		r.rememberDepartedResultPermanents(sacrificed)
		return res
	}
	permanent, ok := r.resolveObject(prim.Object)
	if !ok && prim.Object.Kind() == game.ObjectReferenceNone {
		permanent, ok = firstPermanentControlledBy(r.game, r.obj.Controller)
	}
	if !ok {
		return res
	}
	// "That object's current controller sacrifices it" (ByItsController) is
	// performed by whoever controls the object now; every other sacrifice
	// requires the ability's controller to still control it.
	if !prim.ByItsController && effectiveController(r.game, permanent) != r.obj.Controller {
		return res
	}
	if permanentCantBeSacrificed(r.game, permanent) {
		return res
	}
	res.succeeded = sacrificePermanent(r.game, permanent)
	if res.succeeded {
		r.rememberDepartedResultPermanents([]*game.Permanent{permanent})
	}
	return res
}

func handleSacrificePermanents(r *effectResolver, prim game.SacrificePermanents) effectResolved {
	res := effectResolved{accepted: true}
	var history sacrificeChoiceHistory
	var players []game.PlayerID
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		players = playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup))
	} else if playerID, ok := r.resolvePlayer(prim.Player); ok {
		players = []game.PlayerID{playerID}
	}
	if prim.UnlessPaysGenericMana > 0 {
		manaCost := cost.Mana{cost.O(prim.UnlessPaysGenericMana)}
		payment := game.ResolutionPayment{
			Prompt:   "Pay " + manaCost.String() + "?",
			ManaCost: opt.Val(manaCost),
		}
		// Finish the optional payments before gathering the simultaneous edict's
		// choices: mana abilities used to pay can change the battlefield.
		history.payments = make([]game.PaymentDecision, 0, len(players))
		nonpayers := players[:0]
		for _, playerID := range players {
			payment.Payer = opt.Val(game.CapturedPlayerReference(playerID))
			_, paid := r.engine.resolveResolutionPaymentValue(r.game, r.obj, &payment, r.agents, r.log, history.payments...)
			history.payments = append(history.payments, game.PaymentDecision{Player: playerID, Paid: paid})
			if !paid {
				nonpayers = append(nonpayers, playerID)
			}
		}
		players = nonpayers
	}
	amount := r.quantity(prim.Amount)
	resolver := newReferenceResolver(r.game, r.obj)
	var chosen []*game.Permanent
	var cantSacrifice []game.PlayerID
	for _, playerID := range players {
		if prim.All {
			chosen = append(chosen, playerControlledMatchingSelection(r.game, resolver, playerID, prim.Selection)...)
			continue
		}
		var picked []*game.Permanent
		switch {
		case prim.AnyNumber:
			picked = r.engine.chooseAnyNumberToSacrificeForPlayer(r.game, resolver, playerID, prim.Selection, history, r.agents, r.log)
		case prim.Extremum != game.PermanentChoiceExtremumNone:
			candidates := sacrificeExtremumCandidates(r.game, resolver, playerID, prim.Selection, prim.Extremum)
			if len(candidates) == 0 && prim.Fallback.Kind != game.SacrificeFallbackNone {
				cantSacrifice = append(cantSacrifice, playerID)
			}
			picked = r.engine.chooseSacrificeFromCandidates(r.game, playerID, amount, candidates, history, r.agents, r.log)
		case prim.Fallback.Kind != game.SacrificeFallbackNone &&
			!playerControlsSelection(r.game, resolver, playerID, prim.Selection):
			cantSacrifice = append(cantSacrifice, playerID)
		default:
			picked = r.engine.chooseSacrificePermanentsForPlayer(r.game, resolver, playerID, amount, prim.Selection, history, r.agents, r.log)
		}
		decision := game.SacrificeDecision{Player: playerID}
		for _, permanent := range picked {
			decision.Permanents = append(decision.Permanents, permanent.ObjectID)
		}
		history.sacrifices = append(history.sacrifices, decision)
		chosen = append(chosen, picked...)
	}
	if prim.PublishLinked != "" {
		key := linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
		clearLinkedObjects(r.game, key)
		for _, permanent := range chosen {
			ref := permanentLinkedObjectRef(permanent)
			if prim.PublishObjectBinding {
				// permanentObjectBindingRef preserves the ObjectID even for a token
				// (CardInstanceID == 0) so a downstream reader that resolves the
				// sacrificed permanent by ObjectID through last-known information still
				// sees it; permanentLinkedObjectRef would drop tokens and leave nothing
				// to read (e.g. Braids offering opponents a shared-card-type sacrifice
				// after a Treasure token is sacrificed).
				ref = permanentObjectBindingRef(permanent)
			}
			rememberLinkedObject(r.game, key, ref)
		}
	}
	// Report the number of permanents sacrificed as the resolved amount so a
	// count-scaled follow-up published off this instruction ("add that much",
	// "draw that many", "create that many") reads it. The amount is recorded
	// only when this instruction carries a PublishResult key, so it is inert for
	// the many edicts that do not publish a count.
	res.amount = len(chosen)
	res.succeeded = sacrificePermanentsSimultaneously(r.game, chosen)
	r.rememberDepartedResultPermanents(chosen)
	r.applySacrificeFallback(prim.Fallback, cantSacrifice)
	return res
}

// sacrificeExtremumCandidates returns the permanents playerID could sacrifice to
// an edict narrowed by extremum: those tied for the extreme value among every
// matching permanent the player controls, minus any that can't be sacrificed.
// Values are compared signed, so a 0-power creature is greater than a
// -1-power one (CR 107.1b). The extreme is taken before the can't-be-sacrificed
// filter, so an unsacrificeable greatest permanent leaves an empty pool instead
// of promoting a lesser one.
func sacrificeExtremumCandidates(g *game.Game, resolver referenceResolver, playerID game.PlayerID, sel game.Selection, extremum game.PermanentChoiceExtremum) []*game.Permanent {
	candidates := playerControlledSelectionCandidates(g, resolver, nil, playerID, sel)
	candidates = permanentChoiceExtremumCandidates(g, candidates, extremum)
	return slices.DeleteFunc(candidates, func(permanent *game.Permanent) bool {
		return permanentCantBeSacrificed(g, permanent)
	})
}

// playerControlsSelection reports whether playerID controls at least one
// permanent that satisfies sel, i.e. can satisfy a SacrificePermanents edict.
func playerControlsSelection(g *game.Game, resolver referenceResolver, playerID game.PlayerID, sel game.Selection) bool {
	for _, permanent := range g.Battlefield {
		if effectiveController(g, permanent) != playerID {
			continue
		}
		if permanentCantBeSacrificed(g, permanent) {
			continue
		}
		if resolver.permanentMatchesGroupSelection(&sel, nil, permanent) {
			return true
		}
	}
	return false
}

// playerControlledMatchingSelection returns every permanent playerID controls
// that satisfies sel, in battlefield order. It backs the "sacrifices all <group>
// they control" mass form (All Is Dust), where each player loses every matching
// permanent rather than a chosen amount.
func playerControlledMatchingSelection(g *game.Game, resolver referenceResolver, playerID game.PlayerID, sel game.Selection) []*game.Permanent {
	var matching []*game.Permanent
	for _, permanent := range g.Battlefield {
		if effectiveController(g, permanent) != playerID {
			continue
		}
		if permanentCantBeSacrificed(g, permanent) {
			continue
		}
		if resolver.permanentMatchesGroupSelection(&sel, nil, permanent) {
			matching = append(matching, permanent)
		}
	}
	return matching
}

// applySacrificeFallback applies a SacrificePermanents edict's who-can't rider
// to each player who controlled no eligible permanent ("Each player who can't
// discards a card.").
func (r *effectResolver) applySacrificeFallback(fallback game.SacrificeFallback, players []game.PlayerID) {
	if fallback.Kind == game.SacrificeFallbackNone || len(players) == 0 {
		return
	}
	amount := r.quantity(fallback.Amount)
	for _, playerID := range players {
		switch fallback.Kind {
		case game.SacrificeFallbackDiscard:
			r.discardCardsWithChoices(playerID, amount, game.LinkedObjectKey{})
		case game.SacrificeFallbackLoseLife:
			loseLife(r.game, playerID, amount)
		default:
		}
	}
}

// playerHandSize reports how many cards playerID has in hand, used to gate
// discard alternatives (a player must be able to discard the full required
// count to pick that option).
func playerHandSize(g *game.Game, playerID game.PlayerID) int {
	player, ok := playerByID(g, playerID)
	if !ok {
		return 0
	}
	return player.Hand.Size()
}

const maxConditionalRepeatIterations = 10000

// handleRepeatProcess resolves bounded and result-driven processes. A
// ContinueResult process executes at least once and repeats only while the body
// freshly publishes a successful result under that key. Invocation-owned receipt
// queries preserve enclosing products; the hard ceiling protects the engine from
// malformed non-progressing bodies.
func handleRepeatProcess(r *effectResolver, prim game.RepeatProcess) effectResolved {
	res := effectResolved{accepted: true}
	if prim.ContinueResult != "" {
		for range maxConditionalRepeatIterations {
			controller, ok := playerByID(r.game, r.obj.Controller)
			if !ok || controller.Eliminated {
				break
			}
			result, ok := r.engine.resolveAbilityContentReceipt(r.game, r.obj, prim.Body, r.agents, r.log, prim.ContinueResult)
			res.succeeded = true
			if !ok || !result.Succeeded {
				break
			}
		}
		return res
	}
	times := r.quantity(prim.Times)
	for range times {
		r.engine.resolveAbilityContentWithChoices(r.game, r.obj, prim.Body, r.agents, r.log)
		res.succeeded = true
	}
	return res
}

// handlePunisherEachLoseLife resolves the "punisher" family ("Each opponent
// loses N life unless that player sacrifices a permanent or discards a card."):
// each affected player decides, in APNAP order, whether to take the life loss
// or pay one of the offered alternatives (CR 608). A player who can perform no
// offered alternative simply loses the life.
func handlePunisherEachLoseLife(r *effectResolver, prim game.PunisherEachLoseLife) effectResolved {
	res := effectResolved{accepted: true}
	amount := r.quantity(prim.Amount)
	if amount <= 0 {
		return res
	}
	resolver := newReferenceResolver(r.game, r.obj)
	for _, playerID := range playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup)) {
		r.applyPunisherForPlayer(prim, resolver, playerID, amount)
		res.succeeded = true
	}
	return res
}

// punisherAction identifies the choice an affected player makes when facing a
// punisher effect.
type punisherAction uint8

const (
	punisherLoseLife punisherAction = iota
	punisherSacrifice
	punisherDiscard
)

// applyPunisherForPlayer offers one affected player the punisher's alternatives
// and applies the action they pick. When no alternative is available the player
// loses the life.
func (r *effectResolver) applyPunisherForPlayer(prim game.PunisherEachLoseLife, resolver referenceResolver, playerID game.PlayerID, amount int) {
	actions := []punisherAction{punisherLoseLife}
	options := []game.ChoiceOption{{Index: 0, Label: "Lose life"}}
	if prim.AllowSacrifice && playerControlsSelection(r.game, resolver, playerID, prim.SacrificeSelection) {
		options = append(options, game.ChoiceOption{Index: len(options), Label: "Sacrifice a permanent"})
		actions = append(actions, punisherSacrifice)
	}
	discardCount := max(prim.DiscardCount, 1)
	if prim.AllowDiscard && playerHandSize(r.game, playerID) >= discardCount {
		label := "Discard a card"
		if discardCount > 1 {
			label = fmt.Sprintf("Discard %d cards", discardCount)
		}
		options = append(options, game.ChoiceOption{Index: len(options), Label: label})
		actions = append(actions, punisherDiscard)
	}
	action := punisherLoseLife
	if len(options) > 1 {
		selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
			Kind:             game.ChoiceResolution,
			Player:           playerID,
			Prompt:           "Choose how to respond",
			Options:          options,
			MinChoices:       1,
			MaxChoices:       1,
			DefaultSelection: []int{0},
		}, r.log)
		if len(selected) == 1 && selected[0] >= 0 && selected[0] < len(actions) {
			action = actions[selected[0]]
		}
	}
	tookLoss := false
	switch action {
	case punisherSacrifice:
		chosen := r.engine.chooseSacrificePermanentsForPlayer(r.game, resolver, playerID, 1, prim.SacrificeSelection, sacrificeChoiceHistory{}, r.agents, r.log)
		if len(chosen) == 0 {
			loseLife(r.game, playerID, amount)
			tookLoss = true
			break
		}
		sacrificePermanentsSimultaneously(r.game, chosen)
	case punisherDiscard:
		if !r.discardCardsWithChoices(playerID, discardCount, game.LinkedObjectKey{}) {
			loseLife(r.game, playerID, amount)
			tookLoss = true
		}
	default:
		loseLife(r.game, playerID, amount)
		tookLoss = true
	}
	if tookLoss && prim.ControllerDrawEach {
		r.engine.drawCards(r.game, r.obj.Controller, 1, r.agents, r.log)
	}
}

func handleCounterObject(r *effectResolver, prim game.CounterObject) effectResolved {
	switch prim.Object.Kind() {
	case game.ObjectReferenceTargetStackObject:
		return effectResolved{accepted: true, succeeded: counterTargetStackObject(r.game, r.obj, prim.Object.TargetIndex(), prim.ExileInstead, prim.Destination)}
	case game.ObjectReferenceEventStackObject:
		stackObjectID, ok := copyStackObjectSourceID(r.game, r.obj, prim.Object)
		if !ok {
			return effectResolved{accepted: true}
		}
		return effectResolved{accepted: true, succeeded: counterStackObjectWithDestination(r.game, stackObjectID, prim.ExileInstead, prim.Destination)}
	default:
		return effectResolved{accepted: true}
	}
}

func handleChooseNewTargets(r *effectResolver, prim game.ChooseNewTargets) effectResolved {
	if prim.Object.Kind() != game.ObjectReferenceTargetStackObject {
		return effectResolved{accepted: true}
	}
	return effectResolved{
		accepted:  true,
		succeeded: r.engine.retargetStackObject(r.game, r.obj, prim.Object.TargetIndex(), prim.Rule, r.agents, r.log),
	}
}

func handleChangeStackObjectController(r *effectResolver, prim game.ChangeStackObjectController) effectResolved {
	if prim.Object.Kind() != game.ObjectReferenceTargetStackObject {
		return effectResolved{accepted: true}
	}
	stackObjectID, ok := effectStackObjectID(r.game, r.obj, prim.Object.TargetIndex())
	if !ok {
		return effectResolved{accepted: true}
	}
	target, ok := stackObjectByID(r.game, stackObjectID)
	if !ok {
		return effectResolved{accepted: true}
	}
	controller, ok := r.resolvePlayer(prim.Controller)
	if !ok {
		return effectResolved{accepted: true}
	}
	if departedPlayer(r.game, controller) {
		return effectResolved{accepted: true}
	}
	if target.Copy && !target.CopyOwner.Exists {
		target.CopyOwner = opt.Val(target.Controller)
	} else if target.Kind != game.StackSpell && !target.Copy && !target.AbilityOwner.Exists {
		target.AbilityOwner = opt.Val(target.Controller)
	}
	if target.Kind == game.StackSpell && stackObjectCarriesCastFacts(target) && !target.Caster.Exists {
		target.Caster = opt.Val(target.Controller)
	}
	target.Controller = controller
	return effectResolved{accepted: true, succeeded: true}
}

// handleCopyStackObject puts a copy of the targeted activated or triggered
// ability onto the stack (CR 707). The copy is a new object that resolves
// independently of the original; when the effect allows it, the resolving
// controller may choose new targets for the copy (CR 707.10c).
func handleCopyStackObject(r *effectResolver, prim game.CopyStackObject) effectResolved {
	original, ok := copyStackObjectSource(r, prim)
	if !ok {
		return effectResolved{accepted: true}
	}
	chooser := r.obj.Controller
	if prim.Chooser.Exists {
		resolved, ok := r.resolvePlayer(prim.Chooser.Val)
		if !ok {
			return effectResolved{accepted: true}
		}
		chooser = resolved
	}
	result, _ := copyStackObjectForPlayer(r, prim, original, chooser)
	return result
}

func copyStackObjectForPlayer(r *effectResolver, prim game.CopyStackObject, original *game.StackObject, chooser game.PlayerID) (effectResolved, []id.ID) {
	if departedPlayer(r.game, chooser) {
		return effectResolved{accepted: true}, nil
	}
	var copied []id.ID
	count := prim.Count
	if prim.DynamicCount.IsDynamic() {
		count = r.quantity(prim.DynamicCount)
	} else if count == 0 {
		count = 1
	}
	if count <= 0 {
		return effectResolved{accepted: true}, nil
	}
	for range count {
		copyObj := game.NewStackObjectCopy(original, r.game.IDGen.Next())
		copyDef, copyOK := prepareStackSpellCopy(r.game, original, copyObj, prim.SetColors)
		if original.Kind == game.StackSpell && !copyOK {
			continue
		}
		// The copier controls and owns the spell copy (CR 707.10): the "may copy this spell"
		// player becomes the copy's controller so the copy's own iterative offer
		// chains off the copier's new target rather than the original controller.
		copyObj.Controller = chooser
		copyObj.CopyOwner = opt.Val(chooser)
		if prim.MayChooseNewTargets {
			r.engine.mayRetargetStackObjectChoice(r.game, chooser, copyObj, r.agents, r.log)
		}
		r.game.Stack.Push(copyObj)
		copied = append(copied, copyObj.ID)
		if copyObj.Kind == game.StackSpell {
			emitSpellCopiedEvent(r.game, copyObj, copyDef)
		} else {
			emitTargetEvents(r.game, copyObj)
		}
	}
	if original.Kind == game.StackSpell {
		addend, mayChooseNewTargets := additionalSpellCopies(r.game, chooser)
		for range addend {
			additional := game.NewStackObjectCopy(original, r.game.IDGen.Next())
			copyDef, copyOK := prepareStackSpellCopy(r.game, original, additional, prim.SetColors)
			if !copyOK {
				continue
			}
			additional.Controller = chooser
			additional.CopyOwner = opt.Val(chooser)
			if mayChooseNewTargets {
				r.engine.mayRetargetStackObjectChoice(r.game, chooser, additional, r.agents, r.log)
			}
			r.game.Stack.Push(additional)
			copied = append(copied, additional.ID)
			emitSpellCopiedEvent(r.game, additional, copyDef)
		}
	}

	return effectResolved{accepted: true, succeeded: len(copied) > 0}, copied
}

// prepareStackSpellCopy snapshots a spell's current copiable values onto its new
// copy and applies the copy effect's color exception. Because the snapshot lives
// on the stack object, it survives resolution and becomes the source for later
// copies of this copy.
func prepareStackSpellCopy(g *game.Game, original, copyObj *game.StackObject, setColors []color.Color) (*game.CardDef, bool) {
	if original == nil || copyObj == nil || original.Kind != game.StackSpell {
		return nil, original != nil && copyObj != nil
	}
	def, ok := stackObjectSpellDef(g, original)
	if !ok {
		return nil, setColors == nil
	}
	values := copyableValuesFromDef(def)
	if setColors != nil {
		values.Colors = append([]color.Color(nil), setColors...)
	}
	copyObj.CopyValues = opt.Val(values)
	effective := copyCardDef(def)
	applyCopyValuesToCardDef(effective, &values)
	return effective, true
}

// copyStackObjectSource resolves the stack object a CopyStackObject effect
// copies. It supports a chosen stack-object target ("Copy target spell."), the
// triggering spell of a spell-cast trigger ("Whenever you cast a spell ...,
// copy that spell.", Reflections of Littjara), and the resolving spell itself
// ("copy this spell", Sevinne's Reclamation). Cast triggers may opt in to
// last known information (CR 608.2h); a resolving spell is available directly.
func copyStackObjectSource(r *effectResolver, prim game.CopyStackObject) (*game.StackObject, bool) {
	ref := prim.Object
	if ref.Kind() == game.ObjectReferenceResolvingStackObject {
		return r.obj, true
	}
	if prim.UseTriggerSpellLKI {
		if !r.obj.HasTriggerEvent || r.obj.TriggerEvent.Kind != game.EventSpellCast {
			return nil, false
		}
		return triggeringSpellOrLKI(r.game, r.obj)
	}
	stackObjectID, ok := copyStackObjectSourceID(r.game, r.obj, ref)
	if !ok {
		return nil, false
	}
	return stackObjectByID(r.game, stackObjectID)
}

// copyStackObjectSourceID resolves the stack object id a CopyStackObject effect
// copies for references read from the stack ("Copy target spell." and the
// triggering spell of a spell-cast trigger).
func copyStackObjectSourceID(g *game.Game, obj *game.StackObject, ref game.ObjectReference) (id.ID, bool) {
	switch ref.Kind() {
	case game.ObjectReferenceTargetStackObject:
		return effectStackObjectID(g, obj, ref.TargetIndex())
	case game.ObjectReferenceEventStackObject:
		if obj.HasTriggerEvent && obj.TriggerEvent.StackObjectID != 0 {
			return obj.TriggerEvent.StackObjectID, true
		}
		return 0, false
	default:
		return 0, false
	}
}

// retargetStackObject changes or re-chooses the targets of the spell or ability
// referenced by obj's target slot under rule (CR 115.7). The new targets must
// be legal for the referenced object's own target specs, but the resolving
// controller of the retarget effect (obj.Controller) makes the selection.
func (e *Engine) retargetStackObject(g *game.Game, obj *game.StackObject, targetIndex int, rule game.RetargetRule, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	stackObjectID, ok := effectStackObjectID(g, obj, targetIndex)
	if !ok {
		return false
	}
	target, ok := stackObjectByID(g, stackObjectID)
	if !ok {
		return false
	}
	return e.retargetStackObjectWithRule(g, obj.Controller, target, rule, agents, log)
}

// retargetStackObjectChoice changes the targets of target (CR 115.7a): every
// target changes to another legal target, or none changes.
func (e *Engine) retargetStackObjectChoice(g *game.Game, chooser game.PlayerID, target *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	return e.retargetStackObjectWithRule(g, chooser, target, game.RetargetChangeTargets, agents, log)
}

// mayRetargetStackObjectChoice lets chooser choose new targets for target,
// leaving any of them unchanged (CR 115.7d, CR 707.10c). CopyStackObject's
// "you may choose new targets for the copy" rider uses it for a fresh copy.
func (e *Engine) mayRetargetStackObjectChoice(g *game.Game, chooser game.PlayerID, target *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	return e.retargetStackObjectWithRule(g, chooser, target, game.RetargetChooseNewTargets, agents, log)
}

// retargetGroup is one independently chosen set of target slots on a stack
// object: the host's own targets, or one spliced card's targets (CR 702.47).
type retargetGroup struct {
	spliced int // -1 for the host's own targets
	// mutate marks a mutating creature spell's only target (CR 702.140a),
	// which also selects the creature the spell merges with.
	mutate  bool
	prompt  string
	targets []game.Target
	result  targetChoiceResult
}

// retargetStackObjectWithRule changes (CR 115.7a) or chooses new (CR 115.7d)
// targets for target, with chooser making the selection. When the object is an
// Arcane spell carrying spliced text (CR 702.47), each spliced card's targets
// are chosen independently in addition to the host spell's own targets, so a
// copy may choose new targets for every instance of "target" including the
// spliced text. Changing targets is all-or-none across every group: if any
// target can't change to another legal target, no target changes.
func (e *Engine) retargetStackObjectWithRule(g *game.Game, chooser game.PlayerID, target *game.StackObject, rule game.RetargetRule, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	groups, ok := retargetGroups(g, target, rule)
	if !ok || len(groups) == 0 {
		return false
	}
	previousTargets := stackObjectAnnouncementTargets(target)
	selections := make([]int, len(groups))
	for i := range groups {
		group := &groups[i]
		request := targetChoiceRequest(chooser, group.prompt, group.result.choices)
		if rule == game.RetargetChooseNewTargets {
			request.Options = append(request.Options, game.ChoiceOption{Index: len(group.result.choices), Label: "Keep current targets"})
			request.DefaultSelection = []int{len(group.result.choices)}
		}
		selected := e.chooseChoice(g, agents, request, log)
		selections[i] = -1
		if len(selected) == 1 && selected[0] >= 0 && selected[0] < len(group.result.choices) {
			selections[i] = selected[0]
		}
	}
	bound := make([][]game.Target, len(groups))
	for i, group := range groups {
		if selections[i] < 0 {
			continue
		}
		next, ok := bindRetargetZoneVersions(g, group.result.choices[selections[i]], group.targets)
		if !ok {
			if rule == game.RetargetChangeTargets {
				return false
			}
			selections[i] = -1
			continue
		}
		bound[i] = next
	}
	retargeted := false
	for i, group := range groups {
		if selections[i] < 0 {
			continue
		}
		counts := group.result.targetCounts[selections[i]]
		if group.spliced < 0 {
			target.Targets = bound[i]
			target.TargetCounts = counts
			if group.mutate {
				target.MutateTargetID = bound[i][0].PermanentID
			}
		} else {
			target.SplicedTargets[group.spliced] = bound[i]
			target.SplicedTargetCounts[group.spliced] = counts
		}
		retargeted = true
	}
	if retargeted {
		if _, onStack := stackObjectByID(g, target.ID); onStack {
			changed := *target
			changed.Targets = nil
			changed.SplicedTargets = nil
			for _, next := range stackObjectAnnouncementTargets(target) {
				if !slices.Contains(previousTargets, next) {
					changed.Targets = append(changed.Targets, next)
				}
			}
			for _, event := range prepareTargetEvents(g, &changed) {
				emitEvent(g, event)
			}
		}
	}
	return retargeted
}

// retargetGroups enumerates the legal new-target combinations for each target
// group of target. A group without targets has nothing to change. When
// changing targets, a group with no combination of other legal targets leaves
// every target unchanged (CR 115.7a), so ok is false; when choosing new
// targets, such a group is simply skipped.
func retargetGroups(g *game.Game, target *game.StackObject, rule game.RetargetRule) ([]retargetGroup, bool) {
	specs, specsOK := stackObjectTargetSpecs(g, target)
	if !specsOK {
		return nil, false
	}
	prompt := "Choose new targets"
	if rule == game.RetargetChangeTargets {
		prompt = "Change targets"
	}
	var groups []retargetGroup
	add := func(group retargetGroup) bool {
		if len(group.targets) == 0 {
			return true
		}
		if group.result.kind != targetLegalChoicesFound || len(group.result.choices) == 0 {
			return rule != game.RetargetChangeTargets
		}
		groups = append(groups, group)
		return true
	}
	if target.Kind == game.StackSpell && target.Mutate {
		// A mutating creature spell's target comes from its mutate ability,
		// not its spell text, so it has no other target to change.
		if !add(mutateRetargetGroup(g, target, prompt, rule)) {
			return nil, false
		}
		return groups, true
	}
	if len(specs.specs) > 0 {
		// Re-enumerating a triggered ability's targets must reuse its captured
		// triggering event so event-relative target predicates (e.g. "target
		// creature that player controls", Garland, Royal Kidnapper) resolve the
		// same event player as the original enumeration and resolution recheck.
		retargetEvent := game.Event{}
		if target.HasTriggerEvent {
			retargetEvent = target.TriggerEvent
		}
		if !add(retargetGroup{
			spliced: -1,
			prompt:  prompt,
			targets: target.Targets,
			result:  retargetChoices(g, target.Controller, specs, retargetEvent, target.Targets, target.TargetCounts, target.XValue, rule),
		}) {
			return nil, false
		}
	}
	if target.Kind != game.StackSpell || specs.def == nil {
		return groups, true
	}
	// Spliced targets are enumerated against the spliced card's own specs but
	// evaluated relative to the host spell (the combined spell is the source),
	// mirroring the resolution-time recheck.
	for i := range target.SplicedContent {
		splicedSpecs := splicedContentTargetSpecs(target.SplicedContent[i])
		if len(splicedSpecs) == 0 || i >= len(target.SplicedTargets) || i >= len(target.SplicedTargetCounts) {
			continue
		}
		if !add(retargetGroup{
			spliced: i,
			prompt:  prompt + " of the spliced spell",
			targets: target.SplicedTargets[i],
			result: retargetChoices(g, target.Controller, stackObjectSpecs{def: specs.def, sourceObjectID: target.ID, hostObjectID: target.ID, specs: splicedSpecs},
				game.Event{}, target.SplicedTargets[i], target.SplicedTargetCounts[i], target.XValue, rule),
		}) {
			return nil, false
		}
	}
	return groups, true
}

// stackObjectSpecs bundles the target specs a stack object chose against with
// the source definition and source object ID that target legality is evaluated
// relative to. hostObjectID is the stack object whose targets are being chosen;
// it can never be one of its own targets (CR 115.5). For a spell it equals
// sourceObjectID; an ability keeps its source permanent as sourceObjectID so
// "another" and source-relative predicates still refer to that permanent.
type stackObjectSpecs struct {
	def            *game.CardDef
	sourceObjectID id.ID
	hostObjectID   id.ID
	specs          []game.TargetSpec
}

// stackObjectTargetSpecs returns the target specs the referenced stack object
// chose against. It mirrors the per-kind body lookup used during normal
// resolution so a retarget reuses the same legality rules.
func stackObjectTargetSpecs(g *game.Game, obj *game.StackObject) (stackObjectSpecs, bool) {
	def, defOK := stackObjectSourceDef(g, obj)
	switch obj.Kind {
	case game.StackSpell:
		if !defOK {
			return stackObjectSpecs{}, false
		}
		return stackObjectSpecs{def: def, sourceObjectID: obj.ID, hostObjectID: obj.ID, specs: spellTargetSpecs(def, obj.ChosenModes, castBranchForObject(obj))}, true
	case game.StackActivatedAbility:
		if !defOK {
			if permanent, permanentOK := permanentByObjectID(g, obj.SourceID); permanentOK {
				if physicalDef, physicalOK := physicalPermanentDef(g, permanent); physicalOK {
					def, defOK = physicalDef.FaceDef(obj.Face)
				}
			}
		}
		if !defOK {
			return stackObjectSpecs{}, false
		}
		body := stackObjectActivatedBody(def, obj)
		if body == nil {
			return stackObjectSpecs{}, false
		}
		return stackObjectSpecs{def: def, sourceObjectID: obj.SourceID, hostObjectID: obj.ID, specs: bodyTargetSpecs(body, obj.ChosenModes, obj.XValue)}, true
	case game.StackTriggeredAbility:
		var body game.Ability
		if obj.InlineTrigger != nil {
			body = obj.InlineTrigger
		} else if defOK {
			body = def.BodyAt(obj.AbilityIndex)
		}
		if body == nil {
			return stackObjectSpecs{}, false
		}
		return stackObjectSpecs{def: def, sourceObjectID: obj.SourceID, hostObjectID: obj.ID, specs: bodyTargetSpecs(body, obj.ChosenModes, obj.XValue)}, true
	default:
		return stackObjectSpecs{}, false
	}
}

// handleMoveTopOfLibrary moves the top prim.Amount cards of a referenced
// player's library, or of every player's library in a referenced group, to
// prim.Destination. It is the single runtime path for both mill (graveyard) and
// exile-top-of-library: the destination selects which per-card move helper runs
// while the referent resolution and linked-object publishing scaffolding is
// shared.
//
// PublishLinked remembers every card that actually reaches the destination under
// a source-scoped key. The single-Player form always published; the group form
// now publishes too, at either destination — a rider the split Mill primitive
// could never carry for its group form.
func handleMoveTopOfLibrary(r *effectResolver, prim game.MoveTopOfLibrary) effectResolved {
	requested := r.quantity(prim.Amount)
	res := effectResolved{accepted: true, amount: requested}
	if prim.Destination == zone.Graveyard {
		res.amount, res.amountKnown = 0, true
	}
	var key game.LinkedObjectKey
	if prim.PublishLinked != "" {
		key = linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
		clearLinkedObjects(r.game, key)
	}
	publish := func(cardIDs []id.ID) {
		if prim.Destination == zone.Exile {
			if prim.FaceDown && len(cardIDs) > 0 {
				r.resultObjectsUnavailable = true
			}
			for _, cardID := range cardIDs {
				r.rememberResultCard(cardID)
			}
		}
		if prim.PublishLinked == "" {
			return
		}
		for _, cardID := range cardIDs {
			card, ok := r.game.GetCardInstance(cardID)
			if !ok {
				continue
			}
			rememberLinkedObject(r.game, key, game.LinkedObjectRef{
				CardID:          cardID,
				CardZoneVersion: card.ZoneVersion,
			})
		}
	}
	moveTop := func(playerID game.PlayerID) {
		var cards []id.ID
		if prim.Destination == zone.Exile {
			var moved bool
			cards, moved = exileTopOfLibraryCardsWithResult(r.game, playerID, requested, prim.Counter, r.obj.Controller, prim.FaceDown)
			res.succeeded = res.succeeded || moved
		} else {
			cards = millCardsWithResults(r.game, playerID, requested, func(cardID id.ID, destination zone.Type) {
				res.amount++
				res.succeeded = true
				if destination.IsPublic() {
					r.rememberResultCard(cardID)
				} else {
					r.resultObjectsUnavailable = true
				}
			})
		}
		publish(cards)
	}
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		for _, playerID := range playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup)) {
			moveTop(playerID)
		}
		return res
	}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		moveTop(playerID)
	}
	return res
}

// handlePutHandOnLibraryThenDraw has the resolving player put any number of
// cards from their hand on one end of their library, then draw a number of
// cards equal to the number put plus prim.DrawOffset.
// handleRevealUntil reveals cards from the top of one player's library, or each
// player's library in a referenced group, until a card matching prim.Until is
// revealed, then puts those cards into prim.Destination.
func handleRevealUntil(r *effectResolver, prim game.RevealUntil) effectResolved {
	res := effectResolved{accepted: true}
	if prim.PlayerGroup.Kind != game.PlayerGroupReferenceNone {
		for _, playerID := range playersInAPNAPOrder(r.game, r.playerGroupMembers(prim.PlayerGroup)) {
			r.revealUntilForPlayer(playerID, prim)
		}
		res.succeeded = true
		return res
	}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		r.revealUntilForPlayer(playerID, prim)
		res.succeeded = true
	}
	return res
}

func (r *effectResolver) revealUntilForPlayer(playerID game.PlayerID, prim game.RevealUntil) {
	if prim.MatchToDestinationRestChosenBottom {
		r.engine.revealUntilChosenBottom(r.game, r.obj, playerID, prim, r.agents, r.log)
		return
	}
	if prim.Destination == zone.Library {
		revealUntilToLibraryBottom(r.game, r.obj, playerID, prim.Until)
		return
	}
	revealUntilCards(r.game, playerID, prim)
}

func handlePutHandOnLibraryThenDraw(r *effectResolver, prim game.PutHandOnLibraryThenDraw) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	candidates := append([]id.ID(nil), player.Hand.All()...)
	put := 0
	if len(candidates) > 0 {
		options := make([]game.ChoiceOption, len(candidates))
		for i, cardID := range candidates {
			options[i] = game.ChoiceOption{
				Index: i,
				Label: cardChoiceLabel(r.game, cardID),
				Card:  cardChoiceInfo(r.game, cardID),
			}
		}
		selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
			Kind:       game.ChoiceResolution,
			Player:     playerID,
			Prompt:     "Choose any number of cards to put on your library",
			Options:    options,
			MinChoices: 0,
			MaxChoices: len(candidates),
		}, r.log)
		for _, idx := range selected {
			if idx < 0 || idx >= len(candidates) {
				continue
			}
			if moveCardBetweenZonesWithPlacement(r.game, playerID, candidates[idx], zone.Hand, zone.Library, prim.Bottom) {
				put++
			}
		}
	}
	res.amount = put + prim.DrawOffset
	if res.amount > 0 {
		res.succeeded = r.engine.drawCards(r.game, playerID, res.amount, r.agents, r.log)
	}
	return res
}

func handleDiscardThenDraw(r *effectResolver, prim game.DiscardThenDraw) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	candidates := append([]id.ID(nil), player.Hand.All()...)
	maxChoices := len(candidates)
	if prim.Max > 0 && prim.Max < maxChoices {
		maxChoices = prim.Max
	}
	discarded := 0
	if maxChoices > 0 {
		options := make([]game.ChoiceOption, len(candidates))
		for i, cardID := range candidates {
			options[i] = game.ChoiceOption{
				Index: i,
				Label: cardChoiceLabel(r.game, cardID),
				Card:  cardChoiceInfo(r.game, cardID),
			}
		}
		selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
			Kind:       game.ChoiceResolution,
			Player:     playerID,
			Prompt:     "Choose any number of cards to discard",
			Options:    options,
			MinChoices: 0,
			MaxChoices: maxChoices,
		}, r.log)
		discarded = len(r.discardChosenCards(playerID, selectedCandidates(candidates, selected)))
	}
	res.amount = discarded + prim.DrawOffset
	if res.amount > 0 {
		res.succeeded = r.engine.drawCards(r.game, playerID, res.amount, r.agents, r.log)
	}
	return res
}

// handleDiscardUnlessType resolves "discard N cards unless you discard a <type>
// card." (Thirst for Knowledge family): the player discards prim.Amount cards
// unless they instead discard a single exempt-type card. When the player holds
// an exempt-type card they choose which branch to take; otherwise they discard
// the full count. The exempt branch counts as full payment, so res.amount
// reflects the cards actually discarded.
func handleDiscardUnlessType(r *effectResolver, prim game.DiscardUnlessType) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := r.resolvePlayer(prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	selection := game.Selection{RequiredTypesAny: prim.ExemptTypes}
	hasExempt := false
	for _, cardID := range player.Hand.All() {
		if card, found := r.game.GetCardInstance(cardID); found && handCardMatchesSelection(r.game, card, selection, playerID) {
			hasExempt = true
			break
		}
	}
	if hasExempt {
		exemptOptions := []game.ChoiceOption{
			{Index: 0, Label: "Discard one matching card"},
			{Index: 1, Label: "Discard cards"},
		}
		choice := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
			Kind:             game.ChoiceResolution,
			Player:           playerID,
			Prompt:           "Discard a matching card, or discard cards instead",
			Options:          exemptOptions,
			MinChoices:       1,
			MaxChoices:       1,
			DefaultSelection: []int{0},
		}, r.log)
		if len(choice) == 1 && choice[0] == 0 {
			res.succeeded = r.discardSingleMatching(playerID, selection)
			res.amount = 1
			return res
		}
	}
	res.succeeded = r.discardCardsWithChoices(playerID, prim.Amount, game.LinkedObjectKey{})
	res.amount = min(prim.Amount, len(player.Hand.All()))
	return res
}

// discardSingleMatching discards one chooser-selected card matching selection
// from the player's hand, returning whether a card was discarded.
func (r *effectResolver) discardSingleMatching(playerID game.PlayerID, selection game.Selection) bool {
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return false
	}
	var candidates []id.ID
	for _, cardID := range player.Hand.All() {
		if card, found := r.game.GetCardInstance(cardID); found && handCardMatchesSelection(r.game, card, selection, playerID) {
			candidates = append(candidates, cardID)
		}
	}
	if len(candidates) == 0 {
		return false
	}
	options := make([]game.ChoiceOption, len(candidates))
	for i, cardID := range candidates {
		options[i] = game.ChoiceOption{Index: i, Label: cardChoiceLabel(r.game, cardID), Card: cardChoiceInfo(r.game, cardID)}
	}
	selected := r.engine.chooseChoice(r.game, r.agents, game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           playerID,
		Prompt:           "Choose a card to discard",
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}, r.log)
	if len(selected) != 1 || selected[0] < 0 || selected[0] >= len(candidates) {
		return false
	}
	return len(r.discardChosenCards(playerID, []id.ID{candidates[selected[0]]})) != 0
}

func handleScry(r *effectResolver, prim game.Scry) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		r.engine.scryCards(r.game, r.agents, r.log, playerID, res.amount)
		res.succeeded = res.amount > 0
	}
	return res
}

func handleSurveil(r *effectResolver, prim game.Surveil) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		r.engine.surveilCards(r.game, r.agents, r.log, playerID, res.amount)
		res.succeeded = res.amount > 0
	}
	return res
}

func handleDig(r *effectResolver, prim game.Dig) effectResolved {
	look := r.quantity(prim.Look)
	res := effectResolved{accepted: true, amount: look}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		slots := make([]digRouteSlot, 0, len(prim.Slots))
		for _, slot := range prim.Slots {
			slots = append(slots, digRouteSlot{
				count:       r.quantity(slot.Count),
				destination: slot.Destination,
				bottom:      slot.Bottom,
				play:        slot.Play,
			})
		}
		res.succeeded = r.engine.digCards(r.game, r.agents, r.log, r.obj, playerID, look, r.quantity(prim.Take), prim.Remainder, digFilter{
			selection:    prim.Filter,
			takeUpTo:     prim.TakeUpTo,
			reveal:       prim.Reveal,
			destination:  prim.Destination,
			entersTapped: prim.EntersTapped,
		}, slots)
	}
	return res
}

func handleRevealTopPartition(r *effectResolver, prim game.RevealTopPartition) effectResolved {
	amount := r.quantity(prim.Amount)
	res := effectResolved{accepted: true, amount: amount}
	playerID, ok := r.resolvePlayer(prim.Player)
	if ok {
		res.succeeded = revealTopPartition(r.game, r.obj, playerID, amount, prim.Selection, prim.Remainder)
	}
	return res
}

func handleImpulseExile(r *effectResolver, prim game.ImpulseExile) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := resolvePlayerReference(r.game, r.obj, prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	amount := min(r.quantity(prim.Amount), player.Library.Size())
	res.amount = amount
	if amount <= 0 {
		return res
	}
	simultaneousID := r.game.IDGen.Next()
	var linkKey game.LinkedObjectKey
	if prim.PublishLinked != "" {
		linkKey = linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked))
	}
	for range amount {
		cardID, ok := player.Library.Top()
		if !ok || !moveCardBetweenZonesInBatch(r.game, playerID, cardID, zone.Library, zone.Exile, false, simultaneousID) {
			continue
		}
		card, ok := r.game.GetCardInstance(cardID)
		if !ok || !r.game.Players[card.Owner].Exile.Contains(cardID) {
			// A replacement diverted the card; it gains no exile permission or link.
			continue
		}
		appendPlayFromExileGrant(r.game, r.obj, cardID, game.ImpulsePlayGrant{
			Duration:              prim.Duration,
			Cast:                  prim.Cast,
			SpendAnyMana:          prim.SpendAnyMana,
			WithoutPayingManaCost: prim.WithoutPayingManaCost,
		})
		if prim.PublishLinked != "" {
			rememberLinkedObject(r.game, linkKey, game.LinkedObjectRef{CardID: cardID, CardZoneVersion: card.ZoneVersion, CardZoneVersionSet: true})
		}
		res.succeeded = true
	}
	return res
}

// appendPlayFromExileGrant records a rule effect letting obj's controller play
// or cast cardID from exile for grant's duration, the shared impulse-draw
// permission behind ImpulseExile and a Dig exile slot. A Cast grant permits
// casting an exiled spell but not playing an exiled land, so it emits a
// cast-only permission; otherwise it emits the play-permitting grant. The
// permission is keyed to the source object so it applies to exactly the exiled
// card and expires for the controller (CR 118.7).
func appendPlayFromExileGrant(g *game.Game, obj *game.StackObject, cardID id.ID, grant game.ImpulsePlayGrant) {
	kind := game.RuleEffectPlayFromZone
	if grant.Cast {
		kind = game.RuleEffectCastFromZone
	}
	g.RuleEffects = append(g.RuleEffects, game.RuleEffect{
		ID:                    g.IDGen.Next(),
		Kind:                  kind,
		Controller:            obj.Controller,
		SourceCardID:          obj.SourceCardID,
		SourceObjectID:        obj.SourceID,
		AffectedPlayer:        game.PlayerYou,
		Duration:              grant.Duration,
		CreatedTurn:           g.Turn.TurnNumber,
		CastFromZone:          zone.Exile,
		AffectedCardID:        cardID,
		ExpiresFor:            obj.Controller,
		SpendAnyMana:          grant.SpendAnyMana,
		WithoutPayingManaCost: grant.WithoutPayingManaCost,
	})
}

func handleExileLibraryUntilNonlandCast(r *effectResolver, prim game.ExileLibraryUntilNonlandCast) effectResolved {
	res := effectResolved{accepted: true}
	playerID, ok := resolvePlayerReference(r.game, r.obj, prim.Player)
	if !ok {
		return res
	}
	player, ok := playerByID(r.game, playerID)
	if !ok {
		return res
	}
	var found id.ID
	for {
		cardID, topOK := player.Library.Top()
		if !topOK {
			break
		}
		epoch := player.Library.ReorderVersion()
		destination, moved := moveCardBetweenZonesWithEvent(r.game, game.Event{
			Controller: playerID,
			Player:     playerID,
			CardID:     cardID,
			FromZone:   zone.Library,
			ToZone:     zone.Exile,
		}, zoneMoveOptions{})
		if !moved {
			break
		}
		res.succeeded = true
		card, cardOK := r.game.GetCardInstance(cardID)
		if !cardOK {
			continue
		}
		if destination == zone.Exile && !cardFaceOrDefault(card, game.FaceFront).HasType(types.Land) {
			found = cardID
			break
		}
		requireLibraryAdvance(player, cardID, epoch)
	}
	if found != 0 &&
		r.engine.chooseMay(r.game, r.agents, playerID, "Cast that card without paying its mana cost?", r.log) {
		r.engine.castFreeSpellFromExile(r.game, playerID, found, r.agents, r.log)
	}
	return res
}

// handleExileTopEachLibraryCastFree exiles the top prim.Amount cards of every
// player's library into their owners' exile as one simultaneous batch, then lets
// the resolving controller cast any number of those just-exiled cards without
// paying their mana costs (Etali, Primal Storm). Each cast happens under the
// controller's control wherever the card rests, so cards exiled from an
// opponent's library are still cast by the controller; declined cards stay
// exiled.
func handleExileTopEachLibraryCastFree(r *effectResolver, prim game.ExileTopEachLibraryCastFree) effectResolved {
	res := effectResolved{accepted: true}
	perLibrary := r.quantity(prim.Amount)
	if perLibrary <= 0 {
		return res
	}
	simultaneousID := r.game.IDGen.Next()
	var exiled []id.ID
	for _, playerID := range playersInAPNAPOrder(r.game, r.playerGroupMembers(game.AllPlayersReference())) {
		player, ok := playerByID(r.game, playerID)
		if !ok {
			continue
		}
		for range min(perLibrary, player.Library.Size()) {
			cardID, topOK := player.Library.Top()
			if !topOK || !moveCardBetweenZonesInBatch(r.game, playerID, cardID, zone.Library, zone.Exile, false, simultaneousID) {
				continue
			}
			exiled = append(exiled, cardID)
			res.succeeded = true
		}
	}
	if len(exiled) == 0 {
		return res
	}
	r.engine.castAnyNumberFromExileForFree(r.game, r.obj.Controller, exiled, r.agents, r.log)
	return res
}

func handleInvestigate(r *effectResolver, prim game.Investigate) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	if res.amount <= 0 {
		res.amount = 1
	}
	var recipientRef game.PlayerReference
	if prim.Recipient.Exists {
		recipientRef = prim.Recipient.Val
	}
	recipient, ok := r.recipientController(recipientRef)
	if !ok {
		return res
	}
	if !createTokenPermanentsWithChoices(r.engine, r.game, recipient, clueTokenDef(), res.amount, false, r.agents, r.log) {
		return res
	}
	res.succeeded = true
	return res
}

func handleManifest(r *effectResolver, prim game.Manifest) effectResolved {
	res := effectResolved{accepted: true}
	playerID := stackObjectController(r.obj)
	if prim.Player.Kind() != game.PlayerReferenceNone {
		resolved, ok := r.resolvePlayer(prim.Player)
		if !ok {
			return res
		}
		playerID = resolved
	}
	if prim.PublishLinked != "" {
		clearLinkedObjects(r.game, linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked)))
	}
	manifested, ok := manifestForPlayer(r, playerID, prim.Dread, prim.Cloak)
	res.succeeded = ok
	if ok && prim.PublishLinked != "" && manifested != nil {
		rememberLinkedObject(
			r.game,
			linkedObjectSourceKey(r.game, r.obj, string(prim.PublishLinked)),
			permanentLinkedObjectRef(manifested),
		)
	}
	return res
}

func manifestForPlayer(r *effectResolver, playerID game.PlayerID, dread, cloak bool) (*game.Permanent, bool) {
	if dread {
		return r.engine.manifestDread(r.game, r.agents, r.log, playerID)
	}
	kind := game.FaceDownManifest
	if cloak {
		kind = game.FaceDownCloak
	}
	return r.engine.manifestTopCard(r.game, r.agents, r.log, playerID, kind)
}

func handleTransform(r *effectResolver, prim game.Transform) effectResolved {
	res := effectResolved{accepted: true}
	if permanent, ok := r.resolveObject(prim.Object); ok {
		res.succeeded = transformPermanent(r.game, permanent)
	}
	return res
}

func handleTurnFaceDown(r *effectResolver, prim game.TurnFaceDown) effectResolved {
	res := effectResolved{accepted: true}
	permanent, ok := r.resolveObject(prim.Object)
	if !ok {
		return res
	}
	// A double-faced permanent can't be turned face down (CR 712.14). The
	// instruction still resolves successfully so later instructions in the same
	// effect continue to apply.
	if permanent.FaceDown || permanentIsDoubleFaced(r.game, permanent) {
		return res
	}
	permanent.FaceDownFace = permanent.Face
	permanent.FaceDown = true
	permanent.FaceDownKind = game.FaceDownEffect
	refreshStickerTimestamps(r.game, permanent.Stickers)
	if prim.Characteristics.Exists {
		characteristics := prim.Characteristics.Val
		characteristics.Colors = slices.Clone(characteristics.Colors)
		characteristics.Supertypes = slices.Clone(characteristics.Supertypes)
		characteristics.Types = slices.Clone(characteristics.Types)
		characteristics.Subtypes = slices.Clone(characteristics.Subtypes)
		permanent.FaceDownCharacteristics = opt.Val(characteristics)
	} else {
		permanent.FaceDownCharacteristics = opt.V[game.FaceDownCharacteristics]{}
	}
	res.succeeded = true
	return res
}

func permanentIsDoubleFaced(g *game.Game, permanent *game.Permanent) bool {
	def, ok := physicalPermanentDef(g, permanent)
	if !ok {
		return false
	}
	switch def.Layout {
	case game.LayoutTransform, game.LayoutModalDFC, game.LayoutMeld,
		game.LayoutDoubleFacedToken, game.LayoutReversibleCard:
		return true
	default:
		return false
	}
}

func battlefieldEntryOptions(prim game.PutOnBattlefield) permanentCreationOptions {
	return permanentCreationOptions{
		ForceTapped:       prim.EntryTapped,
		EntersTransformed: prim.EntryTransformed,
		Counters:          prim.EntryCounters,
	}
}

func (r *effectResolver) putLinkedCardOnBattlefieldValue(linkedKey game.LinkedKey, recipientRef game.PlayerReference, options permanentCreationOptions) (*game.Permanent, bool) {
	key := linkedObjectSourceKey(r.game, r.obj, string(linkedKey))
	refs := linkedObjects(r.game, key)
	if len(refs) == 0 {
		return nil, false
	}
	controller, ok := r.recipientController(recipientRef)
	if !ok {
		return nil, false
	}
	cardCondition := r.currentInstruction.CardCondition
	for _, ref := range refs {
		if ref.ObjectID != 0 || ref.CardID == 0 {
			continue
		}
		card, ok := linkedCardInstance(r.game, ref)
		if !ok || card.Def == nil ||
			!cardConditionPredicateSatisfied(r.game, r.obj, card, cardCondition) {
			continue
		}
		if actual, ok := cardZone(r.game, card.ID); !ok || actual != zone.Library {
			continue
		}
		if permanent, ok := r.putResolvedCardOnBattlefieldValue(card, zone.Library, controller, nil, options); ok {
			clearLinkedObjects(r.game, key)
			return permanent, true
		}
	}
	return nil, false
}

func (r *effectResolver) putReferencedCardOnBattlefieldValue(
	ref game.CardReference,
	recipientRef game.PlayerReference,
	continuousEffects []game.ContinuousEffect,
	options permanentCreationOptions,
	ownerControl bool,
) (*game.Permanent, bool) {
	cardID, fromZone, ok := resolveCardReference(r.game, r.obj, ref)
	if !ok || fromZone == zone.None {
		return nil, false
	}
	card, ok := r.game.GetCardInstance(cardID)
	if !ok {
		return nil, false
	}
	controller, ok := r.recipientController(recipientRef)
	if !ok {
		return nil, false
	}
	if ownerControl {
		if owner, ok := playerByID(r.game, card.Owner); ok {
			controller = owner.ID
		}
	}
	return r.putResolvedCardOnBattlefieldValue(card, fromZone, controller, continuousEffects, options)
}

type resolvedBattlefieldCard struct {
	card       *game.CardInstance
	fromZone   zone.Type
	controller game.PlayerID
}

type preparedResolvedBattlefieldCard struct {
	resolved    resolvedBattlefieldCard
	event       game.Event
	replacement zoneChangeReplacementResult
	options     permanentCreationOptions
}

func (r *effectResolver) putReferencedCardsOnBattlefieldCollecting(
	refs []game.CardReference,
	recipientRef game.PlayerReference,
	continuousEffects []game.ContinuousEffect,
	options permanentCreationOptions,
) []*game.Permanent {
	resolved := make([]resolvedBattlefieldCard, 0, len(refs))
	for _, ref := range refs {
		cardID, fromZone, ok := resolveCardReference(r.game, r.obj, ref)
		if !ok || fromZone == zone.None {
			continue
		}
		card, ok := r.game.GetCardInstance(cardID)
		if !ok {
			continue
		}
		controller, ok := r.recipientController(recipientRef)
		if !ok {
			continue
		}
		if ref.Kind == game.CardReferenceEvent {
			if owner, ok := playerByID(r.game, card.Owner); ok {
				controller = owner.ID
			}
		}
		resolved = append(resolved, resolvedBattlefieldCard{
			card:       card,
			fromZone:   fromZone,
			controller: controller,
		})
	}
	return r.putResolvedCardsOnBattlefieldCollecting(resolved, continuousEffects, options)
}

// putResolvedCardsOnBattlefieldValue moves each already-resolved card to the
// battlefield at once, sharing a simultaneous-entry ID when more than one card
// enters so their enter-the-battlefield events and replacements resolve as a
// single batch. It returns true when at least one card entered.
func (r *effectResolver) putResolvedCardsOnBattlefieldValue(
	resolved []resolvedBattlefieldCard,
	continuousEffects []game.ContinuousEffect,
	options permanentCreationOptions,
) bool {
	returned := r.putResolvedCardsOnBattlefieldCollecting(resolved, continuousEffects, options)
	r.rememberEnteredResultPermanents(returned...)
	return len(returned) > 0
}

// putResolvedCardsOnBattlefieldCollecting is the collecting form of
// putResolvedCardsOnBattlefieldValue: it returns the permanents that entered so
// a caller can act on them (declaring them attacking for a "put ... onto the
// battlefield tapped and attacking" effect).
func (r *effectResolver) putResolvedCardsOnBattlefieldCollecting(
	resolved []resolvedBattlefieldCard,
	continuousEffects []game.ContinuousEffect,
	options permanentCreationOptions,
) []*game.Permanent {
	moves := make([]preparedResolvedBattlefieldCard, 0, len(resolved))
	for _, card := range resolved {
		if departedPlayer(r.game, card.controller) || departedPlayer(r.game, card.card.Owner) {
			continue
		}
		entryOptions, admitted := r.prepareAuraEffectEntry(card.card, card.controller, options)
		if !admitted {
			continue
		}
		moves = append(moves, preparedResolvedBattlefieldCard{
			resolved: card,
			options:  entryOptions,
		})
	}
	if len(moves) > 1 && options.SimultaneousID == 0 {
		options.SimultaneousID = r.game.IDGen.Next()
	}
	for i := range moves {
		move := &moves[i]
		card := move.resolved
		move.options.SourceFaceDown = cardFaceDownInZone(r.game, card.card, card.fromZone)
		event := game.Event{
			Kind:           game.EventZoneChanged,
			Controller:     card.controller,
			Player:         card.card.Owner,
			CardID:         card.card.ID,
			FromZone:       card.fromZone,
			ToZone:         zone.Battlefield,
			SimultaneousID: options.SimultaneousID,
		}
		replacement := replacementZoneChange(r.game, event)
		replacement.destination = commanderReplacementDestination(
			r.game,
			card.card.ID,
			replacement.destination,
		)
		move.event = event
		move.replacement = replacement
		move.options.SimultaneousID = options.SimultaneousID
	}
	entries := make([]preparedCardPermanentEntry, 0, len(moves))
	for i := range moves {
		move := &moves[i]
		card := move.resolved
		if move.replacement.destination != zone.Battlefield {
			moveCardBetweenZonesAfterReplacement(
				r.game,
				card.card.Owner,
				card.card.ID,
				card.fromZone,
				move.replacement,
				move.event,
				zoneMoveOptions{},
				options.SimultaneousID,
			)
			continue
		}
		if !removeCardFromZone(r.game, card.card.Owner, card.card.ID, card.fromZone) {
			continue
		}
		entry, ok := prepareCardPermanentFaceForSimultaneousEntry(
			r.engine,
			r.game,
			card.card,
			card.controller,
			card.fromZone,
			game.FaceFront,
			continuousEffects,
			move.options,
			r.agents,
			r.log,
		)
		if !ok {
			if cards, zoneOK := destinationZone(r.game, card.card.Owner, card.fromZone); zoneOK {
				cards.Add(card.card.ID)
				cards.SetFaceDown(card.card.ID, move.options.SourceFaceDown)
			}
			continue
		}
		if entry.destination != zone.Battlefield {
			redirectPendingCardEntry(r.game, card.card, entry.permanent, card.fromZone, entry.destination, move.options)
			continue
		}
		entries = append(entries, entry)
	}
	commitSimultaneousCardPermanentEntries(r.game, entries)
	permanents := make([]*game.Permanent, 0, len(entries))
	for i := range entries {
		permanents = append(permanents, entries[i].permanent)
	}
	return permanents
}

func (r *effectResolver) putResolvedCardOnBattlefieldValue(
	card *game.CardInstance,
	fromZone zone.Type,
	controller game.PlayerID,
	continuousEffects []game.ContinuousEffect,
	options permanentCreationOptions,
) (*game.Permanent, bool) {
	if departedPlayer(r.game, controller) || departedPlayer(r.game, card.Owner) {
		return nil, false
	}
	var admitted bool
	options, admitted = r.prepareAuraEffectEntry(card, controller, options)
	if !admitted {
		return nil, false
	}
	event := game.Event{
		Kind:           game.EventZoneChanged,
		Controller:     controller,
		Player:         card.Owner,
		CardID:         card.ID,
		FromZone:       fromZone,
		ToZone:         zone.Battlefield,
		SimultaneousID: options.SimultaneousID,
	}
	replacement := replacementZoneChange(r.game, event)
	replacement.destination = commanderReplacementDestination(r.game, card.ID, replacement.destination)
	if replacement.destination != zone.Battlefield {
		moveCardBetweenZonesAfterReplacement(
			r.game,
			card.Owner,
			card.ID,
			fromZone,
			replacement,
			event,
			zoneMoveOptions{},
			options.SimultaneousID,
		)
		return nil, false
	}
	options.SourceFaceDown = cardFaceDownInZone(r.game, card, fromZone)
	if !removeCardFromZone(r.game, card.Owner, card.ID, fromZone) {
		return nil, false
	}
	version := card.ZoneVersion
	permanent, ok := createCardPermanentFaceWithOptions(
		r.engine,
		r.game,
		card,
		controller,
		fromZone,
		game.FaceFront,
		continuousEffects,
		options,
		r.agents,
		r.log,
	)
	if !ok {
		if card.ZoneVersion != version {
			return nil, false
		}
		destinationCards, zoneOK := destinationZone(r.game, card.Owner, fromZone)
		if zoneOK {
			destinationCards.Add(card.ID)
			destinationCards.SetFaceDown(card.ID, options.SourceFaceDown)
		}
		return nil, false
	}
	return permanent, permanent != nil
}

func (r *effectResolver) typedTokenDefinition(source game.TokenSource) (*game.CardDef, bool) {
	if spec, ok := source.TokenCopy(); ok {
		return buildTokenCopyDef(r.game, r.obj, spec)
	}
	if def, ok := source.TokenDefRef(); ok {
		return def, def != nil
	}
	return nil, false
}
