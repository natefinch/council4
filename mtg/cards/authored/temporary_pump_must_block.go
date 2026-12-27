package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var CompelledDuel = cardset.Entry{
	OracleID: "256cc907-2a13-4f43-9d37-2e52034cdaf4",
	Name:     "Compelled Duel",
	New:      newCompelledDuel,
	Verification: "mtg/rules/temporary_pump_must_block_test.go: " +
		"TestTemporaryPumpMustBlockScenarios/Compelled_Duel; " +
		"CR 2026-11-06 115.1a, 307.1, 509.1a-d, 601.2c/f/h, 608.2b, " +
		"611.2a/c, 613.4c, 613.11",
}

var EmergentGrowth = cardset.Entry{
	OracleID: "2afd64dd-94b3-4bc6-8411-465b3e07f3c9",
	Name:     "Emergent Growth",
	New:      newEmergentGrowth,
	Verification: "mtg/rules/temporary_pump_must_block_test.go: " +
		"TestTemporaryPumpMustBlockScenarios/Emergent_Growth; " +
		"CR 2026-11-06 115.1a, 307.1, 509.1a-d, 601.2c/f/h, 608.2b, " +
		"611.2a/c, 613.4c, 613.11",
}

func newCompelledDuel() *game.CardDef {
	const text = "Target creature gets +3/+3 until end of turn and must be blocked this turn if able."
	return temporaryPumpMustBlock("Compelled Duel", cost.Mana{cost.O(1), cost.G}, text, 3)
}

func newEmergentGrowth() *game.CardDef {
	const text = "Target creature gets +5/+5 until end of turn and must be blocked this turn if able."
	return temporaryPumpMustBlock("Emergent Growth", cost.Mana{cost.O(3), cost.G}, text, 5)
}

func temporaryPumpMustBlock(name string, manaCost cost.Mana, text string, amount int) *game.CardDef {
	target := game.TargetPermanentReference(0)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			OracleText: text,
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{
					{Primitive: game.ModifyPT{
						Object: target, PowerDelta: game.Fixed(amount),
						ToughnessDelta: game.Fixed(amount), Duration: game.DurationUntilEndOfTurn,
					}},
					{Primitive: game.ApplyRule{
						Object: opt.Val(target),
						RuleEffects: []game.RuleEffect{{
							Kind: game.RuleEffectMustBeBlocked,
						}},
						Duration: game.DurationUntilEndOfTurn,
					}},
				},
			}.Ability()),
		},
	}
}
