package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var ElectroSBolt = cardset.Entry{
	OracleID: "e9222f89-e495-4502-bb0c-f5e802686b01",
	Name:     "Electro's Bolt",
	New:      newElectroSBolt,
	Verification: "mtg/rules/electro_s_bolt_test.go: " +
		"TestElectroSBoltMayhemCastFromGraveyardDealsFourDamage; printing " +
		"25fe063f-35e4-4fca-9889-06834a8ef9b9; Scryfall rulings retrieved " +
		"2026-12-03 (2); CR 2026-11-06 702.187a-c, 118.9/118.9a-d, " +
		"601.2b/c/f-h, 601.3, 307.1, 115.1a, 608.2b, 120.2b",
}

func newElectroSBolt() *game.CardDef {
	const spellText = "Electro's Bolt deals 4 damage to target creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Electro's Bolt",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Sorcery},
			OracleText: spellText + "\nMayhem {1}{R} (You may cast this card from your graveyard for {1}{R} if you discarded it this turn. Timing rules still apply.)",
			AlternativeCosts: []cost.Alternative{
				cost.MayhemAlternative(cost.Mana{cost.O(1), cost.R}),
			},
			SpellAbility: opt.Val(game.Mode{
				Text: spellText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{{Primitive: game.Damage{
					Amount:    game.Fixed(4),
					Recipient: game.ObjectDamageRecipient(game.TargetPermanentReference(0)),
				}}},
			}.Ability()),
		},
	}
}
