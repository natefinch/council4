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
	raiseTheDraugrOracleID = "8727284f-e9a6-49ea-9fb8-1076883ceecf"
	unburyOracleID         = "e2928d3c-b64a-443e-a1c1-fd204bb098ba"
)

var RaiseTheDraugr = cardset.Entry{
	OracleID:     raiseTheDraugrOracleID,
	Name:         "Raise the Draugr",
	New:          newRaiseTheDraugr,
	Verification: "mtg/rules/shared_type_graveyard_returns_test.go: TestRaiseTheDraugrModes/Raise_the_Draugr",
}

var Unbury = cardset.Entry{
	OracleID:     unburyOracleID,
	Name:         "Unbury",
	New:          newUnbury,
	Verification: "mtg/rules/shared_type_graveyard_returns_test.go: TestUnburyModes/Unbury",
}

const (
	returnOneCreatureCardText    = "Return target creature card from your graveyard to your hand."
	returnTwoSharedTypeCardsText = "Return two target creature cards that share a creature type from your graveyard to your hand."
)

func newRaiseTheDraugr() *game.CardDef {
	return newSharedTypeGraveyardReturn("Raise the Draugr")
}

func newUnbury() *game.CardDef {
	return newSharedTypeGraveyardReturn("Unbury")
}

func newSharedTypeGraveyardReturn(name string) *game.CardDef {
	oracleText := "Choose one —\n• " + returnOneCreatureCardText + "\n• " + returnTwoSharedTypeCardsText
	oneCreatureCard := game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "target creature card from your graveyard",
		Allow:      game.TargetAllowCard,
		TargetZone: zone.Graveyard,
		Selection: opt.Val(game.Selection{
			RequiredTypes: []types.Card{types.Creature},
			Controller:    game.ControllerYou,
		}),
	}
	twoSharedTypeCards := oneCreatureCard
	twoSharedTypeCards.MinTargets = 2
	twoSharedTypeCards.MaxTargets = 2
	twoSharedTypeCards.Constraint = "two target creature cards from your graveyard that share a creature type"
	twoSharedTypeCards.SameGraveyard = true
	twoSharedTypeCards.ShareCreatureSubtype = true

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: oracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.AbilityContent{
				MinModes: 1,
				MaxModes: 1,
				Modes: []game.Mode{
					{
						Text:    returnOneCreatureCardText,
						Targets: []game.TargetSpec{oneCreatureCard},
						Sequence: []game.Instruction{{Primitive: game.MoveCard{
							Card:        game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 0},
							FromZone:    zone.Graveyard,
							Destination: zone.Hand,
						}}},
					},
					{
						Text:    returnTwoSharedTypeCardsText,
						Targets: []game.TargetSpec{twoSharedTypeCards},
						Sequence: []game.Instruction{
							{Primitive: game.MoveCard{
								Card:        game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 0},
								FromZone:    zone.Graveyard,
								Destination: zone.Hand,
							}},
							{Primitive: game.MoveCard{
								Card:        game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 1},
								FromZone:    zone.Graveyard,
								Destination: zone.Hand,
							}},
						},
					},
				},
			}),
		},
	}
}
