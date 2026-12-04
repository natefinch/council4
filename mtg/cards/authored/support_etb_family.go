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

const (
	expeditionRaptorOracleID = "0a44da1d-7914-4592-a00f-7e40e0d07f91"
	aerieAuxiliaryOracleID   = "0c97aea7-c997-45b4-a044-84fb5c07a021"
	saddlebackLagacOracleID  = "3d720d55-3df8-40fd-bc93-ad99c1105249"
	reliefCaptainOracleID    = "97e088a3-65eb-42f5-85b8-6aeb770a3f56"
)

const (
	supportTwoText   = "When this creature enters, support 2. (Put a +1/+1 counter on each of up to two other target creatures.)"
	supportThreeText = "When this creature enters, support 3. (Put a +1/+1 counter on each of up to three other target creatures.)"
)

var ExpeditionRaptor = cardset.Entry{
	OracleID:     expeditionRaptorOracleID,
	Name:         "Expedition Raptor",
	New:          newExpeditionRaptor,
	Verification: "mtg/rules/support_etb_family_test.go: TestExpeditionRaptorSupportTwoOnEntry",
}

var AerieAuxiliary = cardset.Entry{
	OracleID:     aerieAuxiliaryOracleID,
	Name:         "Aerie Auxiliary",
	New:          newAerieAuxiliary,
	Verification: "mtg/rules/support_etb_family_test.go: TestAerieAuxiliaryCanChooseOneSupportTarget",
}

var SaddlebackLagac = cardset.Entry{
	OracleID:     saddlebackLagacOracleID,
	Name:         "Saddleback Lagac",
	New:          newSaddlebackLagac,
	Verification: "mtg/rules/support_etb_family_test.go: TestSaddlebackLagacSupportTwoOnEntry",
}

var ReliefCaptain = cardset.Entry{
	OracleID:     reliefCaptainOracleID,
	Name:         "Relief Captain",
	New:          newReliefCaptain,
	Verification: "mtg/rules/support_etb_family_test.go: TestReliefCaptainSupportThreeOnEntry",
}

func newExpeditionRaptor() *game.CardDef {
	return newSupportETBCreature(
		"Expedition Raptor", supportTwoText, cost.Mana{cost.O(3), cost.W, cost.W},
		color.White, []types.Sub{types.Bird}, 2, 2, 2, true,
	)
}

func newAerieAuxiliary() *game.CardDef {
	return newSupportETBCreature(
		"Aerie Auxiliary", supportTwoText, cost.Mana{cost.O(3), cost.W},
		color.White, []types.Sub{types.Bird, types.Soldier}, 3, 3, 2, true,
	)
}

func newSaddlebackLagac() *game.CardDef {
	return newSupportETBCreature(
		"Saddleback Lagac", supportTwoText, cost.Mana{cost.O(3), cost.G},
		color.Green, []types.Sub{types.Lizard}, 3, 1, 2, false,
	)
}

func newReliefCaptain() *game.CardDef {
	return newSupportETBCreature(
		"Relief Captain", supportThreeText, cost.Mana{cost.O(2), cost.W, cost.W},
		color.White, []types.Sub{types.Kor, types.Knight, types.Ally}, 3, 2, 3, false,
	)
}

func newSupportETBCreature(name, supportText string, manaCost cost.Mana, cardColor color.Color, subtypes []types.Sub, power, toughness, support int, flying bool) *game.CardDef {
	oracleText := supportText
	staticAbilities := []game.StaticAbility(nil)
	if flying {
		oracleText = "Flying\n" + oracleText
		staticAbilities = append(staticAbilities, game.FlyingStaticBody)
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:               name,
			ManaCost:           opt.Val(manaCost),
			Types:              []types.Card{types.Creature},
			Subtypes:           subtypes,
			Colors:             []color.Color{cardColor},
			Power:              opt.Val(game.PT{Value: power}),
			Toughness:          opt.Val(game.PT{Value: toughness}),
			OracleText:         oracleText,
			StaticAbilities:    staticAbilities,
			TriggeredAbilities: []game.TriggeredAbility{supportETBAbility(supportText, support)},
		},
	}
}

func supportETBAbility(text string, amount int) game.TriggeredAbility {
	countWord := "two"
	if amount == 3 {
		countWord = "three"
	}
	return game.TriggeredAbility{
		Text: text,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:  game.EventPermanentEnteredBattlefield,
				Source: game.TriggerSourceSelf,
			},
		},
		Content: game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 0,
				MaxTargets: amount,
				Constraint: "up to " + countWord + " other target creatures",
				Allow:      game.TargetAllowPermanent,
				Selection: opt.Val(game.Selection{
					RequiredTypes: []types.Card{types.Creature},
					ExcludeSource: true,
				}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.AddCounter{
					Object:      game.AllTargetPermanentsReference(0),
					Amount:      game.Fixed(1),
					CounterKind: counter.PlusOnePlusOne,
				},
			}},
		}.Ability(),
	}
}
