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
	segmentedKrotiqMegamorphText  = "Megamorph {6}{G}"
	marangRiverSkeletonRegenerate = "{B}: Regenerate this creature."
	marangRiverSkeletonMegamorph  = "Megamorph {3}{B}"
	atarkaEfreetMegamorph         = "Megamorph {2}{R}"
	atarkaEfreetTurnedFaceUp      = "When this creature is turned face up, it deals 1 damage to any target."
	aerieBowmastersMegamorph      = "Megamorph {5}{G}"
)

var SegmentedKrotiq = cardset.Entry{
	OracleID: "05221ba6-53fd-4f45-b8b4-493724f75963",
	Name:     "Segmented Krotiq",
	New:      newSegmentedKrotiq,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Segmented_Krotiq; printing " +
		"dcdbe824-f9c7-4f4d-af92-438b16057d99; Scryfall rulings retrieved " +
		"2026-12-25; CR 2026-11-06 116.2b, 601.2a/f, 702.37a-c/e, " +
		"708.2a, 708.4-8/11, 613.4c",
}

func newSegmentedKrotiq() *game.CardDef {
	const oracleText = segmentedKrotiqMegamorphText + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:      "Segmented Krotiq",
			ManaCost:  opt.Val(cost.Mana{cost.O(5), cost.G}),
			Colors:    []color.Color{color.Green},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Insect},
			Power:     opt.Val(game.PT{Value: 6}),
			Toughness: opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				megamorphStaticAbility(segmentedKrotiqMegamorphText, cost.Mana{cost.O(6), cost.G}),
			},
			OracleText: oracleText,
		},
	}
}

var MarangRiverSkeleton = cardset.Entry{
	OracleID: "0cfbbb26-9e1c-4b79-8b32-dcc05739f5ea",
	Name:     "Marang River Skeleton",
	New:      newMarangRiverSkeleton,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Marang_River_Skeleton; printing " +
		"9497f7e6-2121-44a9-9bd6-258685636b1c; Scryfall rulings retrieved " +
		"2026-12-25; CR 2026-11-06 116.2b, 601.2a/f, 602.2a, 701.19a/c, " +
		"702.37a-c/e, 708.2a, 708.4-8/11",
}

func newMarangRiverSkeleton() *game.CardDef {
	const oracleText = marangRiverSkeletonRegenerate + "\n" +
		marangRiverSkeletonMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:      "Marang River Skeleton",
			ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.B}),
			Colors:    []color.Color{color.Black},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Skeleton},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:           marangRiverSkeletonRegenerate,
				ManaCost:       opt.Val(cost.Mana{cost.B}),
				ZoneOfFunction: zone.Battlefield,
				Content: game.AbilityContent{
					MinModes: 1,
					MaxModes: 1,
					Modes: []game.Mode{{
						Sequence: []game.Instruction{{
							Primitive: game.Regenerate{Object: game.SourcePermanentReference()},
						}},
					}},
				},
			}},
			StaticAbilities: []game.StaticAbility{
				megamorphStaticAbility(marangRiverSkeletonMegamorph, cost.Mana{cost.O(3), cost.B}),
			},
			OracleText: oracleText,
		},
	}
}

var AtarkaEfreet = cardset.Entry{
	OracleID: "177c1f2d-abb9-40ea-afe4-141b08fdeabb",
	Name:     "Atarka Efreet",
	New:      newAtarkaEfreet,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Atarka_Efreet; printing " +
		"b192067c-7cdb-4d3c-95b7-819733e44678; Scryfall rulings retrieved " +
		"2026-12-25; CR 2026-11-06 116.2b, 601.2a/c/f, 603.2a/c, 603.3a/d, " +
		"115.1d/2/4, 120.1/3a, 702.37a-c/e, 708.2a, 708.4-8/11",
}

func newAtarkaEfreet() *game.CardDef {
	const megamorphOracleText = atarkaEfreetMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:      "Atarka Efreet",
			ManaCost:  opt.Val(cost.Mana{cost.O(3), cost.R}),
			Colors:    []color.Color{color.Red},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Efreet, types.Shaman},
			Power:     opt.Val(game.PT{Value: 5}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				megamorphStaticAbility(atarkaEfreetMegamorph, cost.Mana{cost.O(2), cost.R}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: atarkaEfreetTurnedFaceUp,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentTurnedFaceUp,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.AbilityContent{
					MinModes: 1,
					MaxModes: 1,
					Modes: []game.Mode{{
						Targets: []game.TargetSpec{{
							MinTargets: 1,
							MaxTargets: 1,
							Constraint: "any target",
							Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
							Selection: opt.Val(game.Selection{
								RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
							}),
						}},
						Sequence: []game.Instruction{{
							Primitive: game.Damage{
								Amount:    game.Fixed(1),
								Recipient: game.AnyTargetDamageRecipient(0),
							},
						}},
					}},
				},
			}},
			OracleText: megamorphOracleText + "\n" + atarkaEfreetTurnedFaceUp,
		},
	}
}

var AerieBowmasters = cardset.Entry{
	OracleID: "43ace4d5-9006-4bad-bd17-3d368c20564d",
	Name:     "Aerie Bowmasters",
	New:      newAerieBowmasters,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Aerie_Bowmasters; printing " +
		"a6db26b5-d28c-4524-9347-eec412d584bc; Scryfall rulings retrieved " +
		"2026-12-25; CR 2026-11-06 116.2b, 601.2a/f, 509.1a-c, " +
		"702.17a-b, 702.37a-c/e, 708.2a, 708.4-8/11, 613.4c",
}

func newAerieBowmasters() *game.CardDef {
	const oracleText = "Reach (This creature can block creatures with flying.)\n" +
		aerieBowmastersMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:      "Aerie Bowmasters",
			ManaCost:  opt.Val(cost.Mana{cost.O(2), cost.G, cost.G}),
			Colors:    []color.Color{color.Green},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Dog, types.Archer},
			Power:     opt.Val(game.PT{Value: 3}),
			Toughness: opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{
				game.ReachStaticBody,
				megamorphStaticAbility(aerieBowmastersMegamorph, cost.Mana{cost.O(5), cost.G}),
			},
			OracleText: oracleText,
		},
	}
}

func megamorphStaticAbility(text string, manaCost cost.Mana) game.StaticAbility {
	return game.StaticAbility{
		Text: text,
		KeywordAbilities: []game.KeywordAbility{game.MorphKeyword{
			Cost:      manaCost,
			Megamorph: true,
		}},
	}
}
