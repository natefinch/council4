package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var WitchsVengeance = cardset.Entry{
	OracleID: "7b0d9139-b3ad-4065-9b55-aeeda8950bee",
	Name:     "Witch's Vengeance",
	New:      newWitchsVengeance,
	Verification: "mtg/rules/chosen_creature_type_pt_test.go: " +
		"TestChosenCreatureTypePTBatch/Witch's_Vengeance",
}

var DefensiveManeuvers = cardset.Entry{
	OracleID: "812701c3-c9b7-4877-bf2e-c37e0f551c45",
	Name:     "Defensive Maneuvers",
	New:      newDefensiveManeuvers,
	Verification: "mtg/rules/chosen_creature_type_pt_test.go: " +
		"TestChosenCreatureTypePTBatch/Defensive_Maneuvers",
}

func newWitchsVengeance() *game.CardDef {
	const text = "Creatures of the creature type of your choice get -3/-3 until end of turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Witch's Vengeance",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B, cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: text,
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Sequence: []game.Instruction{
					{Primitive: game.Choose{
						Choice: game.ResolutionChoice{
							Kind:          game.ResolutionChoiceSubtype,
							Prompt:        "Choose a creature type",
							SubtypeOfType: types.Creature,
						},
						PublishChoice: game.SpellChosenTypeChoiceKey,
					}},
					{Primitive: game.ApplyContinuous{
						ContinuousEffects: []game.ContinuousEffect{{
							Layer: game.LayerPowerToughnessModify,
							Group: game.BattlefieldGroup(game.Selection{
								RequiredTypes: []types.Card{types.Creature},
								SubtypeChoice: game.SubtypeChoiceResolution,
							}),
							PowerDelta:     -3,
							ToughnessDelta: -3,
						}},
						Duration: game.DurationUntilEndOfTurn,
					}},
				},
			}.Ability()),
		},
	}
}

func newDefensiveManeuvers() *game.CardDef {
	const text = "Creatures of the creature type of your choice get +0/+4 until end of turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Defensive Maneuvers",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			OracleText: text,
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Sequence: []game.Instruction{
					{Primitive: game.Choose{
						Choice: game.ResolutionChoice{
							Kind:          game.ResolutionChoiceSubtype,
							Prompt:        "Choose a creature type",
							SubtypeOfType: types.Creature,
						},
						PublishChoice: game.SpellChosenTypeChoiceKey,
					}},
					{Primitive: game.ApplyContinuous{
						ContinuousEffects: []game.ContinuousEffect{{
							Layer: game.LayerPowerToughnessModify,
							Group: game.BattlefieldGroup(game.Selection{
								RequiredTypes: []types.Card{types.Creature},
								SubtypeChoice: game.SubtypeChoiceResolution,
							}),
							ToughnessDelta: 4,
						}},
						Duration: game.DurationUntilEndOfTurn,
					}},
				},
			}.Ability()),
		},
	}
}
