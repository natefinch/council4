package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	balustradeWurmOracleID     = "2dd32fec-5bc3-4cc0-a9b4-814229a64914"
	resurrectedCultistOracleID = "8b6d37a7-a88e-45dd-b45e-642a44caaf05"

	balustradeWurmOracleText = "This spell can't be countered.\nTrample, haste\nDelirium — {2}{G}{G}: Return this card from your graveyard to the battlefield with a finality counter on it. Activate only if there are four or more card types among cards in your graveyard and only as a sorcery."
	balustradeWurmDelirium   = "Delirium — {2}{G}{G}: Return this card from your graveyard to the battlefield with a finality counter on it. Activate only if there are four or more card types among cards in your graveyard and only as a sorcery."

	resurrectedCultistOracleText = "Delirium — {2}{B}{B}: Return this card from your graveyard to the battlefield with a finality counter on it. Activate only if there are four or more card types among cards in your graveyard and only as a sorcery. (If a creature with a finality counter on it would die, exile it instead.)"
	resurrectedCultistDelirium   = "Delirium — {2}{B}{B}: Return this card from your graveyard to the battlefield with a finality counter on it. Activate only if there are four or more card types among cards in your graveyard and only as a sorcery."

	deliriumFourTypesText = "if there are four or more card types among cards in your graveyard"
)

var (
	BalustradeWurmDeliriumProgram = game.ProgramReference{
		ID: balustradeWurmOracleID + "/delirium/0", Version: "1",
	}
	ResurrectedCultistDeliriumProgram = game.ProgramReference{
		ID: resurrectedCultistOracleID + "/delirium/0", Version: "1",
	}

	BalustradeWurm = cardset.Entry{
		OracleID: balustradeWurmOracleID,
		Name:     "Balustrade Wurm",
		New:      newBalustradeWurm,
		Programs: []cardprogram.Program{{
			Reference: BalustradeWurmDeliriumProgram,
			Resolve:   resolveDeliriumReturn,
		}},
		Verification: "mtg/rules/delirium_returners_test.go: TestBalustradeWurmDeliriumReturnsWithFinality",
	}
	ResurrectedCultist = cardset.Entry{
		OracleID: resurrectedCultistOracleID,
		Name:     "Resurrected Cultist",
		New:      newResurrectedCultist,
		Programs: []cardprogram.Program{{
			Reference: ResurrectedCultistDeliriumProgram,
			Resolve:   resolveDeliriumReturn,
		}},
		Verification: "mtg/rules/delirium_returners_test.go: TestResurrectedCultistDeliriumReturnsWithFinality",
	}
)

func newBalustradeWurm() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Balustrade Wurm",
			OracleText: balustradeWurmOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G, cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Wurm},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				game.CantBeCounteredStaticBody,
				game.TrampleStaticBody,
				game.HasteStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				deliriumReturnAbility(
					balustradeWurmDelirium,
					cost.Mana{cost.O(2), cost.G, cost.G},
					BalustradeWurmDeliriumProgram,
				),
			},
		},
	}
}

func newResurrectedCultist() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Resurrected Cultist",
			OracleText: resurrectedCultistOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Cleric},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			ActivatedAbilities: []game.ActivatedAbility{
				deliriumReturnAbility(
					resurrectedCultistDelirium,
					cost.Mana{cost.O(2), cost.B, cost.B},
					ResurrectedCultistDeliriumProgram,
				),
			},
		},
	}
}

func deliriumReturnAbility(text string, manaCost cost.Mana, program game.ProgramReference) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:           text,
		ManaCost:       opt.Val(manaCost),
		ZoneOfFunction: zone.Graveyard,
		Timing:         game.SorceryOnly,
		ActivationCondition: opt.Val(game.Condition{
			Text: deliriumFourTypesText,
			Aggregates: []game.AggregateComparison{{
				Aggregate: game.AggregateControllerGraveyardCardTypeCount,
				Op:        compare.GreaterOrEqual,
				Value:     4,
			}},
		}),
		Content: game.Mode{Text: text, Program: program}.Ability(),
	}
}

func resolveDeliriumReturn(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.PutOnBattlefield{
		Source: game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceSource}),
		EntryCounters: []game.CounterPlacement{{
			Kind:   counter.Finality,
			Amount: 1,
		}},
	})
	return err
}
