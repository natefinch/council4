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
	germinatingWurmOracleID   = "8735c62d-1508-4bdc-a5d0-f7c68d892a5e"
	germinatingWurmETBText    = "When this creature enters, you gain 2 life."
	germinatingWurmWarpText   = "Warp {1}{G} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)"
	germinatingWurmOracleText = germinatingWurmETBText + "\n" + germinatingWurmWarpText
)

var GerminatingWurm = cardset.Entry{
	OracleID:     germinatingWurmOracleID,
	Name:         "Germinating Wurm",
	New:          newGerminatingWurm,
	Verification: "mtg/rules/germinating_wurm_test.go: TestGerminatingWurm/WarpAndLifeGain",
}

func newGerminatingWurm() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Germinating Wurm",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Plant", "Wurm"},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: germinatingWurmOracleText,
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.O(1), cost.G}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: germinatingWurmETBText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: germinatingWurmETBText,
					Sequence: []game.Instruction{{Primitive: game.GainLife{
						Amount: game.Fixed(2),
						Player: game.ControllerReference(),
					}}},
				}.Ability(),
			}},
		},
	}
}
