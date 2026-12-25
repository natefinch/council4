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

var TakeInventory = cardset.Entry{
	OracleID: "925b3d1b-98cd-44f5-8aa0-e2b17df2808a",
	Name:     "Take Inventory",
	New:      newTakeInventory,
	Verification: "mtg/rules/same_name_inventory_test.go: " +
		"TestTakeInventoryDrawsOneThenSameNameGraveyardCount; CR 2026-09-25 " +
		"121.1-2, 201.2a, 307.1, 601.2a/f-h, 608.1, 608.2c/h/m/n",
}

var FranticInventory = cardset.Entry{
	OracleID: "a7865331-4c53-46db-b2d7-7e5cb21b6b9d",
	Name:     "Frantic Inventory",
	New:      newFranticInventory,
	Verification: "mtg/rules/same_name_inventory_test.go: " +
		"TestFranticInventoryDrawsOneThenSameNameGraveyardCount; CR 2026-09-25 " +
		"121.1-2, 201.2a, 304.1, 601.2a/f-h, 608.1, 608.2c/h/m/n",
}

func newTakeInventory() *game.CardDef {
	return newSameNameInventory("Take Inventory", types.Sorcery)
}

func newFranticInventory() *game.CardDef {
	return newSameNameInventory("Frantic Inventory", types.Instant)
}

func newSameNameInventory(name string, cardType types.Card) *game.CardDef {
	text := "Draw a card, then draw cards equal to the number of cards named " + name + " in your graveyard."
	controller := game.ControllerReference()
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{cardType},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Sequence: []game.Instruction{
					{Primitive: game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()}},
					{Primitive: game.Draw{
						Amount: game.Dynamic(game.DynamicAmount{
							Kind:       game.DynamicAmountCountCardsInZone,
							Multiplier: 1,
							Player:     &controller,
							CardZone:   zone.Graveyard,
							Selection:  &game.Selection{Name: name},
						}),
						Player: game.ControllerReference(),
					}},
				},
			}.Ability()),
		},
	}
}
