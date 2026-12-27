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
	teleportTimingText = "Cast this spell only during the declare attackers step."
	teleportEffectText = "Target creature can't be blocked this turn."
	teleportOracleText = teleportTimingText + "\n" + teleportEffectText
)

var Teleport = cardset.Entry{
	OracleID: "9efcf3d1-a0be-4a34-90c6-85a46b48fb83",
	Name:     "Teleport",
	New:      newTeleport,
	Verification: "mtg/rules/teleport_test.go: " +
		"TestTeleportAttackerCannotBeBlockedThisTurn/Teleport; printing " +
		"39c65d23-4bc5-4f79-a0e5-0cd4b2660f96; CR Wizards 2026-11-06 " +
		"117.1a, 508.2, 601.2c/h, 601.3, 608.2b, 509.1a/b, 611.2a",
}

func newTeleport() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Teleport",
			OracleText: teleportOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.U, cost.U, cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			StaticAbilities: []game.StaticAbility{{
				Text: teleportTimingText,
				CastRestriction: opt.Val(game.Condition{TurnWindow: opt.Val(game.TurnWindow{
					Phase: opt.Val(game.PhaseCombat),
					Step:  opt.Val(game.StepDeclareAttackers),
				})}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: teleportEffectText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.ApplyRule{
						Object:      opt.Val(game.TargetPermanentReference(0)),
						RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectCantBeBlocked}},
						Duration:    game.DurationThisTurn,
					},
				}},
			}.Ability()),
		},
	}
}
