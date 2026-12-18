package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	ultramarinesHonourGuardOracleID = "74cd099c-8476-4f75-bc1a-8b166f696163"
	roadkillRodneyOracleID          = "cd8761ef-b57b-456b-aa12-374ac825087e"
	galadhrimBrigadeOracleID        = "da4bf807-93f3-41b7-8bfd-aa63a551754e"

	ultramarinesHonourGuardText = "Squad {2} (As an additional cost to cast this spell, you may pay {2} any number of times. When this creature enters, create that many tokens that are copies of it.)\nOther creatures you control get +1/+1."
	roadkillRodneyText          = "Squad {3} (As an additional cost to cast this spell, you may pay {3} any number of times. When this creature enters, create that many tokens that are copies of it.)\nDeathtouch\nWhenever this creature deals combat damage to a player, create a Mutagen token."
	galadhrimBrigadeText        = "Squad {1}{G} (As an additional cost to cast this spell, you may pay {1}{G} any number of times. When this creature enters, create that many tokens that are copies of it.)\nOther Elves you control get +1/+1."
)

var (
	UltramarinesHonourGuard = cardset.Entry{
		OracleID: ultramarinesHonourGuardOracleID,
		Name:     "Ultramarines Honour Guard",
		New:      newUltramarinesHonourGuard,
		Verification: "mtg/rules/ultramarines_honour_guard_test.go: " +
			"TestAuthoredUltramarinesHonourGuardScenario",
	}
	RoadkillRodney = cardset.Entry{
		OracleID: roadkillRodneyOracleID,
		Name:     "Roadkill Rodney",
		New:      newRoadkillRodney,
		Verification: "mtg/rules/roadkill_rodney_test.go: " +
			"TestAuthoredRoadkillRodneyScenario",
	}
	GaladhrimBrigade = cardset.Entry{
		OracleID: galadhrimBrigadeOracleID,
		Name:     "Galadhrim Brigade",
		New:      newGaladhrimBrigade,
		Verification: "mtg/rules/galadhrim_brigade_test.go: " +
			"TestAuthoredGaladhrimBrigadeScenario",
	}
)

func newUltramarinesHonourGuard() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Ultramarines Honour Guard",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Astartes, types.Warrior},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: ultramarinesHonourGuardText,
			StaticAbilities: []game.StaticAbility{
				{
					Text: "Squad {2}",
					KeywordAbilities: []game.KeywordAbility{
						game.SquadKeyword{Cost: cost.Mana{cost.O(2)}},
					},
				},
				{
					Text: "Other creatures you control get +1/+1.",
					ContinuousEffects: []game.ContinuousEffect{{
						Duration: game.DurationPermanent,
						Group: game.BattlefieldGroup(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							Controller:    game.ControllerYou,
							ExcludeSource: true,
						}),
						Layer:          game.LayerPowerToughnessModify,
						PowerDelta:     1,
						ToughnessDelta: 1,
					}},
				},
			},
		},
	}
}

func newRoadkillRodney() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name:       "Roadkill Rodney",
			ManaCost:   opt.Val(cost.Mana{cost.O(2)}),
			Types:      []types.Card{types.Artifact, types.Creature},
			Subtypes:   []types.Sub{types.Robot},
			Colors:     []color.Color{},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: roadkillRodneyText,
			StaticAbilities: []game.StaticAbility{{
				Text: "Squad {3}",
				KeywordAbilities: []game.KeywordAbility{
					game.SquadKeyword{Cost: cost.Mana{cost.O(3)}},
				},
			}, game.DeathtouchStaticBody},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: "Whenever this creature deals combat damage to a player, create a Mutagen token.",
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:               game.EventDamageDealt,
						Source:              game.TriggerSourceSelf,
						Subject:             game.TriggerSubjectDamageSource,
						DamageRecipient:     game.DamageRecipientPlayer,
						RequireCombatDamage: true,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.CreateToken{
						Amount: game.Fixed(1),
						Source: game.TokenDef(roadkillRodneyMutagenToken),
					},
				}}}.Ability(),
			}},
		},
	}
}

func newGaladhrimBrigade() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Galadhrim Brigade",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elf, types.Soldier},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: galadhrimBrigadeText,
			StaticAbilities: []game.StaticAbility{
				{
					Text: "Squad {1}{G}",
					KeywordAbilities: []game.KeywordAbility{
						game.SquadKeyword{Cost: cost.Mana{cost.O(1), cost.G}},
					},
				},
				{
					Text: "Other Elves you control get +1/+1.",
					ContinuousEffects: []game.ContinuousEffect{{
						Duration: game.DurationPermanent,
						Group: game.BattlefieldGroup(game.Selection{
							SubtypesAny:   []types.Sub{types.Elf},
							Controller:    game.ControllerYou,
							ExcludeSource: true,
						}),
						Layer:          game.LayerPowerToughnessModify,
						PowerDelta:     1,
						ToughnessDelta: 1,
					}},
				},
			},
		},
	}
}

var roadkillRodneyMutagenToken = newRoadkillRodneyMutagenToken()

func newRoadkillRodneyMutagenToken() *game.CardDef {
	return &game.CardDef{
		CardFace: game.CardFace{
			Name:     "Mutagen",
			Types:    []types.Card{types.Artifact},
			Subtypes: []types.Sub{types.Mutagen},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:     "{1}, {T}, Sacrifice this token: Put a +1/+1 counter on target creature. Activate only as a sorcery.",
				ManaCost: opt.Val(cost.Mana{cost.O(1)}),
				AdditionalCosts: []cost.Additional{
					{Kind: cost.AdditionalTap, CounterKind: counter.PlusOnePlusOne},
					{Kind: cost.AdditionalSacrificeSource, Text: "Sacrifice this token", Amount: 1, CounterKind: counter.PlusOnePlusOne},
				},
				ZoneOfFunction: zone.Battlefield,
				Timing:         game.SorceryOnly,
				Content: game.AbilityContent{
					Modes: []game.Mode{{
						Targets: []game.TargetSpec{{
							MinTargets: 1,
							MaxTargets: 1,
							Constraint: "target creature",
							Allow:      game.TargetAllowPermanent,
							Selection:  opt.Val(game.Selection{RequiredTypesAny: []types.Card{types.Creature}}),
						}},
						Sequence: []game.Instruction{{
							Primitive: game.AddCounter{
								Amount:      game.Fixed(1),
								Object:      game.TargetPermanentReference(0),
								CounterKind: counter.PlusOnePlusOne,
							},
						}},
					}},
					MinModes: 1,
					MaxModes: 1,
				},
			}},
		},
	}
}
