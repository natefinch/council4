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
	alabasterPotionOracleID   = "2fcca686-03c8-4407-9f9f-2b7462470044"
	alabasterPotionOracleText = "Choose one —\n• Target player gains X life.\n• Prevent the next X damage that would be dealt to any target this turn."
)

var AlabasterPotion = cardset.Entry{
	OracleID: alabasterPotionOracleID,
	Name:     "Alabaster Potion",
	New:      newAlabasterPotion,
	Verification: "mtg/rules/alabaster_potion_test.go: " +
		"TestAlabasterPotionModesAndX/life_mode_targets_player_and_gains_X",
}

func newAlabasterPotion() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Alabaster Potion",
			OracleText: alabasterPotionOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.W, cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.AbilityContent{
				Modes: []game.Mode{
					{
						Text: "Target player gains X life.",
						Targets: []game.TargetSpec{{
							MinTargets: 1,
							MaxTargets: 1,
							Constraint: "target player",
							Allow:      game.TargetAllowPlayer,
						}},
						Sequence: []game.Instruction{{Primitive: game.GainLife{
							Amount: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
							Player: game.TargetPlayerReference(0),
						}}},
					},
					{
						Text: "Prevent the next X damage that would be dealt to any target this turn.",
						Targets: []game.TargetSpec{{
							MinTargets: 1,
							MaxTargets: 1,
							Constraint: "any target",
							Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
							Selection: opt.Val(game.Selection{
								RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
							}),
						}},
						Sequence: []game.Instruction{{Primitive: game.PreventDamage{
							Amount:    game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
							AnyTarget: game.AnyTargetDamageRecipient(0),
						}}},
					},
				},
				MinModes: 1,
				MaxModes: 1,
			}),
		},
	}
}
