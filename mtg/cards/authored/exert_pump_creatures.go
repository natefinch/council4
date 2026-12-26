package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	nefCropEntanglerOracleID = "04dc245b-011f-4207-ab5c-1528037200f5"
	hoodedBrawlerOracleID    = "4e40a68a-5e0c-4f4f-9757-02f8139797e2"
	khenraScrapperOracleID   = "6ab8958b-10a2-4601-a609-7a372a47f36c"
)

const (
	nefCropEntanglerOracleText = "Trample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)\n" +
		"You may exert this creature as it attacks. When you do, it gets +1/+2 until end of turn. (An exerted creature won't untap during your next untap step.)"
	hoodedBrawlerOracleText  = "You may exert this creature as it attacks. When you do, it gets +2/+2 until end of turn. (An exerted creature won't untap during your next untap step.)"
	khenraScrapperOracleText = "Menace\nYou may exert this creature as it attacks. When you do, it gets +2/+0 until end of turn. (An exerted creature won't untap during your next untap step.)"
)

var (
	NefCropEntangler = cardset.Entry{
		OracleID:     nefCropEntanglerOracleID,
		Name:         "Nef-Crop Entangler",
		Verification: "mtg/rules/exert_pump_creatures_test.go: TestExertPumpCreaturesUseTheirAttackAbilities/Nef-Crop_Entangler",
		New:          newNefCropEntangler,
	}
	HoodedBrawler = cardset.Entry{
		OracleID:     hoodedBrawlerOracleID,
		Name:         "Hooded Brawler",
		Verification: "mtg/rules/exert_pump_creatures_test.go: TestExertPumpCreaturesUseTheirAttackAbilities/Hooded_Brawler",
		New:          newHoodedBrawler,
	}
	KhenraScrapper = cardset.Entry{
		OracleID:     khenraScrapperOracleID,
		Name:         "Khenra Scrapper",
		Verification: "mtg/rules/exert_pump_creatures_test.go: TestExertPumpCreaturesUseTheirAttackAbilities/Khenra_Scrapper",
		New:          newKhenraScrapper,
	}
)

func newNefCropEntangler() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:            "Nef-Crop Entangler",
			ManaCost:        opt.Val(cost.Mana{cost.O(1), cost.R}),
			Colors:          []color.Color{color.Red},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Human, types.Warrior},
			Power:           opt.Val(game.PT{Value: 2}),
			Toughness:       opt.Val(game.PT{Value: 1}),
			OracleText:      nefCropEntanglerOracleText,
			StaticAbilities: []game.StaticAbility{game.TrampleStaticBody, exertPumpAttackAbility(nefCropEntanglerOracleText, 1, 2)},
		},
	}
}

func newHoodedBrawler() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:            "Hooded Brawler",
			ManaCost:        opt.Val(cost.Mana{cost.O(2), cost.G}),
			Colors:          []color.Color{color.Green},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Snake, types.Warrior},
			Power:           opt.Val(game.PT{Value: 3}),
			Toughness:       opt.Val(game.PT{Value: 2}),
			OracleText:      hoodedBrawlerOracleText,
			StaticAbilities: []game.StaticAbility{exertPumpAttackAbility(hoodedBrawlerOracleText, 2, 2)},
		},
	}
}

func newKhenraScrapper() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:            "Khenra Scrapper",
			ManaCost:        opt.Val(cost.Mana{cost.O(2), cost.R}),
			Colors:          []color.Color{color.Red},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Jackal, types.Warrior},
			Power:           opt.Val(game.PT{Value: 2}),
			Toughness:       opt.Val(game.PT{Value: 3}),
			OracleText:      khenraScrapperOracleText,
			StaticAbilities: []game.StaticAbility{game.MenaceStaticBody, exertPumpAttackAbility(khenraScrapperOracleText, 2, 0)},
		},
	}
}

func exertPumpAttackAbility(text string, power, toughness int) game.StaticAbility {
	return game.StaticAbility{
		Text: text,
		ExertAsItAttacks: opt.Val(game.ExertAttackCost{
			WhenYouDo: opt.Val(game.Mode{Sequence: []game.Instruction{{
				Primitive: game.ModifyPT{
					Object:         game.SourcePermanentReference(),
					PowerDelta:     game.Fixed(power),
					ToughnessDelta: game.Fixed(toughness),
					Duration:       game.DurationUntilEndOfTurn,
				},
			}}}.Ability()),
		}),
	}
}
