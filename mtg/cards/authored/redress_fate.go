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

const redressFateOracleID = "e8ff6780-5f22-42fa-a7c1-7406e8203063"

const redressFateOracleText = "Return all artifact and enchantment cards from your graveyard to the battlefield.\n" +
	"Miracle {3}{W} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)"

var RedressFate = cardset.Entry{
	OracleID: redressFateOracleID,
	Name:     "Redress Fate",
	New:      newRedressFate,
	Verification: "mtg/rules/redress_fate_test.go: " +
		"TestAuthoredRedressFateMiracleScenario/Redress_Fate",
}

func newRedressFate() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:        "Redress Fate",
			OracleText:  redressFateOracleText,
			ManaCost:    opt.Val(cost.Mana{cost.O(6), cost.W, cost.W}),
			Types:       []types.Card{types.Sorcery},
			Colors:      []color.Color{color.White},
			MiracleCost: opt.Val(cost.Mana{cost.O(3), cost.W}),
			SpellAbility: opt.Val(game.Mode{
				Text: "Return all artifact and enchantment cards from your graveyard to the battlefield.",
				Sequence: []game.Instruction{{
					Primitive: game.MassReturnFromGraveyard{
						Player: game.ControllerReference(),
						Selection: game.Selection{
							RequiredTypesAny: []types.Card{types.Artifact, types.Enchantment},
						},
						Destination: zone.Battlefield,
					},
				}},
			}.Ability()),
		},
	}
}
