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
	academicAscentOracleID = "406e853b-713f-4c89-9efb-aca74a11183f"
	academicAscentText     = `Target creature gets +2/+2 and gains flying until end of turn.
Empower Jace 2. (Put two loyalty counters on a Jace token you control. If you don't control one, first create a blue Jace planeswalker token with "[−1]: Surveil 1" and "[−3]: Draw a card.")`

	noAdmittanceOracleID = "d53ae01b-87e1-48e1-9fc3-23a734ce6622"
	noAdmittanceText     = `No Admittance deals 3 damage to any target.
Empower Jace 1. (Put a loyalty counter on a Jace token you control. If you don't control one, first create a blue Jace planeswalker token with "[−1]: Surveil 1" and "[−3]: Draw a card.")`
)

var AcademicAscent = cardset.Entry{
	OracleID: academicAscentOracleID,
	Name:     "Academic Ascent",
	Verification: "mtg/rules/empower_jace_spells_test.go: " +
		"TestAcademicAscentEmpowersAndBuffsTargetCreature/Academic_Ascent; printing " +
		"730d8c28-1e58-4b8e-89e9-445d154d2e83; Scryfall rulings retrieved " +
		"2026-12-25: 4; CR 2026-11-06 601.2a,c,h-i, 608.2b, 611.2a,c, " +
		"613.1f, 613.4c, 514.2, 701.71a, 115.1a, 122.1, 306.5b, 704.5i, 702.9a",
	New: newAcademicAscent,
}

func newAcademicAscent() *game.CardDef {
	const spellText = "Target creature gets +2/+2 and gains flying until end of turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Academic Ascent",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			OracleText: academicAscentText,
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.Mode{
				Text: spellText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypesAny: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{
					{Primitive: game.ApplyContinuous{
						Object: opt.Val(game.TargetPermanentReference(0)),
						ContinuousEffects: []game.ContinuousEffect{
							{
								Layer:          game.LayerPowerToughnessModify,
								PowerDelta:     2,
								ToughnessDelta: 2,
							},
							{
								Layer:       game.LayerAbility,
								AddKeywords: []game.Keyword{game.Flying},
							},
						},
						Duration: game.DurationUntilEndOfTurn,
					}},
					{Primitive: game.EmpowerJace{Amount: game.Fixed(2)}},
				},
			}.Ability()),
		},
	}
}

var NoAdmittance = cardset.Entry{
	OracleID: noAdmittanceOracleID,
	Name:     "No Admittance",
	Verification: "mtg/rules/empower_jace_spells_test.go: " +
		"TestNoAdmittanceDealsDamageAndEmpowersJace/No_Admittance; printing " +
		"11ba4fdd-cc03-4bb6-a493-91a9785771d0; Scryfall rulings retrieved " +
		"2026-12-25: 4; CR 2026-11-06 307.1, 601.2a,c,h-i, 608.2b, 115.4, " +
		"120.1-3, 701.71a, 122.1, 306.5b, 704.5i",
	New: newNoAdmittance,
}

func newNoAdmittance() *game.CardDef {
	const spellText = "No Admittance deals 3 damage to any target."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "No Admittance",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			OracleText: noAdmittanceText,
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			SpellAbility: opt.Val(game.Mode{
				Text: spellText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "any target",
					Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
					}),
				}},
				Sequence: []game.Instruction{
					{Primitive: game.Damage{
						Amount:    game.Fixed(3),
						Recipient: game.AnyTargetDamageRecipient(0),
					}},
					{Primitive: game.EmpowerJace{Amount: game.Fixed(1)}},
				},
			}.Ability()),
		},
	}
}
