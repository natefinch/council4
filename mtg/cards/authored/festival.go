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
	festivalOracleID       = "8e594801-4a8d-4dcd-b328-7eb3de65cf90"
	festivalCastText       = "Cast this spell only during an opponent's upkeep."
	festivalAttackRuleText = "Creatures can't attack this turn."
)

var Festival = cardset.Entry{
	OracleID: festivalOracleID,
	Name:     "Festival",
	New:      newFestival,
	Verification: "mtg/rules/festival_test.go: " +
		"TestFestivalOpponentUpkeepBansAttacksForTurn",
}

func newFestival() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Festival",
			OracleText: festivalCastText + "\n" + festivalAttackRuleText,
			ManaCost:   opt.Val(cost.Mana{cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			StaticAbilities: []game.StaticAbility{{
				Text: festivalCastText,
				CastRestriction: opt.Val(game.Condition{
					OpponentTurn: true,
					TurnWindow: opt.Val(game.TurnWindow{
						Step: opt.Val(game.StepUpkeep),
					}),
				}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: festivalAttackRuleText,
				Sequence: []game.Instruction{{
					Primitive: game.ApplyRule{
						RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectCantAttack}},
						Duration:    game.DurationUntilEndOfTurn,
					},
				}},
			}.Ability()),
		},
	}
}
