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

var SpinEngine = cardset.Entry{
	OracleID: "88e98269-fe0e-42f8-830d-776aa06a58dc",
	Name:     "Spin Engine",
	New:      newSpinEngine,
	Verification: "mtg/rules/targeted_cant_block_activations_test.go: TestSpinEngineTargetedCantBlockActivation; " +
		"printing fc820134-ae9a-4c99-a869-cee7f1f6d79b; CR 2026-09-25 115.1c, 509.1a-b, 601.2c/f-h, 602.2a-b, 608.2b, 611.2a, 514.2",
}

var ScreechingGriffin = cardset.Entry{
	OracleID: "beae83d2-20b8-47ef-83d9-25a7f90d1da2",
	Name:     "Screeching Griffin",
	New:      newScreechingGriffin,
	Verification: "mtg/rules/targeted_cant_block_activations_test.go: TestScreechingGriffinTargetedCantBlockActivation; " +
		"printing 5e2fa710-4615-42de-8716-41b009b56d32; CR 2026-09-25 702.9a-b, 115.1c, 509.1a-b, 601.2c/f-h, 602.2a-b, 608.2b, 611.2a, 514.2",
}

var DuctCrawler = cardset.Entry{
	OracleID: "d47a7aa5-3b64-4ff8-bb10-e46a34d1993c",
	Name:     "Duct Crawler",
	New:      newDuctCrawler,
	Verification: "mtg/rules/targeted_cant_block_activations_test.go: TestDuctCrawlerTargetedCantBlockActivation; " +
		"printing d913e4d2-3502-41f3-871e-59b3b13df58a; CR 2026-09-25 115.1c, 509.1a-b, 601.2c/f-h, 602.2a-b, 608.2b, 611.2a, 514.2",
}

var KozileksPathfinder = cardset.Entry{
	OracleID: "de5a8edb-c41a-4f3a-9231-c54486ba7739",
	Name:     "Kozilek's Pathfinder",
	New:      newKozileksPathfinder,
	Verification: "mtg/rules/targeted_cant_block_activations_test.go: TestKozileksPathfinderTargetedCantBlockActivation; " +
		"printing b75585bd-fdd8-44d1-8c7c-b96df5fc473e; CR 2026-09-25 115.1c, 509.1a-b, 601.2c/f-h, 602.2a-b, 608.2b, 611.2a, 514.2",
}

func newSpinEngine() *game.CardDef {
	const text = "{R}: Target creature can't block this creature this turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Spin Engine",
			ManaCost:   opt.Val(cost.Mana{cost.O(3)}),
			Types:      []types.Card{types.Artifact, types.Creature},
			Subtypes:   []types.Sub{types.Sub("Construct")},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: text,
			ActivatedAbilities: []game.ActivatedAbility{
				targetCantBlockThisSourceAbility(text, cost.Mana{cost.R}),
			},
		},
	}
}

func newScreechingGriffin() *game.CardDef {
	const abilityText = "{R}: Target creature can't block this creature this turn."
	const text = "Flying\n" + abilityText
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Red),
		CardFace: game.CardFace{
			Name:       "Screeching Griffin",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Griffin")},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				targetCantBlockThisSourceAbility(abilityText, cost.Mana{cost.R}),
			},
		},
	}
}

func newDuctCrawler() *game.CardDef {
	const text = "{1}{R}: Target creature can't block this creature this turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Duct Crawler",
			ManaCost:   opt.Val(cost.Mana{cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Insect")},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: text,
			ActivatedAbilities: []game.ActivatedAbility{
				targetCantBlockThisSourceAbility(text, cost.Mana{cost.O(1), cost.R}),
			},
		},
	}
}

func newKozileksPathfinder() *game.CardDef {
	const text = "{C}: Target creature can't block this creature this turn. ({C} represents colorless mana.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name:       "Kozilek's Pathfinder",
			ManaCost:   opt.Val(cost.Mana{cost.O(6)}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Eldrazi")},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: text,
			ActivatedAbilities: []game.ActivatedAbility{
				targetCantBlockThisSourceAbility(text, cost.Mana{cost.C}),
			},
		},
	}
}

func targetCantBlockThisSourceAbility(text string, manaCost cost.Mana) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:           text,
		ManaCost:       opt.Val(manaCost),
		ZoneOfFunction: zone.Battlefield,
		Content: game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target creature",
				Allow:      game.TargetAllowPermanent,
				Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.ApplyRule{
					Object: opt.Val(game.TargetPermanentReference(0)),
					RuleEffects: []game.RuleEffect{{
						Kind:          game.RuleEffectCantBlock,
						BlockedSource: true,
					}},
					Duration: game.DurationThisTurn,
				},
			}},
		}.Ability(),
	}
}
