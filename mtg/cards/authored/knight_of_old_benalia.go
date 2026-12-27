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
	knightOfOldBenaliaOracleID   = "673ddb72-d800-49c3-9ea9-ff74a0e20a97"
	knightOfOldBenaliaETBText    = "When this creature enters, other creatures you control get +1/+1 until end of turn."
	knightOfOldBenaliaOracleText = `Suspend 5—{W} (Rather than cast this card from your hand, you may pay {W} and exile it with five time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)
When this creature enters, other creatures you control get +1/+1 until end of turn.`
)

var KnightOfOldBenalia = cardset.Entry{
	OracleID: knightOfOldBenaliaOracleID,
	Name:     "Knight of Old Benalia",
	New:      newKnightOfOldBenalia,
	Verification: "mtg/rules/knight_of_old_benalia_test.go: " +
		"TestKnightOfOldBenaliaEntersAndPumps/Knight_of_Old_Benalia",
}

func newKnightOfOldBenalia() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Knight of Old Benalia",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W, cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Knight},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: knightOfOldBenaliaOracleText,
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{game.SuspendKeyword{
					Cost:         cost.Mana{cost.W},
					TimeCounters: 5,
				}},
			}},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: knightOfOldBenaliaETBText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Sequence: []game.Instruction{{Primitive: game.ApplyContinuous{
						ContinuousEffects: []game.ContinuousEffect{{
							Layer: game.LayerPowerToughnessModify,
							Group: game.BattlefieldGroup(game.Selection{
								RequiredTypes: []types.Card{types.Creature},
								Controller:    game.ControllerYou,
								ExcludeSource: true,
							}),
							PowerDelta:     1,
							ToughnessDelta: 1,
						}},
						Duration: game.DurationUntilEndOfTurn,
					}}},
				}.Ability(),
			}},
		},
	}
}
