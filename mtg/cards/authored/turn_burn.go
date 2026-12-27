package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const turnBurnOracleID = "41841bbf-1c51-494b-b299-c997cce88e44"

const (
	turnOracleText = "Until end of turn, target creature loses all abilities and becomes a red Weird with base power and toughness 0/1.\n" +
		"Fuse (You may cast one or both halves of this card from your hand.)"
	burnOracleText = "Burn deals 2 damage to any target.\n" +
		"Fuse (You may cast one or both halves of this card from your hand.)"
)

var TurnBurn = cardset.Entry{
	OracleID: turnBurnOracleID,
	Name:     "Turn // Burn",
	New:      newTurnBurn,
	Verification: "mtg/rules/turn_burn_test.go: TestTurnBurnFusedSpell/Turn_Burn; " +
		"CR 105.3, 113.10, 115.1a/4, 205.1a, 601.2c/f/h, 608.2b, " +
		"611.2a/c, 613.1d-f, 613.4b, 514.2, 702.102a-d, 709.3/4 (2026-11-06)",
}

func newTurnBurn() *game.CardDef {
	turn := game.CardFace{
		Name:       "Turn",
		ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
		Colors:     []color.Color{color.Blue},
		Types:      []types.Card{types.Instant},
		OracleText: turnOracleText,
		StaticAbilities: []game.StaticAbility{
			game.FuseStaticBody,
		},
		SpellAbility: opt.Val(game.Mode{
			Text: "Until end of turn, target creature loses all abilities and becomes a red Weird with base power and toughness 0/1.",
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target creature",
				Allow:      game.TargetAllowPermanent,
				Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.ApplyContinuous{
					Object: opt.Val(game.TargetPermanentReference(0)),
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerAbility, RemoveAllAbilities: true},
						{
							Layer: game.LayerType,
							// Replace creature types without removing a land or artifact subtype.
							RemoveSubtypes: types.SubtypesForType(types.Creature),
							AddSubtypes:    []types.Sub{types.Weird},
						},
						{Layer: game.LayerColor, SetColors: []color.Color{color.Red}},
						{
							Layer:        game.LayerPowerToughnessSet,
							SetPower:     opt.Val(game.PT{Value: 0}),
							SetToughness: opt.Val(game.PT{Value: 1}),
						},
					},
					Duration: game.DurationUntilEndOfTurn,
				},
			}},
		}.Ability()),
	}
	burn := game.CardFace{
		Name:       "Burn",
		ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
		Colors:     []color.Color{color.Red},
		Types:      []types.Card{types.Instant},
		OracleText: burnOracleText,
		StaticAbilities: []game.StaticAbility{
			game.FuseStaticBody,
		},
		SpellAbility: opt.Val(game.Mode{
			Text: "Burn deals 2 damage to any target.",
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "any target",
				Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
				}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.Damage{
					Recipient: game.AnyTargetDamageRecipient(0),
					Amount:    game.Fixed(2),
				},
			}},
		}.Ability()),
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Red),
		CardFace:      turn,
		Layout:        game.LayoutSplit,
		Alternate:     opt.Val(burn),
	}
}
