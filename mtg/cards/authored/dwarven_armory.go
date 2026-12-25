package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	dwarvenArmoryOracleID = "aba53a54-8666-430d-899e-45ad9f783a4a"
	dwarvenArmoryText     = "{2}, Sacrifice a land: Put a +2/+2 counter on target creature. Activate only during any upkeep step."
)

var DwarvenArmory = cardset.Entry{
	OracleID: dwarvenArmoryOracleID,
	Name:     "Dwarven Armory",
	New:      newDwarvenArmory,
	Verification: "mtg/rules/dwarven_armory_test.go: " +
		"TestDwarvenArmoryActivatesOnAnOpponentUpkeep",
}

func newDwarvenArmory() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Dwarven Armory",
			OracleText: dwarvenArmoryText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R, cost.R}),
			Types:      []types.Card{types.Enchantment},
			Colors:     []color.Color{color.Red},
			ActivatedAbilities: []game.ActivatedAbility{{
				ZoneOfFunction: zone.Battlefield,
				Text:           dwarvenArmoryText,
				ManaCost:       opt.Val(cost.Mana{cost.O(2)}),
				AdditionalCosts: []cost.Additional{{
					Kind:               cost.AdditionalSacrifice,
					Amount:             1,
					MatchPermanentType: true,
					PermanentType:      types.Land,
				}},
				ActivationCondition: opt.Val(game.Condition{
					TurnWindow: opt.Val(game.TurnWindow{
						Step: opt.Val(game.StepUpkeep),
					}),
				}),
				Content: game.Mode{
					Text: dwarvenArmoryText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.AddCounter{
							Amount:      game.Fixed(1),
							Object:      game.TargetPermanentReference(0),
							CounterKind: counter.PlusTwoPlusTwo,
						},
					}},
				}.Ability(),
			}},
		},
	}
}
