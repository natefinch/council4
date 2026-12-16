package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const stingerquillVoxmancerOracleID = "e8f755f7-ec93-4d2e-bffc-c719984fa13d"
const stingerquillVoxmancerUpkeepText = "At the beginning of your upkeep, if this creature isn't prepared, it becomes prepared."
const stingerquillVoxmancerText = stingerquillVoxmancerUpkeepText + " (While it's prepared, you may cast a copy of its spell. Doing so unprepares it.)"
const viciousVerseOracleText = "Vicious Verse deals 1 damage to target opponent."

var StingerquillVoxmancerViciousVerse = cardset.Entry{
	OracleID: stingerquillVoxmancerOracleID,
	Name:     "Stingerquill Voxmancer // Vicious Verse",
	New:      newStingerquillVoxmancerViciousVerse,
	Verification: "mtg/rules/stingerquill_voxmancer_vicious_verse_test.go: " +
		"TestStingerquillVoxmancerViciousVerseScenario; printing " +
		"84b1c268-3b8a-41b6-92e3-a2ce0cc3d738; Scryfall rulings retrieved " +
		"2026-12-16: 15 WotC rulings; run-pin CR 2026-09-25 115.1a, " +
		"120.3a, 202.2d, 503.1a, 601.2b-i, 603.4, 608.2b, 722.1-3c; " +
		"current CR 2026-11-06 723.1-3c",
}

func newStingerquillVoxmancerViciousVerse() *game.CardDef {
	hybrid := cost.HybridMana(mana.B, mana.R)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Red),
		CardFace: game.CardFace{
			Name:       "Stingerquill Voxmancer",
			ManaCost:   opt.Val(cost.Mana{hybrid}),
			Colors:     []color.Color{color.Black, color.Red},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Goblin, types.Sorcerer},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: stingerquillVoxmancerText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: stingerquillVoxmancerUpkeepText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event:      game.EventBeginningOfStep,
						Controller: game.TriggerControllerYou,
						Step:       game.StepUpkeep,
					},
					InterveningCondition: opt.Val(game.Condition{SourceNotPrepared: true}),
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.Prepare{Object: game.SourcePermanentReference()},
				}}}.Ability(),
			}},
		},
		Layout: game.LayoutPrepare,
		Alternate: opt.Val(game.CardFace{
			Name:       "Vicious Verse",
			ManaCost:   opt.Val(cost.Mana{hybrid}),
			Colors:     []color.Color{color.Black, color.Red},
			Types:      []types.Card{types.Sorcery},
			OracleText: viciousVerseOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: viciousVerseOracleText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target opponent",
					Allow:      game.TargetAllowPlayer,
					Selection:  opt.Val(game.Selection{Player: game.PlayerOpponent}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Damage{
						Amount:    game.Fixed(1),
						Recipient: game.AnyTargetDamageRecipient(0),
					},
				}},
			}.Ability()),
		}),
	}
}
