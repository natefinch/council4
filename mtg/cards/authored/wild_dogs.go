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
	wildDogsOracleID   = "711cda97-bf57-4b22-b9c1-854ef448d27a"
	wildDogsOracleText = "At the beginning of your upkeep, if a player has more life than each other player, " +
		"the player with the most life gains control of this creature.\n" +
		"Cycling {2} ({2}, Discard this card: Draw a card.)"
	wildDogsUpkeepText = "At the beginning of your upkeep, if a player has more life than each other player, " +
		"the player with the most life gains control of this creature."
)

var WildDogs = cardset.Entry{
	OracleID:     wildDogsOracleID,
	Name:         "Wild Dogs",
	New:          newWildDogs,
	Verification: "mtg/rules/wild_dogs_test.go: TestWildDogsUniqueLeaderUpkeep/Wild_Dogs",
}

func newWildDogs() *game.CardDef {
	comparison := game.PlayerComparison{Measure: game.PlayerLife}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Wild Dogs",
			OracleText: wildDogsOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Dog},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			ActivatedAbilities: []game.ActivatedAbility{
				game.CyclingActivatedAbility(cost.Mana{cost.O(2)}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: wildDogsUpkeepText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event:      game.EventBeginningOfStep,
						Controller: game.TriggerControllerYou,
						Step:       game.StepUpkeep,
					},
					InterveningCondition: opt.Val(game.Condition{
						PlayerComparison: opt.Val(game.PlayerComparisonCondition{
							Comparison: comparison,
							Relation:   game.UniquePlayerLeader,
						}),
					}),
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.ApplyContinuous{
						Object:   opt.Val(game.SourcePermanentReference()),
						Duration: game.DurationPermanent,
						ContinuousEffects: []game.ContinuousEffect{{
							Layer:            game.LayerControl,
							NewControllerRef: opt.Val(game.UniqueLeaderReference(comparison)),
						}},
					},
				}}}.Ability(),
			}},
		},
	}
}
