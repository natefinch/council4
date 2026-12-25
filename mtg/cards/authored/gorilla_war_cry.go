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
	gorillaWarCryOracleText = "Cast this spell only during combat before blockers are declared.\n" +
		"All creatures gain menace until end of turn. (They can't be blocked except by two or more creatures.)\n" +
		"Draw a card at the beginning of the next turn's upkeep."
	gorillaWarCryTimingText = "Cast this spell only during combat before blockers are declared."
	gorillaWarCryMenaceText = "All creatures gain menace until end of turn. (They can't be blocked except by two or more creatures.)"
	gorillaWarCryDrawText   = "Draw a card at the beginning of the next turn's upkeep."
)

var GorillaWarCry = cardset.Entry{
	OracleID: "60a7f61c-41ad-4dce-b556-a99bf38c3d73",
	Name:     "Gorilla War Cry",
	New:      newGorillaWarCry,
	Verification: "mtg/rules/turn_window_cast_test.go: TestGorillaWarCryPaidCombatAndNextUpkeep/Gorilla_War_Cry; " +
		"printing 7f738b12-8664-4f27-a006-c4574a71885a; Scryfall ruling 2013-09-20; " +
		"CR Wizards 2026-11-06 117.1a, 503.1, 503.1a, 506.8b, 506.8c, 506.8e, 508.8, " +
		"603.7a-d, 611.2a/c, 702.111a-c",
}

func newGorillaWarCry() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Gorilla War Cry",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			OracleText: gorillaWarCryOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text: gorillaWarCryTimingText,
				CastRestriction: opt.Val(game.Condition{
					TurnWindow: opt.Val(game.TurnWindow{
						Phase:    opt.Val(game.PhaseCombat),
						Relative: game.TurnBeforeBlockersInCombat,
					}),
				}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: gorillaWarCryMenaceText + "\n" + gorillaWarCryDrawText,
				Sequence: []game.Instruction{
					{Primitive: game.ApplyContinuous{
						ContinuousEffects: []game.ContinuousEffect{{
							Layer: game.LayerAbility,
							Group: game.BattlefieldGroup(game.Selection{
								RequiredTypes: []types.Card{types.Creature},
							}),
							AddKeywords: []game.Keyword{game.Menace},
						}},
						Duration: game.DurationUntilEndOfTurn,
					}},
					{Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
						Timing: game.DelayedAtBeginningOfNextUpkeep,
						Text:   gorillaWarCryDrawText,
						Content: game.Mode{
							Text: gorillaWarCryDrawText,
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
