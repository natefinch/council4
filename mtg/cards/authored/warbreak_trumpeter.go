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
	warbreakTrumpeterMorphText  = "Morph {X}{X}{R}"
	warbreakTrumpeterFaceUpText = "When this creature is turned face up, create X 1/1 red Goblin creature tokens."
)

var WarbreakTrumpeter = cardset.Entry{
	OracleID: "40e5c7fe-4d7a-41c0-8b90-ea0b46a01c9d",
	Name:     "Warbreak Trumpeter",
	New:      newWarbreakTrumpeter,
	Verification: "mtg/rules/warbreak_trumpeter_test.go: " +
		"TestWarbreakTrumpeterMorphsAndCreatesXTokens; printing " +
		"fc942957-1067-428c-8ee1-01f9e260efe1; Scryfall rulings retrieved " +
		"2026-12-27; CR 2026-11-06 116.2b, 603.2c/3d, 702.37a/c/e/f, 708.8",
}

func newWarbreakTrumpeter() *game.CardDef {
	goblin := &game.CardDef{CardFace: game.CardFace{
		Name:      "Goblin",
		Colors:    []color.Color{color.Red},
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Goblin},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	}}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name: "Warbreak Trumpeter",
			OracleText: warbreakTrumpeterMorphText + " (You may cast this card face down as a 2/2 creature for {3}. " +
				"Turn it face up any time for its morph cost.)\n" + warbreakTrumpeterFaceUpText,
			ManaCost:  opt.Val(cost.Mana{cost.R}),
			Colors:    []color.Color{color.Red},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Goblin},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{{
				Text:             warbreakTrumpeterMorphText,
				KeywordAbilities: []game.KeywordAbility{game.MorphKeyword{Cost: cost.Mana{cost.X, cost.X, cost.R}}},
			}},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: warbreakTrumpeterFaceUpText,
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
						Sequence: []game.Instruction{{
							Primitive: game.CreateToken{
								Amount: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
								Source: game.TokenDef(goblin),
							},
						}},
					}},
				},
			}},
		},
	}
}
