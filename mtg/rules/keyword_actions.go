package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func resolveFightTargets(g *game.Game, obj *game.StackObject, firstIndex, secondIndex int) {
	first, firstOK := effectPermanentTarget(g, obj, firstIndex)
	second, secondOK := effectPermanentTarget(g, obj, secondIndex)
	if !firstOK || !secondOK || first.ObjectID == second.ObjectID || !permanentHasType(g, first, types.Creature) || !permanentHasType(g, second, types.Creature) {
		return
	}
	resolveFightPermanents(g, first, second)
}

func resolveFightPermanents(g *game.Game, first, second *game.Permanent) {
	if first == nil || second == nil || first.ObjectID == second.ObjectID || !permanentHasType(g, first, types.Creature) || !permanentHasType(g, second, types.Creature) {
		return
	}
	simultaneousID := g.IDGen.Next()
	emitFightEvent(g, first, second, simultaneousID)
	emitFightEvent(g, second, first, simultaneousID)
	dealPermanentDamage(g, first.CardInstanceID, first.ObjectID, effectiveController(g, first), second, effectivePower(g, first), false)
	dealPermanentDamage(g, second.CardInstanceID, second.ObjectID, effectiveController(g, second), first, effectivePower(g, second), false)
}

func effectPermanentTarget(g *game.Game, obj *game.StackObject, targetIndex int) (*game.Permanent, bool) {
	if obj == nil {
		return nil, false
	}
	targetIndex = remapTargetSlot(g, obj, targetIndex)
	if targetIndex < 0 || targetIndex >= len(obj.Targets) {
		return nil, false
	}
	target := obj.Targets[targetIndex]
	if target.Kind != game.TargetPermanent || target.PermanentID == 0 {
		return nil, false
	}
	return permanentByObjectID(g, target.PermanentID)
}

// effectPlayerTarget resolves a target slot to a player, reporting ok=false when
// the slot is out of range, is not a player target, or names a player no longer
// in the game. It is the player analog of effectPermanentTarget and backs Aura
// spells that enchant a player (CR 303.4h).
func effectPlayerTarget(g *game.Game, obj *game.StackObject, targetIndex int) (game.PlayerID, bool) {
	if obj == nil {
		return 0, false
	}
	targetIndex = remapTargetSlot(g, obj, targetIndex)
	if targetIndex < 0 || targetIndex >= len(obj.Targets) {
		return 0, false
	}
	target := obj.Targets[targetIndex]
	if target.Kind != game.TargetPlayer || !isPlayerAlive(g, target.PlayerID) {
		return 0, false
	}
	return target.PlayerID, true
}

func emitFightEvent(g *game.Game, permanent, related *game.Permanent, simultaneousID id.ID) {
	emitEvent(g, game.Event{
		Kind:               game.EventFight,
		SourceID:           permanent.CardInstanceID,
		SourceObjectID:     permanent.ObjectID,
		Controller:         effectiveController(g, permanent),
		PermanentID:        permanent.ObjectID,
		RelatedPermanentID: related.ObjectID,
		SimultaneousID:     simultaneousID,
	})
}

func counterTargetStackObject(g *game.Game, obj *game.StackObject, targetIndex int, exileInstead bool, destination game.CounteredSpellDestination) bool {
	stackObjectID, ok := effectStackObjectID(g, obj, targetIndex)
	if !ok {
		return false
	}
	target, ok := stackObjectByID(g, stackObjectID)
	if !ok {
		return false
	}
	if obj.TargetControllerLKI == nil {
		obj.TargetControllerLKI = make(map[int]game.PlayerID)
	}
	obj.TargetControllerLKI[targetIndex] = target.Controller
	delete(obj.TargetManaValueLKI, targetIndex)
	delete(obj.TargetManaValueLKIObjectIDs, targetIndex)
	if manaValue, known := stackObjectManaValue(g, target); known {
		if obj.TargetManaValueLKI == nil {
			obj.TargetManaValueLKI = make(map[int]int)
		}
		obj.TargetManaValueLKI[targetIndex] = manaValue
		if obj.TargetManaValueLKIObjectIDs == nil {
			obj.TargetManaValueLKIObjectIDs = make(map[int]id.ID)
		}
		obj.TargetManaValueLKIObjectIDs[targetIndex] = target.ID
	}
	if name, known := stackSpellName(g, target); known {
		if obj.TargetNameLKI == nil {
			obj.TargetNameLKI = make(map[int]string)
		}
		obj.TargetNameLKI[targetIndex] = name
	}
	return counterStackObjectWithDestination(g, stackObjectID, exileInstead, destination)
}

