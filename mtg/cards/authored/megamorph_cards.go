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
	avenSunstrikerMegamorph       = "Megamorph {4}{W}"
	misthoofKirinMegamorph        = "Megamorph {1}{W}"
	marshHulkMegamorph            = "Megamorph {6}{B}"
	sandstormChargerMegamorph     = "Megamorph {4}{W}"
	gudulLurkerCantBeBlocked      = "This creature can't be blocked."
	gudulLurkerMegamorph          = "Megamorph {U}"
	dirgurNemesisMegamorph        = "Megamorph {6}{U}"
	ojutaiInterceptorMegamorph    = "Megamorph {3}{U}"
	stormcragElementalMegamorph   = "Megamorph {4}{R}{R}"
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

var AvenSunstriker = cardset.Entry{
	OracleID: "60b0fd7c-a4cc-4a41-8455-debcfeccff81",
	Name:     "Aven Sunstriker",
	New:      newAvenSunstriker,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Aven_Sunstriker; printing " +
		"4a54b36b-5a8d-41a1-9371-1a59d81c2733; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1, 118.3/9, 601.2a/b/f-h, " +
		"122.1, 702.4a-b, 702.9a-b, 702.37a-g, 708.2-9, 708.11",
}

func newAvenSunstriker() *game.CardDef {
	const megamorphOracleText = avenSunstrikerMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:      "Aven Sunstriker",
			ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.W, cost.W}),
			Colors:    []color.Color{color.White},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Bird, types.Warrior},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				{
					Text: "Flying",
					KeywordAbilities: []game.KeywordAbility{
						game.SimpleKeyword{Kind: game.Flying},
					},
				},
				{
					Text: "Double strike (This creature deals both first-strike and regular combat damage.)",
					KeywordAbilities: []game.KeywordAbility{
						game.SimpleKeyword{Kind: game.DoubleStrike},
					},
				},
				megamorphStaticAbility(avenSunstrikerMegamorph, cost.Mana{cost.O(4), cost.W}),
			},
			OracleText: "Flying\nDouble strike (This creature deals both first-strike and regular combat damage.)\n" + megamorphOracleText,
		},
	}
}

var MisthoofKirin = cardset.Entry{
	OracleID: "678eee7a-549d-4f40-a81c-70d036fc299d",
	Name:     "Misthoof Kirin",
	New:      newMisthoofKirin,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Misthoof_Kirin; printing " +
		"ccef8595-96e8-4df3-aa5a-9fc8c5fa9a3d; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1, 118.3/9, 601.2a/b/f-h, " +
		"122.1, 702.9a-b, 702.20a-b, 702.37a-g, 708.2-9, 708.11",
}

func newMisthoofKirin() *game.CardDef {
	const megamorphOracleText = misthoofKirinMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:      "Misthoof Kirin",
			ManaCost:  opt.Val(cost.Mana{cost.O(2), cost.W}),
			Colors:    []color.Color{color.White},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Kirin},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				{
					Text:             "Flying, vigilance",
					KeywordAbilities: game.SimpleKeywords(game.Flying, game.Vigilance),
				},
				megamorphStaticAbility(misthoofKirinMegamorph, cost.Mana{cost.O(1), cost.W}),
			},
			OracleText: "Flying, vigilance\n" + megamorphOracleText,
		},
	}
}

var MarshHulk = cardset.Entry{
	OracleID: "979a581b-22a0-4461-8638-d219587323d7",
	Name:     "Marsh Hulk",
	New:      newMarshHulk,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Marsh_Hulk; printing " +
		"ff347b25-7ce9-42c4-811d-86f3e9c55d75; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1, 118.3/9, 601.2a/b/f-h, " +
		"122.1, 702.37a-g, 708.2-9, 708.11",
}

func newMarshHulk() *game.CardDef {
	const oracleText = marshHulkMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:      "Marsh Hulk",
			ManaCost:  opt.Val(cost.Mana{cost.O(4), cost.B, cost.B}),
			Colors:    []color.Color{color.Black},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Zombie, types.Ogre},
			Power:     opt.Val(game.PT{Value: 4}),
			Toughness: opt.Val(game.PT{Value: 6}),
			StaticAbilities: []game.StaticAbility{
				megamorphStaticAbility(marshHulkMegamorph, cost.Mana{cost.O(6), cost.B}),
			},
			OracleText: oracleText,
		},
	}
}

var SandstormCharger = cardset.Entry{
	OracleID: "aa7a9689-e79a-4562-a621-eadc45966ce8",
	Name:     "Sandstorm Charger",
	New:      newSandstormCharger,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Sandstorm_Charger; printing " +
		"9757be26-4480-43b7-a38a-8e4bde4e2d50; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1, 118.3/9, 601.2a/b/f-h, " +
		"122.1, 702.37a-g, 708.2-9, 708.11",
}

