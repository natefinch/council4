package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	angelTokens "github.com/natefinch/council4/mtg/cards/tokens/a"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	vanishmentOracleID       = "a2ae1a1b-5c4f-46ed-90da-bd50ca914e7c"
	entreatTheAngelsOracleID = "b349f018-c20b-48b0-9e65-d5fd56b24b88"
	zephyrimOracleID         = "d29551ab-e314-4872-9fc5-fe9a442dc8a9"
	reforgeTheSoulOracleID   = "ece854f8-8c60-4f30-894f-2286d3dd61b9"

	vanishmentOracleText = "Put target nonland permanent on top of its owner's library.\n" +
		"Miracle {U} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)"
	entreatTheAngelsOracleText = "Create X 4/4 white Angel creature tokens with flying.\n" +
		"Miracle {X}{W}{W} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)"
	zephyrimOracleText = "Squad {2} (As an additional cost to cast this spell, you may pay {2} any number of times. " +
		"When this creature enters, create that many tokens that are copies of it.)\n" +
		"Flying, vigilance\n" +
		"Miracle {1}{W} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)"
	reforgeTheSoulOracleText = "Each player discards their hand, then draws seven cards.\n" +
		"Miracle {1}{R} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)"
)

var (
	Vanishment = cardset.Entry{
		OracleID: vanishmentOracleID,
		Name:     "Vanishment",
		New:      newVanishment,
		Verification: "mtg/rules/vanishment_test.go: " +
			"TestAuthoredVanishmentMiracleScenario/Vanishment",
	}
	EntreatTheAngels = cardset.Entry{
		OracleID: entreatTheAngelsOracleID,
		Name:     "Entreat the Angels",
		New:      newEntreatTheAngels,
		Verification: "mtg/rules/entreat_the_angels_test.go: " +
			"TestAuthoredEntreatTheAngelsMiracleScenario/Entreat_the_Angels",
	}
	Zephyrim = cardset.Entry{
		OracleID: zephyrimOracleID,
		Name:     "Zephyrim",
		New:      newZephyrim,
		Verification: "mtg/rules/zephyrim_test.go: " +
			"TestAuthoredZephyrimMiracleSquadScenario/Zephyrim",
	}
	ReforgeTheSoul = cardset.Entry{
		OracleID: reforgeTheSoulOracleID,
		Name:     "Reforge the Soul",
		New:      newReforgeTheSoul,
		Verification: "mtg/rules/reforge_the_soul_test.go: " +
			"TestAuthoredReforgeTheSoulMiracleScenario/Reforge_the_Soul",
	}
)

func newVanishment() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:        "Vanishment",
			ManaCost:    opt.Val(cost.Mana{cost.O(4), cost.U}),
			Types:       []types.Card{types.Instant},
			Colors:      []color.Color{color.Blue},
			OracleText:  vanishmentOracleText,
			MiracleCost: opt.Val(cost.Mana{cost.U}),
			SpellAbility: opt.Val(game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "nonland permanent",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{ExcludedTypes: []types.Card{types.Land}}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.MovePermanent{
						Object:      game.TargetPermanentReference(0),
						Destination: zone.Library,
					},
				}},
			}.Ability()),
		},
	}
}

func newEntreatTheAngels() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:        "Entreat the Angels",
			ManaCost:    opt.Val(cost.Mana{cost.X, cost.X, cost.W, cost.W, cost.W}),
			Types:       []types.Card{types.Sorcery},
			Colors:      []color.Color{color.White},
			OracleText:  entreatTheAngelsOracleText,
			MiracleCost: opt.Val(cost.Mana{cost.X, cost.W, cost.W}),
			SpellAbility: opt.Val(game.Mode{
				Sequence: []game.Instruction{{
					Primitive: game.CreateToken{
						Amount: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
						Source: game.TokenDef(angelTokens.AngelToken40c64f08ab2f49338e0ed1a1c729008f),
					},
				}},
			}.Ability()),
		},
	}
}

func newZephyrim() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:        "Zephyrim",
			ManaCost:    opt.Val(cost.Mana{cost.O(3), cost.W}),
			Types:       []types.Card{types.Creature},
			Subtypes:    []types.Sub{types.Human, types.Warrior},
			Colors:      []color.Color{color.White},
			Power:       opt.Val(game.PT{Value: 3}),
			Toughness:   opt.Val(game.PT{Value: 3}),
			OracleText:  zephyrimOracleText,
			MiracleCost: opt.Val(cost.Mana{cost.O(1), cost.W}),
			StaticAbilities: []game.StaticAbility{
				{
					Text: "Squad {2}",
					KeywordAbilities: []game.KeywordAbility{
						game.SquadKeyword{Cost: cost.Mana{cost.O(2)}},
					},
				},
				game.FlyingStaticBody,
				game.VigilanceStaticBody,
			},
		},
	}
}

func newReforgeTheSoul() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:        "Reforge the Soul",
			ManaCost:    opt.Val(cost.Mana{cost.O(3), cost.R, cost.R}),
			Types:       []types.Card{types.Sorcery},
			Colors:      []color.Color{color.Red},
			OracleText:  reforgeTheSoulOracleText,
			MiracleCost: opt.Val(cost.Mana{cost.O(1), cost.R}),
			SpellAbility: opt.Val(game.Mode{
				Sequence: []game.Instruction{
					{Primitive: game.Discard{PlayerGroup: game.AllPlayersReference(), EntireHand: true}},
					{Primitive: game.Draw{Amount: game.Fixed(7), PlayerGroup: game.AllPlayersReference()}},
				},
			}.Ability()),
		},
	}
}
