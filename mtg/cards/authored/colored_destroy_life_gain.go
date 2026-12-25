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

const (
	terminalCriticismOracleID = "213b0814-f768-4408-9cb7-6f5960bcbb7a"
	noxiousGraspOracleID      = "b17f4960-9603-4a81-8dc8-e09e8b822357"
)

var (
	terminalCriticismProgram = game.ProgramReference{ID: terminalCriticismOracleID + "/spell/0", Version: "1"}
	noxiousGraspProgram      = game.ProgramReference{ID: noxiousGraspOracleID + "/spell/0", Version: "1"}

	TerminalCriticism = cardset.Entry{
		OracleID:     terminalCriticismOracleID,
		Name:         "Terminal Criticism",
		New:          newTerminalCriticism,
		Programs:     []cardprogram.Program{{Reference: terminalCriticismProgram, Resolve: resolveColorGatedDestroyAndGainLife}},
		Verification: "mtg/rules/colored_destroy_life_gain_test.go: TestColorGatedRemovalSpells/Terminal_Criticism",
	}

	NoxiousGrasp = cardset.Entry{
		OracleID:     noxiousGraspOracleID,
		Name:         "Noxious Grasp",
		New:          newNoxiousGrasp,
		Programs:     []cardprogram.Program{{Reference: noxiousGraspProgram, Resolve: resolveColorGatedDestroyAndGainLife}},
		Verification: "mtg/rules/colored_destroy_life_gain_test.go: TestColorGatedRemovalSpells/Noxious_Grasp",
	}
)

func newTerminalCriticism() *game.CardDef {
	const text = "Destroy target creature or planeswalker that's blue or red. You gain 1 life."
	return newColorGatedDestroyAndGainLife(
		"Terminal Criticism", terminalCriticismProgram, text,
		"creature or planeswalker that's blue or red", []color.Color{color.Blue, color.Red},
	)
}

func newNoxiousGrasp() *game.CardDef {
	const text = "Destroy target creature or planeswalker that's green or white. You gain 1 life."
	return newColorGatedDestroyAndGainLife(
		"Noxious Grasp", noxiousGraspProgram, text,
		"creature or planeswalker that's green or white", []color.Color{color.Green, color.White},
	)
}

func newColorGatedDestroyAndGainLife(name string, program game.ProgramReference, text, constraint string, colors []color.Color) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.Mode{
				Text:    text,
				Program: program,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: constraint,
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker},
						ColorsAny:        colors,
					}),
				}},
			}.Ability()),
		},
	}
}

func resolveColorGatedDestroyAndGainLife(ctx cardprogram.Context) error {
	if _, err := ctx.Destroy(game.Destroy{Object: game.TargetPermanentReference(0)}); err != nil {
		return err
	}
	_, err := ctx.Execute(game.GainLife{
		Amount: game.Fixed(1),
		Player: game.ControllerReference(),
	})
	return err
}
