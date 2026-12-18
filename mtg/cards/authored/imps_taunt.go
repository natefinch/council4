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
	impsTauntOracleID   = "7ebec169-d941-460e-9e3c-ba54b5066b05"
	impsTauntOracleText = "Buyback {3} (You may pay an additional {3} as you cast this spell. If you do, put this card into your hand as it resolves.)\nTarget creature attacks this turn if able."
)

var (
	impsTauntProgram = game.ProgramReference{ID: impsTauntOracleID + "/spell/0", Version: "1"}

	ImpsTaunt = cardset.Entry{
		OracleID: impsTauntOracleID,
		Name:     "Imps' Taunt",
		New:      newImpsTaunt,
		Programs: []cardprogram.Program{{Reference: impsTauntProgram, Resolve: resolveImpsTaunt}},
		Verification: "mtg/rules/imps_taunt_test.go: " +
			"TestImpsTauntScenario/ImpsTaunt",
	}
)

func newImpsTaunt() *game.CardDef {
	face := game.CardFace{
		Name:            "Imps' Taunt",
		OracleText:      impsTauntOracleText,
		ManaCost:        opt.Val(cost.Mana{cost.O(1), cost.B}),
		Types:           []types.Card{types.Instant},
		Colors:          []color.Color{color.Black},
		StaticAbilities: []game.StaticAbility{buybackStaticWithCost(3)},
	}
	face.SpellAbility = opt.Val(game.Mode{
		Text:    "Target creature attacks this turn if able.",
		Program: impsTauntProgram,
		Targets: []game.TargetSpec{{
			MinTargets: 1,
			MaxTargets: 1,
			Constraint: "target creature",
			Allow:      game.TargetAllowPermanent,
			Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
		}},
	}.Ability())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace:      face,
	}
}

func resolveImpsTaunt(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.ApplyRule{
		Object: opt.Val(game.TargetPermanentReference(0)),
		RuleEffects: []game.RuleEffect{{
			Kind: game.RuleEffectMustAttack,
		}},
		Duration: game.DurationUntilEndOfTurn,
	})
	return err
}
