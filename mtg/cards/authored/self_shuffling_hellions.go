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
	blitzHellionOracleID      = "7ef3f240-05a5-4fc9-a977-a729010a53c2"
	lightningShriekerOracleID = "a5196310-f449-4d5e-8ea8-901a83bad6ff"
	selfShuffleEndStepText    = "At the beginning of the end step, this creature's owner shuffles it into their library."
)

var (
	blitzHellionEndStepProgram = game.ProgramReference{
		ID: blitzHellionOracleID + "/trigger/0", Version: "1",
	}
	lightningShriekerEndStepProgram = game.ProgramReference{
		ID: lightningShriekerOracleID + "/trigger/0", Version: "1",
	}

	BlitzHellion = cardset.Entry{
		OracleID: blitzHellionOracleID,
		Name:     "Blitz Hellion",
		New:      newBlitzHellion,
		Programs: []cardprogram.Program{{
			Reference: blitzHellionEndStepProgram,
			Resolve:   resolveSelfShuffleEndStep,
		}},
		Verification: "mtg/rules/self_shuffling_creatures_test.go: " +
			"TestBlitzHellionSelfShuffle/Blitz_Hellion",
	}
	LightningShrieker = cardset.Entry{
		OracleID: lightningShriekerOracleID,
		Name:     "Lightning Shrieker",
		New:      newLightningShrieker,
		Programs: []cardprogram.Program{{
			Reference: lightningShriekerEndStepProgram,
			Resolve:   resolveSelfShuffleEndStep,
		}},
		Verification: "mtg/rules/self_shuffling_creatures_test.go: " +
			"TestLightningShriekerSelfShuffle/Lightning_Shrieker",
	}
)

func newBlitzHellion() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Red),
		CardFace: game.CardFace{
			Name:       "Blitz Hellion",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.R, cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Hellion},
			Colors:     []color.Color{color.Green, color.Red},
			Power:      opt.Val(game.PT{Value: 7}),
			Toughness:  opt.Val(game.PT{Value: 7}),
			OracleText: "Trample, haste\n" + selfShuffleEndStepText,
			StaticAbilities: []game.StaticAbility{
				game.TrampleStaticBody,
				game.HasteStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{selfShuffleEndStepAbility(blitzHellionEndStepProgram)},
		},
	}
}

func newLightningShrieker() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Lightning Shrieker",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Dragon},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: "Flying, trample, haste\n" + selfShuffleEndStepText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.TrampleStaticBody,
				game.HasteStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{selfShuffleEndStepAbility(lightningShriekerEndStepProgram)},
		},
	}
}

func selfShuffleEndStepAbility(program game.ProgramReference) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: selfShuffleEndStepText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerAt,
			Pattern: game.TriggerPattern{
				Event: game.EventBeginningOfStep,
				Step:  game.StepEnd,
			},
		},
		Content: game.Mode{Text: selfShuffleEndStepText, Program: program}.Ability(),
	}
}

func resolveSelfShuffleEndStep(ctx cardprogram.Context) error {
	sourceID := ctx.View().Source().ObjectID
	permanents, err := ctx.View().Permanents(game.BattlefieldGroup(game.Selection{}))
	if err != nil {
		return err
	}
	for _, permanent := range permanents {
		if permanent.ObjectID == sourceID {
			_, err := ctx.Execute(game.ShufflePermanentIntoLibrary{
				Object: game.SourcePermanentReference(),
			})
			return err
		}
	}
	// These end-step abilities shuffle only while the original permanent is on
	// the battlefield. In particular, don't follow its last-known card into the
	// graveyard when it left in response to the trigger (CR 113.7a and rulings).
	return nil
}
