package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

func castColorDominanceDjinn(t *testing.T, s *scenario, oracleID, name string, coloredMana mana.Color) *game.Permanent {
	t.Helper()

	entry, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if entry.Name != name {
		t.Fatalf("exact %s lookup returned %q", name, entry.Name)
	}

	g := s.game()
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	g.Players[game.Player1].ManaPool.Add(coloredMana, 1)
	setMainPhasePriority(g, game.Player1)
	cardID := s.hand(game.Player1, entry)
	if !s.engine().applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", name)
	}
	s.resolveTop()

	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not enter the battlefield", name)
	}
	return permanent
}

func addDjinnColorDominancePermanent(s *scenario, controller game.PlayerID, name string, permanentColor color.Color) *game.Permanent {
	return s.permanent(controller, &game.CardDef{CardFace: game.CardFace{
		Name:  name,
		Types: []types.Card{types.Artifact},
		Colors: []color.Color{
			permanentColor,
		},
	}}).permanent()
}

func checkDjinnPowerToughness(t *testing.T, g *game.Game, permanent *game.Permanent, name string, wantPower, wantToughness int) {
	t.Helper()
	values := effectivePermanentValues(g, permanent)
	if !values.powerOK || !values.toughnessOK || values.power != wantPower || values.toughness != wantToughness {
		t.Fatalf("%s is %d/%d, want %d/%d", name, values.power, values.toughness, wantPower, wantToughness)
	}
}
