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
	yuanShaoTheIndecisiveOracleID = "2fc5fffa-2eb1-4a3c-af47-3ff8c7df608d"
	familiarGroundOracleID        = "3b92c4dc-2605-42f4-a374-c3be4de3279e"

	yuanShaoTheIndecisiveText = "Horsemanship (This creature can't be blocked except by creatures with horsemanship.)\n" +
		"Each creature you control can't be blocked by more than one creature."
	familiarGroundText = "Each creature you control can't be blocked by more than one creature."
)

var (
	YuanShaoTheIndecisive = cardset.Entry{
		OracleID: yuanShaoTheIndecisiveOracleID,
		Name:     "Yuan Shao, the Indecisive",
		Verification: "mtg/rules/controlled_creatures_one_blocker_test.go: " +
			"TestControlledCreaturesMaximumOneBlocker/Yuan_Shao,_the_Indecisive; " +
			"printing 5e9b3794-2eb1-4a3c-af47-3ff8c7df608d; " +
			"CR 2026-11-06 109.5, 509.1a-b/h, 601.2f-h, 604.1, 608.3a, 611.3a-b, 702.31a-b",
		New: newYuanShaoTheIndecisive,
	}
	FamiliarGround = cardset.Entry{
		OracleID: familiarGroundOracleID,
		Name:     "Familiar Ground",
		Verification: "mtg/rules/controlled_creatures_one_blocker_test.go: " +
			"TestControlledCreaturesMaximumOneBlocker/Familiar_Ground; " +
			"printing a26e990d-726c-4b3b-84b4-9c15a5c4be8c; " +
			"CR 2026-11-06 109.5, 509.1a-b/h, 601.2f-h, 604.1, 608.3a, 611.3a-b, 702.111a-b",
		New: newFamiliarGround,
	}
)

func newYuanShaoTheIndecisive() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Yuan Shao, the Indecisive",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.R}),
			Colors:     []color.Color{color.Red},
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: yuanShaoTheIndecisiveText,
			StaticAbilities: []game.StaticAbility{
				game.HorsemanshipStaticBody,
				{
					Text: "Each creature you control can't be blocked by more than one creature.",
					RuleEffects: []game.RuleEffect{{
						Kind:               game.RuleEffectCantBeBlockedByMoreThanOne,
						AffectedController: game.ControllerYou,
						PermanentTypes:     []types.Card{types.Creature},
					}},
				},
			},
		},
	}
}

func newFamiliarGround() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Familiar Ground",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Enchantment},
			OracleText: familiarGroundText,
			StaticAbilities: []game.StaticAbility{{
				Text: familiarGroundText,
				RuleEffects: []game.RuleEffect{{
					Kind:               game.RuleEffectCantBeBlockedByMoreThanOne,
					AffectedController: game.ControllerYou,
					PermanentTypes:     []types.Card{types.Creature},
				}},
			}},
		},
	}
}
