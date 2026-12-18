package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const shelteredAerieOracleID = "f2c408f6-3994-4a90-a9f5-f248eb976017"

var ShelteredAerie = cardset.Entry{
	OracleID: shelteredAerieOracleID,
	Name:     "Sheltered Aerie",
	New:      newShelteredAerie,
	Verification: "mtg/rules/sheltered_aerie_test.go: " +
		"TestShelteredAerieCastsAndEnchantsLandForTwoMana",
}

func newShelteredAerie() *game.CardDef {
	ability := game.TapManaChoiceCountAbility(
		"{T}: Add two mana of any one color.", 2,
		mana.W, mana.U, mana.B, mana.R, mana.G,
	)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:     "Sheltered Aerie",
			ManaCost: opt.Val(cost.Mana{cost.O(2), cost.G}),
			Colors:   []color.Color{color.Green},
			Types:    []types.Card{types.Enchantment},
			Subtypes: []types.Sub{types.Aura},
			OracleText: "Enchant land\n" +
				"Enchanted land has \"{T}: Add two mana of any one color.\"",
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&game.TargetSpec{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "land",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Land},
					}),
				}),
				{
					Text: "Enchanted land has \"{T}: Add two mana of any one color.\"",
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:        game.LayerAbility,
						Group:        game.AttachedObjectGroup(game.SourcePermanentReference()),
						AddAbilities: []game.Ability{&ability},
					}},
				},
			},
		},
	}
}
