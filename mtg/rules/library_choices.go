package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// The card must still be in its library. The shared mover applies replacements
// and records the actual arrival for the next commander SBA checkpoint.
func putLibraryCardIntoGraveyard(g *game.Game, playerID game.PlayerID, cardID, simultaneousID id.ID) (zone.Type, bool) {
	return moveLibraryCardToGraveyard(g, playerID, cardID, simultaneousID, zoneMoveOptions{})
}

func moveLibraryCardToGraveyard(g *game.Game, playerID game.PlayerID, cardID, simultaneousID id.ID, options zoneMoveOptions) (zone.Type, bool) {
	return moveCardBetweenZonesWithEvent(g, game.Event{
		Kind:           game.EventZoneChanged,
		Controller:     playerID,
		Player:         playerID,
		CardID:         cardID,
		FromZone:       zone.Library,
		ToZone:         zone.Graveyard,
		Amount:         1,
		SimultaneousID: simultaneousID,
	}, options)
}

func millCards(g *game.Game, playerID game.PlayerID, amount int) []id.ID {
	cards, _ := millCardsWithResult(g, playerID, amount)
	return cards
}

func millCardsWithResult(g *game.Game, playerID game.PlayerID, amount int) ([]id.ID, bool) {
	moved := false
	cards := millCardsWithResults(g, playerID, amount, func(id.ID, zone.Type) {
		moved = true
	})
	return cards, moved
}

// Legacy callers and links receive only graveyard entries. The observer sees
// actual library departures, including CR 701.17c public-zone redirects.
func millCardsWithResults(g *game.Game, playerID game.PlayerID, amount int, moved func(id.ID, zone.Type)) []id.ID {
	player, ok := playerByID(g, playerID)
	if !ok || amount <= 0 {
		return nil
	}
	// Mill fixes the top set before applying replacements. A replacement can
	// shuffle, but that must not change which other cards were milled. Process
	// the set by ID, not hidden position (CR 401.2, 701.17a-b).
	cards := peekLibrary(player, amount)
	if len(cards) == 0 {
		return nil
	}
	slices.Sort(cards)
	moves := make([]simultaneousCardMove, 0, len(cards))
	for _, cardID := range cards {
		if card, ok := g.GetCardInstance(cardID); ok {
			moves = append(moves, simultaneousCardMove{
				card:     game.ZoneCardSnapshot{CardID: cardID, ZoneVersion: card.ZoneVersion},
				fromZone: zone.Library, eventAmount: 1,
			})
		}
	}
	var milled []id.ID
	options := simultaneousCardMoveOptions{
		// Even redacted choices can correlate hidden batch members with
		// arrivals. Keep the decisions in seat replay, not public traces.
		unloggedReplacementChoices: len(moves) > 1,
		onArrival: func(event game.Event) {
			if moved != nil {
				moved(event.CardID, event.ToZone)
			}
			if event.ToZone == zone.Graveyard {
				milled = append(milled, event.CardID)
			}
		},
	}
	if ctx, ok := replacementChoiceContextFor(g); ok {
		options.graveyardOrder = func(owner game.PlayerID, arrivals []id.ID) []int {
			return ctx.engine.chooseUnloggedChoice(g, ctx.agents, hiddenLibraryGraveyardOrderRequest(g, owner, arrivals), ctx.log)
		}
	}
	moveCardsBetweenZonesSimultaneously(g, moves, zone.Graveyard, g.IDGen.Next(), options)
	return milled
}

// revealUntilCards reveals cards from the top of playerID's library one at a
// time until a revealed card matches until, then puts every card revealed this
// way (including the matching card) into destination. When the library empties
// before a match, every revealed card is still moved. destination must be
// zone.Graveyard or zone.Hand; all placements share ordinary zone replacements.
func revealUntilCards(g *game.Game, playerID game.PlayerID, prim game.RevealUntil) {
	player, ok := playerByID(g, playerID)
	if !ok {
		return
	}
	if prim.MatchToDestinationRestRandomBottom {
		revealUntilMatchAndBottomRest(g, playerID, prim)
		return
	}
	for {
		cardID, ok := player.Library.Top()
		if !ok {
			return
		}
		epoch := player.Library.ReorderVersion()
		matched := revealedCardMatches(g, playerID, cardID, prim.Until)
		if _, moved := moveCardBetweenZonesWithEvent(g, game.Event{
			Controller: playerID, Player: playerID, CardID: cardID,
			FromZone: zone.Library, ToZone: prim.Destination, Amount: 1,
		}, zoneMoveOptions{}); !moved {
			return
		}
		if matched {
			return
		}
		requireLibraryAdvance(player, cardID, epoch)
	}
}

// revealUntilToLibraryBottom reveals cards from the top of playerID's library
// one at a time until a revealed card matches until (CR 701.20), then puts every
// revealed card, the match included, on the bottom of that library in an order
// drawn from the game's seeded RNG. No player chooses that order, so it is never
// observable. It returns the matching card, unset when the library ran out, and
// the other revealed cards in reveal order. The cards keep their card IDs, but
// the reordered cards are new objects (CR 701.20d); callers holding handles to
// them must revoke those handles.
func revealUntilToLibraryBottom(g *game.Game, obj *game.StackObject, playerID game.PlayerID, until game.Selection) (opt.V[id.ID], []id.ID) {
	player, ok := playerByID(g, playerID)
	if !ok {
		return opt.V[id.ID]{}, nil
	}
	var hit opt.V[id.ID]
	var others, revealed []id.ID
	for _, cardID := range player.Library.All() {
		emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
		revealed = append(revealed, cardID)
		if revealedCardMatches(g, playerID, cardID, until) {
			hit = opt.Val(cardID)
			break
		}
		others = append(others, cardID)
	}
	g.RNG.Shuffle(len(revealed), func(i, j int) {
		revealed[i], revealed[j] = revealed[j], revealed[i]
	})
	for _, cardID := range revealed {
		if player.Library.Remove(cardID) {
			player.Library.AddToBottom(cardID)
		}
	}
	return hit, others
}

