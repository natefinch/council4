package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const megamorphDragonTurnedFaceUpText = "When this creature is turned face up, put a +1/+1 counter on each other Dragon creature you control."

var StormwingDragon = cardset.Entry{
	OracleID: "10796fe6-edf8-427b-986c-e7666a72ec8d",
	Name:     "Stormwing Dragon",
	New:      newStormwingDragon,
	Verification: "mtg/rules/megamorph_dragon_test.go: " +
		"TestAuthoredMegamorphDragons/Stormwing_Dragon; printing " +
		"6da2b004-97e5-41ab-98b0-3637cb32a35a; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1c, 601.2, 603.2, 603.3a, " +
		"702.7a-d, 702.9a-c, 702.37a-g, 708.2-11, 122.6",
}

func newStormwingDragon() *game.CardDef {
	return newMegamorphDragon(
		"Stormwing Dragon", color.Red, cost.Mana{cost.O(5), cost.R},
		cost.Mana{cost.O(5), cost.R, cost.R}, game.FirstStrikeStaticBody,
		"Flying, first strike", "Megamorph {5}{R}{R}",
	)
}

var ShieldhideDragon = cardset.Entry{
	OracleID: "4f5fee21-bf29-4873-baf4-04911c309d81",
	Name:     "Shieldhide Dragon",
	New:      newShieldhideDragon,
	Verification: "mtg/rules/megamorph_dragon_test.go: " +
		"TestAuthoredMegamorphDragons/Shieldhide_Dragon; printing " +
		"fcfd0af4-44e1-424b-8e55-87f84a42d40a; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1c, 601.2, 603.2, 603.3a, " +
		"702.9a-c, 702.15a-f, 702.37a-g, 708.2-11, 122.6",
}

func newShieldhideDragon() *game.CardDef {
	return newMegamorphDragon(
		"Shieldhide Dragon", color.White, cost.Mana{cost.O(5), cost.W},
		cost.Mana{cost.O(5), cost.W, cost.W}, game.LifelinkStaticBody,
		"Flying, lifelink", "Megamorph {5}{W}{W}",
	)
}

var HerdchaserDragon = cardset.Entry{
	OracleID: "9c7073e9-c676-4629-814c-a96e7af905cf",
	Name:     "Herdchaser Dragon",
	New:      newHerdchaserDragon,
	Verification: "mtg/rules/megamorph_dragon_test.go: " +
		"TestAuthoredMegamorphDragons/Herdchaser_Dragon; printing " +
		"5fb84323-b6f7-43ea-baf1-3e29b33b680d; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1c, 601.2, 603.2, 603.3a, " +
		"702.9a-c, 702.19a-g, 702.37a-g, 708.2-11, 122.6",
}

func newHerdchaserDragon() *game.CardDef {
	return newMegamorphDragon(
		"Herdchaser Dragon", color.Green, cost.Mana{cost.O(5), cost.G},
		cost.Mana{cost.O(5), cost.G, cost.G}, game.TrampleStaticBody,
		"Flying, trample", "Megamorph {5}{G}{G}",
	)
}

var AcidSpewerDragon = cardset.Entry{
	OracleID: "f4378682-359f-48b0-adb7-b996b8d972db",
	Name:     "Acid-Spewer Dragon",
	New:      newAcidSpewerDragon,
	Verification: "mtg/rules/megamorph_dragon_test.go: " +
		"TestAuthoredMegamorphDragons/Acid-Spewer_Dragon; printing " +
		"aa8f58f1-4843-4926-b3c4-98898201c216; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 116.2b, 117.1c, 601.2, 603.2, 603.3a, " +
		"702.2a-f, 702.9a-c, 702.37a-g, 708.2-11, 122.6",
}

func newAcidSpewerDragon() *game.CardDef {
	return newMegamorphDragon(
		"Acid-Spewer Dragon", color.Black, cost.Mana{cost.O(5), cost.B},
		cost.Mana{cost.O(5), cost.B, cost.B}, game.DeathtouchStaticBody,
		"Flying, deathtouch", "Megamorph {5}{B}{B}",
	)
}

func newMegamorphDragon(name string, cardColor color.Color, printedCost, megamorphCost cost.Mana, keyword game.StaticAbility, keywordText, megamorphText string) *game.CardDef {
	turnFaceUp := megamorphDragonTurnedFaceUpText
	morphText := megamorphText + " (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:      name,
			ManaCost:  opt.Val(printedCost),
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Dragon},
			Colors:    []color.Color{cardColor},
			Power:     opt.Val(game.PT{Value: 3}),
			Toughness: opt.Val(game.PT{Value: 3}),
			OracleText: keywordText + "\n" + morphText + "\n" +
				turnFaceUp,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				keyword,
				megamorphStaticAbility(megamorphText, megamorphCost),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: turnFaceUp,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentTurnedFaceUp,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: turnFaceUp,
					Sequence: []game.Instruction{{Primitive: game.AddCounter{
						Group: game.BattlefieldGroupExcluding(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							SubtypesAny:   []types.Sub{types.Dragon},
							Controller:    game.ControllerYou,
						}, game.SourcePermanentReference()),
						Amount:      game.Fixed(1),
						CounterKind: counter.PlusOnePlusOne,
					}}},
				}.Ability(),
			}},
		},
	}
}
