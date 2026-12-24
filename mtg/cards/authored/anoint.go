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

const anointOracleID = "fcb03c54-5b9a-428d-bbf6-ef8977770c8d"

const anointOracleText = "Buyback {3} (You may pay an additional {3} as you cast this spell. If you do, put this card into your hand as it resolves.)\n" +
	"Prevent the next 3 damage that would be dealt to target creature this turn."

var AnointProgram = game.ProgramReference{
	ID:      anointOracleID + "/spell/0",
	Version: "1",
}

var Anoint = cardset.Entry{
	OracleID: anointOracleID,
	Name:     "Anoint",
	New:      newAnoint,
	Programs: []cardprogram.Program{{Reference: AnointProgram, Resolve: resolveAnoint}},
	Verification: "mtg/rules/anoint_test.go: " +
		"TestAnointBuybackPreventionScenario/Anoint; printing 193af7bd-547b-489b-bf21-6a2873311afc; " +
		"CR 2026-11-06/2026-09-25 §§ 115.1a, 118.8a-b, 601.2b/c/f-h, 608.2b-c, 615.1-7, 702.27a",
}

func newAnoint() *game.CardDef {
	face := game.CardFace{
		Name:            "Anoint",
		OracleText:      anointOracleText,
		ManaCost:        opt.Val(cost.Mana{cost.W}),
		Types:           []types.Card{types.Instant},
		Colors:          []color.Color{color.White},
		StaticAbilities: []game.StaticAbility{buybackStaticWithCost(3)},
	}
	face.SpellAbility = opt.Val(game.Mode{
		Text:    "Prevent the next 3 damage that would be dealt to target creature this turn.",
		Program: AnointProgram,
		Targets: []game.TargetSpec{{
			MinTargets: 1,
			MaxTargets: 1,
			Constraint: "target creature",
			Allow:      game.TargetAllowPermanent,
			Selection: opt.Val(game.Selection{
				RequiredTypes: []types.Card{types.Creature},
			}),
		}},
	}.Ability())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace:      face,
	}
}

func resolveAnoint(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.PreventDamage{
		Amount: game.Fixed(3),
		Object: game.TargetPermanentReference(0),
	})
	return err
}
