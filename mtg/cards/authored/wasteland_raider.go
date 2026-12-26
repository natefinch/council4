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
	wastelandRaiderOracleID      = "29439669-c9be-46f3-a62f-16de51fefe88"
	wastelandRaiderText          = "Squad {2} (As an additional cost to cast this spell, you may pay {2} any number of times. When this creature enters, create that many tokens that are copies of it.)\nWhen this creature enters, each player sacrifices a creature of their choice."
	wastelandRaiderSacrificeText = "When this creature enters, each player sacrifices a creature of their choice."
)

var WastelandRaider = cardset.Entry{
	OracleID: wastelandRaiderOracleID,
	Name:     "Wasteland Raider",
	Verification: "mtg/rules/wasteland_raider_test.go: " +
		"TestAuthoredWastelandRaiderSquadScenario/Wasteland_Raider",
	New: newWastelandRaider,
}

func newWastelandRaider() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Wasteland Raider",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B, cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Mercenary},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: wastelandRaiderText,
			StaticAbilities: []game.StaticAbility{{
				Text: "Squad {2}",
				KeywordAbilities: []game.KeywordAbility{
					game.SquadKeyword{Cost: cost.Mana{cost.O(2)}},
				},
			}},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: wastelandRaiderSacrificeText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.SacrificePermanents{
						PlayerGroup: game.AllPlayersReference(),
						Amount:      game.Fixed(1),
						Selection: game.Selection{
							RequiredTypes: []types.Card{types.Creature},
						},
					},
				}}}.Ability(),
			}},
		},
	}
}
