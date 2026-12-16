package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var KnightLuminary = cardset.Entry{
	OracleID:     "11809d9b-30f3-49d5-9119-e45b4de044c8",
	Name:         "Knight Luminary",
	New:          newKnightLuminary,
	Verification: "mtg/rules/knight_luminary_test.go: TestKnightLuminaryWarpAndLaterCast",
}

var knightLuminaryHumanSoldier = &game.CardDef{
	ColorIdentity: color.NewIdentity(color.White),
	CardFace: game.CardFace{
		Name:      "Human Soldier",
		Colors:    []color.Color{color.White},
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Human, types.Soldier},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	},
}

func newKnightLuminary() *game.CardDef {
	const etbText = "When this creature enters, create a 1/1 white Human Soldier creature token."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Knight Luminary",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Knight},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: etbText + "\nWarp {1}{W} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)",
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.O(1), cost.W}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: etbText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.CreateToken{
						Amount: game.Fixed(1),
						Source: game.TokenDef(knightLuminaryHumanSoldier),
					},
				}}}.Ability(),
			}},
		},
	}
}
