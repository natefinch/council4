package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var StartFinish = cardset.Entry{
	OracleID: "4ae2750e-3650-42df-a539-ea4cb72fa136",
	Name:     "Start",
	New:      newStartFinish,
	Verification: "mtg/rules/start_finish_test.go: " +
		"TestStartFinishCastBothHalves/Start_Finish; " +
		"printing 9c6f5433-57cc-4cb3-8621-2575fcbff392; " +
		"CR 111.1/111.3-4, 115.1a, 118.8/118.8a/d, 601.2a-c/f-i, " +
		"608.2b-c, 701.8a-c, 701.21a, 702.20a-b, 702.127a, 709.1-4c",
}

func newStartFinish() *game.CardDef {
	const (
		startText     = "Create two 1/1 white Warrior creature tokens with vigilance."
		aftermathText = "Aftermath (Cast this spell only from your graveyard. Then exile it.)"
		costText      = "As an additional cost to cast this spell, sacrifice a creature."
		finishText    = "Destroy target creature."
	)

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Black),
		Layout:        game.LayoutSplit,
		CardFace: game.CardFace{
			Name:       "Start",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			OracleText: startText,
			SpellAbility: opt.Val(game.Mode{
				Text: startText,
				Sequence: []game.Instruction{{
					Primitive: game.CreateToken{
						Amount: game.Fixed(2),
						Source: game.TokenDef(startFinishWarriorToken()),
					},
				}},
			}.Ability()),
		},
		Alternate: opt.Val(game.CardFace{
			Name:       "Finish",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: aftermathText + "\n" + costText + "\n" + finishText,
			AdditionalCosts: []cost.Additional{{
				Kind:               cost.AdditionalSacrifice,
				Text:               "Sacrifice a creature",
				Amount:             1,
				MatchPermanentType: true,
				PermanentType:      types.Creature,
			}},
			StaticAbilities: []game.StaticAbility{game.AftermathStaticBody},
			SpellAbility: opt.Val(game.Mode{
				Text: finishText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Destroy{Object: game.TargetPermanentReference(0)},
				}},
			}.Ability()),
		}),
	}
}

func startFinishWarriorToken() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      "Warrior Token",
		Colors:    []color.Color{color.White},
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Warrior},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
		StaticAbilities: []game.StaticAbility{
			game.VigilanceStaticBody,
		},
	}}
}
