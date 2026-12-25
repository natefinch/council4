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

const moatOracleText = "Creatures without flying can't attack."

var Moat = cardset.Entry{
	OracleID: "42208fea-8c24-451f-861d-6d70c0a7a502",
	Name:     "Moat",
	New:      newMoat,
	Verification: "mtg/rules/moat_test.go: TestMoatPreventsGroundCreaturesFromAttacking/Moat; " +
		"printing e2dffeb3-c858-4b8c-ae1f-109721f7d2da; CR 2026-11-06 508.1c, 604.1-2, 702.9a-c",
}

var MagusOfTheMoat = cardset.Entry{
	OracleID: "a035f865-b4db-4b9f-bccc-8572acd2033c",
	Name:     "Magus of the Moat",
	New:      newMagusOfTheMoat,
	Verification: "mtg/rules/moat_test.go: TestMagusOfTheMoatPreventsGroundCreaturesFromAttacking/Magus_of_the_Moat; " +
		"printing 20dcdda9-66a2-401f-9e1b-5603f771f56f; CR 2026-11-06 508.1c, 604.1-2, 702.9a-c",
}

func newMoat() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Moat",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W, cost.W}),
			Types:      []types.Card{types.Enchantment},
			Colors:     []color.Color{color.White},
			OracleText: moatOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text:           moatOracleText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:               game.RuleEffectCantAttack,
					AffectedController: game.ControllerAny,
					PermanentTypes:     []types.Card{types.Creature},
					AffectedSelection:  game.Selection{ExcludedKeyword: game.Flying},
				}},
			}},
		},
	}
}

func newMagusOfTheMoat() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Magus of the Moat",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W, cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Wizard},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 0}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: moatOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text:           moatOracleText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:               game.RuleEffectCantAttack,
					AffectedController: game.ControllerAny,
					PermanentTypes:     []types.Card{types.Creature},
					AffectedSelection:  game.Selection{ExcludedKeyword: game.Flying},
				}},
			}},
		},
	}
}