func requireLibraryAdvance(player *game.Player, cardID id.ID, epoch uint64) {
	top, exists := player.Library.Top()
	if exists && top == cardID && player.Library.ReorderVersion() == epoch {
		panic(UnsupportedError{Reason: "zone replacement prevented an iterative library process from advancing"})
	}
}

func revealUntilMatchAndBottomRest(g *game.Game, playerID game.PlayerID, prim game.RevealUntil) {
	player, ok := playerByID(g, playerID)
	if !ok {
		return
	}
	var remainder []id.ID
	for _, cardID := range player.Library.All() {
		if revealedCardMatches(g, playerID, cardID, prim.Until) {
			moveCardBetweenZonesInBatch(g, playerID, cardID, zone.Library, prim.Destination, false, 0)
			break
		}
		remainder = append(remainder, cardID)
	}
	g.RNG.Shuffle(len(remainder), func(i, j int) {
		remainder[i], remainder[j] = remainder[j], remainder[i]
	})
	for _, cardID := range remainder {
		if player.Library.Remove(cardID) {
			player.Library.AddToBottom(cardID)
		}
	}
}

func (e *Engine) revealUntilChosenBottom(g *game.Game, obj *game.StackObject, playerID game.PlayerID, prim game.RevealUntil, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
	player, ok := playerByID(g, playerID)
	if !ok {
		return
	}
	var remainder []id.ID
	for _, cardID := range player.Library.All() {
		emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
		if revealedCardMatches(g, playerID, cardID, prim.Until) {
			moveCardBetweenZones(g, playerID, cardID, zone.Library, prim.Destination)
			break
		}
		remainder = append(remainder, cardID)
	}
	options := make([]game.ChoiceOption, len(remainder))
	for index, cardID := range remainder {
		options[index] = game.ChoiceOption{Index: index, Label: cardChoiceLabel(g, cardID), Card: cardChoiceInfo(g, cardID)}
	}
	order := make([]int, len(remainder))
	for index := range order {
		order[index] = index
	}
	if len(order) > 1 {
		order = e.chooseChoice(g, agents, orderChoiceRequest(playerID, "Order the revealed cards on the bottom of your library (first nearest the top).", options), log)
	}
	for _, cardID := range remainder {
		player.Library.Remove(cardID)
	}
	for _, index := range order {
		player.Library.AddToBottom(remainder[index])
	}
}

// revealedCardMatches reports whether the card revealed from playerID's library
// satisfies the reveal-until predicate. An empty predicate matches the first
// revealed card.
func revealedCardMatches(g *game.Game, playerID game.PlayerID, cardID id.ID, until game.Selection) bool {
	if until.Empty() {
		return true
	}
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return false
	}
	return matchSelection(&selectionSubject{
		kind:   subjectCard,
		g:      g,
		card:   card,
		viewer: playerID,
	}, &until)
}

func exileTopOfLibraryCards(g *game.Game, playerID game.PlayerID, amount int, counterKind opt.V[counter.Kind], exiledBy game.PlayerID, faceDown bool) []id.ID {
	cards, _ := exileTopOfLibraryCardsWithResult(g, playerID, amount, counterKind, exiledBy, faceDown)
	return cards
}

func exileTopOfLibraryCardsWithResult(g *game.Game, playerID game.PlayerID, amount int, counterKind opt.V[counter.Kind], exiledBy game.PlayerID, faceDown bool) ([]id.ID, bool) {
	player, ok := playerByID(g, playerID)
	if !ok || amount <= 0 {
		return nil, false
	}
	exiled := make([]id.ID, 0, amount)
	moved := false
	for range amount {
		cardID, ok := player.Library.Top()
		if !ok {
			break
		}
		destination, placed := moveCardBetweenZonesWithEvent(g, game.Event{
			Controller: playerID, Player: playerID, CardID: cardID,
			FromZone: zone.Library, ToZone: zone.Exile, Amount: 1,
		}, zoneMoveOptions{faceDownExile: faceDown})
		if !placed {
			break
		}
		moved = moved || destination != zone.Library
		if destination == zone.Exile {
			exiled = append(exiled, cardID)
		}
		// Counters placed on the new exile incarnation follow the zone change;
		// they must not be mistaken for counters on the departing library card.
		if counterKind.Exists && destination == zone.Exile {
			g.AddExileCounterFromController(cardID, counterKind.Val, 1, exiledBy)
		}
	}
	return exiled, moved
}

func (e *Engine) scryCards(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, amount int) {
	player, ok := playerByID(g, playerID)
	if !ok || amount <= 0 {
		return
	}
	placement := scryPlacement{player: playerID, amount: amount, top: peekLibrary(player, amount)}
	e.chooseScryPlacement(g, agents, log, &placement, nil)
	commitScryPlacement(g, placement)
	emitScryEvent(g, placement, 0)
}

type scryPlacement struct {
	player game.PlayerID
	amount int
	top    []id.ID
	bottom []id.ID
}

