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

const silvergillMentorOracleID = "dcf07f38-422f-46c3-aee9-50540b9c9115"

const (
	silvergillMentorOracleText = "As an additional cost to cast this spell, behold a Merfolk or pay {2}. (To behold a Merfolk, choose a Merfolk you control or reveal a Merfolk card from your hand.)\nWhen this creature enters, create a 1/1 white and blue Merfolk creature token."
	silvergillMentorEntryText  = "When this creature enters, create a 1/1 white and blue Merfolk creature token."
)

var SilvergillMentor = cardset.Entry{
	OracleID: silvergillMentorOracleID,
	Name:     "Silvergill Mentor",
	Verification: "mtg/rules/silvergill_mentor_test.go: " +
		"TestSilvergillMentorBeholdsMerfolkAndCreatesToken",
	New: newSilvergillMentor,
}

func newSilvergillMentor() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Silvergill Mentor",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			OracleText: silvergillMentorOracleText,
			AdditionalCostChoices: []cost.AdditionalChoice{{
				Options: []cost.AdditionalChoiceOption{
					{
						Label: "Choose a Merfolk you control",
						Costs: []cost.Additional{{
							Kind:        cost.AdditionalChoosePermanent,
							Text:        "Choose a Merfolk you control",
							SubtypesAny: cost.SubtypeSet{types.Merfolk},
						}},
					},
					{
						Label: "Reveal a Merfolk card",
						Costs: []cost.Additional{{
							Kind:        cost.AdditionalReveal,
							Text:        "Reveal a Merfolk card from your hand",
							Source:      zone.Hand,
							SubtypesAny: cost.SubtypeSet{types.Merfolk},
						}},
					},
					{
						Label: "Pay {2}",
						Mana:  cost.Mana{cost.O(2)},
					},
				},
			}},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Merfolk, types.Wizard},
			Colors:    []color.Color{color.Blue},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 1}),
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: silvergillMentorEntryText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.CreateToken{
						Amount: game.Fixed(1),
						Source: game.TokenDef(silvergillMentorMerfolkToken),
					},
				}}}.Ability(),
			}},
		},
	}
}

var silvergillMentorMerfolkToken = &game.CardDef{
	ColorIdentity: color.NewIdentity(color.White, color.Blue),
	CardFace: game.CardFace{
		Name:      "Merfolk",
		Colors:    []color.Color{color.White, color.Blue},
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Merfolk},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	},
}
