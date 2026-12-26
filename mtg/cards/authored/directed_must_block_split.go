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
	destinedLeadOracleID   = "7ebde396-6672-491a-a6ce-1de49b12379b"
	armedDangerousOracleID = "a0593a5b-6f76-4eb3-a1b1-9794d2d36c92"

	destinedText          = "Target creature gets +1/+0 and gains indestructible until end of turn."
	leadText              = "All creatures able to block target creature this turn do so."
	aftermathReminderText = "Aftermath (Cast this spell only from your graveyard. Then exile it.)"

	armedText        = "Target creature gets +1/+1 and gains double strike until end of turn."
	dangerousText    = "All creatures able to block target creature this turn do so."
	fuseReminderText = "Fuse (You may cast one or both halves of this card from your hand.)"
)

var (
	DestinedLead = cardset.Entry{
		OracleID: destinedLeadOracleID,
		Name:     "Destined",
		New:      newDestinedLead,
		Verification: "mtg/rules/directed_must_block_split_test.go: " +
			"TestDestinedLead/Destined_Lead; printing 5cf5c549-1e2a-4c47-baf7-e608661b3088; " +
			"CR 509.1a-c/g, 601.2a-c/f-h, 608.2c, 611.2a, 613.1f, 613.4c, " +
			"702.12a, 702.127a, 709.3a-b/709.4b-d",
	}
	ArmedDangerous = cardset.Entry{
		OracleID: armedDangerousOracleID,
		Name:     "Armed",
		New:      newArmedDangerous,
		Verification: "mtg/rules/directed_must_block_split_test.go: " +
			"TestArmedDangerous/Armed_Dangerous; printing ff7f4fc2-6f76-44e7-a30b-7166a0d10d2a; " +
			"CR 509.1a-c/g, 601.2a-c/f-h, 608.2c, 611.2a, 613.1f, 613.4c, " +
			"702.4a, 702.102a-d, 709.3a-b/709.4b-d",
	}
)

func newDestinedLead() *game.CardDef {
	return &game.CardDef{
		CardFace: game.CardFace{
			Name:       "Destined",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			OracleText: destinedText,
			SpellAbility: opt.Val(game.Mode{
				Text:    destinedText,
				Targets: []game.TargetSpec{directedMustBlockCreatureTarget()},
				Sequence: []game.Instruction{{Primitive: game.ApplyContinuous{
					Object: opt.Val(game.TargetPermanentReference(0)),
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerPowerToughnessModify, PowerDelta: 1},
						{Layer: game.LayerAbility, AddKeywords: []game.Keyword{game.Indestructible}},
					},
					Duration: game.DurationUntilEndOfTurn,
				}}},
			}.Ability()),
		},
		ColorIdentity: color.NewIdentity(color.Black, color.Green),
		Layout:        game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Lead",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			OracleText: aftermathReminderText + "\n" + leadText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text:    leadText,
				Targets: []game.TargetSpec{directedMustBlockCreatureTarget()},
				Sequence: []game.Instruction{{Primitive: game.ApplyRule{
					// A global directed requirement makes every creature that can
					// block this target comply at the declare-blockers step.
					RuleEffects: []game.RuleEffect{{
						Kind:                     game.RuleEffectMustBlock,
						RequiredBlockAttackerRef: opt.Val(game.TargetPermanentReference(0)),
					}},
					Duration: game.DurationThisTurn,
				}}},
			}.Ability()),
		}),
	}
}

func newArmedDangerous() *game.CardDef {
	return &game.CardDef{
		CardFace: game.CardFace{
			Name:       "Armed",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			OracleText: armedText + "\n" + fuseReminderText,
			StaticAbilities: []game.StaticAbility{
				game.FuseStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text:    armedText,
				Targets: []game.TargetSpec{directedMustBlockCreatureTarget()},
				Sequence: []game.Instruction{{Primitive: game.ApplyContinuous{
					Object: opt.Val(game.TargetPermanentReference(0)),
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerPowerToughnessModify, PowerDelta: 1, ToughnessDelta: 1},
						{Layer: game.LayerAbility, AddKeywords: []game.Keyword{game.DoubleStrike}},
					},
					Duration: game.DurationUntilEndOfTurn,
				}}},
			}.Ability()),
		},
		ColorIdentity: color.NewIdentity(color.Red, color.Green),
		Layout:        game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Dangerous",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			OracleText: dangerousText + "\n" + fuseReminderText,
			StaticAbilities: []game.StaticAbility{
				game.FuseStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text:    dangerousText,
				Targets: []game.TargetSpec{directedMustBlockCreatureTarget()},
				Sequence: []game.Instruction{{Primitive: game.ApplyRule{
					RuleEffects: []game.RuleEffect{{
						Kind:                     game.RuleEffectMustBlock,
						RequiredBlockAttackerRef: opt.Val(game.TargetPermanentReference(0)),
					}},
					Duration: game.DurationThisTurn,
				}}},
			}.Ability()),
		}),
	}
}

func directedMustBlockCreatureTarget() game.TargetSpec {
	return game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "target creature",
		Allow:      game.TargetAllowPermanent,
		Selection: opt.Val(game.Selection{
			RequiredTypes: []types.Card{types.Creature},
		}),
	}
}
