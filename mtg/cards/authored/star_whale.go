package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	starWhaleOracleID          = "3e84d719-bb76-43a4-b61a-fee30c3aac68"
	starWhaleWardGrantText     = "Other creatures you control have ward {2}."
	starWhaleSuspendOracleText = "Suspend 6—{1}{U} (Rather than cast this card from your hand, you may pay {1}{U} and exile it with six time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	starWhaleOracleText        = "Flying, vigilance\n" + starWhaleWardGrantText + "\n" + starWhaleSuspendOracleText
)

var StarWhale = cardset.Entry{
	OracleID: starWhaleOracleID,
	Name:     "Star Whale",
	New:      newStarWhale,
	Verification: "mtg/rules/star_whale_test.go: TestStarWhaleNormalCastGrantsOtherCreaturesWard; " +
		"mtg/rules/star_whale_test.go: TestStarWhaleSuspendCastGrantsHaste",
}

func newStarWhale() *game.CardDef {
	ward := game.WardStaticAbility(cost.Mana{cost.O(2)})
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Star Whale",
			ManaCost:   opt.Val(cost.Mana{cost.O(6), cost.U, cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Alien, types.Whale},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 8}),
			Toughness:  opt.Val(game.PT{Value: 8}),
			OracleText: starWhaleOracleText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.VigilanceStaticBody,
				{
					Text: starWhaleWardGrantText,
					ContinuousEffects: []game.ContinuousEffect{{
						Layer: game.LayerAbility,
						Group: game.ObjectControlledGroupExcluding(
							game.SourcePermanentReference(),
							game.Selection{RequiredTypes: []types.Card{types.Creature}},
							game.SourcePermanentReference(),
						),
						AddAbilities: []game.Ability{&ward},
					}},
				},
				suspendFamilyAbility(cost.Mana{cost.O(1), cost.U}, 6),
			},
		},
	}
}
