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
	chocoCometOracleID   = "07b28ed7-eab8-4560-9994-3befcba876d3"
	gysahlGreensOracleID = "eddfe7d7-6868-4b81-b46c-d0765e5210e7"

	chocoCometOracleText = "Choco-Comet deals X damage to any target.\n" +
		"Create a 2/2 green Bird creature token with \"" + birdLandfallText + "\""
	gysahlGreensOracleText = "Create a 2/2 green Bird creature token with \"" + birdLandfallText + "\"\n" +
		"Flashback {6}{G} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	birdLandfallText = "Whenever a land you control enters, this token gets +1/+0 until end of turn."
)

var (
	ChocoComet = cardset.Entry{
		OracleID: chocoCometOracleID,
		Name:     "Choco-Comet",
		New:      newChocoComet,
		Verification: "mtg/rules/bird_landfall_spells_test.go: " +
			"TestChocoCometDealsXAndCreatesLandfallBird; printing " +
			"8d8d3903-a7f4-4cd8-8d29-b4a173e4fbb2",
	}
	GysahlGreens = cardset.Entry{
		OracleID: gysahlGreensOracleID,
		Name:     "Gysahl Greens",
		New:      newGysahlGreens,
		Verification: "mtg/rules/bird_landfall_spells_test.go: " +
			"TestGysahlGreensFlashbackCreatesLandfallBirdAndExiles; printing " +
			"020dee17-d85b-44c4-9faa-b1ef977956f4",
	}
)

func newChocoComet() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Choco-Comet",
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.R, cost.R}),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Sorcery},
			OracleText: chocoCometOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: chocoCometOracleText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "any target",
					Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
					}),
				}},
				Sequence: []game.Instruction{
					{Primitive: game.Damage{
						Recipient: game.AnyTargetDamageRecipient(0),
						Amount:    game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
					}},
					{Primitive: game.CreateToken{
						Amount: game.Fixed(1),
						Source: game.TokenDef(birdLandfallTokenDef()),
					}},
				},
			}.Ability()),
		},
	}
}

func newGysahlGreens() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Gysahl Greens",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Sorcery},
			OracleText: gysahlGreensOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text: "Flashback {6}{G}",
				KeywordAbilities: []game.KeywordAbility{
					game.FlashbackKeyword{Cost: cost.Mana{cost.O(6), cost.G}},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: "Create a 2/2 green Bird creature token with \"" + birdLandfallText + "\"",
				Sequence: []game.Instruction{{
					Primitive: game.CreateToken{
						Amount: game.Fixed(1),
						Source: game.TokenDef(birdLandfallTokenDef()),
					},
				}},
			}.Ability()),
		},
	}
}

func birdLandfallTokenDef() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Bird Token",
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Bird},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: birdLandfallText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: birdLandfallText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:            game.EventPermanentEnteredBattlefield,
						Controller:       game.TriggerControllerYou,
						SubjectSelection: game.Selection{RequiredTypes: []types.Card{types.Land}},
					},
				},
				Content: game.Mode{
					Text: birdLandfallText,
					Sequence: []game.Instruction{{
						Primitive: game.ModifyPT{
							Object:     game.SourcePermanentReference(),
							PowerDelta: game.Fixed(1),
							Duration:   game.DurationUntilEndOfTurn,
						},
					}},
				}.Ability(),
			}},
		},
	}
}
