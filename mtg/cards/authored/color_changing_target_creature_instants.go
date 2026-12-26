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
	heavensGateOracleText      = "One or more target creatures become white until end of turn."
	dwarvenSongOracleText      = "One or more target creatures become red until end of turn."
	touchOfDarknessOracleText  = "One or more target creatures become black until end of turn."
	colorCreatureScenarioTests = "mtg/rules/color_changing_target_creature_instants_test.go: "
)

var HeavensGate = cardset.Entry{
	OracleID: "fafdba94-51cd-413c-82f3-eb294825c6ca",
	Name:     "Heaven's Gate",
	New:      newHeavensGate,
	Verification: colorCreatureScenarioTests +
		"TestColorChangingTargetCreatureInstants/Heaven's_Gate; CR 2026-11-06 105.3, 115.1a, " +
		"601.2c/f/h, 608.2b, 611.2c, 613.1e, 514.2",
}

var DwarvenSong = cardset.Entry{
	OracleID: "29b7a220-cfcf-4b44-a5fb-737fd47d46cb",
	Name:     "Dwarven Song",
	New:      newDwarvenSong,
	Verification: colorCreatureScenarioTests +
		"TestColorChangingTargetCreatureInstants/Dwarven_Song; CR 2026-11-06 105.3, 115.1a, " +
		"601.2c/f/h, 608.2b, 611.2c, 613.1e, 514.2",
}

var TouchOfDarkness = cardset.Entry{
	OracleID: "73648693-c67f-454b-83e2-1d1787437a2a",
	Name:     "Touch of Darkness",
	New:      newTouchOfDarkness,
	Verification: colorCreatureScenarioTests +
		"TestColorChangingTargetCreatureInstants/Touch_of_Darkness; CR 2026-11-06 105.3, 115.1a, " +
		"601.2c/f/h, 608.2b, 611.2c, 613.1e, 514.2",
}

func newHeavensGate() *game.CardDef {
	return colorChangingTargetCreatureInstant(
		"Heaven's Gate", heavensGateOracleText, color.White, cost.Mana{cost.W},
	)
}

func newDwarvenSong() *game.CardDef {
	return colorChangingTargetCreatureInstant(
		"Dwarven Song", dwarvenSongOracleText, color.Red, cost.Mana{cost.R},
	)
}

func newTouchOfDarkness() *game.CardDef {
	return colorChangingTargetCreatureInstant(
		"Touch of Darkness", touchOfDarknessOracleText, color.Black, cost.Mana{cost.B},
	)
}

func colorChangingTargetCreatureInstant(name, oracleText string, targetColor color.Color, manaCost cost.Mana) *game.CardDef {
	colors := []color.Color{targetColor}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(targetColor),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: oracleText,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Instant},
			Colors:     colors,
			SpellAbility: opt.Val(game.Mode{
				Text: oracleText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 99,
					Constraint: "one or more target creatures",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypesAny: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.ApplyContinuous{
						Object: opt.Val(game.AllTargetPermanentsReference(0)),
						ContinuousEffects: []game.ContinuousEffect{{
							Layer:     game.LayerColor,
							SetColors: colors,
						}},
						Duration: game.DurationUntilEndOfTurn,
					},
				}},
			}.Ability()),
		},
	}
}
