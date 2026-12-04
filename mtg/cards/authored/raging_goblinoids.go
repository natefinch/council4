package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var RagingGoblinoids = cardset.Entry{
	OracleID: "c807b53f-2917-41a0-812c-57240b623365",
	Name:     "Raging Goblinoids",
	New:      newRagingGoblinoids,
	Verification: "mtg/rules/raging_goblinoids_test.go: " +
		"TestRagingGoblinoidsMayhemCastAttacksThisTurn; printing " +
		"8519598f-ab7f-49b0-90cc-c0b6422ebdf8; Scryfall rulings retrieved " +
		"2026-12-03 (2); CR 2026-11-06 702.187a-b, 118.9a-d, " +
		"601.2b/f-h, 601.3, 302.1/302.6, 702.10a-b",
}

func newRagingGoblinoids() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Raging Goblinoids",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Goblin, types.Berserker, types.Villain},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: "Haste\nMayhem {2}{R} (You may cast this card from your graveyard for {2}{R} if you discarded it this turn. Timing rules still apply.)",
			AlternativeCosts: []cost.Alternative{
				cost.MayhemAlternative(cost.Mana{cost.O(2), cost.R}),
			},
			StaticAbilities: []game.StaticAbility{game.HasteStaticBody},
		},
	}
}
