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
	aleatoryOracleText = "Cast this spell only during combat after blockers are declared.\n" +
		"Flip a coin. If you win the flip, target creature gets +1/+1 until end of turn.\n" +
		"Draw a card at the beginning of the next turn's upkeep."
	aleatoryTimingText = "Cast this spell only during combat after blockers are declared."
	aleatoryEffectText = "Flip a coin. If you win the flip, target creature gets +1/+1 until end of turn."
	aleatoryDrawText   = "Draw a card at the beginning of the next turn's upkeep."
)

var Aleatory = cardset.Entry{
	OracleID: "da4cab2d-0068-440f-ba7c-f2d4e5fa976e",
	Name:     "Aleatory",
	New:      newAleatory,
	Verification: "mtg/rules/aleatory_test.go: TestAleatoryAfterBlockersCoinAndDelayedDraw/Aleatory; " +
		"printing 7380af0a-8a8f-44fd-9456-14a68a2830d3; CR Wizards 2026-11-06 115.1a, 117.1a, " +
		"506.1, 509.1-2, 601.2c/f-h, 601.3, 503.1, 603.7, 608.2b, 611.2a, 613.4c, 705.1-2, 514.2",
}

func newAleatory() *game.CardDef {
	const coinResult game.ResultKey = "aleatory-coin-flip-result"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Aleatory",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			OracleText: aleatoryOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text: aleatoryTimingText,
				CastRestriction: opt.Val(game.Condition{
					TurnWindow: opt.Val(game.TurnWindow{
						Phase:    opt.Val(game.PhaseCombat),
						Relative: game.TurnAfterBlockersInCombat,
					}),
				}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: aleatoryEffectText + "\n" + aleatoryDrawText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{
					{
						Primitive:     game.RollDie{Sides: 2},
						PublishResult: coinResult,
					},
					{
						Primitive: game.ModifyPT{
							Object:         game.TargetPermanentReference(0),
							PowerDelta:     game.Fixed(1),
							ToughnessDelta: game.Fixed(1),
							Duration:       game.DurationUntilEndOfTurn,
						},
						ResultGate: opt.Val(game.InstructionResultGate{
							Key:         coinResult,
							AmountRange: opt.Val(game.IntRange{Min: 2, Max: 2}),
						}),
					},
					{Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
						Timing: game.DelayedAtBeginningOfNextUpkeep,
						Text:   aleatoryDrawText,
						Content: game.Mode{
							Text: aleatoryDrawText,
							Sequence: []game.Instruction{{
								Primitive: game.Draw{
									Amount: game.Fixed(1),
									Player: game.ControllerReference(),
								},
							}},
						}.Ability(),
					}}},
				},
			}.Ability()),
		},
	}
}
