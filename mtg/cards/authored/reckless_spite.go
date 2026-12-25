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

var recklessSpiteProgram = game.ProgramReference{
	ID:      "a684df3a-5441-4daa-86d1-c47a91b35e6a/spell/0",
	Version: "1",
}

var RecklessSpite = cardset.Entry{
	OracleID: "a684df3a-5441-4daa-86d1-c47a91b35e6a",
	Name:     "Reckless Spite",
	New:      newRecklessSpite,
	Programs: []cardprogram.Program{{Reference: recklessSpiteProgram, Resolve: resolveRecklessSpite}},
	Verification: "mtg/rules/reckless_spite_test.go: TestRecklessSpiteDestroysTwoTargetNonblackCreaturesAndLosesFiveLife; " +
		"CR 2026-11-06 105.2, 115.1a/3, 304.1, 601.2c/f-h, 608.2b-c, 701.8a-c, 119.3/6",
}

func newRecklessSpite() *game.CardDef {
	const text = "Destroy two target nonblack creatures. You lose 5 life."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Reckless Spite",
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B, cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.Mode{
				Text:    text,
				Program: recklessSpiteProgram,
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

func resolveRecklessSpite(ctx cardprogram.Context) error {
	if _, err := ctx.Destroy(game.Destroy{Object: game.AllTargetPermanentsReference(0)}); err != nil {
		return err
	}
	_, err := ctx.Execute(game.LoseLife{
		Amount: game.Fixed(5),
		Player: game.ControllerReference(),
	})
	return err
}
