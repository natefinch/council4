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
	maiAndZukoOracleID        = "b86ba0aa-89f3-4924-b3c4-f7ca44468e9b"
	maiAndZukoFirebendingText = "Firebending 3"
	maiAndZukoFlashText       = "You may cast Ally spells and artifact spells as though they had flash."
)

var MaiAndZuko = cardset.Entry{
	OracleID: maiAndZukoOracleID,
	Name:     "Mai and Zuko",
	New:      newMaiAndZuko,
	Verification: "mtg/rules/mai_and_zuko_test.go: " +
		"TestMaiAndZukoFirebendingAndFilteredFlash",
}

func newMaiAndZuko() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black, color.Red),
		CardFace: game.CardFace{
			Name:       "Mai and Zuko",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U, cost.B, cost.R}),
			Colors:     []color.Color{color.Blue, color.Black, color.Red},
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Noble, types.Sub("Ally")},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: maiAndZukoFirebendingText + "\n" + maiAndZukoFlashText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: maiAndZukoFirebendingText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventAttackerDeclared,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.AddMana{
						Amount:                  game.Fixed(3),
						ManaColor:               mana.R,
						PersistUntilEndOfCombat: true,
					},
				}}}.Ability(),
			}},
			StaticAbilities: []game.StaticAbility{{
				Text: maiAndZukoFlashText,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCastSpellsAsThoughFlash,
					Duration:       game.DurationPermanent,
					AffectedPlayer: game.PlayerYou,
					SpellCharacteristicFilters: []game.CharacteristicFilter{
						{Subtypes: []types.Sub{types.Sub("Ally")}},
						{Types: []types.Card{types.Artifact}},
					},
				}},
			}},
		},
	}
}
