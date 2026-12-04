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

const causticExhaleOracleID = "c4023e1f-26e3-4225-98d0-3d33f6654616"

const (
	causticExhaleOracleText = "As an additional cost to cast this spell, behold a Dragon or pay {1}. (To behold a Dragon, choose a Dragon you control or reveal a Dragon card from your hand.)\nTarget creature gets -3/-3 until end of turn."
	causticExhaleEffectText = "Target creature gets -3/-3 until end of turn."
)

var CausticExhale = cardset.Entry{
	OracleID: causticExhaleOracleID,
	Name:     "Caustic Exhale",
	Verification: "mtg/rules/caustic_exhale_test.go: " +
		"TestCausticExhaleChoosesDragonAndGivesTargetCreatureMinusThreeMinusThree",
	New: newCausticExhale,
}

func newCausticExhale() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Caustic Exhale",
			ManaCost:   opt.Val(cost.Mana{cost.B}),
			OracleText: causticExhaleOracleText,
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			AdditionalCostChoices: []cost.AdditionalChoice{{
				Options: []cost.AdditionalChoiceOption{
					{
						Label: "Choose a Dragon you control",
						Costs: []cost.Additional{{
							Kind:        cost.AdditionalChoosePermanent,
							Text:        "Choose a Dragon you control",
							SubtypesAny: cost.SubtypeSet{types.Dragon},
						}},
					},
					{
						Label: "Reveal a Dragon card",
						Costs: []cost.Additional{{
							Kind:        cost.AdditionalReveal,
							Text:        "Reveal a Dragon card from your hand",
							Source:      zone.Hand,
							SubtypesAny: cost.SubtypeSet{types.Dragon},
						}},
					},
					{
						Label: "Pay {1}",
						Mana:  cost.Mana{cost.O(1)},
					},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    causticExhaleEffectText,
				Targets: []game.TargetSpec{creatureTarget()},
				Sequence: []game.Instruction{{
					Primitive: game.ModifyPT{
						Object:         game.TargetPermanentReference(0),
						PowerDelta:     game.Fixed(-3),
						ToughnessDelta: game.Fixed(-3),
						Duration:       game.DurationUntilEndOfTurn,
					},
				}},
			}.Ability()),
		},
	}
}