func (e *Engine) chooseScryPlacement(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, placement *scryPlacement, decisions []game.ScryDecision) {
	cards := placement.top
	playerID := placement.player
	if len(cards) == 1 {
		cardID := cards[0]
		request := libraryChoiceRequest(game.ChoiceScry, playerID, "Scry: choose where to put card.", []string{"top", "bottom"})
		request.Subject = cardChoiceInfo(g, cardID)
		request.Private = true
		request.ScryDecisions = decisions
		selected := e.chooseChoice(g, agents, request, log)
		if len(selected) == 1 && selected[0] == 1 {
			placement.top = nil
			placement.bottom = cards
		}
	} else if len(cards) > 1 {
		options := make([]game.ChoiceOption, len(cards))
		for index, cardID := range cards {
			options[index] = game.ChoiceOption{Index: index, Label: cardChoiceLabel(g, cardID), Card: cardChoiceInfo(g, cardID)}
		}
		selected := e.chooseChoice(g, agents, game.ChoiceRequest{
			Kind: game.ChoiceScry, Player: playerID,
			Prompt:  "Scry: choose cards to put on the bottom of your library.",
			Options: options, MinChoices: 0, MaxChoices: len(cards), Private: true,
			ScryDecisions: decisions,
		}, log)
		var top, bottom []id.ID
		for index, cardID := range cards {
			if slices.Contains(selected, index) {
				bottom = append(bottom, cardID)
			} else {
				top = append(top, cardID)
			}
		}
		for _, group := range []struct {
			cards  []id.ID
			prompt string
		}{
			{top, "Order the cards on top of your library (first nearest the top)."},
			{bottom, "Order the cards on the bottom of your library (first nearest the top)."},
		} {
			if len(group.cards) < 2 {
				continue
			}
			orderOptions := make([]game.ChoiceOption, len(group.cards))
			for index, cardID := range group.cards {
				orderOptions[index] = game.ChoiceOption{Index: index, Label: cardChoiceLabel(g, cardID), Card: cardChoiceInfo(g, cardID)}
			}
			request := orderChoiceRequest(playerID, group.prompt, orderOptions)
			request.Private = true
			request.ScryDecisions = decisions
			order := e.chooseChoice(g, agents, request, log)
			original := slices.Clone(group.cards)
			for index, chosen := range order {
				group.cards[index] = original[chosen]
			}
		}
		placement.top, placement.bottom = top, bottom
	}
}

func commitScryPlacement(g *game.Game, placement scryPlacement) {
	player := g.Players[placement.player]
	// Reordering within the library is not a zone change (CR 400.7).
	for _, cardID := range placement.bottom {
		player.Library.Remove(cardID)
	}
	if len(placement.top)+len(placement.bottom) > 1 {
		reorderLibraryTop(player, placement.top)
	}
	for _, cardID := range placement.bottom {
		player.Library.AddToBottom(cardID)
	}
}

func emitScryEvent(g *game.Game, placement scryPlacement, simultaneousID id.ID) {
	emitEvent(g, game.Event{
		Kind:                       game.EventScry,
		Controller:                 placement.player,
		Player:                     placement.player,
		Amount:                     placement.amount,
		SimultaneousID:             simultaneousID,
		PlayerEventOrdinalThisTurn: nextPlayerEventOrdinalThisTurn(g, game.EventScry, placement.player),
	})
}

func (e *Engine) surveilCards(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, amount int) {
	player, ok := playerByID(g, playerID)
	if !ok || amount <= 0 {
		return
	}
	cards := peekLibrary(player, amount)
	switch len(cards) {
	case 0:
	case 1:
		cardID := cards[0]
		request := libraryChoiceRequest(game.ChoiceSurveil, playerID, "Surveil: choose where to put card.", []string{"top", "graveyard"})
		request.Subject = cardChoiceInfo(g, cardID)
		request.Private = true
		selected := e.chooseChoice(g, agents, request, log)
		if len(selected) == 1 && selected[0] == 1 {
			putLibraryCardIntoGraveyard(g, playerID, cardID, 0)
		}
	default:
		e.surveilMultipleCards(g, agents, log, playerID, cards)
	}
	emitEvent(g, game.Event{
		Kind:                       game.EventSurveil,
		Controller:                 playerID,
		Player:                     playerID,
		Amount:                     amount,
		PlayerEventOrdinalThisTurn: nextPlayerEventOrdinalThisTurn(g, game.EventSurveil, playerID),
	})
}

func (e *Engine) surveilMultipleCards(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, cards []id.ID) {
	// Even unlabeled indices could correlate previously known library
	// positions with public arrivals or reveal where a known card was kept.
	// Seat replay records the answers; the public log does not.
	selected := e.chooseUnloggedChoice(g, agents, game.ChoiceRequest{
		Kind: game.ChoiceSurveil, Player: playerID, Private: true,
		Prompt:  "Surveil: choose cards to put into your graveyard.",
		Options: libraryCardChoiceOptions(g, cards), MaxChoices: len(cards),
	}, log)
	bin := make([]bool, len(cards))
	for _, choice := range selected {
		bin[choice] = true
	}
	var kept, toGraveyard []id.ID
	for i, cardID := range cards {
		if bin[i] {
			toGraveyard = append(toGraveyard, cardID)
		} else {
			kept = append(kept, cardID)
		}
	}
	if len(kept) > 1 {
		request := orderChoiceRequest(playerID, "Order the cards on top of your library (first nearest the top).", libraryCardChoiceOptions(g, kept))
		request.Private = true
		order := e.chooseUnloggedChoice(g, agents, request, log)
		top := make([]id.ID, len(kept))
		for i, choice := range order {
			top[i] = kept[choice]
		}
		kept = top
	}

	switch len(toGraveyard) {
	case 0:
	case 1:
		moveLibraryCardToGraveyard(g, playerID, toGraveyard[0], 0, zoneMoveOptions{unloggedReplacementChoices: true})
	default:
		e.putSurveilledCardsIntoGraveyard(g, agents, log, toGraveyard)
	}

	// Preserve these positions even when a replacement shuffles the library
	// (CR 701.24g). This is not a zone change or reveal.
	reorderLibraryTop(g.Players[playerID], kept)
}

