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

var doublecastProgram = game.ProgramReference{ID: "946675f5-8998-4f1b-934b-85ffe6e2f002/spell/0", Version: "1"}

var Doublecast = cardset.Entry{
	OracleID:     "946675f5-8998-4f1b-934b-85ffe6e2f002",
	Name:         "Doublecast",
	New:          newDoublecast,
	Programs:     []cardprogram.Program{{Reference: doublecastProgram, Resolve: resolveDoublecast}},
	Verification: "mtg/rules/doublecast_test.go: TestDoublecastNextSpellCopy/Doublecast",
}

const doublecastText = "When you next cast an instant or sorcery spell this turn, copy that spell. You may choose new targets for the copy."

func newDoublecast() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:         "Doublecast",
			ManaCost:     opt.Val(cost.Mana{cost.R, cost.R}),
			Types:        []types.Card{types.Sorcery},
			Colors:       []color.Color{color.Red},
			OracleText:   doublecastText,
			SpellAbility: opt.Val(game.Mode{Text: doublecastText, Program: doublecastProgram}.Ability()),
		},
	}
}

func resolveDoublecast(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
		Text: doublecastText,
		EventPattern: opt.Val(game.TriggerPattern{
			Event:         game.EventSpellCast,
			Controller:    game.TriggerControllerYou,
			CardSelection: game.Selection{RequiredTypesAny: []types.Card{types.Instant, types.Sorcery}},
		}),
		OneShot: true,
		Window:  game.DelayedWindowThisTurn,
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.CopyStackObject{
				Object:              game.EventStackObjectReference(),
				MayChooseNewTargets: true,
				UseTriggerSpellLKI:  true,
			},
		}}}.Ability(),
	}})
	return err
}