// stackSpellName returns the name of a spell's cast face — the face the spell was
// cast as, so a modal double-faced spell cast as its back face contributes that
// back face's name. It mirrors stackObjectManaValue's source resolution: a copy
// or token spell resolves through its token def, while a physical spell resolves
// through its card instance. It is captured when a spell is countered so a later
// "different name than that spell" comparison still knows the name.
func stackSpellName(g *game.Game, obj *game.StackObject) (string, bool) {
	if obj == nil || obj.Kind != game.StackSpell {
		return "", false
	}
	if obj.FaceDown {
		// A face-down spell has no name (CR 708.2), so it is known to be nameless
		// rather than name-unknown: every named card differs from it. Returning the
		// concealed real face name would both leak hidden information and wrongly
		// treat a same-named card as matching.
		return "", true
	}
	if def, ok := stackObjectSpellDef(g, obj); ok {
		return def.Name, true
	}
	return "", false
}

func stackObjectManaValue(g *game.Game, obj *game.StackObject) (int, bool) {
	if obj == nil || obj.Kind != game.StackSpell {
		return 0, false
	}
	if obj.FaceDown {
		return 0, true
	}
	if front, ok := transformedStackSpellFrontDef(g, obj); ok {
		return stackManaValue(front, obj.XValue), true
	}
	def, ok := stackObjectSpellDef(g, obj)
	if !ok {
		return 0, false
	}
	return stackManaValue(def, obj.XValue), true
}

// transformedStackSpellFrontDef returns the front face of a transforming
// double-faced spell cast with its back face up. CR 712.8c / 202.3b: such a
// spell's mana value uses its front face's mana cost. A non-cast copy of it is
// a copy of the back face, whose mana value is 0, so it is not reported.
func transformedStackSpellFrontDef(g *game.Game, obj *game.StackObject) (*game.CardDef, bool) {
	if obj == nil || obj.Kind != game.StackSpell || obj.Face != game.FaceBack || obj.FaceDown ||
		obj.Copy && !obj.CastCopy || obj.CopyValues.Exists {
		return nil, false
	}
	physical := obj.SourceTokenDef
	if physical == nil {
		card, ok := g.GetCardInstance(obj.SourceID)
		if !ok && obj.SourceCardID != 0 {
			card, ok = g.GetCardInstance(obj.SourceCardID)
		}
		if !ok || card == nil {
			return nil, false
		}
		physical = card.Def
	}
	if physical == nil || !physical.IsTransformingDoubleFaced() || !physical.Back.Exists {
		return nil, false
	}
	return physical, true
}

func stackObjectKnownManaValue(g *game.Game, obj *game.StackObject) opt.V[int] {
	value, known := stackObjectManaValue(g, obj)
	return optionalInt(value, known)
}

func effectStackObjectID(g *game.Game, obj *game.StackObject, targetIndex int) (id.ID, bool) {
	if obj == nil {
		return 0, false
	}
	targetIndex = remapTargetSlot(g, obj, targetIndex)
	if targetIndex < 0 || targetIndex >= len(obj.Targets) {
		return 0, false
	}
	target := obj.Targets[targetIndex]
	if target.Kind != game.TargetStackObject || target.StackObjectID == 0 {
		return 0, false
	}
	return target.StackObjectID, true
}

