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
	stupefyingTouchOracleID    = "566eafea-c8c2-43d6-b491-f20de276cdb6"
	stupefyingTouchDrawText    = "When this Aura enters, draw a card."
	stupefyingTouchAbilityText = "Enchanted creature's activated abilities can't be activated."
)

var StupefyingTouch = cardset.Entry{
	OracleID: stupefyingTouchOracleID,
	Name:     "Stupefying Touch",
	New:      newStupefyingTouch,
	Verification: "mtg/rules/stupefying_touch_test.go: " +
		"TestStupefyingTouchOracleBehavior/Stupefying_Touch",
}

func newStupefyingTouch() *game.CardDef {
	target := game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "creature",
		Allow:      game.TargetAllowPermanent,
		Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Stupefying Touch",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			OracleText: "Enchant creature\n" + stupefyingTouchDrawText + "\n" + stupefyingTouchAbilityText,
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&target),
				{
					Text: stupefyingTouchAbilityText,
					RuleEffects: []game.RuleEffect{{
						Kind:             game.RuleEffectCantActivateAbilitiesOfPermanent,
						AffectedAttached: true,
					}},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: stupefyingTouchDrawText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: stupefyingTouchDrawText,
					Sequence: []game.Instruction{{
						Primitive: game.Draw{
							Player: game.ControllerReference(),
							Amount: game.Fixed(1),
						},
					}},
				}.Ability(),
			}},
		},
	}
}
