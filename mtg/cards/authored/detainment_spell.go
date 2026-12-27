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
	detainmentSpellOracleID   = "b46526af-6b88-42c4-b317-4b499f151ff0"
	detainmentSpellAttachText = "{1}{W}: Attach this Aura to target creature."
	detainmentSpellLockText   = "Enchanted creature's activated abilities can't be activated."
)

var DetainmentSpell = cardset.Entry{
	OracleID: detainmentSpellOracleID,
	Name:     "Detainment Spell",
	New:      newDetainmentSpell,
	Verification: "mtg/rules/detainment_spell_test.go: " +
		"TestDetainmentSpellOracleBehavior/Detainment_Spell",
}

func newDetainmentSpell() *game.CardDef {
	target := game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "creature",
		Allow:      game.TargetAllowPermanent,
		Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Detainment Spell",
			ManaCost:   opt.Val(cost.Mana{cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			OracleText: "Enchant creature\n" + detainmentSpellLockText + "\n" + detainmentSpellAttachText,
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&target),
				{
					Text: detainmentSpellLockText,
					RuleEffects: []game.RuleEffect{{
						Kind:             game.RuleEffectCantActivateAbilitiesOfPermanent,
						AffectedAttached: true,
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:           detainmentSpellAttachText,
				ZoneOfFunction: zone.Battlefield,
				ManaCost:       opt.Val(cost.Mana{cost.O(1), cost.W}),
				Content: game.Mode{
					Text:    detainmentSpellAttachText,
					Targets: []game.TargetSpec{target},
					Sequence: []game.Instruction{{
						Primitive: game.Attach{
							Attachment: game.SourcePermanentReference(),
							Target:     game.TargetPermanentReference(0),
						},
					}},
				}.Ability(),
			}},
		},
	}
}
