package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var WarlordSElite = cardset.Entry{
	OracleID:     "ee2c8714-6e85-4eb5-9bd6-057b6abfb136",
	Name:         "Warlord's Elite",
	New:          newWarlordSElite,
	Verification: "mtg/rules/warlord_s_elite_test.go: TestAuthoredWarlordsEliteScenario/WarlordsElite",
}

func newWarlordSElite() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Warlord's Elite",
			OracleText: "As an additional cost to cast this spell, tap two untapped artifacts, creatures, and/or lands you control.",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			AdditionalCosts: []cost.Additional{{
				Kind:               cost.AdditionalTapPermanents,
				Text:               "tap two untapped artifacts, creatures, and/or lands you control",
				Amount:             2,
				MatchPermanentType: true,
				PermanentType:      types.Artifact,
				PermanentTypeAlt:   types.Creature,
				PermanentTypeAlt2:  types.Land,
				RequireUntapped:    true,
			}},
		},
	}
}
