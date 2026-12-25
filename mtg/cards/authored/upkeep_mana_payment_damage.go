package authored

import (
	"fmt"

	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	minionOfTeveshSzatOracleID = "93fbf4a7-4283-4eec-afde-6780149b56df"
	forceOfNatureOracleID      = "e3c4c27d-f263-4c69-a4fe-2928136ff68b"

	minionOfTeveshSzatOracleText = "At the beginning of your upkeep, this creature deals 2 damage to you unless you pay {B}{B}.\n{T}: Target creature gets +3/-2 until end of turn."
	forceOfNatureOracleText      = "Trample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)\nAt the beginning of your upkeep, this creature deals 8 damage to you unless you pay {G}{G}{G}{G}."
	minionOfTeveshSzatUpkeepText = "At the beginning of your upkeep, this creature deals 2 damage to you unless you pay {B}{B}."
	forceOfNatureUpkeepText      = "At the beginning of your upkeep, this creature deals 8 damage to you unless you pay {G}{G}{G}{G}."
)

var MinionOfTeveshSzat = cardset.Entry{
	OracleID: minionOfTeveshSzatOracleID,
	Name:     "Minion of Tevesh Szat",
	New:      newMinionOfTeveshSzat,
	Verification: "mtg/rules/upkeep_mana_payment_damage_test.go: " +
		"TestMinionOfTeveshSzatUpkeepManaPaymentOrDamage/Minion_of_Tevesh_Szat",
}

var ForceOfNature = cardset.Entry{
	OracleID: forceOfNatureOracleID,
	Name:     "Force of Nature",
	New:      newForceOfNature,
	Verification: "mtg/rules/upkeep_mana_payment_damage_test.go: " +
		"TestForceOfNatureUpkeepManaPaymentOrDamage/Force_of_Nature",
}

func newMinionOfTeveshSzat() *game.CardDef {
	def := &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Minion of Tevesh Szat",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.B, cost.B, cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Demon, types.Minion},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: minionOfTeveshSzatOracleText,
			TriggeredAbilities: []game.TriggeredAbility{
				upkeepManaPaymentDamage(minionOfTeveshSzatUpkeepText, cost.Mana{cost.B, cost.B}, 2),
			},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            "{T}: Target creature gets +3/-2 until end of turn.",
				ZoneOfFunction:  zone.Battlefield,
				AdditionalCosts: cost.Tap,
				Content: game.Mode{
					Text: "Target creature gets +3/-2 until end of turn.",
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
						}),
					}},
					Sequence: []game.Instruction{{Primitive: game.ModifyPT{
						Object:         game.TargetPermanentReference(0),
						PowerDelta:     game.Fixed(3),
						ToughnessDelta: game.Fixed(-2),
						Duration:       game.DurationUntilEndOfTurn,
					}}},
				}.Ability(),
			}},
		},
	}
	return def
}

func newForceOfNature() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:               "Force of Nature",
			ManaCost:           opt.Val(cost.Mana{cost.O(2), cost.G, cost.G, cost.G, cost.G}),
			Colors:             []color.Color{color.Green},
			Types:              []types.Card{types.Creature},
			Subtypes:           []types.Sub{types.Elemental},
			Power:              opt.Val(game.PT{Value: 8}),
			Toughness:          opt.Val(game.PT{Value: 8}),
			OracleText:         forceOfNatureOracleText,
			StaticAbilities:    []game.StaticAbility{game.TrampleStaticBody},
			TriggeredAbilities: []game.TriggeredAbility{upkeepManaPaymentDamage(forceOfNatureUpkeepText, cost.Mana{cost.G, cost.G, cost.G, cost.G}, 8)},
		},
	}
}

func upkeepManaPaymentDamage(text string, paymentCost cost.Mana, damage int) game.TriggeredAbility {
	const paidResult = game.ResultKey("upkeep-mana-payment-damage-paid")
	return game.TriggeredAbility{
		Text: text,
		Trigger: game.TriggerCondition{
			Type: game.TriggerAt,
			Pattern: game.TriggerPattern{
				Event:  game.EventBeginningOfStep,
				Step:   game.StepUpkeep,
				Player: game.TriggerPlayerYou,
			},
		},
		Content: game.Mode{
			Text: text,
			Sequence: []game.Instruction{
				{
					Primitive: game.Pay{Payment: game.ResolutionPayment{
						Prompt:   fmt.Sprintf("Pay %s?", paymentCost.String()),
						ManaCost: opt.Val(paymentCost),
					}},
					PublishResult: paidResult,
				},
				{
					Primitive: game.Damage{
						Amount:       game.Fixed(damage),
						Recipient:    game.PlayerDamageRecipient(game.ControllerReference()),
						DamageSource: opt.Val(game.SourcePermanentReference()),
					},
					ResultGate: opt.Val(game.InstructionResultGate{
						Key:       paidResult,
						Succeeded: game.TriFalse,
					}),
				},
			},
		}.Ability(),
	}
}
