package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	tokenh "github.com/natefinch/council4/mtg/cards/tokens/h"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const woodworkProdigyOracleID = "f3ed157f-a09b-405f-aec4-0e7a81d80fc8"
const woodworkProdigyUpkeepText = "At the beginning of your upkeep, if this creature isn't prepared, it becomes prepared."
const woodworkProdigyText = woodworkProdigyUpkeepText + " (While it's prepared, you may cast a copy of its spell. Doing so unprepares it.)"
const woodworkSoulTetherOracleText = "Create a Heartwood token. (It's a red and green artifact with \"{T}: Add {R} or {G}.\")"

var WoodworkProdigySoulTether = cardset.Entry{
	OracleID: woodworkProdigyOracleID,
	Name:     "Woodwork Prodigy // Soul Tether",
	New:      newWoodworkProdigySoulTether,
	Verification: "mtg/rules/woodwork_prodigy_soul_tether_test.go: " +
		"TestWoodworkProdigySoulTetherScenario; printing " +
		"7d17f7e3-7b63-4674-9024-4fd1827f40ec; Scryfall rulings retrieved " +
		"2026-12-16: 16 WotC rulings; run-pin CR 2026-09-25 111.10x, " +
		"115.1a, 202.2d, 503.1a, 601.2b-i, 603.4, 608.2b, 722.1-3c; " +
		"current CR 2026-11-06 723.1-3c",
}

func newWoodworkProdigySoulTether() *game.CardDef {
	hybrid := cost.HybridMana(mana.R, mana.G)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red, color.Green),
		CardFace: game.CardFace{
			Name:       "Woodwork Prodigy",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), hybrid}),
			Colors:     []color.Color{color.Red, color.Green},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Cat, types.Druid},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: woodworkProdigyText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: woodworkProdigyUpkeepText,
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
			Name:       "Soul Tether",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), hybrid}),
			Colors:     []color.Color{color.Red, color.Green},
			Types:      []types.Card{types.Sorcery},
			OracleText: woodworkSoulTetherOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: woodworkSoulTetherOracleText,
				Sequence: []game.Instruction{{
					Primitive: game.CreateToken{
						Amount:    game.Fixed(1),
						Source:    game.TokenDef(tokenh.HeartwoodTokened1d8118b182413b99ba52844d35a35b),
						Recipient: opt.Val(game.ControllerReference()),
					},
				}},
			}.Ability()),
		}),
	}
}
