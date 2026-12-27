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

const rapidRescueMilled game.LinkedKey = "rapid-rescue-milled"

var RapidRescueProgram = game.ProgramReference{
	ID:      "de1ad369-5aa3-4c54-8fb1-30b7f1d4d542/spell/0",
	Version: "1",
}

var RapidRescue = cardset.Entry{
	OracleID: "de1ad369-5aa3-4c54-8fb1-30b7f1d4d542",
	Name:     "Rapid Rescue",
	New:      newRapidRescue,
	Programs: []cardprogram.Program{{
		Reference: RapidRescueProgram,
		Resolve:   resolveRapidRescue,
	}},
	Verification: "mtg/rules/rapid_rescue_test.go: TestAuthoredRapidRescueScenario/Rapid_Rescue",
}

func newRapidRescue() *game.CardDef {
	const oracleText = "Mill two cards. You may put a permanent card from among the milled cards into your hand. You gain 2 life. (To mill two cards, put the top two cards of your library into your graveyard.)"
	const spellText = "Mill two cards. You may put a permanent card from among the milled cards into your hand. You gain 2 life."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:         "Rapid Rescue",
			OracleText:   oracleText,
			ManaCost:     opt.Val(cost.Mana{cost.G}),
			Types:        []types.Card{types.Instant},
			Colors:       []color.Color{color.Green},
			SpellAbility: opt.Val(game.Mode{Text: spellText, Program: RapidRescueProgram}.Ability()),
		},
	}
}

func resolveRapidRescue(ctx cardprogram.Context) error {
	if _, err := ctx.Execute(game.MoveTopOfLibrary{
		Player:        game.ControllerReference(),
		Amount:        game.Fixed(2),
		Destination:   zone.Graveyard,
		PublishLinked: rapidRescueMilled,
	}); err != nil {
		return err
	}
	if _, err := ctx.Execute(game.ChooseFromZone{
		Player:      game.ControllerReference(),
		SourceZone:  zone.Graveyard,
		Filter:      game.Selection{RequirePermanentCard: true},
		Quantity:    game.Fixed(1),
		Count:       game.ChooseUpTo,
		Destination: game.ChooseDestination{Zone: zone.Hand},
		Riders:      game.ChooseRiders{FromLinked: rapidRescueMilled},
	}); err != nil {
		return err
	}
	_, err := ctx.Execute(game.GainLife{
		Amount: game.Fixed(2),
		Player: game.ControllerReference(),
	})
	return err
}
