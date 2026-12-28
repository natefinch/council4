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
	naturalSelectionOracleID   = "57f90b30-bcb0-447e-8788-5c5ded187207"
	naturalSelectionOracleText = "Look at the top three cards of target player's library, then put them back in any order. You may have that player shuffle."
)

var NaturalSelection = cardset.Entry{
	OracleID: naturalSelectionOracleID,
	Name:     "Natural Selection",
	New:      newNaturalSelection,
	Verification: "mtg/rules/natural_selection_test.go: TestNaturalSelectionReordersTargetLibrary; " +
		"printing 315a6bfb-5417-465f-97d9-e157f5c3cf79; Scryfall ruling retrieved 2026-12-28 " +
		"(one WotC ruling, 2007-07-15); CR Wizards 2026-11-06 115.1, 401.2, " +
		"601.2a,c,f-h, 608.2b-d, 701.24a",
}

func newNaturalSelection() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Natural Selection",
			ManaCost:   opt.Val(cost.Mana{cost.G}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Green},
			OracleText: naturalSelectionOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: naturalSelectionOracleText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "player",
					Allow:      game.TargetAllowPlayer,
				}},
				Sequence: []game.Instruction{
					{Primitive: game.ReorderLibraryTop{
						Amount:  game.Fixed(3),
						Player:  game.TargetPlayerReference(0),
						Chooser: game.ControllerReference(),
					}},
					{Primitive: game.ShuffleLibrary{
						Player: game.TargetPlayerReference(0),
					}, Optional: true},
				},
			}.Ability()),
		},
	}
}