func (e *Engine) putSurveilledCardsIntoGraveyard(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, cards []id.ID) {
	// A simultaneous batch has no public source order. Use stable card IDs,
	// which do not encode the shuffled positions, for replacement requests,
	// default placement, replacement reveals and zone-change events. The
	// owner can still choose the actual graveyard arrivals' order (CR 404.3).
	slices.Sort(cards)
	moves := make([]simultaneousCardMove, 0, len(cards))
	for _, cardID := range cards {
		if card, ok := g.GetCardInstance(cardID); ok {
			moves = append(moves, simultaneousCardMove{
				card:     game.ZoneCardSnapshot{CardID: card.ID, ZoneVersion: card.ZoneVersion},
				fromZone: zone.Library, eventAmount: 1,
			})
		}
	}
	moveCardsBetweenZonesSimultaneously(g, moves, zone.Graveyard, g.IDGen.Next(), simultaneousCardMoveOptions{
		unloggedReplacementChoices: true,
		graveyardOrder: func(owner game.PlayerID, arrivals []id.ID) []int {
			return e.chooseUnloggedChoice(g, agents, hiddenLibraryGraveyardOrderRequest(g, owner, arrivals), log)
		},
	})
}

func hiddenLibraryGraveyardOrderRequest(g *game.Game, owner game.PlayerID, arrivals []id.ID) game.ChoiceRequest {
	request := orderChoiceRequest(owner, "Order the cards entering your graveyard (first nearest the top).", libraryCardChoiceOptions(g, arrivals))
	request.Private = true
	// By default, keep the batch's placement order, which prepends each card.
	for i := len(arrivals) - 1; i >= 0; i-- {
		request.DefaultSelection = append(request.DefaultSelection, i)
	}
	return request
}

func libraryCardChoiceOptions(g *game.Game, cards []id.ID) []game.ChoiceOption {
	options := make([]game.ChoiceOption, len(cards))
	for i, cardID := range cards {
		options[i] = game.ChoiceOption{Index: i, Label: cardChoiceLabel(g, cardID), Card: cardChoiceInfo(g, cardID)}
	}
	return options
}

// digFilter carries the optional typed parameters of a Dig: an optional
// Selection restricting which looked-at cards may be taken, whether the take
// count is an upper bound (the controller may take fewer, including none),
// whether each taken card is revealed as it is taken, the zone the taken cards
// move to (the player's hand by default, or the battlefield), and whether
// battlefield-bound taken cards enter tapped. Its zero value reproduces the
// plain impulse dig: no filter, an exact take, no reveal, into hand.
type digFilter struct {
	selection    opt.V[game.Selection]
	takeUpTo     bool
	reveal       bool
	destination  zone.Type
	entersTapped bool
}

// digCards resolves a Dig effect: the player looks at the top look cards of
// their library, chooses take of them (bounded by the cards actually seen and,
// when filter.selection is present, by the cards matching it) to move to the
// filter.destination, and the remaining cards go to the destination identified
// by remainder (graveyard or the bottom of the library, in seen order). The
// taken cards go to the player's hand by default, to the battlefield when
// filter.destination is the battlefield (tapped when filter.entersTapped is
// set), or back onto the top of the library when filter.destination is the
// library ("put up to one of them on top of your library"). When
// filter.takeUpTo is set the controller may take fewer than take cards (down to
// none); when filter.reveal is set each taken card is revealed as it is taken.
func (e *Engine) digCards(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, obj *game.StackObject, playerID game.PlayerID, look, take int, remainder game.DigRemainder, filter digFilter, slots []digRouteSlot) bool {
	player, ok := playerByID(g, playerID)
	if !ok || look <= 0 {
		return false
	}
	seen := peekLibrary(player, look)
	if len(seen) == 0 {
		return false
	}
	eligible := seen
	if filter.selection.Exists {
		eligible = make([]id.ID, 0, len(seen))
		for _, cardID := range seen {
			card, cardOK := g.GetCardInstance(cardID)
			if cardOK && cardMatchesSelection(g, obj, card, filter.selection.Val) {
				eligible = append(eligible, cardID)
			}
		}
	}
	if take > len(eligible) {
		take = len(eligible)
	}
	minTake := take
	if filter.takeUpTo {
		minTake = 0
	}
	var taken []id.ID
	if take > 0 {
		taken = e.chooseDigCards(g, agents, log, playerID, eligible, minTake, take, filter.destination)
	}
	// A library-top destination returns the chosen cards to the top of the
	// library ("Put up to one of them on top of your library"). Place them in
	// reverse selection order so the first chosen card ends up on top.
	topOrdered := taken
	if filter.destination == zone.Library {
		topOrdered = make([]id.ID, len(taken))
		for i, cardID := range taken {
			topOrdered[len(taken)-1-i] = cardID
		}
	}
	for _, cardID := range topOrdered {
		if !player.Library.Contains(cardID) {
			continue
		}
		if filter.reveal {
			emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
		}
		switch filter.destination {
		case zone.Battlefield:
			player.Library.Remove(cardID)
			card, cardOK := g.GetCardInstance(cardID)
			if !cardOK {
				continue
			}
			_, _ = createCardPermanentFaceWithOptions(e, g, card, playerID, zone.Library, game.FaceFront, nil, permanentCreationOptions{ForceTapped: filter.entersTapped}, agents, log)
		case zone.Library:
			// The card never leaves the library zone; it is only reordered onto
			// the top, so no cross-zone change event is emitted.
			player.Library.Remove(cardID)
			player.Library.Add(cardID)
		default:
			moveCardBetweenZonesInBatch(g, playerID, cardID, zone.Library, zone.Hand, false, 0)
		}
	}
	routed := make(map[id.ID]bool, len(seen))
	for _, cardID := range taken {
		routed[cardID] = true
	}
	e.routeDigSlots(g, agents, log, obj, playerID, player, seen, routed, slots)
	for _, cardID := range seen {
		if routed[cardID] {
			continue
		}
		if remainder == game.DigRemainderLibraryBottom {
			if player.Library.Remove(cardID) {
				player.Library.AddToBottom(cardID)
			}
			continue
		}
		putLibraryCardIntoGraveyard(g, playerID, cardID, 0)
	}
	return true
}

