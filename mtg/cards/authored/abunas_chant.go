package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const abunasChantOracleID = "2d4721f1-1a49-45aa-99d5-ab8c6f3f3ab6"

var AbunasChant = cardset.Entry{
	OracleID: abunasChantOracleID,
	Name:     "Abuna's Chant",
	New:      newAbunasChant,
	Verification: "mtg/rules/abunas_chant_test.go: " +
		"TestAbunasChantModesAndEntwine/entwined_both_modes",
}

func newAbunasChant() *game.CardDef {
	const lifeMode = "You gain 5 life."
	const preventionMode = "Prevent the next 5 damage that would be dealt to target creature this turn."
	const oracleText = "Choose one —\n• " + lifeMode + "\n• " + preventionMode +
		"\nEntwine {2} (Choose both if you pay the entwine cost.)"

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Abuna's Chant",
			OracleText: oracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.AbilityContent{
				Modes: []game.Mode{
					{
						Text: lifeMode,
						Sequence: []game.Instruction{{
							Primitive: game.GainLife{
								Amount: game.Fixed(5),
								Player: game.ControllerReference(),
							},
						}},
					},
					{
						Text: preventionMode,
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
							Primitive: game.PreventDamage{
								Amount: game.Fixed(5),
								Object: game.TargetPermanentReference(0),
							},
						}},
					},
				},
				MinModes: 1,
				MaxModes: 2,
				// With two modes, choosing both pays the entwine cost once.
				EscalateCost: opt.Val(cost.Mana{cost.O(2)}),
			}),
		},
	}
}
