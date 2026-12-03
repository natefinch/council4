package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	thoughtweftTrioOracleID   = "15fca8d6-8a86-4c24-9178-f0b6496518ab"
	thoughtweftTrioLink       = game.LinkedKey("champion/kithkin")
	thoughtweftTrioChampion   = "Champion a Kithkin"
	thoughtweftTrioReturn     = "When this leaves the battlefield, that card returns to the battlefield."
	thoughtweftTrioBlocks     = "This creature can block any number of creatures."
	thoughtweftTrioOracleText = "First strike, vigilance\n" + thoughtweftTrioChampion + " (When this enters, sacrifice it unless you exile another Kithkin you control. " + thoughtweftTrioReturn + ")\n" + thoughtweftTrioBlocks
)

var ThoughtweftTrio = cardset.Entry{
	OracleID: thoughtweftTrioOracleID,
	Name:     "Thoughtweft Trio",
	New:      newThoughtweftTrio,
	Verification: "mtg/rules/thoughtweft_trio_test.go: TestThoughtweftTrioPaysManaChampionsKithkinAndBlocksAnyNumber; " +
		"printing 9e48d34d-063c-4703-870b-4a22d5774c89; CR 2026-11-06 " +
		"601.2, 509.1a-c/g-h, 607.1-3, 702.7a-b, 702.20a-b, 702.72a-c",
}

func newThoughtweftTrio() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Thoughtweft Trio",
			OracleText: thoughtweftTrioOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W, cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Kithkin, types.Soldier},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				game.FirstStrikeStaticBody,
				game.VigilanceStaticBody,
				{
					Text: thoughtweftTrioBlocks,
					RuleEffects: []game.RuleEffect{{
						Kind:           game.RuleEffectCanBlockAnyNumber,
						AffectedSource: true,
					}},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{
				{
					Text: thoughtweftTrioChampion,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhen,
						Pattern: game.TriggerPattern{
							Event:  game.EventPermanentEnteredBattlefield,
							Source: game.TriggerSourceSelf,
						},
					},
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.ChampionExile{
							Selection: game.Selection{
								RequiredTypes: []types.Card{types.Creature},
								SubtypesAny:   []types.Sub{types.Kithkin},
								ExcludeSource: true,
								Controller:    game.ControllerYou,
							},
							LinkedKey: thoughtweftTrioLink,
						},
					}}}.Ability(),
				},
				{
					Text: thoughtweftTrioReturn,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhen,
						Pattern: game.TriggerPattern{
							Event:         game.EventZoneChanged,
							Source:        game.TriggerSourceSelf,
							MatchFromZone: true,
							FromZone:      zone.Battlefield,
						},
					},
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.PutOnBattlefield{
							Source: game.LinkedBattlefieldSource(thoughtweftTrioLink),
						},
					}}}.Ability(),
				},
			},
		},
	}
}
