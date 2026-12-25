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
	flareOfMaliceOracleID = "4ce156f8-6b0b-41ce-9e8f-b2735c757406"
	flareOfMaliceText     = "You may sacrifice a nontoken black creature rather than pay this spell's mana cost.\nEach opponent sacrifices a creature or planeswalker with the greatest mana value among creatures and planeswalkers they control."
	flareOfMaliceEffect   = "Each opponent sacrifices a creature or planeswalker with the greatest mana value among creatures and planeswalkers they control."
)

var FlareOfMalice = cardset.Entry{
	OracleID: flareOfMaliceOracleID,
	Name:     "Flare of Malice",
	New:      newFlareOfMalice,
	Verification: "mtg/rules/greatest_mana_value_edict_test.go: " +
		"TestFlareOfMaliceAlternativeCostAndGreatestManaValueEdict",
}

func newFlareOfMalice() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Flare of Malice",
			OracleText: flareOfMaliceText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B, cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			AlternativeCosts: []cost.Alternative{{
				Label:    "Sacrifice a nontoken black creature",
				ManaCost: opt.Val(cost.Mana{}),
				AdditionalCosts: []cost.Additional{{
					Kind:               cost.AdditionalSacrifice,
					Text:               "Sacrifice a nontoken black creature",
					Amount:             1,
					MatchPermanentType: true,
					PermanentType:      types.Creature,
					MatchCardColor:     true,
					CardColor:          color.Black,
					RequireNonToken:    true,
				}},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: flareOfMaliceEffect,
				Sequence: []game.Instruction{{Primitive: game.SacrificePermanents{
					PlayerGroup: game.OpponentsReference(),
					Amount:      game.Fixed(1),
					Selection: game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker},
					},
					Extremum: game.PermanentChoiceGreatestManaValue,
				}}},
			}.Ability()),
		},
	}
}