func searchSpecSupported(spec game.SearchSpec) bool {
	if spec.SourceZone != zone.Library {
		return false
	}
	if spec.RevealOnly {
		return spec.Destination == zone.None && spec.Reveal && !spec.SplitDestination.Exists
	}
	if spec.ExileFaceDown {
		return spec.Destination == zone.Exile &&
			!spec.Reveal &&
			!spec.RevealOnly &&
			!spec.AlsoGraveyard &&
			!spec.SplitDestination.Exists &&
			!spec.EntersTapped &&
			len(spec.SlotFilters) == 0 &&
			spec.DestinationPosition == game.SearchPositionUnspecified
	}
	if spec.Destination == zone.Exile {
		return spec.SupportsFaceUpExile()
	}
	if spec.ConditionalShuffle {
		// The choose-your-zones, publish-searched multi-zone search (Finale of
		// Devastation) puts one found card into the hand or onto the battlefield
		// and leaves the library shuffle to a following gated ShuffleLibrary; it
		// composes with MaxManaValueFromX but rejects every other rider.
		return spec.AlsoGraveyard &&
			(spec.Destination == zone.Hand || spec.Destination == zone.Battlefield) &&
			!spec.Reveal &&
			!spec.RevealOnly &&
			!spec.ExileFaceDown &&
			!spec.SplitDestination.Exists &&
			len(spec.SlotFilters) == 0 &&
			!spec.SharedSubtype &&
			!spec.DifferentNames &&
			spec.Name == "" &&
			spec.NameFromChoice == "" &&
			!spec.EntersTapped &&
			spec.DestinationPosition == game.SearchPositionUnspecified
	}
	primary := game.SearchDestination{
		Zone:         spec.Destination,
		Position:     spec.DestinationPosition,
		EntersTapped: spec.EntersTapped,
	}
	if !searchDestinationSupported(primary) {
		return false
	}
	if spec.SplitDestination.Exists &&
		(!searchDestinationSupported(spec.SplitDestination.Val) ||
			spec.SplitDestination.Val.Zone == zone.Library) {
		return false
	}
	if len(spec.SlotFilters) != 0 {
		// A heterogeneous multi-slot search places every found card at the single
		// primary destination, so it cannot also carry a split destination, an
		// ordered library destination, or the shared-subtype correlation, and its
		// shared Filter must be empty (each constraint lives on a slot filter).
		if spec.SplitDestination.Exists ||
			spec.SharedSubtype ||
			spec.MaxManaValueFromX ||
			spec.MaxManaValueFromSacrificedCost.Exists ||
			spec.Name != "" ||
			spec.NameFromChoice != "" ||
			!spec.Filter.Empty() ||
			primary.Zone == zone.Library {
			return false
		}
	}
	return true
}

func searchDestinationSupported(destination game.SearchDestination) bool {
	switch destination.Zone {
	case zone.Hand, zone.Graveyard:
		return destination.Position == game.SearchPositionUnspecified && !destination.EntersTapped
	case zone.Battlefield:
		return destination.Position == game.SearchPositionUnspecified
	case zone.Library:
		return destination.Position == game.SearchPositionTop && !destination.EntersTapped
	default:
		return false
	}
}

