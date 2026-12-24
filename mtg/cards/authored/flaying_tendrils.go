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

const flayingTendrilsOracleID = "cc2d016a-af44-427b-a25a-593274369449"

const flayingTendrilsOracleText = "Devoid (This card has no color.)\nAll creatures get -2/-2 until end of turn. If a creature would die this turn, exile it instead."

const flayingTendrilsEffectText = "All creatures get -2/-2 until end of turn. If a creature would die this turn, exile it instead."

var FlayingTendrils = cardset.Entry{
	OracleID: flayingTendrilsOracleID,
	Name:     "Flaying Tendrils",
	New:      newFlayingTendrils,
	Verification: "mtg/rules/mass_creature_debuff_exile_test.go: " +
		"TestFlayingTendrilsScenario/devoid_mass_debuff_and_later_creature_exile",
}

func newFlayingTendrils() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:     "Flaying Tendrils",
			ManaCost: opt.Val(cost.Mana{cost.O(1), cost.B, cost.B}),
			Types:    []types.Card{types.Sorcery},
			StaticAbilities: []game.StaticAbility{
				game.DevoidStaticBody,
			},
			OracleText: flayingTendrilsOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: flayingTendrilsEffectText,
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
								Description:                  "Flaying Tendrils creature death exile",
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
