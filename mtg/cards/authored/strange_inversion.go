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
	strangeInversionOracleID = "540f8779-cf29-4582-8b7f-95ebcae92925"
	strangeInversionText     = "Switch target creature's power and toughness until end of turn."
)

var StrangeInversion = cardset.Entry{
	OracleID: strangeInversionOracleID,
	Name:     "Strange Inversion",
	New:      newStrangeInversion,
	Verification: "mtg/rules/strange_inversion_test.go: " +
		"TestStrangeInversionSwitchesTargetCreaturePowerAndToughnessAndSplicesOntoArcane/Strange_Inversion",
}

func newStrangeInversion() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Strange Inversion",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Instant},
			Subtypes:   []types.Sub{types.Arcane},
			OracleText: strangeInversionText + "\nSplice onto Arcane {1}{R} (As you cast an Arcane spell, you may reveal this card from your hand and pay its splice cost. If you do, add this card's effects to that spell.)",
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{
					game.SpliceKeyword{Cost: cost.Mana{cost.O(1), cost.R}},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: strangeInversionText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypesAny: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.ApplyContinuous{
						Object: opt.Val(game.TargetPermanentReference(0)),
						ContinuousEffects: []game.ContinuousEffect{{
							Layer: game.LayerPowerToughnessSwitch,
						}},
						Duration: game.DurationUntilEndOfTurn,
					},
				}},
			}.Ability()),
		},
	}
}
