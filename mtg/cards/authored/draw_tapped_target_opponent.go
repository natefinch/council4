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
	theftOfDreamsOracleID         = "008011e2-7b82-4962-af6e-be627112f37f"
	borrowing100000ArrowsOracleID = "a3f10772-d055-419d-a535-4f094eaf437c"
	drawTappedTargetOpponentText  = "Draw a card for each tapped creature target opponent controls."
)

var TheftOfDreams = cardset.Entry{
	OracleID: theftOfDreamsOracleID,
	Name:     "Theft of Dreams",
	New:      newTheftOfDreams,
	Verification: "mtg/rules/draw_tapped_target_opponent_test.go: " +
		"TestDrawForTappedTargetOpponentCreatures/Theft_of_Dreams",
}

var Borrowing100000Arrows = cardset.Entry{
	OracleID: borrowing100000ArrowsOracleID,
	Name:     "Borrowing 100,000 Arrows",
	New:      newBorrowing100000Arrows,
	Verification: "mtg/rules/draw_tapped_target_opponent_test.go: " +
		"TestDrawForTappedTargetOpponentCreatures/Borrowing_100,000_Arrows",
}

func newTheftOfDreams() *game.CardDef {
	return newDrawTappedTargetOpponentCard("Theft of Dreams")
}

func newBorrowing100000Arrows() *game.CardDef {
	return newDrawTappedTargetOpponentCard("Borrowing 100,000 Arrows")
}

func newDrawTappedTargetOpponentCard(name string) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			OracleText: drawTappedTargetOpponentText,
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: drawTappedTargetOpponentText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target opponent",
					Allow:      game.TargetAllowPlayer,
					Selection:  opt.Val(game.Selection{Player: game.PlayerOpponent}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Draw{
						Player: game.ControllerReference(),
						Amount: game.Dynamic(game.DynamicAmount{
							Kind:       game.DynamicAmountCountSelector,
							Multiplier: 1,
							Group: game.PlayerControlledGroup(
								game.TargetPlayerReference(0),
								game.Selection{
									RequiredTypes: []types.Card{types.Creature},
									Tapped:        game.TriTrue,
								},
							),
						}),
					},
				}},
			}.Ability()),
		},
	}
}
