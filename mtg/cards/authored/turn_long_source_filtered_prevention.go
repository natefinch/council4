package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const thwartTheEnemyText = "Prevent all damage that would be dealt this turn by creatures your opponents control."

const obscuringHazeText = "If you control a commander, you may cast this spell without paying its mana cost.\n" +
	thwartTheEnemyText

const (
	attackedThisStepPreventionTimingText = "Cast this spell only during the declare attackers step and only if you've been attacked this step."
	attackingCreaturePreventionText      = "Prevent all damage that would be dealt to you this turn by attacking creatures."
	attackedThisStepPreventionText       = attackedThisStepPreventionTimingText + "\n" + attackingCreaturePreventionText
)

var ThwartTheEnemy = cardset.Entry{
	OracleID: "5799baed-3457-4bf2-adf3-239a41dcc1c8",
	Name:     "Thwart the Enemy",
	New:      newThwartTheEnemy,
	Verification: "mtg/rules/turn_long_source_filtered_prevention_test.go: " +
		"TestTurnLongSourceFilteredPrevention/Thwart_the_Enemy; " +
		"printing a7101f35-d8c9-4320-bffc-8bb25000d103; " +
		"CR 2026-11-06 120.1, 120.2a-b, 120.4b, 514.2, 609.7b, 611.2a, " +
		"614.1, 615.1-4, 615.6",
}

func newThwartTheEnemy() *game.CardDef {
	return turnLongSourceFilteredPreventionSpell(
		"Thwart the Enemy",
		thwartTheEnemyText,
		cost.Mana{cost.O(2), cost.G},
		false,
	)
}

var ObscuringHaze = cardset.Entry{
	OracleID: "d0a31db0-69db-405c-99a3-945617900c54",
	Name:     "Obscuring Haze",
	New:      newObscuringHaze,
	Verification: "mtg/rules/turn_long_source_filtered_prevention_test.go: " +
		"TestTurnLongSourceFilteredPrevention/Obscuring_Haze; " +
		"printing 21c8e59c-edf1-4b4d-982d-3c891e7b96ba; " +
		"CR 2026-11-06 120.1, 120.2a-b, 120.4b, 514.2, 601.2b, 601.2f, " +
		"609.7b, 611.2a, 614.1, 615.1-4, 615.6, 903.3",
}

func newObscuringHaze() *game.CardDef {
	return turnLongSourceFilteredPreventionSpell(
		"Obscuring Haze",
		obscuringHazeText,
		cost.Mana{cost.O(2), cost.G},
		true,
	)
}

var DeepWood = cardset.Entry{
	OracleID: "3f01f627-9fbd-470b-8001-974784ccf421",
	Name:     "Deep Wood",
	New:      newDeepWood,
	Verification: "mtg/rules/turn_long_source_filtered_prevention_test.go: " +
		"TestTurnLongSourceFilteredPrevention/Deep_Wood; " +
		"printing cfa04db1-bf4a-4824-9dc9-f5c510ba62bc; " +
		"CR Wizards 2026-11-06 117.1a, 304.1, 506.4, 508.1k, 508.2, " +
		"508.4, 508.6, 601.2f-h, 120.1, 120.2a-b, 120.4b, 514.2, " +
		"609.7b, 611.2a, 615.1-4, 615.6",
}

func newDeepWood() *game.CardDef {
	return attackedThisStepDamagePreventionSpell("Deep Wood")
}

var HeavyFog = cardset.Entry{
	OracleID: "a2006755-8812-4aad-8567-e8df6e8923da",
	Name:     "Heavy Fog",
	New:      newHeavyFog,
	Verification: "mtg/rules/turn_long_source_filtered_prevention_test.go: " +
		"TestTurnLongSourceFilteredPrevention/Heavy_Fog; " +
		"printing 3932b9a6-1e55-4651-a740-920c4177c435; " +
		"CR Wizards 2026-11-06 117.1a, 304.1, 506.4, 508.1k, 508.2, " +
		"508.4, 508.6, 601.2f-h, 120.1, 120.2a-b, 120.4b, 514.2, " +
		"608.2h, 609.7b, 611.2a, 615.1-4, 615.6",
}

func newHeavyFog() *game.CardDef {
	return attackedThisStepDamagePreventionSpell("Heavy Fog")
}

func attackedThisStepDamagePreventionSpell(name string) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: attackedThisStepPreventionText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Green},
			StaticAbilities: []game.StaticAbility{{
				Text: attackedThisStepPreventionTimingText,
				CastRestriction: opt.Val(game.Condition{
					ControllerAttackedThisStep: true,
				}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: attackingCreaturePreventionText,
				Sequence: []game.Instruction{{
					Primitive: game.CreateReplacement{
						Duration: game.DurationThisTurn,
						Replacement: &game.ReplacementEffect{
							Description:               attackingCreaturePreventionText,
							MatchEvent:                game.EventDamageDealt,
							DamagePreventAll:          true,
							DamageRecipientController: true,
							DamageSourceSelection: &game.Selection{
								RequiredTypes: []types.Card{types.Creature},
								CombatState:   game.CombatStateAttacking,
							},
						},
					},
				}},
			}.Ability()),
		},
	}
}

func turnLongSourceFilteredPreventionSpell(name, oracleText string, manaCost cost.Mana, freeWithCommander bool) *game.CardDef {
	face := game.CardFace{
		Name:       name,
		ManaCost:   opt.Val(manaCost),
		Types:      []types.Card{types.Instant},
		Colors:     []color.Color{color.Green},
		OracleText: oracleText,
		SpellAbility: opt.Val(game.Mode{
			Text: thwartTheEnemyText,
			Sequence: []game.Instruction{{
				Primitive: game.CreateReplacement{
					Duration: game.DurationThisTurn,
					Replacement: &game.ReplacementEffect{
						Description:      thwartTheEnemyText,
						MatchEvent:       game.EventDamageDealt,
						DamagePreventAll: true,
						DamageSourceSelection: &game.Selection{
							RequiredTypesAny: []types.Card{types.Creature},
							Controller:       game.ControllerOpponent,
						},
					},
				},
			}},
		}.Ability()),
	}
	if freeWithCommander {
		face.AlternativeCosts = []cost.Alternative{{
			Label:     "Cast without paying its mana cost",
			Condition: cost.AlternativeConditionControlsCommander,
		}}
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace:      face,
	}
}
