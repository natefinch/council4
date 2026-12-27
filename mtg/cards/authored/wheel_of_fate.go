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
	wheelOfFateOracleID   = "15e4938d-1cd3-4670-9de5-2dc10abe4c19"
	wheelOfFateOracleText = "Suspend 4—{1}{R} (Rather than cast this card from your hand, pay {1}{R} and exile it with four time counters on it. " +
		"At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)\n" +
		"Each player discards their hand, then draws seven cards."
)

var WheelOfFate = cardset.Entry{
	OracleID: wheelOfFateOracleID,
	Name:     "Wheel of Fate",
	New:      newWheelOfFate,
	Verification: "mtg/rules/wheel_of_fate_test.go: " +
		"TestWheelOfFateSuspendResetsAllHands/Wheel_of_Fate",
}

func newWheelOfFate() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Wheel of Fate",
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			OracleText: wheelOfFateOracleText,
			SpellAbility: opt.Val(game.Mode{
				Sequence: []game.Instruction{
					{Primitive: game.Discard{PlayerGroup: game.AllPlayersReference(), EntireHand: true}},
					{Primitive: game.Draw{Amount: game.Fixed(7), PlayerGroup: game.AllPlayersReference()}},
				},
			}.Ability()),
			StaticAbilities: []game.StaticAbility{
				suspendFamilyAbility(cost.Mana{cost.O(1), cost.R}, 4),
			},
		},
	}
}
