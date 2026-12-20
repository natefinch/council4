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

const (
	damageSourceDeathExileText = "If a creature dealt damage by this creature this turn would die, exile it instead."
	incendiaryOraclePumpText   = "{1}{R}: This creature gets +1/+0 until end of turn."
	frostwielderDamageText     = "{T}: This creature deals 1 damage to any target."
)

var IncendiaryOracle = cardset.Entry{
	OracleID: "2c3ed6b9-1a2b-42ad-baa9-ee2a0ad505a7",
	Name:     "Incendiary Oracle",
	New:      newIncendiaryOracle,
	Verification: "mtg/rules/damage_source_creatures_test.go: TestIncendiaryOraclePumpDamageDeathExile; " +
		"printing eb6b9b5c-35ff-47ac-9b04-71257314b686; Scryfall rulings retrieved 2026-12-20 (2 WotC); " +
		"CR 2026-11-06 113.6, 120.4b, 302.6, 400.7, 510.2, 514.2, 601.2f-h, 602.2a-b, " +
		"604.2, 611.2a, 611.3b, 614.1/4-7, 616.1, 700.4, 704.3/5g",
}

var KumanosPupils = cardset.Entry{
	OracleID: "f7f8a186-313e-4a29-bf4e-b6a200dfd1ed",
	Name:     "Kumano's Pupils",
	New:      newKumanosPupils,
	Verification: "mtg/rules/damage_source_creatures_test.go: TestKumanosPupilsCombatDamageDeathExile; " +
		"printing c62b233e-95fe-4cfd-ad89-86e07656bf8b; Scryfall rulings retrieved 2026-12-20 (2 WotC); " +
		"CR 2026-11-06 113.6, 120.4b, 400.7, 510.2, 604.2, 611.3b, 614.1/4-7, 616.1, 700.4, 704.3/5g",
}

var Frostwielder = cardset.Entry{
	OracleID: "f895ec2e-7481-4280-a5c0-38b58c440faf",
	Name:     "Frostwielder",
	New:      newFrostwielder,
	Verification: "mtg/rules/damage_source_creatures_test.go: TestFrostwielderTargetedDamageDeathExile; " +
		"printing a54df527-6949-4b74-821b-b051f493f3c5; Scryfall rulings retrieved 2026-12-20 (1 WotC); " +
		"CR 2026-11-06 113.6, 115.1c/4, 120.4b, 302.6, 400.7, 601.2f-h, 602.2a-b, " +
		"604.2, 611.3b, 614.1/4-7, 616.1, 700.4, 704.3/5g",
}

func newDamageSourceCreature(name, oracleText string, manaCost cost.Mana, power, toughness int) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Sub("Shaman")},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: power}),
			Toughness:  opt.Val(game.PT{Value: toughness}),
			OracleText: oracleText,
			ReplacementAbilities: []game.ReplacementAbility{
				game.DamagedCreatureDeathExileReplacement(damageSourceDeathExileText),
			},
		},
	}
}

func newIncendiaryOracle() *game.CardDef {
	def := newDamageSourceCreature(
		"Incendiary Oracle",
		incendiaryOraclePumpText+"\n"+damageSourceDeathExileText,
		cost.Mana{cost.O(1), cost.R},
		2,
		2,
	)
	def.ActivatedAbilities = []game.ActivatedAbility{{
		Text:           incendiaryOraclePumpText,
		ZoneOfFunction: zone.Battlefield,
		ManaCost:       opt.Val(cost.Mana{cost.O(1), cost.R}),
		Content: game.Mode{
			Text: incendiaryOraclePumpText,
			Sequence: []game.Instruction{{Primitive: game.ModifyPT{
				Object:     game.SourcePermanentReference(),
				PowerDelta: game.Fixed(1),
				Duration:   game.DurationUntilEndOfTurn,
			}}},
		}.Ability(),
	}}
	return def
}

func newKumanosPupils() *game.CardDef {
	return newDamageSourceCreature(
		"Kumano's Pupils",
		damageSourceDeathExileText,
		cost.Mana{cost.O(4), cost.R},
		3,
		3,
	)
}

func newFrostwielder() *game.CardDef {
	def := newDamageSourceCreature(
		"Frostwielder",
		damageSourceDeathExileText+"\n"+frostwielderDamageText,
		cost.Mana{cost.O(2), cost.R, cost.R},
		1,
		2,
	)
	def.ActivatedAbilities = []game.ActivatedAbility{{
		Text:            frostwielderDamageText,
		ZoneOfFunction:  zone.Battlefield,
		AdditionalCosts: cost.Tap,
		Content: game.Mode{
			Text: frostwielderDamageText,
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "any target",
				Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
				}),
			}},
			Sequence: []game.Instruction{{Primitive: game.Damage{
				Amount:    game.Fixed(1),
				Recipient: game.AnyTargetDamageRecipient(0),
			}}},
		}.Ability(),
	}}
	return def
}
