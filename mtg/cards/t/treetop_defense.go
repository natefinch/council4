package t

import (
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// TreetopDefense is the card definition for Treetop Defense.
//
// Type: Instant
// Cost: {1}{G}
//
// Oracle text:
//
//	Cast this spell only during the declare attackers step and only if you've been attacked this step.
//	Creatures you control gain reach until end of turn. (They can block creatures with flying.)
var TreetopDefense = newTreetopDefense

func newTreetopDefense() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name: "Treetop Defense",
			ManaCost: opt.Val(cost.Mana{
				cost.O(1),
				cost.G,
			}),
			Colors: []color.Color{color.Green},
			Types:  []types.Card{types.Instant},
			StaticAbilities: []game.StaticAbility{
				game.StaticAbility{
					Text:            "Cast this spell only during the declare attackers step and only if you've been attacked this step.",
					CastRestriction: opt.Val(game.Condition{ControllerAttackedThisStep: true}),
				},
			},
			SpellAbility: opt.Val(game.Mode{
				Sequence: []game.Instruction{
					{
						Primitive: game.ApplyContinuous{
							ContinuousEffects: []game.ContinuousEffect{
								game.ContinuousEffect{
									Duration:    game.DurationPermanent,
									Group:       game.BattlefieldGroup(game.Selection{RequiredTypes: []types.Card{types.Creature}, Controller: game.ControllerYou}),
									Layer:       game.LayerAbility,
									AddKeywords: []game.Keyword{game.Reach},
								},
							},
							Duration: game.DurationUntilEndOfTurn,
						},
					},
				},
			}.Ability()),
			OracleText: `
			Cast this spell only during the declare attackers step and only if you've been attacked this step.
			Creatures you control gain reach until end of turn. (They can block creatures with flying.)
		`,
		},
	}
}