func (e *Engine) searchLibrary(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID, controllerID game.PlayerID, spec game.SearchSpec, amount int) (bool, *game.Permanent) {
	player, ok := playerByID(g, playerID)
	if !ok {
		return false, nil
	}
	// An opponent's static ability may control this search and exile what it
	// finds (Opposition Agent); resolve once so the deciding player and any
	// exile redirect stay consistent across every card placed by this search.
	control := resolveSearchControl(g, playerID)
	endSearch := beginSearchControl(g, control)
	defer endSearch()
	// A player searches their library when this runs regardless of whether a
	// matching card is found (CR 701.19a), so the search event fires once here
	// for "whenever a player searches their library" triggers.
	emitEvent(g, game.Event{
		Kind:       game.EventLibrarySearched,
		Controller: playerID,
		Player:     playerID,
	})
	if spec.MaxManaValueFromX {
		// "with mana value X or less" bounds the search by the spell's chosen X,
		// resolved from the resolving stack object as the search runs.
		spec.Filter.ManaValue = opt.Val(compare.Int{Op: compare.LessOrEqual, Value: obj.XValue})
		spec.MaxManaValueFromX = false
	}
	if spec.MaxManaValueFromSacrificedCost.Exists {
		// "with mana value X or less, where X is N plus the sacrificed creature's
		// mana value" bounds the search by the sacrificed creature's mana value
		// plus a fixed addend. The creature was sacrificed to pay the spell's
		// additional cost and has left the battlefield, so its mana value is read
		// from last-known information as the search runs.
		bound := spec.MaxManaValueFromSacrificedCost.Val
		if resolved, ok := resolveObjectReference(g, obj, game.SacrificedCostReference()); ok {
			bound += resolvedObjectManaValue(g, &resolved)
		}
		spec.Filter.ManaValue = opt.Val(compare.Int{Op: compare.LessOrEqual, Value: bound})
		spec.MaxManaValueFromSacrificedCost = opt.V[int]{}
	}
	if len(spec.SlotFilters) != 0 {
		e.offerSearchCasts(g, playerID, agents, log)
		return e.searchLibrarySlots(g, obj, agents, log, playerID, controllerID, player, spec, control), nil
	}
	e.offerSearchCasts(g, playerID, agents, log)
	var candidates []id.ID
	for _, cardID := range player.Library.All() {
		if searchSpecMatches(g, obj, cardID, spec) {
			candidates = append(candidates, cardID)
		}
	}
	if spec.Destination == zone.Exile {
		minChoices := 0
		if spec.FailToFindPolicy != game.SearchMayFailToFind && spec.IsUnrestricted() {
			minChoices = amount // CR 701.23d; the request clamps this to available cards.
		}
		found := selectSearchMatches(g, control.searcher, candidates, amount, minChoices, func(request game.ChoiceRequest) []int {
			// Redacted indices could still link public exile arrivals to their
			// prior positions in the hidden library. Keep answers in seat replay.
			request.Private = true
			return e.chooseUnloggedChoice(g, agents, request, log)
		})
		defer player.Library.Shuffle(e.rng)
		return e.placeFaceUpSearchExile(g, obj, agents, log, playerID, found, control), nil
	}
	if spec.AnyNumber {
		// "any number of" is unbounded: the player may take none up to every
		// matching card. The primitive carries no meaningful count, so the choice
		// ceiling is the full candidate set; the zero floor (declining every card)
		// is always legal and is enforced by searchMustFindIfAvailable below.
		amount = len(candidates)
	}
	// The searching player chooses which matching cards to take. Qualified
	// searches may legally fail to find even when matches exist (CR 701.23b).
	// A correlated search ("that share a land type") chooses cards through a
	// staged dependent choice that only offers cards still able to share a subtype
	// with those already chosen, so an illegal combination can never be assembled.
	var found []id.ID
	switch {
	case spec.SharedSubtype:
		found = e.chooseCorrelatedSearchMatches(g, agents, log, control.searcher, candidates, amount)
	case spec.DifferentNames:
		found = e.chooseDifferentNameSearchMatches(g, agents, log, control.searcher, candidates, amount)
	default:
		minChoices := 0
		if searchMustFindIfAvailable(spec, amount) {
			minChoices = 1
		}
		found = e.chooseSearchMatches(g, agents, log, control.searcher, candidates, amount, minChoices)
	}
	if spec.SplitDestination.Exists {
		return e.placeSplitSearch(g, obj, agents, log, playerID, controllerID, player, spec, found, control), nil
	}
	primary := game.SearchDestination{
		Zone:         spec.Destination,
		Position:     spec.DestinationPosition,
		EntersTapped: spec.EntersTapped,
	}
	if primary.Zone == zone.Library {
		if amount != 1 {
			return false, nil
		}
		if len(found) == 0 {
			player.Library.Shuffle(e.rng)
			return false, nil
		}
		cardID := found[0]
		if spec.Reveal {
			emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
		}
		if control.exileFinds {
			placed := e.exileFoundCard(g, obj, agents, log, control, playerID, cardID, zone.Library)
			player.Library.Shuffle(e.rng)
			return placed, nil
		}
		if !player.Library.Remove(cardID) {
			player.Library.Shuffle(e.rng)
			return false, nil
		}
		player.Library.Shuffle(e.rng)
		player.Library.Add(cardID)
		return true, nil
	}
	defer player.Library.Shuffle(e.rng)
	var foundPermanent *game.Permanent
	placedAny := false
	for _, cardID := range found {
		if spec.Reveal {
			emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
		}
		permanent, placed := e.placeFoundCard(g, obj, agents, log, playerID, controllerID, player, cardID, primary, zone.Library, control)
		placedAny = placedAny || placed
		if permanent != nil {
			foundPermanent = permanent
		}
	}
	return placedAny, foundPermanent
}

