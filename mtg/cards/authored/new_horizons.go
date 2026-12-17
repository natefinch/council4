package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const newHorizonsOracleID = "8834d3c9-cdb5-423b-bc78-94a94add5e74"

var NewHorizons = cardset.Entry{
	OracleID: newHorizonsOracleID,
	Name:     "New Horizons",
	New:      newNewHorizons,
	Verification: "mtg/rules/new_horizons_test.go: " +
		"TestNewHorizonsCastsEnchantsLandCountersCreatureAndGrantsMana",
}

func newNewHorizons() *game.CardDef {
	ability := game.TapManaChoiceCountAbility(
		"{T}: Add two mana of any one color.", 2,
		mana.W, mana.U, mana.B, mana.R, mana.G,
	)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:     "New Horizons",
			ManaCost: opt.Val(cost.Mana{cost.O(2), cost.G}),
			Colors:   []color.Color{color.Green},
			Types:    []types.Card{types.Enchantment},
			Subtypes: []types.Sub{types.Aura},
			OracleText: "Enchant land\n" +
				"When this Aura enters, put a +1/+1 counter on target creature you control.\n" +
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
				Text: "When this Aura enters, put a +1/+1 counter on target creature you control.",
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature you control",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							Controller:    game.ControllerYou,
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.AddCounter{
							Object:      game.TargetPermanentReference(0),
							Amount:      game.Fixed(1),
							CounterKind: counter.PlusOnePlusOne,
						},
					}},
				}.Ability(),
			}},
		},
	}
}
