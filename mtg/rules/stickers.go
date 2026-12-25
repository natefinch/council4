package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func (c *programContext) PutSticker(player game.PlayerReference, group game.GroupReference) (bool, error) {
	owner, available, err := c.Player(player)
	if err != nil || !available || !isPlayerAlive(c.game, owner) {
		return false, err
	}
	if err := game.ValidatePrimitive(game.MovePermanent{Group: group, Destination: zone.Library}, c.specs); err != nil {
		return false, err
	}
	g := c.game
	resolver := newEffectResolver(c.engine, g, c.obj, c.agents, c.log)
	var candidates []*game.Permanent
	var options []game.ChoiceOption
	for _, p := range resolver.groupPermanents(group) {
		if activeBattlefieldPermanent(p) && p.Owner == owner {
			candidates = append(candidates, p)
			options = append(options, game.ChoiceOption{
				Index: len(options), Label: permanentChoiceLabel(g, p), Card: permanentChoiceInfo(g, p),
			})
		}
	}
	stickers, definitions := availableStickers(g, owner)
	if len(options) == 0 || len(stickers) == 0 {
		return false, nil
	}
	chosen := c.engine.chooseChoice(g, c.agents, game.ChoiceRequest{
		Player: owner, Kind: game.ChoiceResolution, Prompt: "Choose a permanent to put a sticker on, or decline.",
		Options: options, MaxChoices: 1,
	}, c.log)
	if len(chosen) == 0 {
		return false, nil
	}
	p := candidates[chosen[0]]
	chosen = c.engine.chooseChoice(g, c.agents, game.ChoiceRequest{
		Player: owner, Kind: game.ChoiceResolution, Prompt: "Choose a sticker to place, or decline.",
		Options: stickers, MaxChoices: 1,
	}, c.log)
	if len(chosen) == 0 {
		return false, nil
	}
	info := stickers[chosen[0]].Sticker.Val
	sticker := definitions[chosen[0]]
	placement := game.PlacedSticker{ID: info.ID, Sticker: sticker}
	if sticker.Kind == game.StickerName {
		placement.WordPosition = c.engine.chooseStickerWordPosition(g, c.agents, p, sticker.Text, c.log)
	}
	payer := g.Players[owner]
	previous := payer.TicketCounters
	payer.TicketCounters -= sticker.TicketCost
	placement.PlacementID = g.IDGen.Next()
	placement.Timestamp = game.Timestamp(placement.PlacementID)
	p.Stickers = append(p.Stickers, placement)
	if sticker.TicketCost > 0 {
		emitEvent(g, game.Event{
			Kind: game.EventCountersRemoved, Controller: owner, Player: owner,
			CounterKind: counter.Ticket, PreviousCounterAmount: previous, Amount: sticker.TicketCost,
		})
	}
	return true, nil
}

func availableStickers(g *game.Game, owner game.PlayerID) ([]game.ChoiceOption, []game.Sticker) {
	player := g.Players[owner]
	if len(player.StickerSheets) == 0 {
		return nil, nil
	}
	used := make(map[game.StickerID]bool)
	record := func(stickers []game.PlacedSticker) {
		for _, sticker := range stickers {
			used[sticker.ID] = true
		}
	}
	for _, p := range g.Battlefield {
		if p.Owner == owner {
			record(p.Stickers) // Phasing does not release a sticker.
		}
	}
	for cardID, placed := range g.CardStickers {
		if card, ok := g.GetCardInstance(cardID); ok && card.Owner == owner {
			record(placed)
			continue
		}
		// A token outside the battlefield still exists until the next SBA.
		if player.Graveyard.Contains(cardID) || player.Exile.Contains(cardID) || player.CommandZone.Contains(cardID) {
			record(placed)
		}
	}
	var options []game.ChoiceOption
	var definitions []game.Sticker
	for _, sheet := range player.StickerSheets {
		for i, sticker := range sheet.Stickers {
			key := game.StickerID{Sheet: sheet.ID, Slot: i}
			if used[key] || player.TicketCounters < sticker.TicketCost {
				continue
			}
			label := sticker.Text
			if sticker.Kind == game.StickerPowerToughness {
				label = fmt.Sprintf("%d/%d", sticker.Power, sticker.Toughness)
			}
			if sticker.TicketCost > 0 {
				label += fmt.Sprintf(" (%d tickets)", sticker.TicketCost)
			}
			options = append(options, game.ChoiceOption{Index: len(options), Label: label, Sticker: opt.Val(sticker.Info(key))})
			definitions = append(definitions, sticker)
		}
	}
	return options, definitions
}

