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

const (
	tearsOfRageOracleID = "564ffd21-bffb-488d-a496-cca29f344cdc"
	wakeTheDeadOracleID = "69bf79c3-87d1-4244-8d58-989307c91a12"

	tearsOfRageText = "Cast this spell only during the declare attackers step.\n" +
		"Attacking creatures you control get +X/+0 until end of turn, where X is the number of attacking creatures. " +
		"Sacrifice those creatures at the beginning of the next end step."
	wakeTheDeadText = "Cast this spell only during combat on an opponent's turn.\n" +
		"Return X target creature cards from your graveyard to the battlefield. " +
		"Sacrifice those creatures at the beginning of the next end step."
	delayedGroupSacrificeText = "Sacrifice those creatures at the beginning of the next end step."
)

const (
	tearsOfRageAffected game.LinkedKey = "tears-of-rage-affected"
	wakeTheDeadReturned game.LinkedKey = "wake-the-dead-returned"
)

var wakeTheDeadSpell = game.ProgramReference{ID: wakeTheDeadOracleID + "/spell/0", Version: "1"}

var TearsOfRage = cardset.Entry{
	OracleID: tearsOfRageOracleID,
	Name:     "Tears of Rage",
	New:      newTearsOfRage,
	Verification: "mtg/rules/tears_of_rage_test.go: " +
		"TestTearsOfRageAttackingGroupAndNextEndStepSacrifice/Tears_of_Rage",
}

var WakeTheDead = cardset.Entry{
	OracleID: wakeTheDeadOracleID,
	Name:     "Wake the Dead",
	New:      newWakeTheDead,
	Programs: []cardprogram.Program{{Reference: wakeTheDeadSpell, Resolve: resolveWakeTheDead}},
	Verification: "mtg/rules/wake_the_dead_test.go: " +
		"TestWakeTheDeadOpponentCombatReturnAndNextEndStepSacrifice/Wake_the_Dead",
}

func newTearsOfRage() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Tears of Rage",
			OracleText: tearsOfRageText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R, cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			StaticAbilities: []game.StaticAbility{{
				Text: "Cast this spell only during the declare attackers step.",
				CastRestriction: opt.Val(game.Condition{TurnWindow: opt.Val(game.TurnWindow{
					Phase: opt.Val(game.PhaseCombat),
					Step:  opt.Val(game.StepDeclareAttackers),
				})}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: tearsOfRageText,
				Sequence: []game.Instruction{
					{Primitive: game.ApplyContinuous{
						ContinuousEffects: []game.ContinuousEffect{{
							Layer: game.LayerPowerToughnessModify,
							Group: game.BattlefieldGroup(game.Selection{Controller: game.ControllerYou, RequiredTypes: []types.Card{types.Creature}, CombatState: game.CombatStateAttacking}),
							PowerDeltaDynamic: opt.Val(game.DynamicAmount{
								Kind:       game.DynamicAmountCountSelector,
								Group:      game.BattlefieldGroup(game.Selection{CombatState: game.CombatStateAttacking}),
								Multiplier: 1,
							}),
						}},
						Duration:      game.DurationUntilEndOfTurn,
						PublishLinked: tearsOfRageAffected,
					}},
					{Primitive: delayedGroupSacrifice(tearsOfRageAffected)},
				},
			}.Ability()),
		},
	}
}

func newWakeTheDead() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Wake the Dead",
			OracleText: wakeTheDeadText,
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.B, cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			StaticAbilities: []game.StaticAbility{{
				Text: "Cast this spell only during combat on an opponent's turn.",
				CastRestriction: opt.Val(game.Condition{
					OpponentTurn: true,
					TurnWindow:   opt.Val(game.TurnWindow{Phase: opt.Val(game.PhaseCombat)}),
				}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    wakeTheDeadText,
				Program: wakeTheDeadSpell,
				Targets: []game.TargetSpec{numericCardTargets(game.Selection{
					RequiredTypes: []types.Card{types.Creature},
					Controller:    game.ControllerYou,
				})},
			}.Ability()),
		},
	}
}

func delayedGroupSacrifice(link game.LinkedKey) game.CreateDelayedTrigger {
	return game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
		Text:                delayedGroupSacrificeText,
		Timing:              game.DelayedAtBeginningOfNextEndStep,
		CapturedObjectGroup: opt.Val(game.LinkedObjectReference(string(link))),
		Content: game.Mode{
			Text: delayedGroupSacrificeText,
			Sequence: []game.Instruction{{
				Primitive: game.Sacrifice{Group: game.CapturedObjectsGroup()},
			}},
		}.Ability(),
	}}
}

func resolveWakeTheDead(ctx cardprogram.Context) error {
	var sources []game.BattlefieldSource
	for index, target := range ctx.View().Targets() {
		if target.Kind != game.TargetCard {
			continue
		}
		sources = append(sources, game.CardBattlefieldSource(game.CardReference{
			Kind: game.CardReferenceTarget, TargetIndex: index,
		}))
	}
	if len(sources) != 0 {
		if _, err := ctx.Execute(game.PutOnBattlefield{
			Sources:       sources,
			PublishLinked: wakeTheDeadReturned,
		}); err != nil {
			return err
		}
	}
	_, err := ctx.Execute(delayedGroupSacrifice(wakeTheDeadReturned))
	return err
}
