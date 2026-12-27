package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	tenuredConcocterOracleID  = "0ecd4493-dfb4-4d56-a90e-08b74b474f39"
	ulnaAlleyShopkeepOracleID = "9da7f9ec-872a-471d-8d60-5f4213f0204f"

	lifeGainInfusionText        = "Infusion — This creature gets +2/+0 as long as you gained life this turn."
	tenuredConcocterTargetText  = "Whenever this creature becomes the target of a spell or ability an opponent controls, you may draw a card."
	ulnaAlleyShopkeepMenaceText = "Menace (This creature can't be blocked except by two or more creatures.)"
)

var (
	TenuredConcocter = cardset.Entry{
		OracleID: tenuredConcocterOracleID,
		Name:     "Tenured Concocter",
		New:      newTenuredConcocter,
		Verification: "mtg/rules/life_gain_infusion_creatures_test.go: " +
			"TestLifeGainConditionalPTScenarios/Tenured_Concocter",
	}
	UlnaAlleyShopkeep = cardset.Entry{
		OracleID: ulnaAlleyShopkeepOracleID,
		Name:     "Ulna Alley Shopkeep",
		New:      newUlnaAlleyShopkeep,
		Verification: "mtg/rules/life_gain_infusion_creatures_test.go: " +
			"TestLifeGainConditionalPTScenarios/Ulna_Alley_Shopkeep",
	}
)

func lifeGainInfusionStaticAbility() game.StaticAbility {
	return game.StaticAbility{
		Text: lifeGainInfusionText,
		Condition: opt.Val(game.Condition{
			Text: "you gained life this turn",
			Aggregates: []game.AggregateComparison{{
				Aggregate: game.AggregateControllerGainedLifeThisTurn,
				Op:        compare.GreaterThan,
				Value:     0,
			}},
		}),
		ContinuousEffects: []game.ContinuousEffect{{
			Duration:       game.DurationPermanent,
			AffectedSource: true,
			Layer:          game.LayerPowerToughnessModify,
			PowerDelta:     2,
		}},
	}
}

func newTenuredConcocter() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Tenured Concocter",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Troll, types.Druid},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: "Vigilance\n" + tenuredConcocterTargetText + "\n" + lifeGainInfusionText,
			StaticAbilities: []game.StaticAbility{
				game.VigilanceStaticBody,
				lifeGainInfusionStaticAbility(),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text:     tenuredConcocterTargetText,
				Optional: true,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:           game.EventObjectBecameTarget,
						Controller:      game.TriggerControllerYou,
						CauseController: game.TriggerControllerOpponent,
						Source:          game.TriggerSourceSelf,
						Subject:         game.TriggerSubjectPermanent,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.Draw{
						Amount: game.Fixed(1),
						Player: game.ControllerReference(),
					},
				}}}.Ability(),
			}},
		},
	}
}

func newUlnaAlleyShopkeep() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Ulna Alley Shopkeep",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Goblin, types.Warlock},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: ulnaAlleyShopkeepMenaceText + "\n" + lifeGainInfusionText,
			StaticAbilities: []game.StaticAbility{
				game.MenaceStaticBody,
				lifeGainInfusionStaticAbility(),
			},
		},
	}
}