func (e *Engine) chooseStickerWordPosition(g *game.Game, agents [game.NumPlayers]PlayerAgent, p *game.Permanent, word string, log *TurnLog) int {
	name := permanentEffectiveName(g, p)
	options := make([]game.ChoiceOption, len(stickerNameWords(name))+1)
	for i := range options {
		options[i] = game.ChoiceOption{Index: i, Label: insertStickerName(name, word, i)}
	}
	return e.chooseChoice(g, agents, game.ChoiceRequest{
		Player: effectiveController(g, p), Kind: game.ChoiceResolution, Prompt: "Choose the permanent's new name.",
		Options: options, MinChoices: 1, MaxChoices: 1,
	}, log)[0]
}

func stickerNameWords(name string) []string {
	words := strings.Fields(name)
	return slices.DeleteFunc(words, func(word string) bool { return strings.Trim(word, "_") == "" })
}

func insertStickerName(name, word string, position int) string {
	words := strings.Fields(name)
	index, seen := 0, 0
	for index < len(words) && seen < position {
		if strings.Trim(words[index], "_") != "" {
			seen++
		}
		index++
	}
	return strings.Join(slices.Insert(words, index, word), " ")
}

func permanentStickerEffects(p *game.Permanent, layer game.ContinuousLayer, creature bool) []game.ContinuousEffect {
	var effects []game.ContinuousEffect
	for _, placement := range p.Stickers {
		sticker := placement.Sticker
		effect := game.ContinuousEffect{
			Layer: layer, Timestamp: placement.Timestamp, ID: placement.PlacementID,
			SourceObjectID: p.ObjectID, SourceCardID: p.CardInstanceID,
			AffectedObjectID: p.ObjectID,
		}
		switch {
		case layer == game.LayerText && sticker.Kind == game.StickerName:
			effect.InsertName = sticker.Text
			effect.InsertNamePosition = placement.WordPosition
		case layer == game.LayerAbility && sticker.Kind == game.StickerAbility:
			effect.AddAbilities = sticker.Abilities
		case layer == game.LayerPowerToughnessSet && sticker.Kind == game.StickerPowerToughness && creature:
			effect.SetPower = opt.Val(game.PT{Value: sticker.Power})
			effect.SetToughness = opt.Val(game.PT{Value: sticker.Toughness})
		default:
			continue
		}
		effects = append(effects, effect)
	}
	return effects
}

// Nonbattlefield characteristics must be kept separate from copiable values.
func applyCardStickers(def *game.CardDef, stickers []game.PlacedSticker) {
	for _, placement := range stickers {
		sticker := placement.Sticker
		switch sticker.Kind {
		case game.StickerName:
			def.Name = insertStickerName(def.Name, sticker.Text, placement.WordPosition)
		case game.StickerAbility:
			for _, ability := range sticker.Abilities {
				switch a := ability.(type) {
				case *game.ActivatedAbility:
					def.ActivatedAbilities = append(slices.Clip(def.ActivatedAbilities), *a)
				case *game.TriggeredAbility:
					def.TriggeredAbilities = append(slices.Clip(def.TriggeredAbilities), *a)
				case *game.StaticAbility:
					def.StaticAbilities = append(slices.Clip(def.StaticAbilities), *a)
				case *game.ManaAbility:
					def.ManaAbilities = append(slices.Clip(def.ManaAbilities), *a)
				case *game.ReplacementAbility:
					def.ReplacementAbilities = append(slices.Clip(def.ReplacementAbilities), *a)
				}
			}
		case game.StickerPowerToughness:
			if slices.Contains(def.Types, types.Creature) || slices.Contains(def.Subtypes, types.Vehicle) {
				def.Power = opt.Val(game.PT{Value: sticker.Power})
				def.Toughness = opt.Val(game.PT{Value: sticker.Toughness})
			}
		}
	}
}

func hasGroupStaticSticker(g *game.Game) bool {
	for _, p := range g.Battlefield {
		for _, placement := range p.Stickers {
			for _, ability := range placement.Sticker.Abilities {
				if static, ok := ability.(*game.StaticAbility); ok && len(grantedGroupEffectTemplates(static)) != 0 {
					return true
				}
			}
		}
	}
	return false
}

// Give the new object its own sticker slice before entry replacements query
// its prospective characteristics. Do not consume the departing card's state
// until the final destination is committed.
func prepareEntryStickers(g *game.Game, p *game.Permanent) {
	p.Stickers = slices.Clone(g.CardStickers[p.CardInstanceID])
	refreshStickerTimestamps(g, p.Stickers)
}

