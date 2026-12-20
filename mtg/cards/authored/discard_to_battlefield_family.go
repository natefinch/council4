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
	loxodonSmiterOracleID   = "18ac2282-83af-4acc-b20b-6a95771da688"
	wiltLeafLiegeOracleID   = "2441696b-a9ba-4813-ba2e-e71f85281d05"
	obstinateBalothOracleID = "ee2ab1ab-be1e-4e56-99f2-7784f7350b41"

	opponentDiscardToBattlefieldText = "If a spell or ability an opponent controls causes you to discard this card, put it onto the battlefield instead of putting it into your graveyard."
)

var (
	LoxodonSmiter = cardset.Entry{
		OracleID: loxodonSmiterOracleID,
		Name:     "Loxodon Smiter",
		New:      newLoxodonSmiter,
		Verification: "mtg/rules/discard_to_battlefield_test.go: " +
			"TestDiscardToBattlefieldCards/Loxodon_Smiter; " +
			"printing 69247168-2bfb-4cce-a2a6-61459a0fbce4; CR 2026-09-25 " +
			"113.6g/m, 601.2, 614.1a/5/6, 616.1, 701.6a/9a",
	}
	WiltLeafLiege = cardset.Entry{
		OracleID: wiltLeafLiegeOracleID,
		Name:     "Wilt-Leaf Liege",
		New:      newWiltLeafLiege,
		Verification: "mtg/rules/discard_to_battlefield_test.go: " +
			"TestDiscardToBattlefieldCards/Wilt-Leaf_Liege; " +
			"printing 4d383bbf-6bb1-4c2c-899b-65d8df9d0889; CR 2026-09-25 " +
			"107.4e, 113.6m, 601.2f/h, 613.4c/5, 614.1a/5/6, 616.1, 701.9a",
	}
	ObstinateBaloth = cardset.Entry{
		OracleID: obstinateBalothOracleID,
		Name:     "Obstinate Baloth",
		New:      newObstinateBaloth,
		Verification: "mtg/rules/discard_to_battlefield_test.go: " +
			"TestDiscardToBattlefieldCards/Obstinate_Baloth; " +
			"printing e1b7809f-f3a3-439e-8bae-c083842de1bf; CR 2026-09-25 " +
			"113.6m, 601.2f/h, 603.2, 614.1a/5/6, 616.1, 701.9a",
	}
)

func newLoxodonSmiter() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.White),
		CardFace: game.CardFace{
			Name:       "Loxodon Smiter",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G, cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elephant, types.Soldier},
			Colors:     []color.Color{color.Green, color.White},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: "This spell can't be countered.\n" + opponentDiscardToBattlefieldText,
			StaticAbilities: []game.StaticAbility{
				game.CantBeCounteredStaticBody,
			},
			ReplacementAbilities: []game.ReplacementAbility{{
				Text: opponentDiscardToBattlefieldText,
				Replacement: game.ReplacementEffect{
					Description:      opponentDiscardToBattlefieldText,
					MatchEvent:       game.EventZoneChanged,
					MatchFromZone:    true,
					FromZone:         zone.Hand,
					MatchToZone:      true,
					ToZone:           zone.Graveyard,
					ReplaceToZone:    zone.Battlefield,
					ControllerFilter: game.TriggerControllerOpponent,
				},
			}},
		},
	}
}

func newWiltLeafLiege() *game.CardDef {
	greenAnthemText := "Other green creatures you control get +1/+1."
	whiteAnthemText := "Other white creatures you control get +1/+1."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.White),
		CardFace: game.CardFace{
			Name: "Wilt-Leaf Liege",
			ManaCost: opt.Val(cost.Mana{
				cost.O(1),
				cost.HybridMana(mana.G, mana.W),
				cost.HybridMana(mana.G, mana.W),
				cost.HybridMana(mana.G, mana.W),
			}),
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Elf, types.Knight},
			Colors:    []color.Color{color.Green, color.White},
			Power:     opt.Val(game.PT{Value: 4}),
			Toughness: opt.Val(game.PT{Value: 4}),
			OracleText: "({G/W} can be paid with either {G} or {W}.)\n" +
				greenAnthemText + "\n" + whiteAnthemText + "\n" + opponentDiscardToBattlefieldText,
			StaticAbilities: []game.StaticAbility{
				{
					Text: greenAnthemText,
					ContinuousEffects: []game.ContinuousEffect{{
						Duration: game.DurationPermanent,
						Group: game.BattlefieldGroup(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							ColorsAny:     []color.Color{color.Green},
							Controller:    game.ControllerYou,
							ExcludeSource: true,
						}),
						Layer:          game.LayerPowerToughnessModify,
						PowerDelta:     1,
						ToughnessDelta: 1,
					}},
				},
				{
					Text: whiteAnthemText,
					ContinuousEffects: []game.ContinuousEffect{{
						Duration: game.DurationPermanent,
						Group: game.BattlefieldGroup(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							ColorsAny:     []color.Color{color.White},
							Controller:    game.ControllerYou,
							ExcludeSource: true,
						}),
						Layer:          game.LayerPowerToughnessModify,
						PowerDelta:     1,
						ToughnessDelta: 1,
					}},
				},
			},
			ReplacementAbilities: []game.ReplacementAbility{{
				Text: opponentDiscardToBattlefieldText,
				Replacement: game.ReplacementEffect{
					Description:      opponentDiscardToBattlefieldText,
					MatchEvent:       game.EventZoneChanged,
					MatchFromZone:    true,
					FromZone:         zone.Hand,
					MatchToZone:      true,
					ToZone:           zone.Graveyard,
					ReplaceToZone:    zone.Battlefield,
					ControllerFilter: game.TriggerControllerOpponent,
				},
			}},
		},
	}
}

func newObstinateBaloth() *game.CardDef {
	const etbText = "When this creature enters, you gain 4 life."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Obstinate Baloth",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G, cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Beast},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: etbText + "\n" + opponentDiscardToBattlefieldText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: etbText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.GainLife{
						Amount: game.Fixed(4),
						Player: game.ControllerReference(),
					},
				}}}.Ability(),
			}},
			ReplacementAbilities: []game.ReplacementAbility{{
				Text: opponentDiscardToBattlefieldText,
				Replacement: game.ReplacementEffect{
					Description:      opponentDiscardToBattlefieldText,
					MatchEvent:       game.EventZoneChanged,
					MatchFromZone:    true,
					FromZone:         zone.Hand,
					MatchToZone:      true,
					ToZone:           zone.Graveyard,
					ReplaceToZone:    zone.Battlefield,
					ControllerFilter: game.TriggerControllerOpponent,
				},
			}},
		},
	}
}