// placeFaceUpSearchExile moves the fixed set together. Publish in stable card
// ID order, not the cards' former library positions or the private pick order.
func (e *Engine) placeFaceUpSearchExile(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, found []id.ID, control searchControl) bool {
	slices.Sort(found)
	moves := make([]simultaneousCardMove, 0, len(found))
	sources := make(map[id.ID]searchExileSource)
	for _, cardID := range found {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		moves = append(moves, simultaneousCardMove{
			card:     game.ZoneCardSnapshot{CardID: cardID, ZoneVersion: card.ZoneVersion},
			fromZone: zone.Library, eventAmount: 1,
		})
		if control.exileFinds {
			sources[cardID] = e.chooseSearchExileSource(g, agents, log, control, playerID, cardID, true)
		}
	}
	if len(moves) == 0 {
		return false
	}
	return moveCardsBetweenZonesSimultaneously(g, moves, zone.Exile, g.IDGen.Next(), simultaneousCardMoveOptions{
		source: obj, unloggedReplacementChoices: true,
		graveyardOrder: func(owner game.PlayerID, arrivals []id.ID) []int {
			return e.chooseUnloggedChoice(g, agents, hiddenLibraryGraveyardOrderRequest(g, owner, arrivals), log)
		},
		onArrival: func(event game.Event) {
			if source, controlled := sources[event.CardID]; controlled && event.ToZone == zone.Exile {
				grantSearchExilePlayPermission(g, source, event.CardID)
			}
		},
	})
}

// searchLibraryAndGraveyard resolves a "search your library and/or graveyard for
// a card named X, reveal it, and put it into your hand. If you search your
// library this way, shuffle." planeswalker-companion tutor. The searching player
// finds a single card matching the spec's name in either their library or
// graveyard, reveals it, and puts it into their hand; the library is shuffled
// afterward because it is always among the searched zones. The player may decline
// to find a card even when a match exists (CR 701.19e).
func (e *Engine) searchLibraryAndGraveyard(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, spec game.SearchSpec) bool {
	player, ok := playerByID(g, playerID)
	if !ok {
		return false
	}
	control := resolveSearchControl(g, playerID)
	endSearch := beginSearchControl(g, control)
	defer endSearch()
	// Searching the library fires the search event once (CR 701.19a) and forces
	// the closing shuffle, both of which always apply because the library is
	// among the searched zones.
	emitEvent(g, game.Event{
		Kind:       game.EventLibrarySearched,
		Controller: playerID,
		Player:     playerID,
	})
	defer player.Library.Shuffle(e.rng)

	e.offerSearchCasts(g, playerID, agents, log)
	type tutorCandidate struct {
		cardID   id.ID
		fromZone zone.Type
	}
	var candidates []tutorCandidate
	for _, cardID := range player.Library.All() {
		if searchSpecMatches(g, obj, cardID, spec) {
			candidates = append(candidates, tutorCandidate{cardID: cardID, fromZone: zone.Library})
		}
	}
	for _, cardID := range player.Graveyard.All() {
		if searchSpecMatches(g, obj, cardID, spec) {
			candidates = append(candidates, tutorCandidate{cardID: cardID, fromZone: zone.Graveyard})
		}
	}
	if len(candidates) == 0 {
		return false
	}
	candidateIDs := make([]id.ID, len(candidates))
	for i := range candidates {
		candidateIDs[i] = candidates[i].cardID
	}
	// The tutor is optional ("you may search"), so the player may always decline
	// to find a card (minimum of zero chosen).
	found := e.chooseSearchMatches(g, agents, log, control.searcher, candidateIDs, 1, 0)
	if len(found) == 0 {
		return false
	}
	cardID := found[0]
	fromZone := zone.Library
	for i := range candidates {
		if candidates[i].cardID == cardID {
			fromZone = candidates[i].fromZone
			break
		}
	}
	emitCardRevealEvent(g, obj, playerID, cardID, fromZone)
	_, placed := e.placeFoundCard(g, obj, agents, log, playerID, playerID, player, cardID, game.SearchDestination{Zone: zone.Hand}, fromZone, control)
	return placed
}

func searchMustFindIfAvailable(spec game.SearchSpec, amount int) bool {
	if spec.AnyNumber {
		// An "any number of" search may always find zero cards (CR 701.19c), so it
		// never forces a find, even when the resolved candidate count is one and
		// the filter is otherwise unrestricted.
		return false
	}
	switch spec.FailToFindPolicy {
	case game.SearchMustFindIfAvailable:
		return true
	case game.SearchMayFailToFind:
		return false
	default:
		return amount == 1 && spec.IsUnrestricted()
	}
}

