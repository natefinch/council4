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

const huntmasterLigerOracleID = "38f5e6bf-18a3-4ff3-9726-a25a9715a2d9"

const huntmasterLigerMutateTriggerText = "Whenever this creature mutates, other creatures you control get +X/+X until end of turn, where X is the number of times this creature has mutated."

var huntmasterLigerMutateProgram = game.ProgramReference{
	ID:      huntmasterLigerOracleID + "/trigger/0",
	Version: "1",
}

var HuntmasterLiger = cardset.Entry{
	OracleID: huntmasterLigerOracleID,
	Name:     "Huntmaster Liger",
	New:      newHuntmasterLiger,
	Programs: []cardprogram.Program{{
		Reference: huntmasterLigerMutateProgram,
		Resolve:   resolveHuntmasterLigerMutate,
	}},
	Verification: "mtg/rules/huntmaster_liger_test.go: " +
		"TestHuntmasterLigerMutateCostAndPump/Huntmaster_Liger",
}

func newHuntmasterLiger() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Huntmaster Liger",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Cat},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: "Mutate {2}{W} (If you cast this spell for its mutate cost, put it over or under target non-Human creature you own. They mutate into the creature on top plus all abilities from under it.)\n" + huntmasterLigerMutateTriggerText,
			StaticAbilities: []game.StaticAbility{
				game.MutateStaticAbility(cost.Mana{cost.O(2), cost.W}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: huntmasterLigerMutateTriggerText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentMutated,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Program: huntmasterLigerMutateProgram}.Ability(),
			}},
		},
	}
}

func resolveHuntmasterLigerMutate(ctx cardprogram.Context) error {
	mutateCount := ctx.View().Source().MutateCount
	if mutateCount == 0 {
		return nil
	}
	_, err := ctx.Execute(game.ApplyContinuous{
		ContinuousEffects: []game.ContinuousEffect{{
			Group: game.PlayerControlledGroupExcluding(
				game.ControllerReference(),
				game.Selection{RequiredTypesAny: []types.Card{types.Creature}},
				game.SourcePermanentReference(),
			),
			Layer:          game.LayerPowerToughnessModify,
			PowerDelta:     mutateCount,
			ToughnessDelta: mutateCount,
		}},
		Duration: game.DurationUntilEndOfTurn,
	})
	return err
}