// digRouteSlot is one resolved ordered destination of a dig: count cards the
// player chooses from the still-unrouted looked-at cards move to destination
// (bottom of the library when bottom is set for a library destination), with an
// impulse play/cast grant applied to each exiled card when play is present. It
// is the runtime form of game.DigSlot with its Count already resolved.
type digRouteSlot struct {
	count       int
	destination zone.Type
	bottom      bool
	play        opt.V[game.ImpulsePlayGrant]
}

// routeDigSlots fans the looked-at cards into the ordered slots after the
// primary take. For each slot in printed order the digging player chooses from
// the cards not yet routed, taking as many as the remaining pool allows when the
// library is short ("as much as possible"), then those cards move to the slot's
// destination. It records every routed card in routed so the caller sends only
// the leftover looked-at cards to the remainder destination.
func (e *Engine) routeDigSlots(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, obj *game.StackObject, playerID game.PlayerID, player *game.Player, seen []id.ID, routed map[id.ID]bool, slots []digRouteSlot) {
	for _, slot := range slots {
		avail := make([]id.ID, 0, len(seen))
		for _, cardID := range seen {
			if !routed[cardID] {
				avail = append(avail, cardID)
			}
		}
		count := min(slot.count, len(avail))
		if count <= 0 {
			continue
		}
		for _, cardID := range e.chooseDigSlotCards(g, agents, log, playerID, avail, count, slot) {
			if routeDigSlotCard(g, obj, playerID, player, cardID, slot) {
				routed[cardID] = true
			}
		}
	}
}

// routeDigSlotCard moves cardID from playerID's library to slot's destination
// and, for an exile slot with a play grant, records the impulse play/cast
// permission over the exiled card. The exile slot moves the card through the
// shared mover handles every cross-zone placement. Library placements are
// reordering, not new card incarnations. It reports whether the card was routed.
func routeDigSlotCard(g *game.Game, obj *game.StackObject, playerID game.PlayerID, player *game.Player, cardID id.ID, slot digRouteSlot) bool {
	switch slot.destination {
	case zone.Exile:
		if !moveCardBetweenZonesInBatch(g, playerID, cardID, zone.Library, zone.Exile, false, 0) {
			return false
		}
		if slot.play.Exists {
			appendPlayFromExileGrant(g, obj, cardID, slot.play.Val)
		}
		return true
	case zone.Graveyard:
		_, moved := putLibraryCardIntoGraveyard(g, playerID, cardID, 0)
		return moved
	case zone.Library:
		if !player.Library.Remove(cardID) {
			return false
		}
		if slot.bottom {
			player.Library.AddToBottom(cardID)
		} else {
			player.Library.Add(cardID)
		}
		return true
	default:
		return moveCardBetweenZonesInBatch(g, playerID, cardID, zone.Library, zone.Hand, false, 0)
	}
}

// chooseDigSlotCards asks the digging player which count of the avail cards to
// route to a dig slot's destination. It reuses the ChoiceDig pathway with the
// selection bounded to exactly count so a short library takes as many as remain.
// Agents that do not answer fall back to the deterministic first-count selection.
func (e *Engine) chooseDigSlotCards(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, avail []id.ID, count int, slot digRouteSlot) []id.ID {
	options := make([]game.ChoiceOption, len(avail))
	defaults := make([]int, 0, count)
	for i, cardID := range avail {
		options[i] = game.ChoiceOption{Index: i, Label: cardChoiceLabel(g, cardID), Card: cardChoiceInfo(g, cardID)}
		if i < count {
			defaults = append(defaults, i)
		}
	}
	selected := e.chooseChoice(g, agents, game.ChoiceRequest{
		Kind:             game.ChoiceDig,
		Player:           playerID,
		Prompt:           digSlotPrompt(slot),
		Options:          options,
		MinChoices:       count,
		MaxChoices:       count,
		DefaultSelection: defaults,
	}, log)
	chosen := make([]id.ID, 0, len(selected))
	for _, index := range selected {
		if index >= 0 && index < len(avail) {
			chosen = append(chosen, avail[index])
		}
	}
	return chosen
}

