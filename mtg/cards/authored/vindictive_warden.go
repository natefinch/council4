package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	vindictiveWardenOracleID        = "43b339ec-4d7d-41ac-a5ab-96c6a6de00e2"
	vindictiveWardenMenaceText      = "Menace (This creature can't be blocked except by two or more creatures.)"
	vindictiveWardenFirebendingText = "Firebending 1 (Whenever this creature attacks, add {R}. " +
		"This mana lasts until end of combat.)"
	vindictiveWardenDamageText = "{3}: This creature deals 1 damage to each opponent."
)

var VindictiveWarden = cardset.Entry{
	OracleID: vindictiveWardenOracleID,
	Name:     "Vindictive Warden",
	New:      newVindictiveWarden,
	Verification: "mtg/rules/vindictive_warden_test.go: " +
		"TestVindictiveWardenAttacksAndUsesFirebendingToDamageEachOpponent",
}

func newVindictiveWarden() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Red),
		CardFace: game.CardFace{
			Name:      "Vindictive Warden",
			ManaCost:  opt.Val(cost.Mana{cost.O(2), cost.HybridMana(mana.B, mana.R)}),
			Colors:    []color.Color{color.Black, color.Red},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Human, types.Soldier},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 3}),
			OracleText: vindictiveWardenMenaceText + "\n" + vindictiveWardenFirebendingText + "\n" +
				vindictiveWardenDamageText,
			StaticAbilities: []game.StaticAbility{game.MenaceStaticBody},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: vindictiveWardenFirebendingText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventAttackerDeclared,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.AddMana{
						ManaColor:               mana.R,
						Amount:                  game.Fixed(1),
						PersistUntilEndOfCombat: true,
					},
				}}}.Ability(),
			}},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:           vindictiveWardenDamageText,
				ZoneOfFunction: zone.Battlefield,
				ManaCost:       opt.Val(cost.Mana{cost.O(3)}),
				Content: game.Mode{
					Text: vindictiveWardenDamageText,
					Sequence: []game.Instruction{{
						Primitive: game.Damage{
							Amount:    game.Fixed(1),
							Recipient: game.PlayerGroupDamageRecipient(game.OpponentsReference()),
						},
					}},
				}.Ability(),
			}},
		},
	}
}