// searchLibraryRevealOnlyCards reveals matching cards while leaving them in the
// library. It backs a RevealOnly search whose found cards later placement will
// route and whose closing shuffle is a separate instruction, so it neither moves
// the card nor shuffles. The searching player may decline to find a card unless
// the spec requires finding one. When an opponent's Opposition Agent controls the
// search, its controller makes the choice, the found card is removed and exiled
// face up to its owner with lasting play permission for the controller, and no
// card is returned: it is already gone from the library it would have moved from.
func (e *Engine) searchLibraryRevealOnlyCards(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, spec game.SearchSpec, amount int) []id.ID {
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil
	}
	control := resolveSearchControl(g, playerID)
	endSearch := beginSearchControl(g, control)
	defer endSearch()
	emitEvent(g, game.Event{
		Kind:       game.EventLibrarySearched,
		Controller: playerID,
		Player:     playerID,
	})
	e.offerSearchCasts(g, playerID, agents, log)
	var candidates []id.ID
	for _, cardID := range player.Library.All() {
		if searchSpecMatches(g, obj, cardID, spec) {
			candidates = append(candidates, cardID)
		}
	}
	minChoices := 0
	if searchMustFindIfAvailable(spec, amount) {
		minChoices = amount
	}
	var found []id.ID
	if spec.DifferentNames {
		found = e.chooseDifferentNameSearchMatches(g, agents, log, control.searcher, candidates, amount)
	} else {
		found = e.chooseSearchMatches(g, agents, log, control.searcher, candidates, amount, minChoices)
	}
	var revealed []id.ID
	for _, cardID := range found {
		if control.exileFinds {
			e.exileFoundCard(g, obj, agents, log, control, playerID, cardID, zone.Library)
			continue
		}
		if spec.Reveal {
			emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
		}
		revealed = append(revealed, cardID)
	}
	return revealed
}

// searchLibrarySlots resolves a heterogeneous multi-slot library search whose
// slots each match a distinct filter ("a Forest card and a Plains card", Krosan
// Verge). It runs one optional dependent choice per slot in source order,
// offering only library cards that match that slot's filter and were not already
// taken by an earlier slot, so the same card never fills two slots. Every found
// card enters the single shared destination (spec.Destination, spec.EntersTapped)
// under controllerID's control, and the library is shuffled once afterward. The
// player may decline any slot (CR 701.19e). It returns whether any card was found.
func (e *Engine) searchLibrarySlots(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID, controllerID game.PlayerID, player *game.Player, spec game.SearchSpec, control searchControl) bool {
	dest := game.SearchDestination{
		Zone:         spec.Destination,
		Position:     spec.DestinationPosition,
		EntersTapped: spec.EntersTapped,
	}
	taken := make(map[id.ID]bool)
	var found []id.ID
	for _, filter := range spec.SlotFilters {
		var candidates []id.ID
		for _, cardID := range player.Library.All() {
			if taken[cardID] {
				continue
			}
			if searchSlotMatches(g, obj, cardID, filter) {
				candidates = append(candidates, cardID)
			}
		}
		picked := e.chooseSearchMatches(g, agents, log, control.searcher, candidates, 1, 0)
		if len(picked) == 1 {
			taken[picked[0]] = true
			found = append(found, picked[0])
		}
	}
	placedAny := false
	for _, cardID := range found {
		if spec.Reveal {
			emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
		}
		_, placed := e.placeFoundCard(g, obj, agents, log, playerID, controllerID, player, cardID, dest, zone.Library, control)
		placedAny = placedAny || placed
	}
	player.Library.Shuffle(e.rng)
	return placedAny
}

// searchSlotMatches reports whether a library card satisfies one slot filter of
// a heterogeneous multi-slot library search.
func searchSlotMatches(g *game.Game, obj *game.StackObject, cardID id.ID, filter game.Selection) bool {
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return false
	}
	return cardMatchesSelection(g, obj, card, filter)
}