func newSandstormCharger() *game.CardDef {
	const oracleText = sandstormChargerMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:      "Sandstorm Charger",
			ManaCost:  opt.Val(cost.Mana{cost.O(4), cost.W}),
			Colors:    []color.Color{color.White},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Beast},
			Power:     opt.Val(game.PT{Value: 3}),
			Toughness: opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{
				megamorphStaticAbility(sandstormChargerMegamorph, cost.Mana{cost.O(4), cost.W}),
			},
			OracleText: oracleText,
		},
	}
}

var GudulLurker = cardset.Entry{
	OracleID: "bde976c6-afed-44bb-8e3d-4103289dff5e",
	Name:     "Gudul Lurker",
	New:      newGudulLurker,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Gudul_Lurker; printing " +
		"c84d5344-2d15-43da-b536-27e0d308606b; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1, 601.2b/f/h, 122.1a, " +
		"509.1b, 510.1a-c, 702.37a-g, 708.2a/4/7-9/11, 613.4c",
}

func newGudulLurker() *game.CardDef {
	const oracleText = gudulLurkerCantBeBlocked + "\n" +
		gudulLurkerMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:      "Gudul Lurker",
			ManaCost:  opt.Val(cost.Mana{cost.U}),
			Colors:    []color.Color{color.Blue},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Salamander},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				game.CantBeBlockedStaticBody,
				megamorphStaticAbility(gudulLurkerMegamorph, cost.Mana{cost.U}),
			},
			OracleText: oracleText,
		},
	}
}

var DirgurNemesis = cardset.Entry{
	OracleID: "c08b444b-6617-4199-b9da-5d4e81cd7597",
	Name:     "Dirgur Nemesis",
	New:      newDirgurNemesis,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Dirgur_Nemesis; printing " +
		"54c388de-c2c9-4975-9eac-86a8030a9884; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1, 601.2b/f/h, 122.1a, " +
		"510.1a-b, 702.3a-b, 702.37a-g, 708.2a/4/7-9/11, 613.4c",
}

func newDirgurNemesis() *game.CardDef {
	const oracleText = "Defender\n" +
		dirgurNemesisMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:      "Dirgur Nemesis",
			ManaCost:  opt.Val(cost.Mana{cost.O(5), cost.U}),
			Colors:    []color.Color{color.Blue},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Serpent},
			Power:     opt.Val(game.PT{Value: 6}),
			Toughness: opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				game.DefenderStaticBody,
				megamorphStaticAbility(dirgurNemesisMegamorph, cost.Mana{cost.O(6), cost.U}),
			},
			OracleText: oracleText,
		},
	}
}

var OjutaiInterceptor = cardset.Entry{
	OracleID: "ecc42076-5cce-4e00-a21b-34846ea41df2",
	Name:     "Ojutai Interceptor",
	New:      newOjutaiInterceptor,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Ojutai_Interceptor; printing " +
		"59a84666-ad2b-494c-b52b-ecee14788ef2; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1, 601.2b/f/h, 122.1a, " +
		"509.1b, 510.1a-b, 702.9a-b, 702.37a-g, 708.2a/4/7-9/11, 613.4c",
}

func newOjutaiInterceptor() *game.CardDef {
	const oracleText = "Flying\n" +
		ojutaiInterceptorMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:      "Ojutai Interceptor",
			ManaCost:  opt.Val(cost.Mana{cost.O(3), cost.U}),
			Colors:    []color.Color{color.Blue},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Bird, types.Soldier},
			Power:     opt.Val(game.PT{Value: 3}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				megamorphStaticAbility(ojutaiInterceptorMegamorph, cost.Mana{cost.O(3), cost.U}),
			},
			OracleText: oracleText,
		},
	}
}

var StormcragElemental = cardset.Entry{
	OracleID: "f28c18a1-13f8-4360-adc7-9d828ab1e933",
	Name:     "Stormcrag Elemental",
	New:      newStormcragElemental,
	Verification: "mtg/rules/megamorph_cards_test.go: " +
		"TestAuthoredMegamorphCards/Stormcrag_Elemental; printing " +
		"a906f718-635b-4d51-8896-530c52b260f7; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1, 601.2b/f/h, 122.1a, " +
		"510.1a-c, 702.19a-b, 702.37a-g, 708.2a/4/7-9/11, 613.4c",
}

func newStormcragElemental() *game.CardDef {
	const oracleText = "Trample\n" +
		stormcragElementalMegamorph + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:      "Stormcrag Elemental",
			ManaCost:  opt.Val(cost.Mana{cost.O(5), cost.R}),
			Colors:    []color.Color{color.Red},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Elemental},
			Power:     opt.Val(game.PT{Value: 5}),
			Toughness: opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				game.TrampleStaticBody,
				megamorphStaticAbility(stormcragElementalMegamorph, cost.Mana{cost.O(4), cost.R, cost.R}),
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
