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
	jennikasTechniqueOracleID = "90b1226f-4c90-47fd-98f3-ad4edd3b3518"
	karaisTechniqueOracleID   = "e53fb128-bf90-4af6-b998-ef9c250001cb"
)

const (
	jennikasTechniqueOracleText = "Sneak {R} (You may cast this spell for {R} if you also return an unblocked attacker you control to hand during the declare blockers step.)\nJennika's Technique deals 2 damage to each creature."
	karaisPlusModeText          = "Target creature gets +3/+3 until end of turn."
	karaisMinusModeText         = "Target creature gets -3/-3 until end of turn."
	karaisTechniqueOracleText   = "Sneak {W}{B} (You may cast this spell for {W}{B} if you also return an unblocked attacker you control to hand during the declare blockers step.)\nChoose one or both —\n• " + karaisPlusModeText + "\n• " + karaisMinusModeText
)

var JennikasTechnique = cardset.Entry{
	OracleID: jennikasTechniqueOracleID,
	Name:     "Jennika's Technique",
	New:      newJennikasTechnique,
	Verification: "mtg/rules/sneak_technique_pair_test.go: TestJennikasTechniqueSneakDamagesEachCreature; " +
		"printing df559199-c8b9-455b-aa07-0a042348de96; Scryfall record and rulings retrieved 2026-12-26; " +
		"CR 2026-11-06 117.1a, 118.9a,c, 509.1h, 509.2, 601.2b,f-h, 702.190a, 120.1-.2, 704.5g",
}

var KaraisTechnique = cardset.Entry{
	OracleID: karaisTechniqueOracleID,
	Name:     "Karai's Technique",
	New:      newKaraisTechnique,
	Verification: "mtg/rules/sneak_technique_pair_test.go: TestKaraisTechniqueSneakChoosesBothModes; " +
		"printing 037fe188-3355-4724-b2eb-e2448fc55607; Scryfall record and rulings retrieved 2026-12-26; " +
		"CR 2026-11-06 117.1a, 118.9a,c, 509.1h, 509.2, 601.2b,c,f-h, 700.2a,c, 702.190a, 611.2a,c, 613.4c",
}

func newJennikasTechnique() *game.CardDef {
	const effectText = "Jennika's Technique deals 2 damage to each creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:             "Jennika's Technique",
			ManaCost:         opt.Val(cost.Mana{cost.O(2), cost.R}),
			Types:            []types.Card{types.Instant},
			Colors:           []color.Color{color.Red},
			OracleText:       jennikasTechniqueOracleText,
			AlternativeCosts: []cost.Alternative{cost.SneakAlternative(cost.Mana{cost.R})},
			SpellAbility: opt.Val(game.Mode{
				Text: effectText,
				Sequence: []game.Instruction{{
					Primitive: game.Damage{
						Amount: game.Fixed(2),
						Recipient: game.GroupDamageRecipient(game.BattlefieldGroup(
							game.Selection{RequiredTypes: []types.Card{types.Creature}},
						)),
					},
				}},
			}.Ability()),
		},
	}
}

func newKaraisTechnique() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Black),
		CardFace: game.CardFace{
			Name:             "Karai's Technique",
			ManaCost:         opt.Val(cost.Mana{cost.O(1), cost.W, cost.B}),
			Types:            []types.Card{types.Sorcery},
			Colors:           []color.Color{color.White, color.Black},
			OracleText:       karaisTechniqueOracleText,
			AlternativeCosts: []cost.Alternative{cost.SneakAlternative(cost.Mana{cost.W, cost.B})},
			SpellAbility: opt.Val(game.AbilityContent{
				Modes: []game.Mode{
					{
						Text:    karaisPlusModeText,
						Targets: []game.TargetSpec{techniqueCreatureTarget()},
						Sequence: []game.Instruction{{
							Primitive: game.ModifyPT{
								Object:         game.TargetPermanentReference(0),
								PowerDelta:     game.Fixed(3),
								ToughnessDelta: game.Fixed(3),
								Duration:       game.DurationUntilEndOfTurn,
							},
						}},
					},
					{
						Text:    karaisMinusModeText,
						Targets: []game.TargetSpec{techniqueCreatureTarget()},
						Sequence: []game.Instruction{{
							Primitive: game.ModifyPT{
								Object:         game.TargetPermanentReference(0),
								PowerDelta:     game.Fixed(-3),
								ToughnessDelta: game.Fixed(-3),
								Duration:       game.DurationUntilEndOfTurn,
							},
						}},
					},
				},
				MinModes: 1,
				MaxModes: 2,
			}),
		},
	}
}

func techniqueCreatureTarget() game.TargetSpec {
	return game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "target creature",
		Allow:      game.TargetAllowPermanent,
		Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
	}
}
