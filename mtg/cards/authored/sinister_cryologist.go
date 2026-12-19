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
	sinisterCryologistOracleID   = "be3038ff-b39e-4d2e-97ee-85de074ccfd3"
	sinisterCryologistEnterText  = "When this creature enters, target creature an opponent controls gets -3/-0 until end of turn."
	sinisterCryologistWarpText   = "Warp {U} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)"
	sinisterCryologistOracleText = sinisterCryologistEnterText + "\n" + sinisterCryologistWarpText
)

var SinisterCryologist = cardset.Entry{
	OracleID: sinisterCryologistOracleID,
	Name:     "Sinister Cryologist",
	New:      newSinisterCryologist,
	Verification: "mtg/rules/sinister_cryologist_test.go: " +
		"TestSinisterCryologistWarpDebuffAndLaterRecast/Sinister_Cryologist",
}

func newSinisterCryologist() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Sinister Cryologist",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Jellyfish, types.Wizard},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: sinisterCryologistOracleText,
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.U}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: sinisterCryologistEnterText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: sinisterCryologistEnterText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "creature an opponent controls",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							Controller:    game.ControllerOpponent,
						}),
					}},
					Sequence: []game.Instruction{{Primitive: game.ModifyPT{
						Object:         game.TargetPermanentReference(0),
						PowerDelta:     game.Fixed(-3),
						ToughnessDelta: game.Fixed(0),
						Duration:       game.DurationUntilEndOfTurn,
					}}},
				}.Ability(),
			}},
		},
	}
}