func refreshStickerTimestamps(g *game.Game, stickers []game.PlacedSticker) {
	for i := range stickers {
		stickers[i].Timestamp = game.Timestamp(g.IDGen.Next())
	}
}

func storeCardStickers(g *game.Game, cardID id.ID, stickers []game.PlacedSticker) {
	if len(stickers) == 0 {
		delete(g.CardStickers, cardID)
		return
	}
	if g.CardStickers == nil {
		g.CardStickers = make(map[id.ID][]game.PlacedSticker)
	}
	g.CardStickers[cardID] = slices.Clone(stickers)
}

func finishCardStickerTransition(g *game.Game, event game.Event) {
	stickers := g.CardStickers[event.CardID]
	if event.CardID == 0 || len(stickers) == 0 {
		return
	}
	switch {
	case event.ToZone == zone.Battlefield || !event.ToZone.IsPublic():
		delete(g.CardStickers, event.CardID)
	case event.FromZone != event.ToZone || event.ToZone == zone.Exile:
		refreshStickerTimestamps(g, stickers)
	}
}

// CR 123.5c uses the final public destinations, including replacements. An
// entire sticker cohort stays together on just one of the former components.
func chooseDepartingStickerDestination(g *game.Game, move *preparedPermanentZoneMove) {
	p := move.permanent
	if len(p.Stickers) == 0 {
		return
	}
	type arrival struct {
		component int
		label     string
	}
	var candidates []arrival
	add := func(destination zone.Type, cardID id.ID, token *game.CardDef, face game.FaceIndex, faceDown bool, component int) {
		if !destination.IsPublic() {
			return
		}
		label := destination.String()
		if faceDown {
			label = fmt.Sprintf("Face-down component %d → %s", component+2, label)
		} else if card, ok := g.GetCardInstance(cardID); ok {
			if def, ok := cardFaceDef(card, face); ok {
				label = def.Name + " → " + label
			}
		} else if token != nil {
			label = token.Name + " (token) → " + label
		}
		candidates = append(candidates, arrival{component, label})
	}
	top := p.CardInstanceID
	if p.Token {
		top = p.ObjectID
	}
	add(move.actualDestination, top, p.TokenDef, p.Face, p.FaceDown, -1)
	for i := range move.componentMoves {
		component := &move.componentMoves[i]
		add(component.destination, component.cardID, component.tokenDef, component.face, component.faceDown, i)
	}
	if len(candidates) == 0 {
		return
	}
	selected := 0
	if len(candidates) > 1 {
		options := make([]game.ChoiceOption, len(candidates))
		for i, candidate := range candidates {
			options[i] = game.ChoiceOption{Index: i, Label: candidate.label}
		}
		if ctx, ok := replacementChoiceContextFor(g); ok {
			selected = ctx.engine.chooseChoice(g, ctx.agents, game.ChoiceRequest{
				Player: p.Owner, Kind: game.ChoiceResolution, Prompt: "Choose which departing object retains the stickers.",
				Options: options, MinChoices: 1, MaxChoices: 1,
			}, ctx.log)[0]
		}
	}
	move.stickerDestination = opt.Val(candidates[selected].component)
}

func placeDepartingStickers(g *game.Game, move *preparedPermanentZoneMove) {
	if !move.stickerDestination.Exists {
		return
	}
	p := move.permanent
	if index := move.stickerDestination.Val; index >= 0 {
		component := &move.componentMoves[index]
		if component.cardID == 0 && component.tokenDef != nil {
			component.cardID = g.IDGen.Next()
		}
		storeCardStickers(g, component.cardID, p.Stickers)
	} else if p.Token {
		storeCardStickers(g, p.ObjectID, p.Stickers)
		refreshStickerTimestamps(g, g.CardStickers[p.ObjectID])
	} else {
		storeCardStickers(g, p.CardInstanceID, p.Stickers)
	}
}

func cardStickerName(name string, stickers []game.PlacedSticker) string {
	for _, p := range stickers {
		if p.Sticker.Kind == game.StickerName {
			name = insertStickerName(name, p.Sticker.Text, p.WordPosition)
		}
	}
	return name
}

func publicStickers(placed []game.PlacedSticker) []game.StickerInfo {
	var out []game.StickerInfo
	for _, p := range placed {
		out = append(out, p.Sticker.Info(p.ID))
	}
	return out
}
