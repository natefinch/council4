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
	ensoulArtifactOracleID       = "02628058-c9d8-4265-afd1-3fb697ec89f7"
	mightstonesAnimationOracleID = "de68a69a-0c4e-43b9-821d-2fe2269b5e48"

	ensoulArtifactAnimationText      = "Enchanted artifact is a creature with base power and toughness 5/5 in addition to its other types."
	mightstonesAnimationEnterText    = "When this Aura enters, draw a card."
	mightstonesAnimationCreatureText = "Enchanted artifact is a creature with base power and toughness 4/4 in addition to its other types."
)

var (
	EnsoulArtifact = cardset.Entry{
		OracleID: ensoulArtifactOracleID,
		Name:     "Ensoul Artifact",
		New:      newEnsoulArtifact,
		Verification: "mtg/rules/artifact_animation_auras_test.go: " +
			"TestEnsoulArtifactEnchantsArtifactAndSetsFiveByFive",
	}
	MightstonesAnimation = cardset.Entry{
		OracleID: mightstonesAnimationOracleID,
		Name:     "Mightstone's Animation",
		New:      newMightstonesAnimation,
		Verification: "mtg/rules/artifact_animation_auras_test.go: " +
			"TestMightstonesAnimationEnchantsArtifactDrawsAndSetsFourByFour",
	}
)

func newEnsoulArtifact() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Ensoul Artifact",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Blue},
			OracleText: "Enchant artifact\n" + ensoulArtifactAnimationText,
			StaticAbilities: artifactAnimationAuraStaticAbilities(
				ensoulArtifactAnimationText,
				5,
			),
		},
	}
}

func newMightstonesAnimation() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Mightstone's Animation",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Blue},
			OracleText: "Enchant artifact\n" + mightstonesAnimationEnterText + "\n" + mightstonesAnimationCreatureText,
			StaticAbilities: artifactAnimationAuraStaticAbilities(
				mightstonesAnimationCreatureText,
				4,
			),
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: mightstonesAnimationEnterText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.Draw{
						Player: game.ControllerReference(),
						Amount: game.Fixed(1),
					},
				}}}.Ability(),
			}},
		},
	}
}

func artifactAnimationAuraStaticAbilities(animationText string, basePower int) []game.StaticAbility {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return []game.StaticAbility{
		game.EnchantStaticAbility(&game.TargetSpec{
			MinTargets: 1,
			MaxTargets: 1,
			Constraint: "artifact",
			Allow:      game.TargetAllowPermanent,
			Selection: opt.Val(game.Selection{
				RequiredTypes: []types.Card{types.Artifact},
			}),
		}),
		{
			Text: animationText,
			ContinuousEffects: []game.ContinuousEffect{
				{
					Layer:    game.LayerType,
					Group:    attached,
					AddTypes: []types.Card{types.Creature},
				},
				{
					Layer:        game.LayerPowerToughnessSet,
					Group:        attached,
					SetPower:     opt.Val(game.PT{Value: basePower}),
					SetToughness: opt.Val(game.PT{Value: basePower}),
				},
			},
		},
	}
}
