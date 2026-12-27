package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const creatureSourceDamagePreventionText = "Prevent all damage that would be dealt to this creature by creatures."

var ChampionLancer = cardset.Entry{
	OracleID: "2681bfb5-127b-4046-85ac-72be584999cb",
	Name:     "Champion Lancer",
	New:      newChampionLancer,
	Verification: "mtg/rules/creature_source_damage_prevention_test.go: " +
		"TestCreatureSourceDamagePrevention/Champion_Lancer",
}

func newChampionLancer() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Champion Lancer",
			OracleText: creatureSourceDamagePreventionText,
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.W, cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Knight},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			ReplacementAbilities: []game.ReplacementAbility{
				creatureSourceDamagePrevention(creatureSourceDamagePreventionText),
			},
		},
	}
}

var UncleIstvan = cardset.Entry{
	OracleID: "44e855a4-95f9-4515-a868-a8ad7a2db751",
	Name:     "Uncle Istvan",
	New:      newUncleIstvan,
	Verification: "mtg/rules/creature_source_damage_prevention_test.go: " +
		"TestCreatureSourceDamagePrevention/Uncle_Istvan",
}

func newUncleIstvan() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Uncle Istvan",
			OracleText: creatureSourceDamagePreventionText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B, cost.B, cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			ReplacementAbilities: []game.ReplacementAbility{
				creatureSourceDamagePrevention(creatureSourceDamagePreventionText),
			},
		},
	}
}

func creatureSourceDamagePrevention(text string) game.ReplacementAbility {
	return game.ReplacementAbility{
		Text: text,
		Replacement: game.ReplacementEffect{
			Description:         text,
			MatchEvent:          game.EventDamageDealt,
			ControllerFilter:    game.TriggerControllerAny,
			DamagePreventAll:    true,
			DamageRecipientSelf: true,
			DamageSourceSelection: &game.Selection{
				RequiredTypes: []types.Card{types.Creature},
			},
			Duration: game.DurationPermanent,
		},
	}
}
