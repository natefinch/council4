package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
)

// observeWorldSupertypes runs after a committed battlefield change, not after
// each member of a simultaneous event. Track the effective supertype (layers
// 1–4), not entry or effect timestamps: losing and regaining world starts a
// new interval, while replacing one source of world with another does not
// restart an uninterrupted interval (CR 205.4f, 704.5k).
func observeWorldSupertypes(g *game.Game) {
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	var gainedAt game.Timestamp
	for _, permanent := range g.Battlefield {
		if !activeBattlefieldPermanent(permanent) {
			continue // Phasing doesn't change the object's history (CR 702.26d).
		}
		if !permanentHasSupertype(g, permanent, types.World) {
			permanent.WorldSince = 0
		} else if permanent.WorldSince == 0 {
			if gainedAt == 0 {
				gainedAt = game.Timestamp(g.IDGen.Next())
			}
			permanent.WorldSince = gainedAt
		}
	}
}

// CR 704.5k: only the uniquely newest world permanent survives. If the newest
// duration is tied, all world permanents leave, even those older than the tie.
func worldRuleStateBasedActionCandidates(g *game.Game) []id.ID {
	var worlds []id.ID
	var newest game.Timestamp
	var keeper id.ID
	for _, permanent := range g.Battlefield {
		if !activeBattlefieldPermanent(permanent) || permanent.WorldSince == 0 {
			continue
		}
		worlds = append(worlds, permanent.ObjectID)
		switch {
		case permanent.WorldSince > newest:
			newest, keeper = permanent.WorldSince, permanent.ObjectID
		case permanent.WorldSince == newest:
			keeper = 0
		}
	}
	if keeper != 0 {
		return slices.DeleteFunc(worlds, func(objectID id.ID) bool { return objectID == keeper })
	}
	return worlds
}
