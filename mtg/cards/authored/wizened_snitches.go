package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// WizenedSnitches is the printed creature with Flying and a global library-top
// reveal static ability.
var WizenedSnitches = cardset.Entry{
	OracleID: "2ac4aca3-d5d6-4027-9f09-8b5f20e2438b", Name: "Wizened Snitches", New: newWizenedSnitches,
	Verification: "mtg/rules/wizened_snitches_test.go: TestWizenedSnitchesCastPaysAndRevealsEveryLibraryTop",
}

func newWizenedSnitches() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name: "Wizened Snitches", OracleText: "Flying\nPlayers play with the top card of their libraries revealed.",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Supertypes: []types.Super{}, Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Faerie, types.Rogue},
			Colors: []color.Color{color.Blue}, Power: opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				{
					Text: "Players play with the top card of their libraries revealed.",
					RuleEffects: []game.RuleEffect{
						{Kind: game.RuleEffectPlayWithTopCardRevealed, AffectedPlayer: game.PlayerYou},
						{Kind: game.RuleEffectPlayWithTopCardRevealed, AffectedPlayer: game.PlayerOpponent},
					},
				},
			},
		},
	}
}
