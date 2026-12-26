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
	ceruleanWispsOracleID    = "a6605c50-558e-417c-8c75-6c45b06d6e13"
	ceruleanWispsText        = "Target creature becomes blue until end of turn. Untap that creature.\nDraw a card."
	niveousWispsOracleID     = "e4ecd56c-216d-4c3a-9dfa-09ae1be03e4f"
	niveousWispsText         = "Target creature becomes white until end of turn. Tap that creature.\nDraw a card."
	viridescentWispsOracleID = "3003e19e-ae60-4e10-b688-d0cac2a63cb2"
	viridescentWispsText     = "Target creature becomes green and gets +1/+0 until end of turn.\nDraw a card."
)

var CeruleanWisps = cardset.Entry{
	OracleID:     ceruleanWispsOracleID,
	Name:         "Cerulean Wisps",
	New:          newCeruleanWisps,
	Verification: "mtg/rules/color_changing_cantrip_wisps_test.go: TestColorChangingCantripWisps/Cerulean_Wisps",
}

var NiveousWisps = cardset.Entry{
	OracleID:     niveousWispsOracleID,
	Name:         "Niveous Wisps",
	New:          newNiveousWisps,
	Verification: "mtg/rules/color_changing_cantrip_wisps_test.go: TestColorChangingCantripWisps/Niveous_Wisps",
}

var ViridescentWisps = cardset.Entry{
	OracleID:     viridescentWispsOracleID,
	Name:         "Viridescent Wisps",
	New:          newViridescentWisps,
	Verification: "mtg/rules/color_changing_cantrip_wisps_test.go: TestColorChangingCantripWisps/Viridescent_Wisps",
}

func newCeruleanWisps() *game.CardDef {
	return colorChangingCantripWisp("Cerulean Wisps", ceruleanWispsText, color.Blue, cost.Mana{cost.U}, []game.Instruction{
		{Primitive: game.ApplyContinuous{
			Object: opt.Val(game.TargetPermanentReference(0)),
			ContinuousEffects: []game.ContinuousEffect{{
				Layer:     game.LayerColor,
				SetColors: []color.Color{color.Blue},
			}},
			Duration: game.DurationUntilEndOfTurn,
		}},
		{Primitive: game.Untap{Object: game.TargetPermanentReference(0)}},
		{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
	})
}

func newNiveousWisps() *game.CardDef {
	return colorChangingCantripWisp("Niveous Wisps", niveousWispsText, color.White, cost.Mana{cost.W}, []game.Instruction{
		{Primitive: game.ApplyContinuous{
			Object: opt.Val(game.TargetPermanentReference(0)),
			ContinuousEffects: []game.ContinuousEffect{{
				Layer:     game.LayerColor,
				SetColors: []color.Color{color.White},
			}},
			Duration: game.DurationUntilEndOfTurn,
		}},
		{Primitive: game.Tap{Object: game.TargetPermanentReference(0)}},
		{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
	})
}

func newViridescentWisps() *game.CardDef {
	return colorChangingCantripWisp("Viridescent Wisps", viridescentWispsText, color.Green, cost.Mana{cost.G}, []game.Instruction{
		{Primitive: game.ApplyContinuous{
			Object: opt.Val(game.TargetPermanentReference(0)),
			ContinuousEffects: []game.ContinuousEffect{{
				Layer:     game.LayerColor,
				SetColors: []color.Color{color.Green},
			}},
			Duration: game.DurationUntilEndOfTurn,
		}},
		{Primitive: game.ModifyPT{
			Object:     game.TargetPermanentReference(0),
			PowerDelta: game.Fixed(1),
			Duration:   game.DurationUntilEndOfTurn,
		}},
		{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
	})
}

func colorChangingCantripWisp(name, oracleText string, cardColor color.Color, manaCost cost.Mana, sequence []game.Instruction) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: oracleText,
			ManaCost:   opt.Val(manaCost),
			Colors:     []color.Color{cardColor},
			Types:      []types.Card{types.Instant},
			SpellAbility: opt.Val(game.Mode{
				Text: oracleText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: sequence,
			}.Ability()),
		},
	}
}
