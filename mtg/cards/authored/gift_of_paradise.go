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

const giftOfParadiseOracleID = "43a86d36-9653-4498-a533-8b30b919cdbf"

var GiftOfParadise = cardset.Entry{
	OracleID: giftOfParadiseOracleID,
	Name:     "Gift of Paradise",
	New:      newGiftOfParadise,
	Verification: "mtg/rules/gift_of_paradise_test.go: " +
		"TestGiftOfParadiseCastsAndEnchantsLandForLifeAndMana",
}

func newGiftOfParadise() *game.CardDef {
	ability := game.TapManaChoiceCountAbility(
		"{T}: Add two mana of any one color.", 2,
		mana.W, mana.U, mana.B, mana.R, mana.G,
	)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:     "Gift of Paradise",
			ManaCost: opt.Val(cost.Mana{cost.O(2), cost.G}),
			Colors:   []color.Color{color.Green},
			Types:    []types.Card{types.Enchantment},
			Subtypes: []types.Sub{types.Aura},
			OracleText: "Enchant land\n" +
				"When this Aura enters, you gain 3 life.\n" +
				"Enchanted land has \"{T}: Add two mana of any one color.\"",
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&game.TargetSpec{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "land",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Land},
					}),
				}),
				{
					Text: "Enchanted land has \"{T}: Add two mana of any one color.\"",
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:        game.LayerAbility,
						Group:        game.AttachedObjectGroup(game.SourcePermanentReference()),
						AddAbilities: []game.Ability{&ability},
					}},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.GainLife{
						Player: game.ControllerReference(),
						Amount: game.Fixed(3),
					},
				}}}.Ability(),
			}},
		},
	}
}