// digSlotPrompt names the destination a dig slot's chosen cards move to so the
// choice prompt matches the printed effect.
func digSlotPrompt(slot digRouteSlot) string {
	switch slot.destination {
	case zone.Exile:
		return "Dig: choose cards to exile."
	case zone.Graveyard:
		return "Dig: choose cards to put into your graveyard."
	case zone.Library:
		if slot.bottom {
			return "Dig: choose cards to put on the bottom of your library."
		}
		return "Dig: choose cards to put on top of your library."
	default:
		return "Dig: choose cards to put into your hand."
	}
}

// chooseDigCards asks the digging player which of the eligible cards (already
// filtered to those that may be taken) to move to destination. minTake and
// maxTake bound the selection: an exact dig passes minTake == maxTake, while a
// typed "you may reveal up to N" dig passes minTake 0 so the player may decline.
// Agents that do not answer fall back to the deterministic first-take selection,
// preserving prior engine behavior.
func (e *Engine) chooseDigCards(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, eligible []id.ID, minTake, maxTake int, destination zone.Type) []id.ID {
	options := make([]game.ChoiceOption, 0, len(eligible))
	defaults := make([]int, 0, minTake)
	for i, cardID := range eligible {
		options = append(options, game.ChoiceOption{Index: i, Label: cardChoiceLabel(g, cardID), Card: cardChoiceInfo(g, cardID)})
		if i < minTake {
			defaults = append(defaults, i)
		}
	}
	request := game.ChoiceRequest{
		Kind:             game.ChoiceDig,
		Player:           playerID,
		Prompt:           digChoicePrompt(destination),
		Options:          options,
		MinChoices:       minTake,
		MaxChoices:       maxTake,
		DefaultSelection: defaults,
	}
	selected := e.chooseChoice(g, agents, request, log)
	taken := make([]id.ID, 0, len(selected))
	for _, index := range selected {
		if index >= 0 && index < len(eligible) {
			taken = append(taken, eligible[index])
		}
	}
	return taken
}

// digChoicePrompt names the destination the chosen dig cards move to so the
// choice prompt matches the printed effect.
func digChoicePrompt(destination zone.Type) string {
	switch destination {
	case zone.Battlefield:
		return "Dig: choose cards to put onto the battlefield."
	case zone.Library:
		return "Dig: choose cards to put on top of your library."
	default:
		return "Dig: choose cards to put into your hand."
	}
}

func (e *Engine) manifestTopCard(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID, kind game.FaceDownKind) (*game.Permanent, bool) {
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil, false
	}
	cardID, ok := player.Library.Top()
	if !ok {
		return nil, false
	}
	card, ok := g.GetCardInstance(cardID)
	if !ok || !player.Library.Remove(cardID) {
		return nil, false
	}
	permanent, ok := createCardPermanentFaceDownWithChoices(e, g, card, playerID, zone.Library, game.FaceFront, kind, opt.V[faceDownCastFacts]{}, agents, log)
	return permanent, ok
}

func (e *Engine) manifestDread(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, playerID game.PlayerID) (*game.Permanent, bool) {
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil, false
	}
	cards := peekLibrary(player, 2)
	if len(cards) == 0 {
		return nil, false
	}
	chosenIndex := 0
	if len(cards) > 1 {
		selected := e.chooseChoice(g, agents, manifestDreadChoiceRequest(g, playerID, cards), log)
		if len(selected) == 1 && selected[0] >= 0 && selected[0] < len(cards) {
			chosenIndex = selected[0]
		}
	}
	chosenID := cards[chosenIndex]
	chosen, ok := g.GetCardInstance(chosenID)
	if !ok || !player.Library.Remove(chosenID) {
		return nil, false
	}
	manifested, ok := createCardPermanentFaceDownWithChoices(e, g, chosen, playerID, zone.Library, game.FaceFront, game.FaceDownManifest, opt.V[faceDownCastFacts]{}, agents, log)
	if !ok {
		return nil, false
	}
	for _, cardID := range cards {
		if cardID == chosenID {
			continue
		}
		putLibraryCardIntoGraveyard(g, playerID, cardID, 0)
	}
	return manifested, true
}

func manifestDreadChoiceRequest(g *game.Game, playerID game.PlayerID, cards []id.ID) game.ChoiceRequest {
	options := make([]game.ChoiceOption, 0, len(cards))
	for i, cardID := range cards {
		label := "unknown card"
		if card, ok := g.GetCardInstance(cardID); ok {
			label = cardFaceOrDefault(card, game.FaceFront).Name
		}
		options = append(options, game.ChoiceOption{Index: i, Label: label})
	}
	return game.ChoiceRequest{
		Kind:             game.ChoiceManifest,
		Player:           playerID,
		Prompt:           "Manifest dread: choose a card to manifest.",
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}
}

// chooseSearchMatches asks the deciding player which matching library cards to
// take. The decider is the searching player for an ordinary search and the
// opponent controlling the search (Opposition Agent) when one applies; either way
// the candidate card names are offered as visible choice labels, so the decider
// sees the otherwise-hidden library. minChoices is zero for qualified or "up to"
// searches and the required count for an unrestricted exact-card search,
// computed from the spec independently of who decides so fail-to-find stays
// correct.
func (e *Engine) chooseSearchMatches(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, decider game.PlayerID, candidates []id.ID, amount, minChoices int) []id.ID {
	return selectSearchMatches(g, decider, candidates, amount, minChoices, func(request game.ChoiceRequest) []int {
		return e.chooseChoice(g, agents, request, log)
	})
}

