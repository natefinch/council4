package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	darkTutelageOracleID  = "0c6ce7c9-316b-4171-a8fa-ca26af1eecb7"
	darkConfidantOracleID = "2068185c-1b50-47d0-aa3f-bf505d199428"
	darkstarAugurOracleID = "67d2a021-a042-4e5f-b6e4-39cb35514794"

	upkeepRevealLifeLossText = "At the beginning of your upkeep, reveal the top card of your library and put that card into your hand. You lose life equal to its mana value."
)

var (
	darkTutelageUpkeep  = game.ProgramReference{ID: darkTutelageOracleID + "/trigger/0", Version: "1"}
	darkConfidantUpkeep = game.ProgramReference{ID: darkConfidantOracleID + "/trigger/0", Version: "1"}
	darkstarAugurUpkeep = game.ProgramReference{ID: darkstarAugurOracleID + "/trigger/0", Version: "1"}
)

var DarkTutelage = cardset.Entry{
	OracleID: darkTutelageOracleID, Name: "Dark Tutelage", New: newDarkTutelage,
	Verification: "mtg/rules/dark_upkeep_cards_test.go: TestDarkTutelageRevealsSplitCardAndLosesCombinedManaValue",
	Programs:     []cardprogram.Program{{Reference: darkTutelageUpkeep, Resolve: resolveUpkeepRevealLifeLoss}},
}

var DarkConfidant = cardset.Entry{
	OracleID: darkConfidantOracleID, Name: "Dark Confidant", New: newDarkConfidant,
	Verification: "mtg/rules/dark_upkeep_cards_test.go: TestDarkConfidantRevealsSplitCardAndLosesCombinedManaValue",
	Programs:     []cardprogram.Program{{Reference: darkConfidantUpkeep, Resolve: resolveUpkeepRevealLifeLoss}},
}

var DarkstarAugur = cardset.Entry{
	OracleID: darkstarAugurOracleID, Name: "Darkstar Augur", New: newDarkstarAugur,
	Verification: "mtg/rules/dark_upkeep_cards_test.go: TestDarkstarAugurOffspringCopyTriggersUpkeep",
	Programs:     []cardprogram.Program{{Reference: darkstarAugurUpkeep, Resolve: resolveUpkeepRevealLifeLoss}},
}

func newDarkTutelage() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name: "Dark Tutelage", OracleText: upkeepRevealLifeLossText,
			ManaCost: opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:    []types.Card{types.Enchantment}, Colors: []color.Color{color.Black},
			TriggeredAbilities: []game.TriggeredAbility{upkeepRevealTrigger(darkTutelageUpkeep)},
		},
	}
}

func newDarkConfidant() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name: "Dark Confidant", OracleText: upkeepRevealLifeLossText,
			ManaCost: opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:    []types.Card{types.Creature}, Subtypes: []types.Sub{types.Human, types.Wizard},
			Colors: []color.Color{color.Black}, Power: opt.Val(game.PT{Value: 2}),
			Toughness:          opt.Val(game.PT{Value: 1}),
			TriggeredAbilities: []game.TriggeredAbility{upkeepRevealTrigger(darkConfidantUpkeep)},
		},
	}
}

func newDarkstarAugur() *game.CardDef {
	text := "Offspring {B} (You may pay an additional {B} as you cast this spell. If you do, when this creature enters, create a 1/1 token copy of it.)\nFlying\n" + upkeepRevealLifeLossText
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name: "Darkstar Augur", OracleText: text,
			ManaCost: opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:    []types.Card{types.Creature}, Subtypes: []types.Sub{types.Bat, types.Warlock},
			Colors: []color.Color{color.Black}, Power: opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{
				game.OffspringStaticAbility(cost.Mana{cost.B}), game.FlyingStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				game.OffspringEnterTriggeredAbility(), upkeepRevealTrigger(darkstarAugurUpkeep),
			},
		},
	}
}

func upkeepRevealTrigger(program game.ProgramReference) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: upkeepRevealLifeLossText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerAt,
			Pattern: game.TriggerPattern{
				Event: game.EventBeginningOfStep, Controller: game.TriggerControllerYou, Step: game.StepUpkeep,
			},
		},
		Content: game.Mode{Text: upkeepRevealLifeLossText, Program: program}.Ability(),
	}
}

func resolveUpkeepRevealLifeLoss(ctx cardprogram.Context) error {
	revealed, err := ctx.Execute(game.Reveal{
		Player: game.ControllerReference(), Amount: game.Fixed(1), PublishLinked: "revealed",
	})
	if err != nil || len(revealed.Cards) == 0 {
		return err
	}
	manaValue := revealed.Cards[0].Info.ManaValue
	if _, err := ctx.MoveCards(cardprogram.CardPlacement{Cards: revealed.Cards, Destination: zone.Hand}); err != nil {
		return err
	}
	_, err = ctx.Execute(game.LoseLife{Player: game.ControllerReference(), Amount: game.Fixed(manaValue)})
	return err
}
