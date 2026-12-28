package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var GuardianOfTheGreatDoor = cardset.Entry{
	OracleID:     "18ba355d-a25f-4a5d-b734-11739b0b86af",
	Name:         "Guardian of the Great Door",
	New:          newGuardianOfTheGreatDoor,
	Verification: "mtg/rules/guardian_of_the_great_door_test.go: TestAuthoredGuardianOfTheGreatDoorScenario/GuardianOfTheGreatDoor",
}

func newGuardianOfTheGreatDoor() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Guardian of the Great Door",
			OracleText: "As an additional cost to cast this spell, tap four untapped artifacts, creatures, and/or lands you control.\nFlying",
			ManaCost:   opt.Val(cost.Mana{cost.W, cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Angel},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			AdditionalCosts: []cost.Additional{{
				Kind:               cost.AdditionalTapPermanents,
				Text:               "tap four untapped artifacts, creatures, and/or lands you control",
				Amount:             4,
				MatchPermanentType: true,
				PermanentType:      types.Artifact,
				PermanentTypeAlt:   types.Creature,
				PermanentTypeAlt2:  types.Land,
				RequireUntapped:    true,
			}},
			StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
		},
	}
}