func selectSearchMatches(g *game.Game, decider game.PlayerID, candidates []id.ID, amount, minChoices int, choose func(game.ChoiceRequest) []int) []id.ID {
	if len(candidates) == 0 || amount <= 0 {
		return nil
	}
	selected := choose(searchChoiceRequest(g, decider, candidates, amount, minChoices))
	found := make([]id.ID, 0, len(selected))
	for _, index := range selected {
		if index >= 0 && index < len(candidates) {
			found = append(found, candidates[index])
		}
	}
	return found
}

func searchChoiceRequest(g *game.Game, decider game.PlayerID, candidates []id.ID, amount, minChoices int) game.ChoiceRequest {
	options := make([]game.ChoiceOption, 0, len(candidates))
	for i, cardID := range candidates {
		label := "unknown card"
		if card, ok := g.GetCardInstance(cardID); ok {
			label = cardFaceOrDefault(card, game.FaceFront).Name
		}
		options = append(options, game.ChoiceOption{Index: i, Label: label})
	}
	maxChoices := min(amount, len(candidates))
	// Without an answering agent the engine falls back to DefaultSelection. Pick
	// the first maxChoices matches so nil/non-choice agents keep the prior
	// deterministic first-match behavior rather than failing to find.
	defaultSelection := make([]int, 0, maxChoices)
	for i := range maxChoices {
		defaultSelection = append(defaultSelection, i)
	}
	return game.ChoiceRequest{
		Kind:             game.ChoiceSearch,
		Player:           decider,
		Prompt:           "Search your library: choose matching cards to find.",
		Options:          options,
		MinChoices:       min(minChoices, maxChoices),
		MaxChoices:       maxChoices,
		DefaultSelection: defaultSelection,
	}
}

// chooseCorrelatedSearchMatches chooses up to amount matching library cards under
// a "share a land type" correlation: every chosen card must share at least one
// subtype with each other chosen card. It runs a staged dependent choice, one
// card at a time, only ever offering cards that still share a subtype with all
// cards already chosen, so an illegal combination cannot be assembled rather than
// being chosen and then silently dropped (CR 701.19). The player may stop early
// or fail to find entirely by choosing none at any stage. Agents that do not
// answer fall back to the deterministic first-compatible-card selection.
func (e *Engine) chooseCorrelatedSearchMatches(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, decider game.PlayerID, candidates []id.ID, amount int) []id.ID {
	if len(candidates) == 0 || amount <= 0 {
		return nil
	}
	remaining := slices.Clone(candidates)
	var found []id.ID
	var common []types.Sub // running subtype intersection; nil before the first pick
	for len(found) < amount {
		pool := make([]id.ID, 0, len(remaining))
		for _, cardID := range remaining {
			if len(found) == 0 || cardSharesAnySubtype(g, cardID, common) {
				pool = append(pool, cardID)
			}
		}
		if len(pool) == 0 {
			break
		}
		pick, ok := e.chooseCorrelatedSearchCard(g, agents, log, decider, pool)
		if !ok {
			break
		}
		found = append(found, pick)
		common = restrictSharedSubtypes(g, common, pick, len(found) == 1)
		remaining = removeFoundID(remaining, pick)
	}
	return found
}

// chooseDifferentNameSearchMatches chooses up to amount matching library cards
// under a "with different names" correlation: no two chosen cards may share a
// name. It runs a staged dependent choice, one card at a time, only ever
// offering cards whose name no already-chosen card has, so a duplicate-name set
// cannot be assembled rather than being chosen and then silently dropped
// (CR 701.19). The player may stop early or fail to find entirely by choosing
// none at any stage. Agents that do not answer fall back to the deterministic
// first-available-card selection.
func (e *Engine) chooseDifferentNameSearchMatches(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, decider game.PlayerID, candidates []id.ID, amount int) []id.ID {
	if len(candidates) == 0 || amount <= 0 {
		return nil
	}
	remaining := slices.Clone(candidates)
	var found []id.ID
	chosenNames := map[string]bool{}
	for len(found) < amount {
		pool := make([]id.ID, 0, len(remaining))
		for _, cardID := range remaining {
			if !chosenNames[searchCardName(g, cardID)] {
				pool = append(pool, cardID)
			}
		}
		if len(pool) == 0 {
			break
		}
		pick, ok := e.chooseCorrelatedSearchCard(g, agents, log, decider, pool)
		if !ok {
			break
		}
		found = append(found, pick)
		chosenNames[searchCardName(g, pick)] = true
		remaining = removeFoundID(remaining, pick)
	}
	return found
}

// searchCardName returns a library card's front-face name, or "" when the card
// cannot be resolved so an unidentifiable card never blocks a distinct pick.
func searchCardName(g *game.Game, cardID id.ID) string {
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return ""
	}
	return cardFaceOrDefault(card, game.FaceFront).Name
}

// chooseCorrelatedSearchCard offers one optional pick from the still-compatible
// pool of a correlated search. It returns the chosen card and true, or ok=false
// when the player declines (choosing none stops the search). Agents that do not
// answer default to the first pool card so nil agents find deterministically.
func (e *Engine) chooseCorrelatedSearchCard(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, decider game.PlayerID, pool []id.ID) (id.ID, bool) {
	options := make([]game.ChoiceOption, 0, len(pool))
	for i, cardID := range pool {
		label := "unknown card"
		if card, ok := g.GetCardInstance(cardID); ok {
			label = cardFaceOrDefault(card, game.FaceFront).Name
		}
		options = append(options, game.ChoiceOption{Index: i, Label: label, Card: cardChoiceInfo(g, cardID)})
	}
	request := game.ChoiceRequest{
		Kind:             game.ChoiceSearch,
		Player:           decider,
		Prompt:           "Search your library: choose matching cards to find.",
		Options:          options,
		MinChoices:       0,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}
	selected := e.chooseChoice(g, agents, request, log)
	if len(selected) == 1 && selected[0] >= 0 && selected[0] < len(pool) {
		return pool[selected[0]], true
	}
	return 0, false
}

