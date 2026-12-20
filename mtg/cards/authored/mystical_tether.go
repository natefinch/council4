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

const mysticalTetherOracleID = "fb1a6986-39f7-4592-9039-7e30f5ccd009"
const mysticalTetherOracleText = "You may cast this spell as though it had flash if you pay {2} more to cast it.\nWhen this enchantment enters, exile target artifact or creature an opponent controls until this enchantment leaves the battlefield."

var MysticalTether = cardset.Entry{
	OracleID: mysticalTetherOracleID,
	Name:     "Mystical Tether",
	New:      newMysticalTether,
	Verification: "mtg/rules/mystical_tether_test.go: " +
		"TestMysticalTetherSurchargeExilesAndReturnsTarget/Mystical_Tether",
}

func newMysticalTether() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:           "Mystical Tether",
			ManaCost:       opt.Val(cost.Mana{cost.O(2), cost.W}),
			Colors:         []color.Color{color.White},
			Types:          []types.Card{types.Enchantment},
			FlashSurcharge: 2,
			OracleText:     mysticalTetherOracleText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: "When this enchantment enters, exile target artifact or creature an opponent controls until this enchantment leaves the battlefield.",
				Trigger: game.TriggerCondition{
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: "When this enchantment enters, exile target artifact or creature an opponent controls until this enchantment leaves the battlefield.",
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target artifact or creature an opponent controls",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypesAny: []types.Card{types.Artifact, types.Creature},
							Controller:       game.ControllerOpponent,
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.MovePermanent{
							Object:            game.TargetPermanentReference(0),
							Destination:       zone.Exile,
							UntilSourceLeaves: true,
						},
					}},
				}.Ability(),
			}},
		},
	}
}
