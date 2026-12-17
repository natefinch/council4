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

const torporOrbText = "Creatures entering don't cause abilities to trigger."

var TorporOrb = cardset.Entry{
	OracleID: "97326cad-b13c-4e52-82ce-850a39e5ff08",
	Name:     "Torpor Orb",
	New:      newTorporOrb,
	Verification: "mtg/rules/torpor_orb_test.go: TestTorporOrbSuppressesItsControllerCreatureEntryTrigger; " +
		"printing dbf02a38-d10d-463e-ab99-e7fd848a1bd3; CR 2026-11-06 " +
		"603.2, 603.6a-d, 603.10a, 614.12",
}

func newTorporOrb() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name:       "Torpor Orb",
			ManaCost:   opt.Val(cost.Mana{cost.O(2)}),
			Types:      []types.Card{types.Artifact},
			OracleText: torporOrbText,
			StaticAbilities: []game.StaticAbility{{
				Text:           torporOrbText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:     game.RuleEffectSuppressCreatureEnteringTriggers,
					Duration: game.DurationPermanent,
				}},
			}},
		},
	}
}
