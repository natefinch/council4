package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/zone"
)

func mayhemCastPermitted(g *game.Game, player game.PlayerID, card *game.CardInstance, def *game.CardDef) bool {
	if card.Owner != player || !slices.ContainsFunc(def.AlternativeCosts, func(alternative cost.Alternative) bool {
		return alternative.Mechanic == cost.AlternativeMechanicMayhem && alternative.ManaCost.Exists
	}) || !g.Players[player].Graveyard.Contains(card.ID) {
		return false
	}
	// The discard event records the resulting graveyard object, not just the
	// physical card. A card that leaves and returns is a new object (CR 400.7).
	return slices.ContainsFunc(eventsThisTurnWindow(g), func(event game.Event) bool {
		return event.Kind == game.EventCardDiscarded && event.Player == player &&
			event.CardID == card.ID && event.ToZone == zone.Graveyard &&
			event.CardZoneVersion == card.ZoneVersion
	})
}
