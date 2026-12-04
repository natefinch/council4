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
	uncleIrohOracleID        = "8a98ddac-7341-4118-b188-51d8d03afd1d"
	uncleIrohFirebendingText = "Firebending 1 (Whenever this creature attacks, add {R}. This mana lasts until end of combat.)"
	uncleIrohLessonText      = "Lesson spells you cast cost {1} less to cast."
)

var UncleIroh = cardset.Entry{
	OracleID: uncleIrohOracleID,
	Name:     "Uncle Iroh",
	New:      newUncleIroh,
	Verification: "mtg/rules/uncle_iroh_test.go: " +
		"TestUncleIrohCastsDiscountedLessonAndFirebendsOnAttack",
}

func newUncleIroh() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Red),
		CardFace: game.CardFace{
			Name: "Uncle Iroh",
			ManaCost: opt.Val(cost.Mana{
				cost.O(1),
				cost.HybridMana(mana.R, mana.G),
				cost.HybridMana(mana.R, mana.G),
			}),
			Colors:     []color.Color{color.Green, color.Red},
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Noble, types.Sub("Ally")},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: uncleIrohFirebendingText + "\n" + uncleIrohLessonText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: uncleIrohFirebendingText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventAttackerDeclared,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.AddMana{
						Amount:                  game.Fixed(1),
						ManaColor:               mana.R,
						PersistUntilEndOfCombat: true,
					},
				}}}.Ability(),
			}},
			StaticAbilities: []game.StaticAbility{{
				Text: uncleIrohLessonText,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCostModifier,
					Duration:       game.DurationPermanent,
					AffectedPlayer: game.PlayerYou,
					CostModifier: game.CostModifier{
						Kind:             game.CostModifierSpell,
						GenericReduction: 1,
						CardSelection:    game.Selection{SubtypesAny: []types.Sub{types.Lesson}},
					},
				}},
			}},
		},
	}
}
