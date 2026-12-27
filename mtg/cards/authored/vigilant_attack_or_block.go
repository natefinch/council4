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
	ironGolemOracleID         = "43990801-ed4a-49ff-a96e-03faa302214f"
	relentlessRaptorOracleID  = "4727db28-98e9-453d-90c3-2d51365d32fc"
	vigilantAttackOrBlockText = "This creature attacks or blocks each combat if able."
	vigilantCreaturesText     = "Vigilance\n" + vigilantAttackOrBlockText
)

var IronGolem = cardset.Entry{
	OracleID: ironGolemOracleID,
	Name:     "Iron Golem",
	New:      newIronGolem,
	Verification: "mtg/rules/vigilant_attack_or_block_creatures_test.go: " +
		"TestVigilantAttackOrBlockCreatures/Iron_Golem",
}

func newIronGolem() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name:            "Iron Golem",
			OracleText:      vigilantCreaturesText,
			ManaCost:        opt.Val(cost.Mana{cost.O(4)}),
			Types:           []types.Card{types.Artifact, types.Creature},
			Subtypes:        []types.Sub{types.Golem},
			Power:           opt.Val(game.PT{Value: 5}),
			Toughness:       opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{game.VigilanceStaticBody, mustAttackOrBlockStaticBody()},
		},
	}
}

var RelentlessRaptor = cardset.Entry{
	OracleID: relentlessRaptorOracleID,
	Name:     "Relentless Raptor",
	New:      newRelentlessRaptor,
	Verification: "mtg/rules/vigilant_attack_or_block_creatures_test.go: " +
		"TestVigilantAttackOrBlockCreatures/Relentless_Raptor",
}

func newRelentlessRaptor() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red, color.White),
		CardFace: game.CardFace{
			Name:            "Relentless Raptor",
			OracleText:      vigilantCreaturesText,
			ManaCost:        opt.Val(cost.Mana{cost.R, cost.W}),
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Dinosaur},
			Colors:          []color.Color{color.Red, color.White},
			Power:           opt.Val(game.PT{Value: 3}),
			Toughness:       opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{game.VigilanceStaticBody, mustAttackOrBlockStaticBody()},
		},
	}
}

func mustAttackOrBlockStaticBody() game.StaticAbility {
	return game.StaticAbility{
		Text: vigilantAttackOrBlockText,
		RuleEffects: []game.RuleEffect{
			{Kind: game.RuleEffectMustAttack, AffectedSource: true},
			{Kind: game.RuleEffectMustBlock, AffectedSource: true},
		},
	}
}
