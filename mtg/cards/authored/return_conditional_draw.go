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
	geistwaveOracleID       = "14d5ed90-0aa7-48f0-9017-83912b9e89d1"
	boomerangBasicsOracleID = "acd881eb-f3b4-4174-9fc2-e3c7c213886b"
	returnConditionalText   = "Return target nonland permanent to its owner's hand. If you controlled that permanent, draw a card."
)

var (
	geistwaveSpellProgram = game.ProgramReference{
		ID:      geistwaveOracleID + "/spell/0",
		Version: "1",
	}
	boomerangBasicsSpellProgram = game.ProgramReference{
		ID:      boomerangBasicsOracleID + "/spell/0",
		Version: "1",
	}
)

var Geistwave = cardset.Entry{
	OracleID: geistwaveOracleID,
	Name:     "Geistwave",
	New:      newGeistwave,
	Programs: []cardprogram.Program{{
		Reference: geistwaveSpellProgram,
		Resolve:   resolveReturnConditionalDraw,
	}},
	Verification: "mtg/rules/return_conditional_draw_test.go: TestReturnConditionalDrawCards/Geistwave",
}

var BoomerangBasics = cardset.Entry{
	OracleID: boomerangBasicsOracleID,
	Name:     "Boomerang Basics",
	New:      newBoomerangBasics,
	Programs: []cardprogram.Program{{
		Reference: boomerangBasicsSpellProgram,
		Resolve:   resolveReturnConditionalDraw,
	}},
	Verification: "mtg/rules/return_conditional_draw_test.go: TestReturnConditionalDrawCards/Boomerang_Basics",
}

func newGeistwave() *game.CardDef {
	return returnConditionalDrawSpell(
		"Geistwave",
		cost.Mana{cost.O(1), cost.U},
		types.Instant,
		nil,
		geistwaveSpellProgram,
	)
}

func newBoomerangBasics() *game.CardDef {
	return returnConditionalDrawSpell(
		"Boomerang Basics",
		cost.Mana{cost.U},
		types.Sorcery,
		[]types.Sub{types.Lesson},
		boomerangBasicsSpellProgram,
	)
}

func returnConditionalDrawSpell(
	name string,
	manaCost cost.Mana,
	spellType types.Card,
	subtypes []types.Sub,
	program game.ProgramReference,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: returnConditionalText,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{spellType},
			Subtypes:   subtypes,
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: returnConditionalText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target nonland permanent",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						ExcludedTypes: []types.Card{types.Land},
					}),
				}},
				Program: program,
			}.Ability()),
		},
	}
}

func resolveReturnConditionalDraw(ctx cardprogram.Context) error {
	target := game.TargetPermanentReference(0)
	controller, available, err := ctx.View().Player(game.ObjectControllerReference(target))
	if err != nil {
		return err
	}
	if !available {
		return nil
	}
	draw := controller == ctx.View().Source().Controller

	if _, err := ctx.Execute(game.MovePermanent{
		Object:      target,
		Destination: zone.Hand,
	}); err != nil {
		return err
	}
	if !draw {
		return nil
	}
	_, err = ctx.Execute(game.Draw{
		Player: game.ControllerReference(),
		Amount: game.Fixed(1),
	})
	return err
}
