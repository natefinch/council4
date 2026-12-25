package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var wickedPactProgram = game.ProgramReference{
	ID:      "39e21a5a-b278-478a-854c-17695c0f6246/spell/0",
	Version: "1",
}

var WickedPact = cardset.Entry{
	OracleID: "39e21a5a-b278-478a-854c-17695c0f6246",
	Name:     "Wicked Pact",
	New:      newWickedPact,
	Programs: []cardprogram.Program{{Reference: wickedPactProgram, Resolve: resolveWickedPact}},
	Verification: "mtg/rules/wicked_pact_test.go: TestWickedPactDestroysTwoTargetNonblackCreaturesAndLosesFiveLife; " +
		"CR 2026-11-06 105.2, 115.1a/3, 307.1, 601.2c/f-h, 608.2b-c, 701.8a-c, 119.3/6",
}

func newWickedPact() *game.CardDef {
	const text = "Destroy two target nonblack creatures. You lose 5 life."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Wicked Pact",
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B, cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.Mode{
				Text:    text,
				Program: wickedPactProgram,
				Targets: []game.TargetSpec{{
					MinTargets: 2,
					MaxTargets: 2,
					Constraint: "nonblack creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes:  []types.Card{types.Creature},
						ExcludedColors: []color.Color{color.Black},
					}),
				}},
			}.Ability()),
		},
	}
}

func resolveWickedPact(ctx cardprogram.Context) error {
	if _, err := ctx.Destroy(game.Destroy{Object: game.AllTargetPermanentsReference(0)}); err != nil {
		return err
	}
	_, err := ctx.Execute(game.LoseLife{
		Amount: game.Fixed(5),
		Player: game.ControllerReference(),
	})
	return err
}
