package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const deliriumOracleID = "a00e5eb6-b916-4cd6-8ff2-c02f4929abc7"
const deliriumTimingText = "Cast this spell only during an opponent's turn."
const deliriumEffectText = "Tap target creature that player controls. That creature deals damage equal to its power to the player. Prevent all combat damage that would be dealt to and dealt by the creature this turn."
const deliriumOracleText = deliriumTimingText + "\n" + deliriumEffectText

var DeliriumProgram = game.ProgramReference{
	ID:      deliriumOracleID + "/spell/0",
	Version: "1",
}

var Delirium = cardset.Entry{
	OracleID: deliriumOracleID,
	Name:     "Delirium",
	New:      newDelirium,
	Programs: []cardprogram.Program{{Reference: DeliriumProgram, Resolve: resolveDelirium}},
	Verification: "mtg/rules/delirium_test.go: " +
		"TestDeliriumScenario/Delirium",
}

func newDelirium() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Red),
		CardFace: game.CardFace{
			Name:       "Delirium",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B, cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black, color.Red},
			OracleText: deliriumOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text:            deliriumTimingText,
				CastRestriction: opt.Val(game.Condition{OpponentTurn: true}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    deliriumEffectText,
				Program: DeliriumProgram,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature that player controls",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
					}),
					ControlledByActivePlayer: true,
				}},
			}.Ability()),
		},
	}
}

func resolveDelirium(ctx cardprogram.Context) error {
	target := game.TargetPermanentReference(0)
	if _, err := ctx.Execute(game.Tap{Object: target}); err != nil {
		return err
	}
	if _, err := ctx.Execute(game.Damage{
		Amount: game.Dynamic(game.DynamicAmount{
			Kind:       game.DynamicAmountObjectPower,
			Multiplier: 1,
			Object:     target,
		}),
		Recipient:    game.PlayerDamageRecipient(game.ObjectControllerReference(target)),
		DamageSource: opt.Val(target),
	}); err != nil {
		return err
	}
	for _, prevention := range []game.PreventDamage{
		{Object: target, All: true, CombatOnly: true},
		{Object: target, All: true, CombatOnly: true, BySource: true},
	} {
		if _, err := ctx.Execute(prevention); err != nil {
			return err
		}
	}
	return nil
}
