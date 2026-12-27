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
	ruhamDjinnOracleID = "16ad3b64-a87f-47e8-8e7b-b97bf084a3d2"
	ruhamDjinnText     = "This creature gets -2/-2 as long as white is the most common color among all permanents or is tied for most common."

	gohamDjinnOracleID      = "e9db02fb-78e2-44b3-9e1b-ef0148234337"
	gohamDjinnRegenerate    = "{1}{B}: Regenerate this creature."
	gohamDjinnDominanceText = "This creature gets -2/-2 as long as black is the most common color among all permanents or is tied for most common."

	halamDjinnOracleID = "fb85d8d1-6938-48bf-9a6d-d4616b05b4f6"
	halamDjinnText     = "This creature gets -2/-2 as long as red is the most common color among all permanents or is tied for most common."

	sulamDjinnOracleID  = "01e311d2-8fe6-4e64-9575-3ef266985f0b"
	sulamDjinnDominance = "This creature gets -2/-2 as long as green is the most common color among all permanents or is tied for most common."
)

var RuhamDjinn = cardset.Entry{
	OracleID: ruhamDjinnOracleID,
	Name:     "Ruham Djinn",
	Verification: "mtg/rules/ruham_djinn_test.go: " +
		"TestRuhamDjinnFirstStrikeWhenWhiteTiedForMostCommon; printing a46c7718-1ecc-418c-b213-13be9de5cb7f",
	New: newRuhamDjinn,
}

func newRuhamDjinn() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Ruham Djinn",
			OracleText: "First strike\n" + ruhamDjinnText,
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Djinn},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				game.FirstStrikeStaticBody,
				djinnColorDominanceAbility(ruhamDjinnText, color.White),
			},
		},
	}
}

var GohamDjinn = cardset.Entry{
	OracleID: gohamDjinnOracleID,
	Name:     "Goham Djinn",
	Verification: "mtg/rules/goham_djinn_test.go: " +
		"TestGohamDjinnPaysToRegenerateWhileBlackIsTied; printing d67796c7-4d93-4c50-8839-bb69e075bc42",
	New: newGohamDjinn,
}

func newGohamDjinn() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Goham Djinn",
			OracleText: gohamDjinnRegenerate + "\n" + gohamDjinnDominanceText,
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Djinn},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:           gohamDjinnRegenerate,
				ManaCost:       opt.Val(cost.Mana{cost.O(1), cost.B}),
				ZoneOfFunction: zone.Battlefield,
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.Regenerate{Object: game.SourcePermanentReference()},
				}}}.Ability(),
			}},
			StaticAbilities: []game.StaticAbility{
				djinnColorDominanceAbility(gohamDjinnDominanceText, color.Black),
			},
		},
	}
}

var HalamDjinn = cardset.Entry{
	OracleID: halamDjinnOracleID,
	Name:     "Halam Djinn",
	Verification: "mtg/rules/halam_djinn_test.go: " +
		"TestHalamDjinnHasteAttacksWhileRedTiedForMostCommon; printing 369ade1f-e909-47ae-bb01-19588269ad8f",
	New: newHalamDjinn,
}

func newHalamDjinn() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Halam Djinn",
			OracleText: "Haste\n" + halamDjinnText,
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Djinn},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 6}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				game.HasteStaticBody,
				djinnColorDominanceAbility(halamDjinnText, color.Red),
			},
		},
	}
}

var SulamDjinn = cardset.Entry{
	OracleID: sulamDjinnOracleID,
	Name:     "Sulam Djinn",
	Verification: "mtg/rules/sulam_djinn_test.go: " +
		"TestSulamDjinnMostCommonPermanentColor; printing 7aeab16f-e104-47e7-81c7-b6e0123120d7; " +
		"CR 2026-11-06 105.1-3, 110.1, 604.1-2, 611.3a-b, 613.1e, 613.4c, 702.26b",
	New: newSulamDjinn,
}

func newSulamDjinn() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Sulam Djinn",
			OracleText: "Trample\n" + sulamDjinnDominance,
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Djinn},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 6}),
			Toughness:  opt.Val(game.PT{Value: 6}),
			StaticAbilities: []game.StaticAbility{
				game.TrampleStaticBody,
				djinnColorDominanceAbility(sulamDjinnDominance, color.Green),
			},
		},
	}
}

func djinnColorDominanceAbility(text string, dominantColor color.Color) game.StaticAbility {
	return game.StaticAbility{
		Text: text,
		Condition: opt.Val(game.Condition{
			MostCommonPermanentColor: opt.Val(dominantColor),
		}),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer: game.LayerPowerToughnessModify, AffectedSource: true,
			PowerDelta: -2, ToughnessDelta: -2,
		}},
	}
}
