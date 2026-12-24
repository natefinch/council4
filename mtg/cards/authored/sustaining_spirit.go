package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const sustainingSpiritText = "Cumulative upkeep {1}{W} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\n" +
	"Damage that would reduce your life total to less than 1 reduces it to 1 instead."

var SustainingSpirit = cardset.Entry{
	OracleID: "683c81ae-38cd-4db1-b7e7-a09d34b6431e",
	Name:     "Sustaining Spirit",
	New:      newSustainingSpirit,
	Verification: "mtg/rules/sustaining_spirit_test.go: " +
		"TestSustainingSpiritCastsFloorsDamageAndPaysCumulativeUpkeep; " +
		"printing 9fe9e2e6-c430-4806-b833-dc6d91f7ed80; CR 2026-11-06 " +
		"119.2-4/6, 120.3a/f, 120.4b-d, 614.1, 615.12, 702.24a-b",
}

func newSustainingSpirit() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Sustaining Spirit",
			OracleText: sustainingSpiritText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Angel, types.Spirit},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 0}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			ReplacementAbilities: []game.ReplacementAbility{
				game.DamageLifeFloorReplacement("Damage that would reduce your life total to less than 1 reduces it to 1 instead."),
			},
			TriggeredAbilities: []game.TriggeredAbility{
				game.CumulativeUpkeepTriggeredAbility(cost.Mana{cost.O(1), cost.W}),
			},
		},
	}
}
