package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	barbedSliverOracleID   = "8fbca9ba-8b83-40ca-9f7e-5c483ba76675"
	spectralSliverOracleID = "b08d4381-1a75-4c59-9551-b3133f7495a3"
	armorSliverOracleID    = "c284b1fd-f238-478a-bcf1-c4b8f32f11f3"

	barbedSliverOracleText   = `All Sliver creatures have "{2}: This creature gets +1/+0 until end of turn."`
	spectralSliverOracleText = `All Sliver creatures have "{2}: This creature gets +1/+1 until end of turn."`
	armorSliverOracleText    = `All Sliver creatures have "{2}: This creature gets +0/+1 until end of turn."`
)

var (
	BarbedSliver = cardset.Entry{
		OracleID: barbedSliverOracleID,
		Name:     "Barbed Sliver",
		New:      newBarbedSliver,
		Verification: "mtg/rules/sliver_activated_pump_test.go: " +
			"TestBarbedSliverGrantsActivatedPump",
	}
	SpectralSliver = cardset.Entry{
		OracleID: spectralSliverOracleID,
		Name:     "Spectral Sliver",
		New:      newSpectralSliver,
		Verification: "mtg/rules/sliver_activated_pump_test.go: " +
			"TestSpectralSliverGrantsActivatedPump",
	}
	ArmorSliver = cardset.Entry{
		OracleID: armorSliverOracleID,
		Name:     "Armor Sliver",
		New:      newArmorSliver,
		Verification: "mtg/rules/sliver_activated_pump_test.go: " +
			"TestArmorSliverGrantsActivatedPump",
	}
)

func newBarbedSliver() *game.CardDef {
	return newSliverActivatedPump(
		"Barbed Sliver",
		barbedSliverOracleText,
		"{2}: This creature gets +1/+0 until end of turn.",
		"This creature gets +1/+0 until end of turn.",
		cost.Mana{cost.O(2), cost.R},
		color.Red,
		[]types.Sub{types.Sliver},
		1,
		0,
	)
}

func newSpectralSliver() *game.CardDef {
	return newSliverActivatedPump(
		"Spectral Sliver",
		spectralSliverOracleText,
		"{2}: This creature gets +1/+1 until end of turn.",
		"This creature gets +1/+1 until end of turn.",
		cost.Mana{cost.O(2), cost.B},
		color.Black,
		[]types.Sub{types.Sliver, types.Spirit},
		1,
		1,
	)
}

func newArmorSliver() *game.CardDef {
	return newSliverActivatedPump(
		"Armor Sliver",
		armorSliverOracleText,
		"{2}: This creature gets +0/+1 until end of turn.",
		"This creature gets +0/+1 until end of turn.",
		cost.Mana{cost.O(2), cost.W},
		color.White,
		[]types.Sub{types.Sliver},
		0,
		1,
	)
}

func newSliverActivatedPump(
	name, oracleText, activationText, effectText string,
	manaCost cost.Mana,
	cardColor color.Color,
	subtypes []types.Sub,
	powerDelta, toughnessDelta int,
) *game.CardDef {
	ability := &game.ActivatedAbility{
		Text:           activationText,
		ManaCost:       opt.Val(cost.Mana{cost.O(2)}),
		ZoneOfFunction: zone.Battlefield,
		Content: game.Mode{
			Text: effectText,
			Sequence: []game.Instruction{{
				Primitive: game.ApplyContinuous{
					Object: opt.Val(game.SourcePermanentReference()),
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:          game.LayerPowerToughnessModify,
						PowerDelta:     powerDelta,
						ToughnessDelta: toughnessDelta,
					}},
					Duration: game.DurationUntilEndOfTurn,
				},
			}},
		}.Ability(),
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Creature},
			Subtypes:   append([]types.Sub(nil), subtypes...),
			Colors:     []color.Color{cardColor},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{{
				Text: oracleText,
				ContinuousEffects: []game.ContinuousEffect{{
					Layer: game.LayerAbility,
					Group: game.BattlefieldGroup(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						SubtypesAny:   []types.Sub{types.Sliver},
					}),
					AddAbilities: []game.Ability{ability},
				}},
			}},
		},
	}
}
