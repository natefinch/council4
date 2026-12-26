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
	magusOfTheAbyssOracleID = "66958c48-3ac7-4f41-aa3e-adacaa24ea4f"
	theAbyssOracleID        = "a02a7816-c967-4503-bb08-f8db44915250"
	abyssUpkeepText         = "At the beginning of each player's upkeep, destroy target nonartifact creature that player controls of their choice. It can't be regenerated."
)

var MagusOfTheAbyss = cardset.Entry{
	OracleID:     magusOfTheAbyssOracleID,
	Name:         "Magus of the Abyss",
	New:          newMagusOfTheAbyss,
	Verification: "mtg/rules/abyss_family_test.go: TestMagusOfTheAbyssUpkeepPlayerChoosesAndDestroysTarget",
}

var TheAbyss = cardset.Entry{
	OracleID:     theAbyssOracleID,
	Name:         "The Abyss",
	New:          newTheAbyss,
	Verification: "mtg/rules/abyss_family_test.go: TestTheAbyssUpkeepPlayerChoosesAndDestroysTarget/The_Abyss",
}

func newMagusOfTheAbyss() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Magus of the Abyss",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Wizard},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: abyssUpkeepText,
			TriggeredAbilities: []game.TriggeredAbility{
				abyssUpkeepAbility(),
			},
		},
	}
}

func newTheAbyss() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "The Abyss",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B}),
			Colors:     []color.Color{color.Black},
			Supertypes: []types.Super{types.World},
			Types:      []types.Card{types.Enchantment},
			OracleText: abyssUpkeepText,
			TriggeredAbilities: []game.TriggeredAbility{
				abyssUpkeepAbility(),
			},
		},
	}
}

func abyssUpkeepAbility() game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: abyssUpkeepText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerAt,
			Pattern: game.TriggerPattern{
				Event:  game.EventBeginningOfStep,
				Player: game.TriggerPlayerAny,
				Step:   game.StepUpkeep,
			},
		},
		TargetsChosenByEventPlayer: true,
		Content: game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target nonartifact creature that player controls",
				Allow:      game.TargetAllowPermanent,
				Selection: opt.Val(game.Selection{
					RequiredTypes:           []types.Card{types.Creature},
					ExcludedTypes:           []types.Card{types.Artifact},
					ControlledByEventPlayer: true,
				}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.Destroy{
					Object:              game.TargetPermanentReference(0),
					PreventRegeneration: true,
				},
			}},
		}.Ability(),
	}
}
