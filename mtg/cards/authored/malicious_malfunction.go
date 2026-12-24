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

const maliciousMalfunctionOracleID = "c7ecaa1a-fbf7-436b-a1c9-d7810b0dc5dc"

const maliciousMalfunctionText = "All creatures get -2/-2 until end of turn. If a creature would die this turn, exile it instead."

var MaliciousMalfunction = cardset.Entry{
	OracleID: maliciousMalfunctionOracleID,
	Name:     "Malicious Malfunction",
	New:      newMaliciousMalfunction,
	Verification: "mtg/rules/mass_creature_debuff_exile_test.go: " +
		"TestMaliciousMalfunctionScenario/mass_debuff_and_later_creature_exile",
}

func newMaliciousMalfunction() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Malicious Malfunction",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B, cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Sorcery},
			OracleText: maliciousMalfunctionText,
			SpellAbility: opt.Val(game.Mode{
				Text: maliciousMalfunctionText,
				Sequence: []game.Instruction{
					{
						Primitive: game.ApplyContinuous{
							ContinuousEffects: []game.ContinuousEffect{{
								Layer:          game.LayerPowerToughnessModify,
								Group:          game.BattlefieldGroup(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
								PowerDelta:     -2,
								ToughnessDelta: -2,
							}},
							Duration: game.DurationUntilEndOfTurn,
						},
					},
					{
						Primitive: game.CreateReplacement{
							Duration: game.DurationThisTurn,
							Replacement: &game.ReplacementEffect{
								Description:                  "Malicious Malfunction creature death exile",
								MatchEvent:                   game.EventZoneChanged,
								MatchFromZone:                true,
								FromZone:                     zone.Battlefield,
								MatchToZone:                  true,
								ToZone:                       zone.Graveyard,
								ReplaceToZone:                zone.Exile,
								AffectedObjectMustBeCreature: true,
							},
						},
					},
				},
			}.Ability()),
		},
	}
}
