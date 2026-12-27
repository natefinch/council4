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
	naiadOfHiddenCovesOracleID = "38b4798d-47cc-4ffd-8b0b-e90b5da2ee2d"
	geyserDrakeOracleID        = "411b9158-e427-4099-bd30-3fbb22edb553"

	opponentTurnSpellDiscountText = "During turns other than yours, spells you cast cost {1} less to cast."
)

var NaiadOfHiddenCoves = cardset.Entry{
	OracleID: naiadOfHiddenCovesOracleID,
	Name:     "Naiad of Hidden Coves",
	Verification: "mtg/rules/opponent_turn_spell_discount_test.go: " +
		"TestOpponentTurnSpellDiscounts/Naiad_of_Hidden_Coves; " +
		"printing dc6ae489-658b-4c12-b204-f7b58ce84375; CR 2026-11-06 " +
		"102.1, 601.2f-h, 118.7a",
	New: newNaiadOfHiddenCoves,
}

var GeyserDrake = cardset.Entry{
	OracleID: geyserDrakeOracleID,
	Name:     "Geyser Drake",
	Verification: "mtg/rules/opponent_turn_spell_discount_test.go: " +
		"TestOpponentTurnSpellDiscounts/Geyser_Drake; " +
		"printing b270377b-33eb-4e5e-9d14-0da2876da74f; CR 2026-11-06 " +
		"102.1, 601.2f-h, 118.7a, 702.9b",
	New: newGeyserDrake,
}

func newNaiadOfHiddenCoves() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Naiad of Hidden Coves",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Enchantment, types.Creature},
			Subtypes:   []types.Sub{types.Sub("Nymph")},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: opponentTurnSpellDiscountText,
			StaticAbilities: []game.StaticAbility{
				opponentTurnSpellDiscount(),
			},
		},
	}
}

func newGeyserDrake() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Geyser Drake",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Colors:     []color.Color{color.Blue},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Drake")},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: "Flying\n" + opponentTurnSpellDiscountText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				opponentTurnSpellDiscount(),
			},
		},
	}
}

func opponentTurnSpellDiscount() game.StaticAbility {
	return game.StaticAbility{
		Text:      opponentTurnSpellDiscountText,
		Condition: opt.Val(game.Condition{OpponentTurn: true}),
		RuleEffects: []game.RuleEffect{{
			Kind:           game.RuleEffectCostModifier,
			AffectedPlayer: game.PlayerYou,
			CostModifier: game.CostModifier{
				Kind:             game.CostModifierSpell,
				GenericReduction: 1,
			},
		}},
	}
}
