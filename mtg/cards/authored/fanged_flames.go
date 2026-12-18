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

const fangedFlamesOracleID = "46515251-2172-4b0a-81ac-4c0120b73360"
const fangedFlamesOracleText = "Devoid (This card has no color.)\nFanged Flames deals 4 damage to target creature or planeswalker. If that creature or planeswalker would die this turn, exile it instead."

var FangedFlames = cardset.Entry{
	OracleID: fangedFlamesOracleID,
	Name:     "Fanged Flames",
	New:      newFangedFlames,
	Verification: "mtg/rules/fanged_flames_test.go: " +
		"TestFangedFlamesScenario/devoid_damage_and_later_death, " +
		"TestFangedFlamesScenario/planeswalker_damage",
}

func newFangedFlames() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Fanged Flames",
			OracleText: fangedFlamesOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Sorcery},
			StaticAbilities: []game.StaticAbility{
				game.DevoidStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text:    "Fanged Flames deals 4 damage to target creature or planeswalker. If that creature or planeswalker would die this turn, exile it instead.",
				Targets: []game.TargetSpec{creatureOrPlaneswalkerTarget()},
				Sequence: []game.Instruction{
					{Primitive: game.Damage{
						Amount:    game.Fixed(4),
						Recipient: game.ObjectDamageRecipient(game.TargetPermanentReference(0)),
					}},
					{Primitive: game.CreateReplacement{
						Object:   game.TargetPermanentReference(0),
						Duration: game.DurationThisTurn,
						Replacement: &game.ReplacementEffect{
							Description:   "Fanged Flames death exile",
							MatchEvent:    game.EventZoneChanged,
							MatchFromZone: true,
							FromZone:      zone.Battlefield,
							MatchToZone:   true,
							ToZone:        zone.Graveyard,
							ReplaceToZone: zone.Exile,
						},
					}},
				},
			}.Ability()),
		},
	}
}
