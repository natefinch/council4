package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
)

func domainCostFamilyCard(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact %s lookup returned %q", name, def.Name)
	}
	return def
}

func addAllDomainBasicLandTypes(g *game.Game, controller game.PlayerID) {
	for _, subtype := range []types.Sub{
		types.Plains, types.Island, types.Swamp, types.Mountain, types.Forest,
	} {
		land := addBasicLandPermanent(g, controller, subtype)
		land.Tapped = true
	}
}