// placeFoundCard moves a found library card into a single-card search
// destination slot. The card must still be in its source zone so replacements
// see its actual incarnation before movement. A found card put onto the battlefield
// enters under controllerID's control (which equals playerID unless a search
// names a different controller, e.g. "under target player's control"); other
// destinations always go to the searching player. fromZone is the zone the found
// card is leaving (the library for a plain library tutor, the graveyard for the
// graveyard half of a multi-zone search), reported on the emitted zone-change
// event and as the source zone a battlefield entry comes from. When control
// redirects finds to exile (Opposition Agent), the requested destination is
// ignored and the card is exiled to its owner with lasting play permission for
// the beneficiary of the exile effect its owner chooses (exileFoundCard). It
// returns the created permanent for a battlefield destination and false if
// placement fails.
func (e *Engine) placeFoundCard(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID, controllerID game.PlayerID, player *game.Player, cardID id.ID, dest game.SearchDestination, fromZone zone.Type, control searchControl) (*game.Permanent, bool) {
	if control.exileFinds {
		return nil, e.exileFoundCard(g, obj, agents, log, control, playerID, cardID, fromZone)
	}
	switch dest.Zone {
	case zone.Hand, zone.Graveyard:
		_, placed := moveSearchCard(g, obj, playerID, cardID, fromZone, dest.Zone)
		return nil, placed
	case zone.Battlefield:
		card, ok := g.GetCardInstance(cardID)
		if !ok || !removeCardFromZone(g, playerID, cardID, fromZone) {
			return nil, false
		}
		return createCardPermanentFaceWithOptions(e, g, card, controllerID, fromZone, game.FaceFront, nil, permanentCreationOptions{ForceTapped: dest.EntersTapped}, [game.NumPlayers]PlayerAgent{}, nil)
	case zone.Library:
		if dest.Position != game.SearchPositionTop {
			return nil, false
		}
		if fromZone != zone.Library {
			_, placed := moveSearchCard(g, obj, playerID, cardID, fromZone, zone.Library)
			return nil, placed
		}
		if !removeCardFromZone(g, playerID, cardID, fromZone) {
			return nil, false
		}
		player.Library.Add(cardID)
		return nil, true
	default:
		return nil, false
	}
}

func moveSearchCard(g *game.Game, obj *game.StackObject, playerID game.PlayerID, cardID id.ID, fromZone, toZone zone.Type) (zone.Type, bool) {
	return moveCardBetweenZonesWithEvent(g, game.Event{
		Kind: game.EventZoneChanged, SourceID: stackObjectSourceID(obj),
		StackObjectID: stackObjectID(obj), Controller: stackObjectController(obj),
		Player: playerID, CardID: cardID, FromZone: fromZone, ToZone: toZone, Amount: 1,
	}, zoneMoveOptions{})
}

// placeSplitSearch resolves a split-destination library search (Cultivate,
// Kodama's Reach). It reveals the found cards, then distributes them across the
// two single-card slots: the primary slot is (spec.Destination,
// spec.EntersTapped) and the secondary slot is spec.SplitDestination. With two
// cards found the searching player assigns one card to each slot; with one card
// found the searching player chooses which slot it fills (CR 701.19). It always
// shuffles afterward and returns whether any card was found.
func (e *Engine) placeSplitSearch(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID, controllerID game.PlayerID, player *game.Player, spec game.SearchSpec, found []id.ID, control searchControl) bool {
	primary := game.SearchDestination{Zone: spec.Destination, EntersTapped: spec.EntersTapped}
	secondary := spec.SplitDestination.Val
	if spec.Reveal {
		for _, cardID := range found {
			emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
		}
	}
	switch len(found) {
	case 0:
		player.Library.Shuffle(e.rng)
		return false
	case 1:
		dest := primary
		if e.chooseSplitSearchSlot(g, agents, log, control.searcher, primary, secondary) == 1 {
			dest = secondary
		}
		_, _ = e.placeFoundCard(g, obj, agents, log, playerID, controllerID, player, found[0], dest, zone.Library, control)
	default:
		primaryCard := found[e.chooseSplitSearchPrimaryCard(g, agents, log, control.searcher, primary, found)]
		for _, cardID := range found {
			dest := secondary
			if cardID == primaryCard {
				dest = primary
			}
			_, _ = e.placeFoundCard(g, obj, agents, log, playerID, controllerID, player, cardID, dest, zone.Library, control)
		}
	}
	player.Library.Shuffle(e.rng)
	return len(found) > 0
}

// chooseSplitSearchSlot asks the deciding player which slot the lone found card
// fills when a split-destination search finds only one card. The decider is the
// searcher normally, or the opponent controlling the search. It returns 0 for the
// primary slot and 1 for the secondary slot, defaulting to the primary slot for
// agents that do not answer.
func (e *Engine) chooseSplitSearchSlot(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, decider game.PlayerID, primary, secondary game.SearchDestination) int {
	request := libraryChoiceRequest(
		game.ChoiceSearch,
		decider,
		"Split search: choose where to put the found card.",
		[]string{searchDestinationLabel(primary), searchDestinationLabel(secondary)},
	)
	selected := e.chooseChoice(g, agents, request, log)
	if len(selected) == 1 && selected[0] == 1 {
		return 1
	}
	return 0
}

