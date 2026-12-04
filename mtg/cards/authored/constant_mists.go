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
	constantMistsOracleID   = "c850a29e-dc40-4ab6-89f1-d501a1a350d1"
	constantMistsOracleText = "Buyback—Sacrifice a land. (You may sacrifice a land in addition to any other costs as you cast this spell. If you do, put this card into your hand as it resolves.)\nPrevent all combat damage that would be dealt this turn."
)

var constantMistsProgram = game.ProgramReference{
	ID:      constantMistsOracleID + "/spell/0",
	Version: "1",
}

var ConstantMists = cardset.Entry{
	OracleID: constantMistsOracleID,
	Name:     "Constant Mists",
	New:      newConstantMists,
	Programs: []cardprogram.Program{{
		Reference: constantMistsProgram,
		Resolve:   resolveConstantMists,
	}},
	Verification: "mtg/rules/constant_mists_test.go: TestConstantMistsBuybackPreventsAllCombatDamage",
}

func newConstantMists() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Constant Mists",
			OracleText: constantMistsOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Green},
			StaticAbilities: []game.StaticAbility{{
				Text:           "Buyback—Sacrifice a land.",
				ZoneOfFunction: zone.Stack,
				KeywordAbilities: []game.KeywordAbility{game.BuybackKeyword{
					AdditionalCosts: []cost.Additional{{
						Kind:               cost.AdditionalSacrifice,
						Text:               "Sacrifice a land",
						Amount:             1,
						MatchPermanentType: true,
						PermanentType:      types.Land,
					}},
				}},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    "Prevent all combat damage that would be dealt this turn.",
				Program: constantMistsProgram,
			}.Ability()),
		},
	}
}

func resolveConstantMists(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.PreventDamage{
		All:        true,
		CombatOnly: true,
		Global:     true,
	})
	return err
}
