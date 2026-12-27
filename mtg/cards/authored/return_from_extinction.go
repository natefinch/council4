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

const returnFromExtinctionOracleID = "3937a96c-3be1-465d-98b6-1db67d2215e6"

var ReturnFromExtinction = cardset.Entry{
	OracleID: returnFromExtinctionOracleID, Name: "Return from Extinction", New: newReturnFromExtinction,
	Verification: "mtg/rules/return_from_extinction_test.go: TestReturnFromExtinctionModes/Return_from_Extinction",
}

func newReturnFromExtinction() *game.CardDef {
	const oneCardText = "Return target creature card from your graveyard to your hand."
	const sharedTypeText = "Return two target creature cards that share a creature type from your graveyard to your hand."
	const oracleText = "Choose one —\n• " + oneCardText + "\n• " + sharedTypeText

	creatureCard := game.TargetSpec{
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
	sharedCreatureCards := creatureCard
	sharedCreatureCards.MinTargets = 2
	sharedCreatureCards.MaxTargets = 2
	sharedCreatureCards.Constraint = "two target creature cards from your graveyard that share a creature type"
	sharedCreatureCards.SameGraveyard = true
	sharedCreatureCards.ShareCreatureSubtype = true

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Return from Extinction",
			OracleText: oracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.AbilityContent{
				MinModes: 1,
				MaxModes: 1,
				Modes: []game.Mode{
					{
						Text:    oneCardText,
						Targets: []game.TargetSpec{creatureCard},
						Sequence: []game.Instruction{{Primitive: game.MoveCard{
							Card:        game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 0},
							FromZone:    zone.Graveyard,
							Destination: zone.Hand,
						}}},
					},
					{
						Text:    sharedTypeText,
						Targets: []game.TargetSpec{sharedCreatureCards},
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
