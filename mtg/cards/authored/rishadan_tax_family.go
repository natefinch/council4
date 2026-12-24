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
	rishadanCutpurseOracleID = "147e0e74-f76b-4f0a-951f-d39afdd72c02"
	rishadanFootpadOracleID  = "a59f147b-3e03-4e82-aa34-48c220ea32e6"
	rishadanBrigandOracleID  = "ae2db472-c699-4c39-aa35-c359ac42df4e"

	rishadanCutpurseTriggerText = "When this creature enters, each opponent sacrifices a permanent of their choice unless they pay {1}."
	rishadanFootpadTriggerText  = "When this creature enters, each opponent sacrifices a permanent of their choice unless they pay {2}."
	rishadanBrigandTriggerText  = "When this creature enters, each opponent sacrifices a permanent of their choice unless they pay {3}."
	rishadanBrigandBlockText    = "This creature can block only creatures with flying."
)

var RishadanCutpurse = cardset.Entry{
	OracleID:     rishadanCutpurseOracleID,
	Name:         "Rishadan Cutpurse",
	New:          newRishadanCutpurse,
	Verification: "mtg/rules/rishadan_tax_family_test.go: TestRishadanCutpurseResolvesETB",
}

var RishadanFootpad = cardset.Entry{
	OracleID:     rishadanFootpadOracleID,
	Name:         "Rishadan Footpad",
	New:          newRishadanFootpad,
	Verification: "mtg/rules/rishadan_tax_family_test.go: TestRishadanFootpadResolvesETB",
}

var RishadanBrigand = cardset.Entry{
	OracleID:     rishadanBrigandOracleID,
	Name:         "Rishadan Brigand",
	New:          newRishadanBrigand,
	Verification: "mtg/rules/rishadan_tax_family_test.go: TestRishadanBrigandResolvesETBAndBlocksFlying",
}

func newRishadanCutpurse() *game.CardDef {
	return newRishadanTaxCreature("Rishadan Cutpurse", rishadanCutpurseTriggerText, cost.Mana{cost.O(2), cost.U}, 1, 1, 1, false)
}

func newRishadanFootpad() *game.CardDef {
	return newRishadanTaxCreature("Rishadan Footpad", rishadanFootpadTriggerText, cost.Mana{cost.O(3), cost.U}, 2, 2, 2, false)
}

func newRishadanBrigand() *game.CardDef {
	return newRishadanTaxCreature("Rishadan Brigand", rishadanBrigandTriggerText, cost.Mana{cost.O(4), cost.U}, 3, 2, 3, true)
}

func newRishadanTaxCreature(name, triggerText string, manaCost cost.Mana, power, toughness, tax int, flying bool) *game.CardDef {
	oracleText := triggerText
	staticAbilities := []game.StaticAbility(nil)
	if flying {
		oracleText = "Flying\n" + triggerText + "\n" + rishadanBrigandBlockText
		staticAbilities = append(staticAbilities,
			game.FlyingStaticBody,
			game.StaticAbility{
				Text: rishadanBrigandBlockText,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCanBlockOnlyCreaturesWith,
					AffectedSource: true,
					BlockerRestriction: game.BlockerRestriction{
						Kind: game.BlockerRestrictionFlying,
					},
				}},
			},
		)
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:            name,
			ManaCost:        opt.Val(manaCost),
			Colors:          []color.Color{color.Blue},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Human, types.Pirate},
			Power:           opt.Val(game.PT{Value: power}),
			Toughness:       opt.Val(game.PT{Value: toughness}),
			OracleText:      oracleText,
			StaticAbilities: staticAbilities,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: triggerText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.SacrificePermanents{
						PlayerGroup:           game.OpponentsReference(),
						Amount:                game.Fixed(1),
						UnlessPaysGenericMana: tax,
					},
				}}}.Ability(),
			}},
		},
	}
}