// cardSharesAnySubtype reports whether the library card has any subtype in subs.
// It returns false for an empty subtype set so the first card of a correlated
// search is never gated by it.
func cardSharesAnySubtype(g *game.Game, cardID id.ID, subs []types.Sub) bool {
	if len(subs) == 0 {
		return false
	}
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return false
	}
	return card.Def.HasAnySubtype(subs...)
}

// restrictSharedSubtypes narrows the running subtype intersection of a correlated
// search by the just-picked card's subtypes. The first pick seeds the
// intersection with the card's full subtype list; each later pick keeps only the
// subtypes the new card also has, honoring dual basics that carry more than one
// land subtype.
func restrictSharedSubtypes(g *game.Game, common []types.Sub, cardID id.ID, first bool) []types.Sub {
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return common
	}
	subtypes := card.Def.Subtypes
	if first {
		return slices.Clone(subtypes)
	}
	kept := make([]types.Sub, 0, len(common))
	for _, sub := range common {
		if slices.Contains(subtypes, sub) {
			kept = append(kept, sub)
		}
	}
	return kept
}

// removeFoundID returns ids without the first occurrence of target.
func removeFoundID(ids []id.ID, target id.ID) []id.ID {
	out := make([]id.ID, 0, len(ids))
	for _, cardID := range ids {
		if cardID != target {
			out = append(out, cardID)
		}
	}
	return out
}

func (e *Engine) exploreCreature(
	g *game.Game,
	obj *game.StackObject,
	agents [game.NumPlayers]PlayerAgent,
	log *TurnLog,
	playerID game.PlayerID,
	creature *game.Permanent,
) bool {
	player, ok := playerByID(g, playerID)
	if !ok || creature == nil {
		return false
	}
	cardID, ok := player.Library.Top()
	if !ok {
		return false
	}
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return false
	}
	emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
	if slices.Contains(cardFaceOrDefault(card, game.FaceFront).Types, types.Land) {
		moveCardBetweenZonesInBatch(g, playerID, cardID, zone.Library, zone.Hand, false, 0)
		return true
	}

	addCountersToPermanentControlledBy(g, playerID, creature, counter.PlusOnePlusOne, 1)
	selected := e.chooseChoice(g, agents, libraryChoiceRequest(game.ChoiceExplore, playerID, "Explore: choose where to put revealed nonland card.", []string{"top", "graveyard"}), log)
	if len(selected) == 1 && selected[0] == 1 {
		putLibraryCardIntoGraveyard(g, playerID, cardID, 0)
	}
	return true
}

func peekLibrary(player *game.Player, amount int) []id.ID {
	if amount <= 0 {
		return nil
	}
	cards := player.Library.All()
	if amount > len(cards) {
		amount = len(cards)
	}
	return append([]id.ID(nil), cards[:amount]...)
}

// revealTopPartition reveals the top amount cards of playerID's library, puts
// every revealed card matching selection into that player's hand, and routes the
// rest to remainder (the player's graveyard or the bottom of their library). It
// backs the RevealTopPartition primitive: every revealed card is turned face up
// publicly and the matching cards are taken without a choice, so the partition
// is fully deterministic.
func revealTopPartition(g *game.Game, obj *game.StackObject, playerID game.PlayerID, amount int, selection game.Selection, remainder game.DigRemainder) bool {
	player, ok := playerByID(g, playerID)
	if !ok || amount <= 0 {
		return false
	}
	seen := peekLibrary(player, amount)
	if len(seen) == 0 {
		return false
	}
	for _, cardID := range seen {
		emitCardRevealEvent(g, obj, playerID, cardID, zone.Library)
	}
	for _, cardID := range seen {
		card, cardOK := g.GetCardInstance(cardID)
		if !cardOK || !player.Library.Contains(cardID) {
			continue
		}
		if cardMatchesSelection(g, obj, card, selection) {
			moveCardBetweenZonesInBatch(g, playerID, cardID, zone.Library, zone.Hand, false, 0)
			continue
		}
		if remainder == game.DigRemainderLibraryBottom {
			player.Library.Remove(cardID)
			player.Library.AddToBottom(cardID)
			continue
		}
		putLibraryCardIntoGraveyard(g, playerID, cardID, 0)
	}
	return true
}

func reorderLibraryTop(player *game.Player, cards []id.ID) {
	if len(cards) == 0 {
		return
	}

	for _, cardID := range cards {
		player.Library.Remove(cardID)
	}
	for i := len(cards) - 1; i >= 0; i-- {
		player.Library.Add(cards[i])
	}
}

func libraryChoiceRequest(kind game.ChoiceKind, playerID game.PlayerID, prompt string, labels []string) game.ChoiceRequest {
	options := make([]game.ChoiceOption, 0, len(labels))
	for i, label := range labels {
		options = append(options, game.ChoiceOption{Index: i, Label: label})
	}
	return game.ChoiceRequest{
		Kind:             kind,
		Player:           playerID,
		Prompt:           prompt,
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}
}
