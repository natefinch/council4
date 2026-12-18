package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	panaceaOracleID   = "08ee7879-3c9d-43c6-a44e-f81180f938fd"
	panaceaOracleText = "{X}{X}, {T}: Prevent the next X damage that would be dealt to any target this turn."
)

var Panacea = cardset.Entry{
	OracleID: panaceaOracleID,
	Name:     "Panacea",
	New:      newPanacea,
	Verification: "mtg/rules/panacea_test.go: " +
		"TestPanaceaPreventsXDamageToTargetPlayer",
}

func newPanacea() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Panacea",
		OracleText: panaceaOracleText,
		ManaCost:   opt.Val(cost.Mana{cost.O(4)}),
		Types:      []types.Card{types.Artifact},
		ActivatedAbilities: []game.ActivatedAbility{{
			Text:            panaceaOracleText,
			ZoneOfFunction:  zone.Battlefield,
			ManaCost:        opt.Val(cost.Mana{cost.X, cost.X}),
			AdditionalCosts: cost.Tap,
			Content: game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "any target",
					Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
					}),
				}},
				Sequence: []game.Instruction{{Primitive: game.PreventDamage{
					Amount:    game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
					AnyTarget: game.AnyTargetDamageRecipient(0),
				}}},
			}.Ability(),
		}},
	}}
}
