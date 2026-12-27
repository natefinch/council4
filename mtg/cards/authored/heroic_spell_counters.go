package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const heroicSpellTargetCounterText = "Heroic — Whenever you cast a spell that targets this creature, put a +1/+1 counter on it."

var LagonnaBandTrailblazer = cardset.Entry{
	OracleID: "09cc0faa-71d7-428b-9fc4-5ba09e244e89",
	Name:     "Lagonna-Band Trailblazer",
	New:      newLagonnaBandTrailblazer,
	Verification: "mtg/rules/heroic_spell_counters_test.go: " +
		"TestHeroicSpellTargetCounters/Lagonna-Band_Trailblazer; " +
		"printing 38a6f533-6acb-4c24-ae9d-fe4977230156; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 601.2c/i, 603.2/c/3, 117.5, 122.1/a",
}

func newLagonnaBandTrailblazer() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:      "Lagonna-Band Trailblazer",
			ManaCost:  opt.Val(cost.Mana{cost.W}),
			Colors:    []color.Color{color.White},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Centaur, types.Scout},
			Power:     opt.Val(game.PT{Value: 0}),
			Toughness: opt.Val(game.PT{Value: 4}),
			TriggeredAbilities: []game.TriggeredAbility{
				heroicSpellTargetCounterAbility(),
			},
			OracleText: heroicSpellTargetCounterText,
		},
	}
}

var FabledHero = cardset.Entry{
	OracleID: "f9fd9b1c-4c00-4db7-bbfe-7fd5d8bb9258",
	Name:     "Fabled Hero",
	New:      newFabledHero,
	Verification: "mtg/rules/heroic_spell_counters_test.go: " +
		"TestHeroicSpellTargetCounters/Fabled_Hero; " +
		"printing 642d9a5c-5697-4747-adce-5a71bcf1c086; Scryfall rulings retrieved " +
		"2026-12-26; CR 2026-11-06 113.2c, 601.2c/i, 603.2/c/3, 117.5, " +
		"122.1/a, 702.4a-b",
}

func newFabledHero() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:      "Fabled Hero",
			ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.W, cost.W}),
			Colors:    []color.Color{color.White},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Human, types.Soldier},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{
				game.DoubleStrikeStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				heroicSpellTargetCounterAbility(),
			},
			OracleText: "Double strike\n" + heroicSpellTargetCounterText,
		},
	}
}

func heroicSpellTargetCounterAbility() game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: heroicSpellTargetCounterText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:              game.EventSpellCast,
				Controller:         game.TriggerControllerYou,
				SpellTargetsSource: true,
			},
		},
		Content: game.AbilityContent{
			MinModes: 1,
			MaxModes: 1,
			Modes: []game.Mode{{
				Sequence: []game.Instruction{{
					Primitive: game.AddCounter{
						Amount:      game.Fixed(1),
						Object:      game.SourcePermanentReference(),
						CounterKind: counter.PlusOnePlusOne,
					},
				}},
			}},
		},
	}
}
