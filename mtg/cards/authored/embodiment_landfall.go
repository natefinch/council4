package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const embodimentLandfallText = "Landfall — Whenever a land you control enters, you may have target land you control become a 3/3 Elemental creature with haste until end of turn. It's still a land."

var (
	EmbodimentOfFury = cardset.Entry{
		OracleID:     "0e8adf34-0834-4027-9cda-18df69239e2b",
		Name:         "Embodiment of Fury",
		New:          newEmbodimentOfFury,
		Verification: "mtg/rules/landfall_temporary_land_animation_test.go: TestLandfallTemporaryLandAnimation/Embodiment_of_Fury",
	}
	EmbodimentOfInsight = cardset.Entry{
		OracleID:     "ee1c7532-dc97-432d-964f-1c4087ab5248",
		Name:         "Embodiment of Insight",
		New:          newEmbodimentOfInsight,
		Verification: "mtg/rules/landfall_temporary_land_animation_test.go: TestLandfallTemporaryLandAnimation/Embodiment_of_Insight",
	}
)

func newEmbodimentOfFury() *game.CardDef {
	return embodimentLandfallCreature(
		"Embodiment of Fury",
		cost.Mana{cost.O(3), cost.R},
		color.Red,
		4,
		3,
		"Trample",
		"Land creatures you control have trample.",
		game.TrampleStaticBody,
		game.Trample,
	)
}

func newEmbodimentOfInsight() *game.CardDef {
	return embodimentLandfallCreature(
		"Embodiment of Insight",
		cost.Mana{cost.O(4), cost.G},
		color.Green,
		4,
		4,
		"Vigilance",
		"Land creatures you control have vigilance.",
		game.VigilanceStaticBody,
		game.Vigilance,
	)
}

func embodimentLandfallCreature(
	name string,
	manaCost cost.Mana,
	cardColor color.Color,
	power, toughness int,
	keywordText, landKeywordText string,
	keywordAbility game.StaticAbility,
	landKeyword game.Keyword,
) *game.CardDef {
	oracleText := keywordText + "\n" + landKeywordText + "\n" + embodimentLandfallText
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Colors:     []color.Color{cardColor},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elemental},
			Power:      opt.Val(game.PT{Value: power}),
			Toughness:  opt.Val(game.PT{Value: toughness}),
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{
				keywordAbility,
				{
					Text: landKeywordText,
					ContinuousEffects: []game.ContinuousEffect{{
						Duration: game.DurationPermanent,
						Group: game.ObjectControlledGroup(game.SourcePermanentReference(), game.Selection{
							RequiredTypes: []types.Card{types.Land, types.Creature},
						}),
						Layer:       game.LayerAbility,
						AddKeywords: []game.Keyword{landKeyword},
					}},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text:     embodimentLandfallText,
				Optional: true,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:            game.EventPermanentEnteredBattlefield,
						Controller:       game.TriggerControllerYou,
						SubjectSelection: game.Selection{RequiredTypes: []types.Card{types.Land}},
					},
				},
				Content: game.Mode{
					Text: embodimentLandfallText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target land you control",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Land},
							Controller:    game.ControllerYou,
						}),
					}},
					Sequence: []game.Instruction{{Primitive: game.ApplyContinuous{
						Object: opt.Val(game.TargetPermanentReference(0)),
						ContinuousEffects: []game.ContinuousEffect{
							{
								Duration: game.DurationPermanent,
								Layer:    game.LayerType,
								AddTypes: []types.Card{types.Creature},
								AddSubtypes: []types.Sub{
									types.Elemental,
								},
							},
							{
								Duration:     game.DurationPermanent,
								Layer:        game.LayerPowerToughnessSet,
								SetPower:     opt.Val(game.PT{Value: 3}),
								SetToughness: opt.Val(game.PT{Value: 3}),
							},
							{
								Duration:    game.DurationPermanent,
								Layer:       game.LayerAbility,
								AddKeywords: []game.Keyword{game.Haste},
							},
						},
						Duration: game.DurationUntilEndOfTurn,
					}}},
				}.Ability(),
			}},
		},
	}
}
