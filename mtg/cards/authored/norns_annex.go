package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const nornsAnnexOracleText = "({W/P} can be paid with either {W} or 2 life.)\nCreatures can't attack you or planeswalkers you control unless their controller pays {W/P} for each of those creatures."

var NornsAnnex = cardset.Entry{
	OracleID: "9a1fbe72-4a17-42be-8e23-d7d30a5e59c1",
	Name:     "Norn's Annex",
	New:      newNornsAnnex,
	Verification: "mtg/rules/norns_annex_test.go: " +
		"TestRegisteredNornsAnnexPhyrexianAttackTaxPaidWithLife/Norn's_Annex; " +
		"printing d25bbe18-709c-4ed3-a047-5578ecfaaba7; CR 2026-11-06 107.4f, 118.3, 118.3b, " +
		"508.1b-d, 508.1f-j, 508.1k, 508.1m",
}

func newNornsAnnex() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Norn's Annex",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.PhyrexianMana(mana.W), cost.PhyrexianMana(mana.W)}),
			Types:      []types.Card{types.Artifact},
			Colors:     []color.Color{color.White},
			OracleText: nornsAnnexOracleText,
			StaticAbilities: []game.StaticAbility{{
				Text:           nornsAnnexOracleText,
				ZoneOfFunction: zone.Battlefield,
				RuleEffects: []game.RuleEffect{{
					Kind:                           game.RuleEffectAttackTaxPerCreature,
					AffectedPlayer:                 game.PlayerYou,
					AttackTaxIncludesPlaneswalkers: true,
					AttackTaxPhyrexianColor:        mana.W,
				}},
			}},
		},
	}
}
