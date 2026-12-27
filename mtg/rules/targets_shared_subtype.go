package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// graveyardSubtypeSnapshot is taken while the card is still in the graveyard,
// where characteristic-defining abilities and owned-card type effects apply.
// A cast proposal publishes it only if the proposal commits.
type graveyardSubtypeSnapshot struct {
	card     game.ZoneCardSnapshot
	subtypes []types.Sub
}

func snapshotGraveyardSubtypes(g *game.Game, cardID id.ID, from zone.Type) graveyardSubtypeSnapshot {
	if from == zone.Graveyard {
		if card, ok := g.GetCardInstance(cardID); ok {
			return graveyardSubtypeSnapshot{
				card:     game.ZoneCardSnapshot{CardID: cardID, ZoneVersion: card.ZoneVersion},
				subtypes: offBattlefieldCardTypeLine(g, card).subtypes,
			}
		}
	}
	return graveyardSubtypeSnapshot{}
}

func (snapshot graveyardSubtypeSnapshot) remember(g *game.Game) {
	if snapshot.card.CardID == 0 {
		return
	}
	if g.GraveyardLastKnownSubtypes == nil {
		g.GraveyardLastKnownSubtypes = make(map[game.ZoneCardSnapshot][]types.Sub)
	}
	g.GraveyardLastKnownSubtypes[snapshot.card] = slices.Clone(snapshot.subtypes)
}

func targetsShareCreatureSubtype(g *game.Game, targets []game.Target, allowLastKnown bool) bool {
	if len(targets) != 2 || targets[0].Kind != game.TargetCard || targets[1].Kind != game.TargetCard || sameGraveyardTargetIncarnation(targets[0], targets[1]) {
		return false
	}
	a := graveyardTargetSubtypes(g, targets[0], allowLastKnown)
	b := graveyardTargetSubtypes(g, targets[1], allowLastKnown)
	return slices.ContainsFunc(a, func(subtype types.Sub) bool {
		return types.KnownSubtypeForType(types.Creature, subtype) && slices.Contains(b, subtype)
	})
}

func sameGraveyardTargetIncarnation(a, b game.Target) bool {
	return a.CardID == b.CardID && (!a.CardZoneVersionSet || !b.CardZoneVersionSet || a.CardZoneVersion == b.CardZoneVersion)
}

func graveyardTargetSubtypes(g *game.Game, target game.Target, allowLastKnown bool) []types.Sub {
	if card, ok := g.GetCardInstance(target.CardID); ok &&
		(!target.CardZoneVersionSet || card.ZoneVersion == target.CardZoneVersion) &&
		g.Players[card.Owner].Graveyard.Contains(card.ID) {
		return offBattlefieldCardTypeLine(g, card).subtypes
	}
	if allowLastKnown && target.CardZoneVersionSet {
		return g.GraveyardLastKnownSubtypes[game.ZoneCardSnapshot{CardID: target.CardID, ZoneVersion: target.CardZoneVersion}]
	}
	return nil
}
