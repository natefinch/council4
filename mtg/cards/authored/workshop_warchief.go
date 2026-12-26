package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	tokenR "github.com/natefinch/council4/mtg/cards/tokens/r"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	workshopWarchiefOracleID   = "0695af85-7405-4512-bb97-42517a532ada"
	workshopWarchiefEntersText = "When this creature enters, you gain 3 life."
	workshopWarchiefDiesText   = "When this creature dies, create a 4/4 green Rhino Warrior creature token."
	workshopWarchiefOracleText = `Trample
When this creature enters, you gain 3 life.
When this creature dies, create a 4/4 green Rhino Warrior creature token.
Blitz {4}{G}{G} (If you cast this spell for its blitz cost, it gains haste and "When this creature dies, draw a card." Sacrifice it at the beginning of the next end step.)`
)

var WorkshopWarchief = cardset.Entry{
	OracleID: workshopWarchiefOracleID,
	Name:     "Workshop Warchief",
	New:      newWorkshopWarchief,
	Verification: "mtg/rules/workshop_warchief_test.go: " +
		"TestWorkshopWarchiefBlitzTramplesAndDiesForTokenAndCard",
}

func newWorkshopWarchief() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:             "Workshop Warchief",
			ManaCost:         opt.Val(cost.Mana{cost.O(3), cost.G, cost.G}),
			AlternativeCosts: []cost.Alternative{cost.BlitzAlternative(cost.Mana{cost.O(4), cost.G, cost.G})},
			Types:            []types.Card{types.Creature},
			Subtypes:         []types.Sub{types.Rhino, types.Warrior},
			Colors:           []color.Color{color.Green},
			Power:            opt.Val(game.PT{Value: 5}),
			Toughness:        opt.Val(game.PT{Value: 3}),
			OracleText:       workshopWarchiefOracleText,
			TriggeredAbilities: []game.TriggeredAbility{
				{
					Text: workshopWarchiefEntersText,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhen,
						Pattern: game.TriggerPattern{
							Event:  game.EventPermanentEnteredBattlefield,
							Source: game.TriggerSourceSelf,
						},
					},
					Content: game.Mode{
						Text: workshopWarchiefEntersText,
						Sequence: []game.Instruction{{Primitive: game.GainLife{
							Player: game.ControllerReference(),
							Amount: game.Fixed(3),
						}}},
					}.Ability(),
				},
				{
					Text: workshopWarchiefDiesText,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhen,
						Pattern: game.TriggerPattern{
							Event:  game.EventPermanentDied,
							Source: game.TriggerSourceSelf,
							SubjectSelection: game.Selection{
								RequiredTypes: []types.Card{types.Creature},
							},
						},
					},
					Content: game.Mode{
						Text: workshopWarchiefDiesText,
						Sequence: []game.Instruction{{Primitive: game.CreateToken{
							Amount: game.Fixed(1),
							Source: game.TokenDef(tokenR.RhinoWarriorTokenb21d35b612504716bc65817f875caf64),
						}}},
					}.Ability(),
				},
			},
			StaticAbilities: []game.StaticAbility{
				game.TrampleStaticBody,
				game.BlitzStaticAbility(),
			},
		},
	}
}
