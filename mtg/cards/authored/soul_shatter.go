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
	soulShatterOracleID = "615927c2-3fb0-4e64-a1a7-55fb56de1423"
	soulShatterText     = "Each opponent sacrifices a creature or planeswalker with the greatest mana value among creatures and planeswalkers they control."
)

var SoulShatter = cardset.Entry{
	OracleID: soulShatterOracleID,
	Name:     "Soul Shatter",
	New:      newSoulShatter,
	Verification: "mtg/rules/greatest_mana_value_edict_test.go: " +
		"TestSoulShatterGreatestManaValueEdict",
}

func newSoulShatter() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Soul Shatter",
			OracleText: soulShatterText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.Mode{
				Text: soulShatterText,
				Sequence: []game.Instruction{{Primitive: game.SacrificePermanents{
					PlayerGroup: game.OpponentsReference(),
					Amount:      game.Fixed(1),
					Selection: game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker},
					},
					Extremum: game.PermanentChoiceGreatestManaValue,
				}}},
			}.Ability()),
		},
	}
}
