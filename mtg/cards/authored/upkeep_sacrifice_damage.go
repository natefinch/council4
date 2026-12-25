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
	lordOfThePitOracleID  = "ea152809-85a2-4fde-8251-3b1f267e4443"
	liegeOfThePitOracleID = "fd775874-0182-46b1-8624-267bdc4e8075"
)

const (
	lordOfThePitUpkeepSacrificeResult  game.ResultKey = lordOfThePitOracleID + "/upkeep-sacrifice"
	liegeOfThePitUpkeepSacrificeResult game.ResultKey = liegeOfThePitOracleID + "/upkeep-sacrifice"
)

const pitUpkeepText = "At the beginning of your upkeep, sacrifice a creature other than this creature. If you can't, this creature deals 7 damage to you."

var LordOfThePit = cardset.Entry{
	OracleID: lordOfThePitOracleID,
	Name:     "Lord of the Pit",
	New:      newLordOfThePit,
	Verification: "mtg/rules/upkeep_sacrifice_damage_test.go: " +
		"TestLordOfThePitUpkeepSacrificeOrDamage/LordOfThePit",
}

var LiegeOfThePit = cardset.Entry{
	OracleID: liegeOfThePitOracleID,
	Name:     "Liege of the Pit",
	New:      newLiegeOfThePit,
	Verification: "mtg/rules/upkeep_sacrifice_damage_test.go: " +
		"TestLiegeOfThePitMorphAndUpkeepSacrificeOrDamage/LiegeOfThePit",
}

func newLordOfThePit() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Lord of the Pit",
			OracleText: "Flying, trample\n" + pitUpkeepText,
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.B, cost.B, cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Demon},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 7}),
			Toughness:  opt.Val(game.PT{Value: 7}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.TrampleStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				pitUpkeepSacrificeAbility(lordOfThePitUpkeepSacrificeResult),
			},
		},
	}
}

func newLiegeOfThePit() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name: "Liege of the Pit",
			OracleText: "Flying, trample\n" + pitUpkeepText +
				"\nMorph {B}{B}{B}{B} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)",
			ManaCost:  opt.Val(cost.Mana{cost.O(5), cost.B, cost.B, cost.B}),
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Demon},
			Colors:    []color.Color{color.Black},
			Power:     opt.Val(game.PT{Value: 7}),
			Toughness: opt.Val(game.PT{Value: 7}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.TrampleStaticBody,
				{
					Text: "Morph {B}{B}{B}{B}",
					KeywordAbilities: []game.KeywordAbility{
						game.MorphKeyword{Cost: cost.Mana{cost.B, cost.B, cost.B, cost.B}},
					},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{
				pitUpkeepSacrificeAbility(liegeOfThePitUpkeepSacrificeResult),
			},
		},
	}
}

func pitUpkeepSacrificeAbility(result game.ResultKey) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: pitUpkeepText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerAt,
			Pattern: game.TriggerPattern{
				Event:      game.EventBeginningOfStep,
				Controller: game.TriggerControllerYou,
				Step:       game.StepUpkeep,
			},
		},
		Content: game.Mode{Sequence: []game.Instruction{
			{
				Primitive: game.SacrificePermanents{
					Player: game.ControllerReference(),
					Amount: game.Fixed(1),
					Selection: game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						ExcludeSource: true,
					},
				},
				PublishResult: result,
			},
			{
				Primitive: game.Damage{
					Amount:       game.Fixed(7),
					Recipient:    game.PlayerDamageRecipient(game.ControllerReference()),
					DamageSource: opt.Val(game.SourcePermanentReference()),
				},
				ResultGate: opt.Val(game.InstructionResultGate{
					Key: result, Succeeded: game.TriFalse,
				}),
			},
		}}.Ability(),
	}
}
