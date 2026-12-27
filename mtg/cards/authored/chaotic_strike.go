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
	chaoticStrikeOracleText = "Cast this spell only during combat after blockers are declared.\n" +
		"Flip a coin. If you win the flip, target creature gets +1/+1 until end of turn.\n" +
		"Draw a card."
	chaoticStrikeTimingText = "Cast this spell only during combat after blockers are declared."
	chaoticStrikeEffectText = "Flip a coin. If you win the flip, target creature gets +1/+1 until end of turn.\n" +
		"Draw a card."
)

var ChaoticStrike = cardset.Entry{
	OracleID: "1f0b3549-2d24-49e8-85bc-55e3a5e5f6b8",
	Name:     "Chaotic Strike",
	New:      newChaoticStrike,
	Verification: "mtg/rules/chaotic_strike_test.go: TestChaoticStrikePostBlockersCoinFlipAndDraw/ChaoticStrike; " +
		"printing 061df8e4-6947-4bbb-9fe7-52ca4fd95d65; CR Wizards 2026-11-06 115.1a, 117.1a/3a, " +
		"121.1, 506.1, 509.1-2, 601.2c/f-h, 601.3, 608.2b, 611.2a, 613.4c, 705.1-2, 514.2",
}

func newChaoticStrike() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Chaotic Strike",
			OracleText: chaoticStrikeOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			StaticAbilities: []game.StaticAbility{{
				Text: chaoticStrikeTimingText,
				CastRestriction: opt.Val(game.Condition{
					TurnWindow: opt.Val(game.TurnWindow{
						Phase:    opt.Val(game.PhaseCombat),
						Relative: game.TurnAfterBlockersInCombat,
					}),
				}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: chaoticStrikeEffectText,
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
						PublishResult: "chaotic-strike-coin-flip-result",
					},
					{
						Primitive: game.ModifyPT{
							Object:         game.TargetPermanentReference(0),
							PowerDelta:     game.Fixed(1),
							ToughnessDelta: game.Fixed(1),
							Duration:       game.DurationUntilEndOfTurn,
						},
						ResultGate: opt.Val(game.InstructionResultGate{
							Key:         "chaotic-strike-coin-flip-result",
							AmountRange: opt.Val(game.IntRange{Min: 2, Max: 2}),
						}),
					},
					{Primitive: game.Draw{
						Amount: game.Fixed(1),
						Player: game.ControllerReference(),
					}},
				},
			}.Ability()),
		},
	}
}
