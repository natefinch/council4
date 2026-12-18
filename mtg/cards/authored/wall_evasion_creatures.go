package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const wallEvasionText = "This creature can't be blocked by Walls."
const juggernautMustAttackText = "This creature attacks each combat if able."

var BogRats = cardset.Entry{
	OracleID:     "035d61a9-5ca2-4275-b8df-fcfa9f5c1b31",
	Name:         "Bog Rats",
	New:          newBogRats,
	Verification: "mtg/rules/wall_evasion_creatures_test.go: TestBogRatsWallEvasionScenario",
}

func newBogRats() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:            "Bog Rats",
			ManaCost:        opt.Val(cost.Mana{cost.B}),
			Colors:          []color.Color{color.Black},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Rat},
			Power:           opt.Val(game.PT{Value: 1}),
			Toughness:       opt.Val(game.PT{Value: 1}),
			OracleText:      wallEvasionText,
			StaticAbilities: []game.StaticAbility{wallEvasionStaticAbility()},
		},
	}
}

var RampartCrawler = cardset.Entry{
	OracleID:     "302c0400-043d-42fa-abbb-488e520116ba",
	Name:         "Rampart Crawler",
	New:          newRampartCrawler,
	Verification: "mtg/rules/wall_evasion_creatures_test.go: TestRampartCrawlerWallEvasionScenario",
}

func newRampartCrawler() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:            "Rampart Crawler",
			ManaCost:        opt.Val(cost.Mana{cost.B}),
			Colors:          []color.Color{color.Black},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Lizard, types.Mercenary},
			Power:           opt.Val(game.PT{Value: 1}),
			Toughness:       opt.Val(game.PT{Value: 1}),
			OracleText:      wallEvasionText,
			StaticAbilities: []game.StaticAbility{wallEvasionStaticAbility()},
		},
	}
}

var Juggernaut = cardset.Entry{
	OracleID:     "4ac9116f-36bc-4d71-b696-d6ee064e1d58",
	Name:         "Juggernaut",
	New:          newJuggernaut,
	Verification: "mtg/rules/wall_evasion_creatures_test.go: TestJuggernautWallEvasionAndMustAttackScenario",
}

func newJuggernaut() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name:       "Juggernaut",
			ManaCost:   opt.Val(cost.Mana{cost.O(4)}),
			Types:      []types.Card{types.Artifact, types.Creature},
			Subtypes:   []types.Sub{types.Juggernaut},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: juggernautMustAttackText + "\n" + wallEvasionText,
			StaticAbilities: []game.StaticAbility{
				{
					Text: juggernautMustAttackText,
					RuleEffects: []game.RuleEffect{{
						Kind:           game.RuleEffectMustAttack,
						AffectedSource: true,
						Duration:       game.DurationPermanent,
					}},
				},
				wallEvasionStaticAbility(),
			},
		},
	}
}

func wallEvasionStaticAbility() game.StaticAbility {
	return game.StaticAbility{
		Text: wallEvasionText,
		RuleEffects: []game.RuleEffect{{
			Kind:           game.RuleEffectCantBeBlockedByCreaturesWith,
			AffectedSource: true,
			Duration:       game.DurationPermanent,
			BlockerRestriction: game.BlockerRestriction{
				Kind: game.BlockerRestrictionSelection,
				Selection: game.Selection{
					SubtypesAny: []types.Sub{types.Wall},
				},
			},
		}},
	}
}
