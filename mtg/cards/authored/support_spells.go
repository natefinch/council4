package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	shoulderToShoulderOracleID = "4ffa7cc8-4774-430d-b898-5bd26366e124"
	leadByExampleOracleID      = "9a50418c-3cdc-4e3e-b02c-6da646093120"
	pressIntoServiceOracleID   = "a729a684-9171-4ca9-83ad-1d199afad7bb"
)

var (
	ShoulderToShoulder = cardset.Entry{
		OracleID: shoulderToShoulderOracleID,
		Name:     "Shoulder to Shoulder",
		New:      newShoulderToShoulder,
		Verification: "mtg/rules/spell_support_test.go: " +
			"TestSpellSupportScenarios/Shoulder_to_Shoulder",
	}
	LeadByExample = cardset.Entry{
		OracleID: leadByExampleOracleID,
		Name:     "Lead by Example",
		New:      newLeadByExample,
		Verification: "mtg/rules/spell_support_test.go: " +
			"TestSpellSupportScenarios/Lead_by_Example",
	}
	PressIntoService = cardset.Entry{
		OracleID: pressIntoServiceOracleID,
		Name:     "Press into Service",
		New:      newPressIntoService,
		Verification: "mtg/rules/spell_support_test.go: " +
			"TestSpellSupportScenarios/Press_into_Service",
	}
)

const supportSpellTargetsText = "Support 2. (Put a +1/+1 counter on each of up to two target creatures.)"

func supportSpellTargets() game.TargetSpec {
	return game.TargetSpec{
		MinTargets: 0,
		MaxTargets: 2,
		Constraint: "up to two target creatures",
		Allow:      game.TargetAllowPermanent,
		Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
	}
}

func newShoulderToShoulder() *game.CardDef {
	const text = supportSpellTargetsText + "\nDraw a card."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Shoulder to Shoulder",
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.Mode{
				Text:    text,
				Targets: []game.TargetSpec{supportSpellTargets()},
				Sequence: []game.Instruction{
					{Primitive: game.AddCounter{
						Object: game.AllTargetPermanentsReference(0), Amount: game.Fixed(1),
						CounterKind: counter.PlusOnePlusOne,
					}},
					{Primitive: game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()}},
				},
			}.Ability()),
		},
	}
}

func newLeadByExample() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Lead by Example",
			OracleText: supportSpellTargetsText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Green},
			SpellAbility: opt.Val(game.Mode{
				Text:    supportSpellTargetsText,
				Targets: []game.TargetSpec{supportSpellTargets()},
				Sequence: []game.Instruction{{Primitive: game.AddCounter{
					Object: game.AllTargetPermanentsReference(0), Amount: game.Fixed(1),
					CounterKind: counter.PlusOnePlusOne,
				}}},
			}.Ability()),
		},
	}
}

func newPressIntoService() *game.CardDef {
	const text = supportSpellTargetsText + "\n" +
		"Gain control of target creature until end of turn. Untap that creature. It gains haste until end of turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Press into Service",
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				// Keep the required control target in slot 0; the optional Support
				// group can vary in size without shifting that reference. Target
				// specifications are announced together, so this need not mirror
				// the printed order of the two target instances.
				Targets: []game.TargetSpec{
					{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
					},
					supportSpellTargets(),
				},
				Sequence: []game.Instruction{
					{Primitive: game.AddCounter{
						Object: game.AllTargetPermanentsReference(1), Amount: game.Fixed(1),
						CounterKind: counter.PlusOnePlusOne,
					}},
					{Primitive: game.ApplyContinuous{
						Object: opt.Val(game.TargetPermanentReference(0)),
						ContinuousEffects: []game.ContinuousEffect{{
							Layer:            game.LayerControl,
							NewControllerRef: opt.Val(game.ControllerReference()),
						}},
						Duration: game.DurationUntilEndOfTurn,
					}},
					{Primitive: game.Untap{Object: game.TargetPermanentReference(0)}},
					{Primitive: game.ApplyContinuous{
						Object: opt.Val(game.TargetPermanentReference(0)),
						ContinuousEffects: []game.ContinuousEffect{{
							Layer:       game.LayerAbility,
							AddKeywords: []game.Keyword{game.Haste},
						}},
						Duration: game.DurationUntilEndOfTurn,
					}},
				},
			}.Ability()),
		},
	}
}
