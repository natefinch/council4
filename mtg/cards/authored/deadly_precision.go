package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const deadlyPrecisionOracleID = "d23ca3d2-0731-4df4-a3c6-69ddf0c58601"

const deadlyPrecisionOracleText = "As an additional cost to cast this spell, pay {4} or sacrifice an artifact or creature.\nDestroy target creature."

var DeadlyPrecision = cardset.Entry{
	OracleID: deadlyPrecisionOracleID,
	Name:     "Deadly Precision",
	Verification: "mtg/rules/mana_or_sacrifice_additional_cost_test.go: " +
		"TestDeadlyPrecisionManaOrSacrificeDestroyTarget/Deadly_Precision",
	New: newDeadlyPrecision,
}

func newDeadlyPrecision() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Deadly Precision",
			OracleText: deadlyPrecisionOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			AdditionalCostChoices: []cost.AdditionalChoice{{
				Options: []cost.AdditionalChoiceOption{
					{
						Label: "Pay {4}",
						Mana:  cost.Mana{cost.O(4)},
					},
					{
						Label: "Sacrifice an artifact or creature",
						Costs: []cost.Additional{{
							Kind:               cost.AdditionalSacrifice,
							Text:               "Sacrifice an artifact or creature",
							Amount:             1,
							MatchPermanentType: true,
							PermanentType:      types.Artifact,
							PermanentTypeAlt:   types.Creature,
						}},
					},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: "Destroy target creature.",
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
					Primitive: game.Destroy{Object: game.TargetPermanentReference(0)},
				}},
			}.Ability()),
		},
	}
}
