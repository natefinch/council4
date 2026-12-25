package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	stoneCatapultOracleID = "c3ead850-3f22-4edb-ac96-40abbdf27905"
	stoneCatapultText     = "{T}: Destroy target tapped nonblack creature. Activate only during your turn, before attackers are declared."
)

var StoneCatapult = cardset.Entry{
	OracleID: stoneCatapultOracleID,
	Name:     "Stone Catapult",
	New:      newStoneCatapult,
	Verification: "mtg/rules/stone_catapult_test.go: " +
		"TestStoneCatapultDestroysTappedNonblackCreatureBeforeAttackers",
}

func newStoneCatapult() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Stone Catapult",
			OracleText: stoneCatapultText,
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			ActivatedAbilities: []game.ActivatedAbility{{
				ZoneOfFunction: zone.Battlefield,
				Text:           stoneCatapultText,
				AdditionalCosts: []cost.Additional{{
					Kind: cost.AdditionalTap,
				}},
				ActivationCondition: opt.Val(game.Condition{
					SourceControllerTurn: true,
					TurnWindow: opt.Val(game.TurnWindow{
						Relative: game.TurnBeforeAttackers,
					}),
				}),
				Content: game.Mode{
					Text: stoneCatapultText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target tapped nonblack creature",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes:  []types.Card{types.Creature},
							ExcludedColors: []color.Color{color.Black},
							Tapped:         game.TriTrue,
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.Destroy{Object: game.TargetPermanentReference(0)},
					}},
				}.Ability(),
			}},
		},
	}
}
