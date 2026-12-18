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

const (
	mercilessHarlequinOracleID = "10e0ccdf-9a31-402a-9fbf-f501ce63fa52"
	distractTheGuardsOracleID  = "5b3687e5-546f-4a70-aa5c-b7db3300a3f4"
	brotherhoodAmbushersID     = "aea65f96-3c76-4761-9a7a-2d5c10d75ca0"
	achillesDavenportOracleID  = "b921a672-721e-4bd8-a10b-a6de8c13c7d8"

	mercilessHarlequinEnterText = "When this creature enters, you draw a card and you lose 1 life."
	distractTheGuardsSpellText  = "Create three 1/1 white Human Rogue creature tokens."
	achillesDavenportBonusText  = "Other Assassins you control get +1/+1."
)

var (
	MercilessHarlequin = cardset.Entry{
		OracleID: mercilessHarlequinOracleID,
		Name:     "Merciless Harlequin",
		New:      newMercilessHarlequin,
		Verification: "mtg/rules/merciless_harlequin_test.go: " +
			"TestMercilessHarlequinFreerunningScenario/MercilessHarlequin",
	}
	DistractTheGuards = cardset.Entry{
		OracleID: distractTheGuardsOracleID,
		Name:     "Distract the Guards",
		New:      newDistractTheGuards,
		Verification: "mtg/rules/distract_the_guards_test.go: " +
			"TestDistractTheGuardsFreerunningScenario/DistractTheGuards",
	}
	BrotherhoodAmbushers = cardset.Entry{
		OracleID: brotherhoodAmbushersID,
		Name:     "Brotherhood Ambushers",
		New:      newBrotherhoodAmbushers,
		Verification: "mtg/rules/brotherhood_ambushers_test.go: " +
			"TestBrotherhoodAmbushersFreerunningScenario/BrotherhoodAmbushers",
	}
	AchillesDavenport = cardset.Entry{
		OracleID: achillesDavenportOracleID,
		Name:     "Achilles Davenport",
		New:      newAchillesDavenport,
		Verification: "mtg/rules/achilles_davenport_test.go: " +
			"TestAchillesDavenportFreerunningScenario/AchillesDavenport",
	}
)

var distractTheGuardsToken = &game.CardDef{CardFace: game.CardFace{
	Name:      "Human Rogue Token",
	Types:     []types.Card{types.Creature},
	Subtypes:  []types.Sub{types.Human, types.Rogue},
	Colors:    []color.Color{color.White},
	Power:     opt.Val(game.PT{Value: 1}),
	Toughness: opt.Val(game.PT{Value: 1}),
}}

func newMercilessHarlequin() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Merciless Harlequin",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Assassin},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: "Freerunning {1}{B} (You may cast this spell for its freerunning cost if you dealt combat damage to a player this turn with an Assassin or commander.)\n" + mercilessHarlequinEnterText,
			AlternativeCosts: []cost.Alternative{{
				Label:     "Freerunning {1}{B}",
				ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.B}),
				Condition: cost.AlternativeConditionFreerunning,
			}},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: mercilessHarlequinEnterText,
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
					Event:  game.EventPermanentEnteredBattlefield,
					Source: game.TriggerSourceSelf,
				}},
				Content: game.Mode{Sequence: []game.Instruction{
					{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
					{Primitive: game.LoseLife{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
				}}.Ability(),
			}},
		},
	}
}

func newDistractTheGuards() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Distract the Guards",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W, cost.W}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.White},
			OracleText: "Freerunning {1}{W} (You may cast this spell for its freerunning cost if you dealt combat damage to a player this turn with an Assassin or commander.)\n" + distractTheGuardsSpellText,
			AlternativeCosts: []cost.Alternative{{
				Label:     "Freerunning {1}{W}",
				ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.W}),
				Condition: cost.AlternativeConditionFreerunning,
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: distractTheGuardsSpellText,
				Sequence: []game.Instruction{{Primitive: game.CreateToken{
					Amount: game.Fixed(3),
					Source: game.TokenDef(distractTheGuardsToken),
				}}},
			}.Ability()),
		},
	}
}

func newBrotherhoodAmbushers() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Brotherhood Ambushers",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Assassin},
			Power:      opt.Val(game.PT{Value: 6}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: "Freerunning {3}{B} (You may cast this spell for its freerunning cost if you dealt combat damage to a player this turn with an Assassin or commander.)",
			AlternativeCosts: []cost.Alternative{{
				Label:     "Freerunning {3}{B}",
				ManaCost:  opt.Val(cost.Mana{cost.O(3), cost.B}),
				Condition: cost.AlternativeConditionFreerunning,
			}},
		},
	}
}

func newAchillesDavenport() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black),
		CardFace: game.CardFace{
			Name:       "Achilles Davenport",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U, cost.B}),
			Supertypes: []types.Super{types.Legendary},
			Colors:     []color.Color{color.Blue, color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Assassin},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: "Freerunning {U}{B} (You may cast this spell for its freerunning cost if you dealt combat damage to a player this turn with an Assassin or commander.)\nMenace (This creature can't be blocked except by two or more creatures.)\n" + achillesDavenportBonusText,
			AlternativeCosts: []cost.Alternative{{
				Label:     "Freerunning {U}{B}",
				ManaCost:  opt.Val(cost.Mana{cost.U, cost.B}),
				Condition: cost.AlternativeConditionFreerunning,
			}},
			StaticAbilities: []game.StaticAbility{
				game.MenaceStaticBody,
				{
					Text:           achillesDavenportBonusText,
					ZoneOfFunction: zone.Battlefield,
					ContinuousEffects: []game.ContinuousEffect{{
						Layer: game.LayerPowerToughnessModify,
						Group: game.BattlefieldGroup(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							SubtypesAny:   []types.Sub{types.Assassin},
							Controller:    game.ControllerYou,
							ExcludeSource: true,
						}),
						PowerDelta:     1,
						ToughnessDelta: 1,
					}},
				},
			},
		},
	}
}
