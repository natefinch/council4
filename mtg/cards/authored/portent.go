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
	portentOracleID   = "e744dbb6-2d56-462a-8d49-d79c73944048"
	portentOracleText = "Look at the top three cards of target player's library, then put them back in any order. You may have that player shuffle.\nDraw a card at the beginning of the next turn's upkeep."
	portentDrawText   = "Draw a card at the beginning of the next turn's upkeep."
)

var Portent = cardset.Entry{
	OracleID: portentOracleID,
	Name:     "Portent",
	New:      newPortent,
	Verification: "mtg/rules/portent_test.go: TestPortentTargetLibraryShuffleAndNextUpkeepDraw; " +
		"printing 5b360632-9c81-4b9c-8b9f-ac0b51c974a0; Scryfall ruling retrieved 2026-12-28 " +
		"(one WotC ruling, 2004-10-04); CR Wizards 2026-11-06 101.3, 115.1, 401.2, " +
		"601.2a,c,f-h, 608.2b-d, 701.24a, 503.1, 603.7a,d, 121.2",
}

func newPortent() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Portent",
			ManaCost:   opt.Val(cost.Mana{cost.U}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue},
			OracleText: portentOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: portentOracleText,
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
					{Primitive: game.CreateDelayedTrigger{
						Trigger: game.DelayedTriggerDef{
							Timing: game.DelayedAtBeginningOfNextUpkeep,
							Text:   portentDrawText,
							Content: game.Mode{
								Text: portentDrawText,
								Sequence: []game.Instruction{{
									Primitive: game.Draw{
										Player: game.ControllerReference(),
										Amount: game.Fixed(1),
									},
								}},
							}.Ability(),
						},
					}},
				},
			}.Ability()),
		},
	}
}
