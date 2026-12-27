package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// FieldOfDreams declares the World enchantment and its global library-top
// reveal static ability.
var FieldOfDreams = cardset.Entry{
	OracleID: "6dcc62f8-2fd9-473b-9e6a-2dd7e610f855", Name: "Field of Dreams", New: newFieldOfDreams,
	Verification: "mtg/rules/field_of_dreams_test.go: TestFieldOfDreamsCastPaysAndRevealsEveryLibraryTop",
}

func newFieldOfDreams() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name: "Field of Dreams", OracleText: "Players play with the top card of their libraries revealed.",
			ManaCost:   opt.Val(cost.Mana{cost.U}),
			Supertypes: []types.Super{types.World}, Types: []types.Card{types.Enchantment},
			Colors: []color.Color{color.Blue},
			StaticAbilities: []game.StaticAbility{{
				Text: "Players play with the top card of their libraries revealed.",
				RuleEffects: []game.RuleEffect{
					{Kind: game.RuleEffectPlayWithTopCardRevealed, AffectedPlayer: game.PlayerYou},
					{Kind: game.RuleEffectPlayWithTopCardRevealed, AffectedPlayer: game.PlayerOpponent},
				},
			}},
		},
	}
}
