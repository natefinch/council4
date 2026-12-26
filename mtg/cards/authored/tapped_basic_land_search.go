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

const basicLandSearchText = "Search your library for a basic land card, put it onto the battlefield tapped, then shuffle."
const aftermathText = "Aftermath (Cast this spell only from your graveyard. Then exile it.)"

var ThunderherdMigration = cardset.Entry{
	OracleID: "006bbd8b-2007-419d-8b84-9ff73f2f95b7",
	Name:     "Thunderherd Migration",
	Verification: "mtg/rules/tapped_basic_land_search_test.go: " +
		"TestTappedBasicLandSearchFamily/Thunderherd_Migration",
	New: newThunderherdMigration,
}

var SpringMind = cardset.Entry{
	OracleID: "6dd7e861-7ae2-49e6-a9ab-8fd761939e22",
	Name:     "Spring // Mind",
	Verification: "mtg/rules/tapped_basic_land_search_test.go: " +
		"TestTappedBasicLandSearchFamily/Spring_Mind",
	New: newSpringMind,
}

var RoadRuin = cardset.Entry{
	OracleID: "f18d8939-7ee8-4a44-a1c8-6ae3a08f52fd",
	Name:     "Road // Ruin",
	Verification: "mtg/rules/tapped_basic_land_search_test.go: " +
		"TestTappedBasicLandSearchFamily/Road_Ruin",
	New: newRoadRuin,
}

func tappedBasicLandSearchMode() game.Mode {
	return game.Mode{
		Text: basicLandSearchText,
		Sequence: []game.Instruction{{
			Primitive: game.Search{
				Player: game.ControllerReference(),
				Amount: game.Fixed(1),
				Spec: game.SearchSpec{
					SourceZone:       zone.Library,
					Destination:      zone.Battlefield,
					FailToFindPolicy: game.SearchMayFailToFind,
					EntersTapped:     true,
					Filter: game.Selection{
						RequiredTypes: []types.Card{types.Land},
						Supertypes:    []types.Super{types.Basic},
					},
				},
			},
		}},
	}
}

func newThunderherdMigration() *game.CardDef {
	const text = "As an additional cost to cast this spell, reveal a Dinosaur card from your hand or pay {1}.\n" +
		basicLandSearchText
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Thunderherd Migration",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			OracleText: text,
			AdditionalCostChoices: []cost.AdditionalChoice{
				revealOrPayCost(types.Dinosaur, 1),
			},
			SpellAbility: opt.Val(tappedBasicLandSearchMode().Ability()),
		},
	}
}

func newSpringMind() *game.CardDef {
	const drawText = "Draw two cards."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Blue),
		CardFace: game.CardFace{
			Name:         "Spring",
			ManaCost:     opt.Val(cost.Mana{cost.O(2), cost.G}),
			Types:        []types.Card{types.Sorcery},
			Colors:       []color.Color{color.Green},
			OracleText:   basicLandSearchText,
			SpellAbility: opt.Val(tappedBasicLandSearchMode().Ability()),
		},
		Layout: game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Mind",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.U, cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			OracleText: aftermathText + "\n" + drawText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text: drawText,
				Sequence: []game.Instruction{{
					Primitive: game.Draw{
						Player: game.ControllerReference(),
						Amount: game.Fixed(2),
					},
				}},
			}.Ability()),
		}),
	}
}

func newRoadRuin() *game.CardDef {
	const ruinText = "Ruin deals damage to target creature equal to the number of lands you control."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Red),
		CardFace: game.CardFace{
			Name:         "Road",
			ManaCost:     opt.Val(cost.Mana{cost.O(2), cost.G}),
			Types:        []types.Card{types.Instant},
			Colors:       []color.Color{color.Green},
			OracleText:   basicLandSearchText,
			SpellAbility: opt.Val(tappedBasicLandSearchMode().Ability()),
		},
		Layout: game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Ruin",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R, cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			OracleText: aftermathText + "\n" + ruinText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text: ruinText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Damage{
						Amount: game.Dynamic(game.DynamicAmount{
							Kind: game.DynamicAmountCountSelector,
							Group: game.BattlefieldGroup(game.Selection{
								RequiredTypes: []types.Card{types.Land},
								Controller:    game.ControllerYou,
							}),
						}),
						Recipient: game.ObjectDamageRecipient(game.TargetPermanentReference(0)),
					},
				}},
			}.Ability()),
		}),
	}
}
