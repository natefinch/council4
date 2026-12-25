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

const (
	ghazbanOgreOracleID        = "d361bdd4-afb8-493d-9091-ebe22f215834"
	undercoverButlerOracleID   = "ff135dc7-31c8-41d6-a5d5-626217844d09"
	gloriousEnforcerOracleID   = "3dcbbbeb-4efe-4363-bfb4-b7d7f803bafa"
	ghazbanOgreUpkeepText      = "At the beginning of your upkeep, if a player has more life than each other player, the player with the most life gains control of this creature."
	undercoverButlerAttackText = "Whenever this creature attacks the player with the most life or tied for most life, it can't be blocked this turn."
	gloriousEnforcerCombatText = "At the beginning of each combat, if you have more life than an opponent, this creature gains double strike until end of turn."
)

var GhazbanOgre = cardset.Entry{
	OracleID: ghazbanOgreOracleID,
	Name:     "Ghazbán Ogre",
	New:      newGhazbanOgre,
	Verification: "mtg/rules/ghazban_ogre_test.go: " +
		"TestGhazbanOgreUniqueLeaderUpkeep/unique_leader_at_resolution_gains_control",
}

var UndercoverButler = cardset.Entry{
	OracleID: undercoverButlerOracleID,
	Name:     "Undercover Butler",
	New:      newUndercoverButler,
	Verification: "mtg/rules/undercover_butler_test.go: " +
		"TestUndercoverButlerAttackComparisonGrant/tied_leading_player_stays_unblockable_after_totals_change",
}

var GloriousEnforcer = cardset.Entry{
	OracleID: gloriousEnforcerOracleID,
	Name:     "Glorious Enforcer",
	New:      newGloriousEnforcer,
	Verification: "mtg/rules/glorious_enforcer_test.go: " +
		"TestGloriousEnforcerLifeCheckGainsDoubleStrike/different_opponent_satisfies_recheck",
}

func newGhazbanOgre() *game.CardDef {
	comparison := game.PlayerComparison{Measure: game.PlayerLife}
	condition := game.Condition{PlayerComparison: opt.Val(game.PlayerComparisonCondition{
		Comparison: comparison,
		Relation:   game.UniquePlayerLeader,
	})}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Ghazbán Ogre",
			ManaCost:   opt.Val(cost.Mana{cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Ogre},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: ghazbanOgreUpkeepText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: ghazbanOgreUpkeepText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event:      game.EventBeginningOfStep,
						Controller: game.TriggerControllerYou,
						Step:       game.StepUpkeep,
					},
					InterveningCondition: opt.Val(condition),
				},
				Content: game.Mode{Text: ghazbanOgreUpkeepText, Sequence: []game.Instruction{{
					Primitive: game.ApplyContinuous{
						Object:   opt.Val(game.SourcePermanentReference()),
						Duration: game.DurationPermanent,
						ContinuousEffects: []game.ContinuousEffect{{
							Layer:            game.LayerControl,
							NewControllerRef: opt.Val(game.UniqueLeaderReference(comparison)),
						}},
					},
				}}}.Ability(),
			}},
		},
	}
}

func newUndercoverButler() *game.CardDef {
	comparison := game.PlayerComparison{Measure: game.PlayerLife}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black),
		CardFace: game.CardFace{
			Name:       "Undercover Butler",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.HybridMana(mana.U, mana.B)}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Rogue},
			Colors:     []color.Color{color.Blue, color.Black},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: undercoverButlerAttackText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: undercoverButlerAttackText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventAttackerDeclared,
						Source: game.TriggerSourceSelf,
						AttackComparison: opt.Val(game.AttackPlayerComparison{
							Comparison: comparison,
							Subject:    game.AttackedPlayerComparison,
						}),
					},
				},
				Content: game.Mode{Text: undercoverButlerAttackText, Sequence: []game.Instruction{{
					Primitive: game.ApplyRule{
						Object: opt.Val(game.SourcePermanentReference()),
						RuleEffects: []game.RuleEffect{{
							Kind: game.RuleEffectCantBeBlocked,
						}},
						Duration: game.DurationThisTurn,
					},
				}}}.Ability(),
			}},
		},
	}
}

func newGloriousEnforcer() *game.CardDef {
	opponentComparison := game.PlayerComparison{
		Measure:  game.PlayerLife,
		Scope:    game.CompareOpponents,
		Extremum: game.PlayerMinimum,
	}
	condition := game.Condition{PlayerComparison: opt.Val(game.PlayerComparisonCondition{
		Comparison: opponentComparison,
		Relation:   game.OpponentOutranksController,
	})}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Glorious Enforcer",
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.W, cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Angel},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: "Flying, lifelink\n" + gloriousEnforcerCombatText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.LifelinkStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: gloriousEnforcerCombatText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event: game.EventBeginningOfStep,
						Step:  game.StepBeginningOfCombat,
					},
					InterveningCondition: opt.Val(condition),
				},
				Content: game.Mode{Text: gloriousEnforcerCombatText, Sequence: []game.Instruction{{
					Primitive: game.ApplyContinuous{
						Object:   opt.Val(game.SourcePermanentReference()),
						Duration: game.DurationUntilEndOfTurn,
						ContinuousEffects: []game.ContinuousEffect{{
							Layer:       game.LayerAbility,
							AddKeywords: []game.Keyword{game.DoubleStrike},
						}},
					},
				}}}.Ability(),
			}},
		},
	}
}
