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
	guardGomazoaText     = "Defender, flying\nPrevent all combat damage that would be dealt to this creature."
	seraphOfTheSwordText = "Flying\nPrevent all combat damage that would be dealt to this creature."
	everdawnChampionText = "Prevent all combat damage that would be dealt to this creature."
)

var GuardGomazoa = cardset.Entry{
	OracleID: "7c565975-aebc-4599-ac32-5594c718e2cb",
	Name:     "Guard Gomazoa",
	New:      newGuardGomazoa,
	Verification: "mtg/rules/self_combat_damage_prevention_test.go: " +
		"TestSelfCombatDamagePrevention/Guard_Gomazoa; printing 505969a2-0869-461e-a69a-3b380579e00a; " +
		"CR 2026-09-25 120.2a, 120.4b, 510.1a-d, 510.2, 615.1, 615.4, 615.6",
}

func newGuardGomazoa() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Guard Gomazoa",
			OracleText: guardGomazoaText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Jellyfish},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{{
				Text:             "Defender, flying",
				KeywordAbilities: game.SimpleKeywords(game.Defender, game.Flying),
			}},
			ReplacementAbilities: []game.ReplacementAbility{
				selfCombatDamagePrevention("Prevent all combat damage that would be dealt to this creature."),
			},
		},
	}
}

var SeraphOfTheSword = cardset.Entry{
	OracleID: "84ee74e9-b3e3-4f47-8b3c-5c1a70f5cad6",
	Name:     "Seraph of the Sword",
	New:      newSeraphOfTheSword,
	Verification: "mtg/rules/self_combat_damage_prevention_test.go: " +
		"TestSelfCombatDamagePrevention/Seraph_of_the_Sword; printing d9789cac-5774-4f72-82c3-18f11f9d4a62; " +
		"CR 2026-09-25 120.2a, 120.4b, 510.1a-d, 510.2, 615.1, 615.4, 615.6, 702.19a-b",
}

func newSeraphOfTheSword() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Seraph of the Sword",
			OracleText: seraphOfTheSwordText,
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Angel},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{{
				Text:             "Flying",
				KeywordAbilities: game.SimpleKeywords(game.Flying),
			}},
			ReplacementAbilities: []game.ReplacementAbility{
				selfCombatDamagePrevention("Prevent all combat damage that would be dealt to this creature."),
			},
		},
	}
}

var EverdawnChampion = cardset.Entry{
	OracleID: "964e065f-380d-491b-9225-244c5f9edda7",
	Name:     "Everdawn Champion",
	New:      newEverdawnChampion,
	Verification: "mtg/rules/self_combat_damage_prevention_test.go: " +
		"TestSelfCombatDamagePrevention/Everdawn_Champion; printing 46c38e2a-3a82-402f-a436-f9ebb2ba2ea4; " +
		"CR 2026-09-25 120.2a, 120.4b, 510.1a-d, 510.2, 615.1, 615.4, 615.6, 702.19a-b",
}

func newEverdawnChampion() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Everdawn Champion",
			OracleText: everdawnChampionText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W, cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			ReplacementAbilities: []game.ReplacementAbility{
				selfCombatDamagePrevention("Prevent all combat damage that would be dealt to this creature."),
			},
		},
	}
}

func selfCombatDamagePrevention(text string) game.ReplacementAbility {
	return game.ReplacementAbility{
		Text: text,
		Replacement: game.ReplacementEffect{
			Description:         text,
			MatchEvent:          game.EventDamageDealt,
			ControllerFilter:    game.TriggerControllerAny,
			DamagePreventAll:    true,
			DamageRecipientSelf: true,
			DamageCombatOnly:    true,
			Duration:            game.DurationPermanent,
		},
	}
}
