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
	protegesAwakeningOracleID = "07617648-6490-4719-acec-7705671f7e01"
	protegesAwakeningText     = "Empower Jace 6. (Put six loyalty counters on a Jace token you control. If you don't control one, first create a blue Jace planeswalker token with \"[−1]: Surveil 1\" and \"[−3]: Draw a card.\")\nDraw a card."
)

var ProtegesAwakening = cardset.Entry{
	OracleID: protegesAwakeningOracleID,
	Name:     "Protege's Awakening",
	Verification: "mtg/rules/proteges_awakening_test.go: " +
		"TestProtegesAwakening/Protege's_Awakening; printing a08c7ec2-4c6a-4db2-85a7-41afe8731523; " +
		"CR 2026-11-06 §§ 111.1-4, 121.1-2, 122.1e, 306.5b-c, 307.1-2, 601.2a-b/h-i, 608.2c, 701.71a",
	New: newProtegesAwakening,
}

func newProtegesAwakening() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Protege's Awakening",
			OracleText: protegesAwakeningText,
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Sorcery},
			SpellAbility: opt.Val(game.Mode{
				Text: protegesAwakeningText,
				Sequence: []game.Instruction{
					{Primitive: game.EmpowerJace{Amount: game.Fixed(6)}},
					{Primitive: game.Draw{
						Amount: game.Fixed(1),
						Player: game.ControllerReference(),
					}},
				},
			}.Ability()),
		},
	}
}