// chooseSplitSearchPrimaryCard asks the deciding player which of the two found
// cards enters the primary slot; the other card fills the secondary slot. The
// decider is the searcher normally, or the opponent controlling the search. The
// prompt names the primary destination so it stays accurate for hand-first
// wordings as well as the usual battlefield-first ones. It returns the index
// into found, defaulting to the first card for agents that do not answer.
func (e *Engine) chooseSplitSearchPrimaryCard(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, decider game.PlayerID, primary game.SearchDestination, found []id.ID) int {
	options := make([]game.ChoiceOption, 0, len(found))
	for i, cardID := range found {
		label := "unknown card"
		if card, ok := g.GetCardInstance(cardID); ok {
			label = cardFaceOrDefault(card, game.FaceFront).Name
		}
		options = append(options, game.ChoiceOption{Index: i, Label: label})
	}
	request := game.ChoiceRequest{
		Kind:             game.ChoiceSearch,
		Player:           decider,
		Prompt:           "Split search: choose which card goes to " + searchDestinationLabel(primary) + ".",
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}
	selected := e.chooseChoice(g, agents, request, log)
	if len(selected) == 1 && selected[0] >= 0 && selected[0] < len(found) {
		return selected[0]
	}
	return 0
}

// searchDestinationLabel renders a split-search slot for a choice prompt.
func searchDestinationLabel(dest game.SearchDestination) string {
	switch dest.Zone {
	case zone.Battlefield:
		if dest.EntersTapped {
			return "battlefield tapped"
		}
		return "battlefield"
	case zone.Hand:
		return "hand"
	default:
		return "unknown zone"
	}
}

func searchSpecMatches(g *game.Game, obj *game.StackObject, cardID id.ID, spec game.SearchSpec) bool {
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return false
	}
	if spec.Name != "" && card.Def.Name != spec.Name {
		return false
	}
	return cardMatchesSelection(g, obj, card, spec.Filter)
}

func revealCards(g *game.Game, obj *game.StackObject, playerID game.PlayerID, zoneType zone.Type, amount int) bool {
	return len(revealCardIDs(g, obj, playerID, zoneType, amount)) > 0
}

func revealCardIDs(g *game.Game, obj *game.StackObject, playerID game.PlayerID, zoneType zone.Type, amount int) []id.ID {
	if amount <= 0 {
		amount = 1
	}
	player, ok := playerByID(g, playerID)
	if !ok || zoneType != zone.Library {
		return nil
	}
	var revealed []id.ID
	for _, cardID := range player.Library.All() {
		if len(revealed) >= amount {
			break
		}
		// Departed tokens remain in their zone until the next SBA, but are not cards.
		if _, card := g.GetCardInstance(cardID); !card {
			continue
		}
		emitCardRevealEvent(g, obj, playerID, cardID, zoneType)
		revealed = append(revealed, cardID)
	}
	return revealed
}

func emitCardRevealEvent(g *game.Game, obj *game.StackObject, playerID game.PlayerID, cardID id.ID, zoneType zone.Type) {
	emitEvent(g, game.Event{
		Kind:          game.EventCardRevealed,
		SourceID:      stackObjectSourceID(obj),
		StackObjectID: stackObjectID(obj),
		Controller:    stackObjectController(obj),
		Player:        playerID,
		CardID:        cardID,
		FromZone:      zoneType,
		Amount:        1,
	})
}

func clueTokenDef() *game.CardDef {
	two := cost.Mana{cost.O(2)}
	additionalCosts := []cost.Additional{{
		Kind:               cost.AdditionalSacrificeSource,
		Text:               "Sacrifice this artifact",
		Amount:             1,
		MatchPermanentType: true,
		PermanentType:      types.Artifact,
	}}
	drawContent := game.Mode{
		Sequence: []game.Instruction{
			{Primitive: game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()}},
		},
	}.Ability()

	return &game.CardDef{CardFace: game.CardFace{Name: "Clue Token",
		Types:    []types.Card{types.Artifact},
		Subtypes: []types.Sub{types.Clue},
		ActivatedAbilities: []game.ActivatedAbility{{
			Text:            "{2}, Sacrifice this artifact: Draw a card.",
			ManaCost:        opt.Val(two),
			AdditionalCosts: additionalCosts,
			Content:         drawContent,
		}}},
	}
}
