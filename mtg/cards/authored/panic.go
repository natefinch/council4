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
	panicOracleText = "Cast this spell only during combat before blockers are declared.\n" +
		"Target creature can't block this turn.\n" +
		"Draw a card at the beginning of the next turn's upkeep."
	panicTimingText = "Cast this spell only during combat before blockers are declared."
	panicBlockText  = "Target creature can't block this turn."
	panicDrawText   = "Draw a card at the beginning of the next turn's upkeep."
)

var Panic = cardset.Entry{
	OracleID: "e98429a7-a83f-4b69-afad-9eb68b09e38e",
	Name:     "Panic",
	New:      newPanic,
	Verification: "mtg/rules/panic_test.go: TestPanicCombatCastAndDelayedDraw/Panic; " +
		"printing c3e48eae-7cae-44f0-b009-71f37e698756; CR Wizards 2026-11-06 117.1a, " +
		"506.1, 509.1-2, 601.2c/f-h, 601.3, 503.1, 603.7, 608.2b, 611.2a, 514.2",
}

func newPanic() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Panic",
			ManaCost:   opt.Val(cost.Mana{cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			OracleText: panicOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text: panicTimingText,
				CastRestriction: opt.Val(game.Condition{
					TurnWindow: opt.Val(game.TurnWindow{
						Phase:    opt.Val(game.PhaseCombat),
						Relative: game.TurnBeforeBlockersInCombat,
					}),
				}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: panicBlockText + "\n" + panicDrawText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{
					{Primitive: game.ApplyRule{
						Object:      opt.Val(game.TargetPermanentReference(0)),
						RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectCantBlock}},
						Duration:    game.DurationThisTurn,
					}},
					{Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
						Timing: game.DelayedAtBeginningOfNextUpkeep,
						Text:   panicDrawText,
						Content: game.Mode{
							Text: panicDrawText,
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
