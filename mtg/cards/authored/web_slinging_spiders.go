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
	spiderManBrooklynVisionaryOracleID = "2ca85872-9436-4515-af50-c13e59605627"
	spiderManWebSlingerOracleID        = "505231d8-714f-4c5b-a635-d1662bd18a78"
	amazingSpiderGirlOracleID          = "7a6c4216-7aff-41d4-8d79-bd1ac0b263ae"

	spiderManBrooklynVisionaryText = "Web-slinging {2}{G} (You may cast this spell for {2}{G} if you also return a tapped creature you control to its owner's hand.)\n" +
		"When Spider-Man enters, search your library for a basic land card, put it onto the battlefield tapped, then shuffle."
	spiderManWebSlingerText = "Web-slinging {W} (You may cast this spell for {W} if you also return a tapped creature you control to its owner's hand.)"
	amazingSpiderGirlText   = "Web-slinging {2}{W} (You may cast this spell for {2}{W} if you also return a tapped creature you control to its owner's hand.)\nFlying, vigilance"
	spiderManSearchText     = "When Spider-Man enters, search your library for a basic land card, put it onto the battlefield tapped, then shuffle."
)

var (
	SpiderManBrooklynVisionary = cardset.Entry{
		OracleID: spiderManBrooklynVisionaryOracleID,
		Name:     "Spider-Man, Brooklyn Visionary",
		New:      newSpiderManBrooklynVisionary,
		Verification: "mtg/rules/web_slinging_spiders_test.go: " +
			"TestSpiderManBrooklynVisionaryWebSlingingAndSearch",
	}
	SpiderManWebSlinger = cardset.Entry{
		OracleID: spiderManWebSlingerOracleID,
		Name:     "Spider-Man, Web-Slinger",
		New:      newSpiderManWebSlinger,
		Verification: "mtg/rules/web_slinging_spiders_test.go: " +
			"TestSpiderManWebSlingerWebSlingingCast",
	}
	AmazingSpiderGirl = cardset.Entry{
		OracleID: amazingSpiderGirlOracleID,
		Name:     "Amazing Spider-Girl",
		New:      newAmazingSpiderGirl,
		Verification: "mtg/rules/web_slinging_spiders_test.go: " +
			"TestAmazingSpiderGirlWebSlingingFlyingVigilance",
	}
)

func webSlingingAlternative(manaCost cost.Mana) cost.Alternative {
	return cost.Alternative{
		Label:    "Web-slinging",
		ManaCost: opt.Val(manaCost),
		AdditionalCosts: []cost.Additional{{
			Kind:               cost.AdditionalReturnToHand,
			Text:               "Return a tapped creature you control to its owner's hand",
			Amount:             1,
			MatchPermanentType: true,
			PermanentType:      types.Creature,
			RequireTapped:      true,
		}},
	}
}

func newSpiderManBrooklynVisionary() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Spider-Man, Brooklyn Visionary",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.G}),
			Colors:     []color.Color{color.Green},
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Spider, types.Human, types.Hero},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: spiderManBrooklynVisionaryText,
			AlternativeCosts: []cost.Alternative{
				webSlingingAlternative(cost.Mana{cost.O(2), cost.G}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: spiderManSearchText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.Search{
						Player: game.ControllerReference(),
						Amount: game.Fixed(1),
						Spec: game.SearchSpec{
							SourceZone:  zone.Library,
							Destination: zone.Battlefield,
							Filter: game.Selection{
								RequiredTypes: []types.Card{types.Land},
								Supertypes:    []types.Super{types.Basic},
							},
							FailToFindPolicy: game.SearchMayFailToFind,
							EntersTapped:     true,
						},
					},
				}}}.Ability(),
			}},
		},
	}
}

func newSpiderManWebSlinger() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Spider-Man, Web-Slinger",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Colors:     []color.Color{color.White},
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Spider, types.Human, types.Hero},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: spiderManWebSlingerText,
			AlternativeCosts: []cost.Alternative{
				webSlingingAlternative(cost.Mana{cost.W}),
			},
		},
	}
}

func newAmazingSpiderGirl() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Amazing Spider-Girl",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W, cost.W}),
			Colors:     []color.Color{color.White},
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Spider, types.Human, types.Hero},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: amazingSpiderGirlText,
			AlternativeCosts: []cost.Alternative{
				webSlingingAlternative(cost.Mana{cost.O(2), cost.W}),
			},
			StaticAbilities: []game.StaticAbility{{
				Text:             "Flying, vigilance",
				KeywordAbilities: game.SimpleKeywords(game.Flying, game.Vigilance),
			}},
		},
	}
}
