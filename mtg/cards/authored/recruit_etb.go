package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	tokenH "github.com/natefinch/council4/mtg/cards/tokens/h"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	esgarothGarrisonOracleID  = "84597236-2cfc-4654-b126-a8ee252f4d14"
	longLakeNuisanceOracleID  = "a833fdf1-db0c-4846-8452-d3b2059c2355"
	patientInstructorOracleID = "bddd7e99-ec74-4ca6-9137-155b85695a95"

	recruitDiscardLink  = "recruit-discarded"
	recruitReminderText = "(Draw a card, then discard a card. If you discarded a nonland card, create a 1/1 white Human Soldier creature token.)"
	recruitETBText      = "When this creature enters, recruit. " + recruitReminderText
)

var (
	EsgarothGarrison = cardset.Entry{
		OracleID: esgarothGarrisonOracleID,
		Name:     "Esgaroth Garrison",
		Verification: "mtg/rules/recruit_etb_test.go: " +
			"TestRecruitETBCardsOwnText/Esgaroth_Garrison",
		New: newEsgarothGarrison,
	}
	LongLakeNuisance = cardset.Entry{
		OracleID: longLakeNuisanceOracleID,
		Name:     "Long Lake Nuisance",
		Verification: "mtg/rules/recruit_etb_test.go: " +
			"TestRecruitETBCardsOwnText/Long_Lake_Nuisance",
		New: newLongLakeNuisance,
	}
	PatientInstructor = cardset.Entry{
		OracleID: patientInstructorOracleID,
		Name:     "Patient Instructor",
		Verification: "mtg/rules/recruit_etb_test.go: " +
			"TestRecruitETBCardsOwnText/Patient_Instructor",
		New: newPatientInstructor,
	}
)

func newEsgarothGarrison() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:      "Esgaroth Garrison",
			ManaCost:  opt.Val(cost.Mana{cost.O(4), cost.W}),
			Colors:    []color.Color{color.White},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Human, types.Soldier},
			Power:     opt.Val(game.PT{IsStar: true}),
			Toughness: opt.Val(game.PT{Value: 5}),
			DynamicPower: opt.Val(game.DynamicValue{
				Kind: game.DynamicValueControllerCreatureCount,
			}),
			OracleText: "Esgaroth Garrison's power is equal to the number of creatures you control.\n" +
				recruitETBText,
			TriggeredAbilities: []game.TriggeredAbility{recruitETB()},
		},
	}
}

func newLongLakeNuisance() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Long Lake Nuisance",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Bird},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: "Flying\n" + recruitETBText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{recruitETB()},
		},
	}
}

func newPatientInstructor() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Blue),
		CardFace: game.CardFace{
			Name: "Patient Instructor",
			ManaCost: opt.Val(cost.Mana{
				cost.O(2),
				cost.HybridMana(mana.W, mana.U),
			}),
			Colors:     []color.Color{color.White, color.Blue},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Citizen},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: "Vigilance\n" + recruitETBText,
			StaticAbilities: []game.StaticAbility{
				game.VigilanceStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{recruitETB()},
		},
	}
}

func recruitETB() game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: recruitETBText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:  game.EventPermanentEnteredBattlefield,
				Source: game.TriggerSourceSelf,
			},
		},
		Content: game.Mode{
			Text: recruitETBText,
			Sequence: []game.Instruction{
				{
					Primitive: game.Draw{
						Player: game.ControllerReference(),
						Amount: game.Fixed(1),
					},
				},
				{
					Primitive: game.Discard{
						Player:        game.ControllerReference(),
						Amount:        game.Fixed(1),
						PublishLinked: recruitDiscardLink,
					},
				},
				{
					Primitive: game.CreateToken{
						Amount: game.Fixed(1),
						Source: game.TokenDef(tokenH.HumanSoldierTokena4095286d51b4527b6ce23aa539fc23a),
					},
					CardCondition: opt.Val(game.CardSelection{
						Card: game.CardReference{
							Kind:   game.CardReferenceLinked,
							LinkID: recruitDiscardLink,
						},
						Selection: game.Selection{
							ExcludedTypes: []types.Card{types.Land},
						},
					}),
				},
			},
		}.Ability(),
	}
}
