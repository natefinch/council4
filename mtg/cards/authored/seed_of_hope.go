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

const seedOfHopeMilled game.LinkedKey = "seed-of-hope-milled"

var SeedOfHopeProgram = game.ProgramReference{
	ID:      "863d6607-912b-4186-9874-87d5473ec481/spell/0",
	Version: "1",
}

var SeedOfHope = cardset.Entry{
	OracleID: "863d6607-912b-4186-9874-87d5473ec481",
	Name:     "Seed of Hope",
	New:      newSeedOfHope,
	Programs: []cardprogram.Program{{
		Reference: SeedOfHopeProgram,
		Resolve:   resolveSeedOfHope,
	}},
	Verification: "mtg/rules/seed_of_hope_test.go: TestAuthoredSeedOfHopeScenario/Seed_of_Hope",
}

func newSeedOfHope() *game.CardDef {
	const oracleText = "Mill two cards. You may put a permanent card from among the milled cards into your hand. You gain 2 life. (To mill two cards, put the top two cards of your library into your graveyard.)"
	const spellText = "Mill two cards. You may put a permanent card from among the milled cards into your hand. You gain 2 life."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:         "Seed of Hope",
			OracleText:   oracleText,
			ManaCost:     opt.Val(cost.Mana{cost.G}),
			Types:        []types.Card{types.Instant},
			Colors:       []color.Color{color.Green},
			SpellAbility: opt.Val(game.Mode{Text: spellText, Program: SeedOfHopeProgram}.Ability()),
		},
	}
}

func resolveSeedOfHope(ctx cardprogram.Context) error {
	if _, err := ctx.Execute(game.MoveTopOfLibrary{
		Player:        game.ControllerReference(),
		Amount:        game.Fixed(2),
		Destination:   zone.Graveyard,
		PublishLinked: seedOfHopeMilled,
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
		Riders:      game.ChooseRiders{FromLinked: seedOfHopeMilled},
	}); err != nil {
		return err
	}
	_, err := ctx.Execute(game.GainLife{
		Amount: game.Fixed(2),
		Player: game.ControllerReference(),
	})
	return err
}
