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
	ainokSurvivalistMegamorphText = "Megamorph {1}{G}"
	ainokSurvivalistTurnedFaceUp  = "When this creature is turned face up, destroy target artifact or enchantment an opponent controls."
)

var AinokSurvivalist = cardset.Entry{
	OracleID: "7a5dae5f-29ab-4996-b236-c754de8769bc",
	Name:     "Ainok Survivalist",
	New:      newAinokSurvivalist,
	Verification: "mtg/rules/morph_face_up_triggers_test.go: " +
		"TestMorphFaceUpTriggers/Ainok_Survivalist; printing " +
		"0f4b5b18-569f-4f61-ad2f-966ba4fbabdc; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 115.1, 116.2b, 601.2c, 603.2c, " +
		"603.3d, 608.2b, 701.8a, 702.37b/e, 708.8/11",
}

func newAinokSurvivalist() *game.CardDef {
	oracleText := ainokSurvivalistMegamorphText +
		" (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)\n" +
		ainokSurvivalistTurnedFaceUp
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:      "Ainok Survivalist",
			ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.G}),
			Colors:    []color.Color{color.Green},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Dog, types.Shaman},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				megamorphStaticAbility(ainokSurvivalistMegamorphText, cost.Mana{cost.O(1), cost.G}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: ainokSurvivalistTurnedFaceUp,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentTurnedFaceUp,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.AbilityContent{
					MinModes: 1,
					MaxModes: 1,
					Modes: []game.Mode{{
						Targets: []game.TargetSpec{{
							MinTargets: 1,
							MaxTargets: 1,
							Constraint: "target artifact or enchantment an opponent controls",
							Allow:      game.TargetAllowPermanent,
							Selection: opt.Val(game.Selection{
								RequiredTypesAny: []types.Card{types.Artifact, types.Enchantment},
								Controller:       game.ControllerOpponent,
							}),
						}},
						Sequence: []game.Instruction{{
							Primitive: game.Destroy{Object: game.TargetPermanentReference(0)},
						}},
					}},
				},
			}},
			OracleText: oracleText,
		},
	}
}
