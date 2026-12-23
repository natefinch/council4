package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	nourishingShoalOracleID   = "2aa0e0e5-cb6d-4518-8eff-d29f935486e0"
	sickeningShoalOracleID    = "2da8e9d6-e8a8-46a5-a478-3e81098d2a08"
	blazingShoalOracleID      = "ccba143d-ed9b-4044-bdad-f010a0e38e47"
	nourishingShoalOracleText = "You may exile a green card with mana value X from your hand rather than pay this spell's mana cost.\nYou gain X life."
	sickeningShoalOracleText  = "You may exile a black card with mana value X from your hand rather than pay this spell's mana cost.\nTarget creature gets -X/-X until end of turn."
	blazingShoalOracleText    = "You may exile a red card with mana value X from your hand rather than pay this spell's mana cost.\nTarget creature gets +X/+0 until end of turn."
)

var (
	NourishingShoal = cardset.Entry{
		OracleID:     nourishingShoalOracleID,
		Name:         "Nourishing Shoal",
		New:          newNourishingShoal,
		Verification: "mtg/rules/shoals_test.go: TestNourishingShoalScenario",
	}
	SickeningShoal = cardset.Entry{
		OracleID:     sickeningShoalOracleID,
		Name:         "Sickening Shoal",
		New:          newSickeningShoal,
		Verification: "mtg/rules/shoals_test.go: TestSickeningShoalScenario",
	}
	BlazingShoal = cardset.Entry{
		OracleID:     blazingShoalOracleID,
		Name:         "Blazing Shoal",
		New:          newBlazingShoal,
		Verification: "mtg/rules/shoals_test.go: TestBlazingShoalScenario",
	}
)

func newNourishingShoal() *game.CardDef {
	return newShoal("Nourishing Shoal", nourishingShoalOracleText, color.Green, cost.G, "green", game.Mode{
		Text: "You gain X life.",
		Sequence: []game.Instruction{{
			Primitive: game.GainLife{
				Amount: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
				Player: game.ControllerReference(),
			},
		}},
	})
}

func newSickeningShoal() *game.CardDef {
	minusX := game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX, Multiplier: -1})
	return newShoal("Sickening Shoal", sickeningShoalOracleText, color.Black, cost.B, "black", game.Mode{
		Text:    "Target creature gets -X/-X until end of turn.",
		Targets: []game.TargetSpec{shoalCreatureTarget()},
		Sequence: []game.Instruction{{
			Primitive: game.ModifyPT{
				Object:         game.TargetPermanentReference(0),
				PowerDelta:     minusX,
				ToughnessDelta: minusX,
				Duration:       game.DurationUntilEndOfTurn,
			},
		}},
	})
}

func newBlazingShoal() *game.CardDef {
	return newShoal("Blazing Shoal", blazingShoalOracleText, color.Red, cost.R, "red", game.Mode{
		Text:    "Target creature gets +X/+0 until end of turn.",
		Targets: []game.TargetSpec{shoalCreatureTarget()},
		Sequence: []game.Instruction{{
			Primitive: game.ModifyPT{
				Object:     game.TargetPermanentReference(0),
				PowerDelta: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
				Duration:   game.DurationUntilEndOfTurn,
			},
		}},
	})
}

func newShoal(name, oracleText string, cardColor color.Color, symbol cost.Symbol, colorName string, mode game.Mode) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: oracleText,
			ManaCost:   opt.Val(cost.Mana{cost.X, symbol, symbol}),
			Types:      []types.Card{types.Instant},
			Subtypes:   []types.Sub{"Arcane"},
			Colors:     []color.Color{cardColor},
			AlternativeCosts: []cost.Alternative{{
				Label: "Exile a " + colorName + " card with mana value X",
				AdditionalCosts: []cost.Additional{{
					Kind:             cost.AdditionalExile,
					Source:           zone.Hand,
					Amount:           1,
					ManaValueEqualsX: true,
					MatchCardColor:   true,
					CardColor:        cardColor,
				}},
			}},
			SpellAbility: opt.Val(mode.Ability()),
		},
	}
}

func shoalCreatureTarget() game.TargetSpec {
	return game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "creature",
		Allow:      game.TargetAllowPermanent,
		Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
	}
}
