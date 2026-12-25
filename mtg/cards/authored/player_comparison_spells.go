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

var (
	SunsetRevelry = cardset.Entry{
		OracleID: "65779f3b-7fc5-4847-99d7-78f697d34c3d",
		Name:     "Sunset Revelry",
		New:      newSunsetRevelry,
		Verification: "mtg/rules/player_comparison_spells_test.go: " +
			"TestPlayerComparisonSpells/Sunset_Revelry",
	}
	TimelyReinforcements = cardset.Entry{
		OracleID: "64f4f0ed-e924-459e-86a4-8202fae6ef3e",
		Name:     "Timely Reinforcements",
		New:      newTimelyReinforcements,
		Verification: "mtg/rules/player_comparison_spells_test.go: " +
			"TestPlayerComparisonSpells/Timely_Reinforcements",
	}
	SurvivalCache = cardset.Entry{
		OracleID: "5fb8be5a-3666-4680-84e2-341cb269df07",
		Name:     "Survival Cache",
		New:      newSurvivalCache,
		Verification: "mtg/rules/player_comparison_spells_test.go: " +
			"TestPlayerComparisonSpells/Survival_Cache",
	}
	PulseOfTheFields = cardset.Entry{
		OracleID: "fc401c08-514d-43ea-9f57-6c3afe7c2652",
		Name:     "Pulse of the Fields",
		New:      newPulseOfTheFields,
		Verification: "mtg/rules/player_comparison_spells_test.go: " +
			"TestPlayerComparisonSpells/Pulse_of_the_Fields",
	}
)

func newSunsetRevelry() *game.CardDef {
	const text = "If an opponent has more life than you, you gain 4 life.\n" +
		"If an opponent controls more creatures than you, create two 1/1 white Human creature tokens.\n" +
		"If an opponent has more cards in hand than you, draw a card."
	return comparisonSorcery("Sunset Revelry", text, cost.Mana{cost.O(1), cost.W}, []game.Instruction{
		playerComparisonInstruction(game.GainLife{
			Player: game.ControllerReference(), Amount: game.Fixed(4),
		}, game.PlayerLife, game.PlayerMaximum),
		playerComparisonInstruction(game.CreateToken{
			Amount: game.Fixed(2), Source: game.TokenDef(playerComparisonToken("Human Token", types.Human)),
		}, game.PlayerCreatureCount, game.PlayerMaximum),
		playerComparisonInstruction(game.Draw{
			Player: game.ControllerReference(), Amount: game.Fixed(1),
		}, game.PlayerHandSize, game.PlayerMaximum),
	})
}

func newTimelyReinforcements() *game.CardDef {
	const text = "If you have less life than an opponent, you gain 6 life. " +
		"If you control fewer creatures than an opponent, create three 1/1 white Soldier creature tokens."
	return comparisonSorcery("Timely Reinforcements", text, cost.Mana{cost.O(2), cost.W}, []game.Instruction{
		playerComparisonInstruction(game.GainLife{
			Player: game.ControllerReference(), Amount: game.Fixed(6),
		}, game.PlayerLife, game.PlayerMaximum),
		playerComparisonInstruction(game.CreateToken{
			Amount: game.Fixed(3), Source: game.TokenDef(playerComparisonToken("Soldier Token", types.Soldier)),
		}, game.PlayerCreatureCount, game.PlayerMaximum),
	})
}

func newSurvivalCache() *game.CardDef {
	const text = "You gain 2 life. Then if you have more life than an opponent, draw a card.\n" +
		"Rebound (If you cast this spell from your hand, exile it as it resolves. At the beginning of your next upkeep, " +
		"you may cast this card from exile without paying its mana cost.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name: "Survival Cache",
			ManaCost: opt.Val(cost.Mana{
				cost.O(2),
				cost.W,
			}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Sorcery},
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				game.ReboundStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text: "You gain 2 life. Then if you have more life than an opponent, draw a card.",
				Sequence: []game.Instruction{
					{Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(2)}},
					playerComparisonInstruction(game.Draw{
						Player: game.ControllerReference(), Amount: game.Fixed(1),
					}, game.PlayerLife, game.PlayerMinimum),
				},
			}.Ability()),
		},
	}
}

func newPulseOfTheFields() *game.CardDef {
	const text = "You gain 4 life. Then if an opponent has more life than you, " +
		"return Pulse of the Fields to its owner's hand."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Pulse of the Fields",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W, cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Instant},
			OracleText: text,
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Sequence: []game.Instruction{
					{Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(4)}},
					playerComparisonInstruction(game.MoveResolvingSpell{Destination: zone.Hand},
						game.PlayerLife, game.PlayerMaximum),
				},
			}.Ability()),
		},
	}
}

func comparisonSorcery(name, text string, manaCost cost.Mana, sequence []game.Instruction) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Sorcery},
			OracleText: text,
			SpellAbility: opt.Val(game.Mode{
				Text:     text,
				Sequence: sequence,
			}.Ability()),
		},
	}
}

func playerComparisonToken(name string, subtype types.Sub) *game.CardDef {
	return &game.CardDef{
		CardFace: game.CardFace{
			Name:      name,
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{subtype},
			Colors:    []color.Color{color.White},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
		},
	}
}

func playerComparisonInstruction(primitive game.Primitive, measure game.PlayerMeasure, extremum game.PlayerExtremum) game.Instruction {
	condition := game.Condition{
		PlayerComparison: opt.Val(game.PlayerComparisonCondition{
			Comparison: game.PlayerComparison{
				Measure:  measure,
				Scope:    game.CompareOpponents,
				Extremum: extremum,
			},
			Relation: game.OpponentOutranksController,
		}),
	}
	return game.Instruction{
		Primitive: primitive,
		Condition: opt.Val(game.EffectCondition{Condition: opt.Val(condition)}),
	}
}
