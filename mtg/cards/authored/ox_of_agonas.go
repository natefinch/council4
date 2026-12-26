package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const oxOfAgonasOracleID = "22113051-c971-4108-953b-95356d21323a"

const oxOfAgonasTriggerText = "When this creature enters, discard your hand, then draw three cards."

const oxOfAgonasText = oxOfAgonasTriggerText + "\n" +
	"Escape—{R}{R}, Exile eight other cards from your graveyard. " +
	"(You may cast this card from your graveyard for its escape cost.)\n" +
	"This creature escapes with a +1/+1 counter on it."

var OxOfAgonas = cardset.Entry{
	OracleID:     oxOfAgonasOracleID,
	Name:         "Ox of Agonas",
	New:          newOxOfAgonas,
	Verification: "mtg/rules/ox_of_agonas_test.go: TestOxOfAgonasOwnText/Ox_of_Agonas",
}

func newOxOfAgonas() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Ox of Agonas",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.R, cost.R}),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Ox},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: oxOfAgonasText,
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: game.SimpleKeywords(game.Escape),
			}},
			AlternativeCosts: []cost.Alternative{{
				Label:    "Escape",
				Mechanic: cost.AlternativeMechanicEscape,
				ManaCost: opt.Val(cost.Mana{cost.R, cost.R}),
				AdditionalCosts: []cost.Additional{{
					Kind:          cost.AdditionalExile,
					Text:          "Exile eight other cards from your graveyard",
					Source:        zone.Graveyard,
					Amount:        8,
					ExcludeSource: true,
				}},
			}},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: oxOfAgonasTriggerText,
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
					Event:  game.EventPermanentEnteredBattlefield,
					Source: game.TriggerSourceSelf,
				}},
				Content: game.Mode{Sequence: []game.Instruction{
					{Primitive: game.Discard{Player: game.ControllerReference(), EntireHand: true}},
					{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(3)}},
				}}.Ability(),
			}},
			ReplacementAbilities: []game.ReplacementAbility{game.EntersWithCountersIfReplacement(
				"This creature escapes with a +1/+1 counter on it.",
				&game.Condition{EventPermanentWasEscaped: true},
				game.CounterPlacement{Kind: counter.PlusOnePlusOne, Amount: 1},
			)},
		},
	}
}
