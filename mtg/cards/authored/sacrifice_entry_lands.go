package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	heartOfYavimayaOracleID = "6c9a854c-0509-4ed4-9d94-c45b823b65e5"
	heartOfYavimayaText     = "If this land would enter, sacrifice a Forest instead. If you do, put this land onto the battlefield. If you don't, put it into its owner's graveyard.\n{T}: Add {G}.\n{T}: Target creature gets +1/+1 until end of turn."
	heartOfYavimayaPumpText = "{T}: Target creature gets +1/+1 until end of turn."

	kjeldoranOutpostOracleID = "8b370db5-dfb9-4ea0-9017-bae3e767b041"
	kjeldoranOutpostText     = "If this land would enter, sacrifice a Plains instead. If you do, put this land onto the battlefield. If you don't, put it into its owner's graveyard.\n{T}: Add {W}.\n{1}{W}, {T}: Create a 1/1 white Soldier creature token."
	kjeldoranSoldierText     = "{1}{W}, {T}: Create a 1/1 white Soldier creature token."

	lotusValeOracleID = "01fc5bb3-ebd7-4ab4-8aef-2ece1e1d9b7c"
	lotusValeText     = "If this land would enter, sacrifice two untapped lands instead. If you do, put this land onto the battlefield. If you don't, put it into its owner's graveyard.\n{T}: Add three mana of any one color."
	lotusValeManaText = "{T}: Add three mana of any one color."

	scorchedRuinsOracleID = "6ee68855-c8c5-422b-88da-163c09a96416"
	scorchedRuinsText     = "If this land would enter, sacrifice two untapped lands instead. If you do, put this land onto the battlefield. If you don't, put it into its owner's graveyard.\n{T}: Add {C}{C}{C}{C}."
	scorchedRuinsManaText = "{T}: Add {C}{C}{C}{C}."
)

var HeartOfYavimaya = cardset.Entry{
	OracleID: heartOfYavimayaOracleID,
	Name:     "Heart of Yavimaya",
	New:      newHeartOfYavimaya,
	Verification: "mtg/rules/sacrifice_entry_lands_test.go: " +
		"TestHeartOfYavimayaPaysForestAndUsesBothAbilities/Heart_of_Yavimaya",
}

var KjeldoranOutpost = cardset.Entry{
	OracleID: kjeldoranOutpostOracleID,
	Name:     "Kjeldoran Outpost",
	New:      newKjeldoranOutpost,
	Verification: "mtg/rules/sacrifice_entry_lands_test.go: " +
		"TestKjeldoranOutpostPaysPlainsAndCreatesSoldier/Kjeldoran_Outpost",
}

var LotusVale = cardset.Entry{
	OracleID: lotusValeOracleID,
	Name:     "Lotus Vale",
	New:      newLotusVale,
	Verification: "mtg/rules/sacrifice_entry_lands_test.go: " +
		"TestLotusValePaysTwoUntappedLandsForChosenMana/Lotus_Vale",
}

var ScorchedRuins = cardset.Entry{
	OracleID: scorchedRuinsOracleID,
	Name:     "Scorched Ruins",
	New:      newScorchedRuins,
	Verification: "mtg/rules/sacrifice_entry_lands_test.go: " +
		"TestScorchedRuinsPaysTwoUntappedLandsForColorlessMana/Scorched_Ruins",
}

func newHeartOfYavimaya() *game.CardDef {
	pump := game.ActivatedAbility{
		ZoneOfFunction:  zone.Battlefield,
		Text:            heartOfYavimayaPumpText,
		AdditionalCosts: cost.Tap,
		Content: game.Mode{
			Text: heartOfYavimayaPumpText,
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
				Primitive: game.ModifyPT{
					Object:         game.TargetPermanentReference(0),
					PowerDelta:     game.Fixed(1),
					ToughnessDelta: game.Fixed(1),
					Duration:       game.DurationUntilEndOfTurn,
				},
			}},
		}.Ability(),
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:               "Heart of Yavimaya",
			Types:              []types.Card{types.Land},
			OracleText:         heartOfYavimayaText,
			ManaAbilities:      []game.ManaAbility{game.TapManaAbility(mana.G)},
			ActivatedAbilities: []game.ActivatedAbility{pump},
			ReplacementAbilities: []game.ReplacementAbility{
				sacrificeEntryLandReplacement(
					heartOfYavimayaText,
					"Sacrifice a Forest",
					1,
					types.Forest,
					false,
				),
			},
		},
	}
}

