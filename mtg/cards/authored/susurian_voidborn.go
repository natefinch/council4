package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var SusurianVoidborn = cardset.Entry{
	OracleID:     "4f754f11-3b6d-4a4e-86d7-7495e475ef74",
	Name:         "Susurian Voidborn",
	New:          newSusurianVoidborn,
	Verification: "mtg/rules/susurian_voidborn_test.go: TestSusurianVoidbornWarpAndDeathDrain/Susurian_Voidborn",
}

func newSusurianVoidborn() *game.CardDef {
	const diesText = "Whenever this creature or another creature or artifact you control dies, target opponent loses 1 life and you gain 1 life."

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:      "Susurian Voidborn",
			ManaCost:  opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Vampire, types.Soldier},
			Colors:    []color.Color{color.Black},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
			OracleText: diesText + "\n" +
				"Warp {B} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)",
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.B}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: diesText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:      game.EventPermanentDied,
						Controller: game.TriggerControllerYou,
						SubjectSelection: game.Selection{
							RequiredTypesAny: []types.Card{types.Creature, types.Artifact},
						},
						SubjectSelectionOrSelf: true,
					},
				},
				Content: game.Mode{
					Text: diesText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target opponent",
						Allow:      game.TargetAllowPlayer,
						Selection:  opt.Val(game.Selection{Player: game.PlayerOpponent}),
					}},
					Sequence: []game.Instruction{
						{Primitive: game.LoseLife{Amount: game.Fixed(1), Player: game.TargetPlayerReference(0)}},
						{Primitive: game.GainLife{Amount: game.Fixed(1), Player: game.ControllerReference()}},
					},
				}.Ability(),
			}},
		},
	}
}
