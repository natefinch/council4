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

const kinsbaileAspirantOracleID = "845d80ee-1cd5-437a-90a5-40dcc657d3aa"

const (
	kinsbaileAspirantOracleText = "As an additional cost to cast this spell, behold a Kithkin or pay {2}. (To behold a Kithkin, choose a Kithkin you control or reveal a Kithkin card from your hand.)\nWhenever another creature you control enters, this creature gets +1/+1 until end of turn."
	kinsbaileAspirantBeholdText = "Whenever another creature you control enters, this creature gets +1/+1 until end of turn."
)

var KinsbaileAspirant = cardset.Entry{
	OracleID: kinsbaileAspirantOracleID,
	Name:     "Kinsbaile Aspirant",
	Verification: "mtg/rules/kinsbaile_aspirant_test.go: " +
		"TestKinsbaileAspirantBeholdsOrPaysAndGrowsWhenAnotherCreatureEnters",
	New: newKinsbaileAspirant,
}

func newKinsbaileAspirant() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Kinsbaile Aspirant",
			ManaCost:   opt.Val(cost.Mana{cost.W}),
			OracleText: kinsbaileAspirantOracleText,
			AdditionalCostChoices: []cost.AdditionalChoice{{
				Options: []cost.AdditionalChoiceOption{
					{
						Label: "Choose a Kithkin you control",
						Costs: []cost.Additional{{
							Kind:        cost.AdditionalChoosePermanent,
							Text:        "Choose a Kithkin you control",
							SubtypesAny: cost.SubtypeSet{types.Kithkin},
						}},
					},
					{
						Label: "Reveal a Kithkin card",
						Costs: []cost.Additional{{
							Kind:        cost.AdditionalReveal,
							Text:        "Reveal a Kithkin card from your hand",
							Source:      zone.Hand,
							SubtypesAny: cost.SubtypeSet{types.Kithkin},
						}},
					},
					{
						Label: "Pay {2}",
						Mana:  cost.Mana{cost.O(2)},
					},
				},
			}},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Kithkin, types.Citizen},
			Colors:    []color.Color{color.White},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 1}),
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: kinsbaileAspirantBeholdText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:       game.EventPermanentEnteredBattlefield,
						Controller:  game.TriggerControllerYou,
						ExcludeSelf: true,
						SubjectSelection: game.Selection{
							RequiredTypes: []types.Card{types.Creature},
						},
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.ModifyPT{
						Object:         game.SourcePermanentReference(),
						PowerDelta:     game.Fixed(1),
						ToughnessDelta: game.Fixed(1),
						Duration:       game.DurationUntilEndOfTurn,
					},
				}}}.Ability(),
			}},
		},
	}
}