func newKjeldoranOutpost() *game.CardDef {
	token := &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:      "Soldier Token",
			Colors:    []color.Color{color.White},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Soldier},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
		},
	}
	createSoldier := game.ActivatedAbility{
		ZoneOfFunction:  zone.Battlefield,
		Text:            kjeldoranSoldierText,
		ManaCost:        opt.Val(cost.Mana{cost.O(1), cost.W}),
		AdditionalCosts: cost.Tap,
		Content: game.Mode{
			Text: kjeldoranSoldierText,
			Sequence: []game.Instruction{{
				Primitive: game.CreateToken{
					Amount: game.Fixed(1),
					Source: game.TokenDef(token),
				},
			}},
		}.Ability(),
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:               "Kjeldoran Outpost",
			Types:              []types.Card{types.Land},
			OracleText:         kjeldoranOutpostText,
			ManaAbilities:      []game.ManaAbility{game.TapManaAbility(mana.W)},
			ActivatedAbilities: []game.ActivatedAbility{createSoldier},
			ReplacementAbilities: []game.ReplacementAbility{
				sacrificeEntryLandReplacement(
					kjeldoranOutpostText,
					"Sacrifice a Plains",
					1,
					types.Plains,
					false,
				),
			},
		},
	}
}

func newLotusVale() *game.CardDef {
	manaAbility := game.TapManaChoiceCountAbility(
		lotusValeManaText, 3, mana.W, mana.U, mana.B, mana.R, mana.G,
	)
	return &game.CardDef{
		CardFace: game.CardFace{
			Name:          "Lotus Vale",
			Types:         []types.Card{types.Land},
			OracleText:    lotusValeText,
			ManaAbilities: []game.ManaAbility{manaAbility},
			ReplacementAbilities: []game.ReplacementAbility{
				sacrificeEntryLandReplacement(
					lotusValeText,
					"Sacrifice two untapped lands",
					2,
					"",
					true,
				),
			},
		},
	}
}

func newScorchedRuins() *game.CardDef {
	manaAbility := game.ManaAbility{
		Text:            scorchedRuinsManaText,
		AdditionalCosts: cost.Tap,
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.AddMana{
				Amount:    game.Fixed(4),
				ManaColor: mana.C,
			},
		}}}.Ability(),
	}
	return &game.CardDef{
		CardFace: game.CardFace{
			Name:          "Scorched Ruins",
			Types:         []types.Card{types.Land},
			OracleText:    scorchedRuinsText,
			ManaAbilities: []game.ManaAbility{manaAbility},
			ReplacementAbilities: []game.ReplacementAbility{
				sacrificeEntryLandReplacement(
					scorchedRuinsText,
					"Sacrifice two untapped lands",
					2,
					"",
					true,
				),
			},
		},
	}
}

func sacrificeEntryLandReplacement(
	oracleText string,
	paymentText string,
	amount int,
	subtype types.Sub,
	requireUntapped bool,
) game.ReplacementAbility {
	payment := cost.Additional{
		Kind:               cost.AdditionalSacrifice,
		Text:               paymentText,
		Amount:             amount,
		MatchPermanentType: true,
		PermanentType:      types.Land,
		RequireUntapped:    requireUntapped,
	}
	if subtype != "" {
		payment.SubtypesAny = cost.SubtypeSet{subtype}
	}
	return game.EntersUnlessPaidElseZoneReplacement(
		oracleText,
		game.ResolutionPayment{
			Prompt:          paymentText + "?",
			AdditionalCosts: []cost.Additional{payment},
		},
		zone.Graveyard,
	)
}
