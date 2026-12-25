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
	temptingLicidOracleID = "3b2206ed-55e9-4735-b969-59d9e089bb10"
	temptingLicidText     = "{G}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {G} to end this effect."
	temptingLicidBlocks   = "All creatures able to block enchanted creature do so."

	corruptingLicidOracleID = "503ddd47-4b0c-4a2a-b77a-fb321044b438"
	corruptingLicidText     = "{B}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {B} to end this effect."
	corruptingLicidFear     = "Enchanted creature has fear. (It can't be blocked except by artifact creatures and/or black creatures.)"

	nurturingLicidOracleID = "537a7af1-2b7e-4828-b645-7e34e86058d5"
	nurturingLicidText     = "{G}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {G} to end this effect."
	nurturingLicidRegen    = "{G}: Regenerate enchanted creature."

	enragingLicidOracleID = "5ec9f317-887a-4e08-a165-e7cf15eb071d"
	enragingLicidText     = "{R}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {R} to end this effect."
	enragingLicidHaste    = "Enchanted creature has haste."
)

var TemptingLicid = cardset.Entry{
	OracleID: temptingLicidOracleID,
	Name:     "Tempting Licid",
	New:      newTemptingLicid,
	Verification: "mtg/rules/licid_aura_transform_test.go: " +
		"TestLicidAuraTransforms/Tempting_Licid",
}

func newTemptingLicid() *game.CardDef {
	target := licidCreatureTarget()
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Tempting Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: temptingLicidText + "\n" + temptingLicidBlocks,
			StaticAbilities: []game.StaticAbility{
				enchant,
				{
					Text: temptingLicidBlocks,
					RuleEffects: []game.RuleEffect{{
						Kind:             game.RuleEffectMustBeBlockedByAllAble,
						AffectedAttached: true,
						Duration:         game.DurationPermanent,
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{
				licidTransformationAbility(
					temptingLicidText,
					cost.Mana{cost.G},
					cost.Mana{cost.G},
					target,
					enchant,
				),
			},
		},
	}
}

var CorruptingLicid = cardset.Entry{
	OracleID: corruptingLicidOracleID,
	Name:     "Corrupting Licid",
	New:      newCorruptingLicid,
	Verification: "mtg/rules/licid_aura_transform_test.go: " +
		"TestLicidAuraTransforms/Corrupting_Licid",
}

func newCorruptingLicid() *game.CardDef {
	target := licidCreatureTarget()
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Corrupting Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.Black},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: corruptingLicidText + "\n" + corruptingLicidFear,
			StaticAbilities: []game.StaticAbility{
				enchant,
				licidAttachedKeyword(corruptingLicidFear, game.Fear),
			},
			ActivatedAbilities: []game.ActivatedAbility{
				licidTransformationAbility(
					corruptingLicidText,
					cost.Mana{cost.B},
					cost.Mana{cost.B},
					target,
					enchant,
				),
			},
		},
	}
}

var NurturingLicid = cardset.Entry{
	OracleID: nurturingLicidOracleID,
	Name:     "Nurturing Licid",
	New:      newNurturingLicid,
	Verification: "mtg/rules/licid_aura_transform_test.go: " +
		"TestLicidAuraTransforms/Nurturing_Licid",
}

func newNurturingLicid() *game.CardDef {
	target := licidCreatureTarget()
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Nurturing Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: nurturingLicidText + "\n" + nurturingLicidRegen,
			StaticAbilities: []game.StaticAbility{
				enchant,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				licidTransformationAbility(
					nurturingLicidText,
					cost.Mana{cost.G},
					cost.Mana{cost.G},
					target,
					enchant,
				),
				{
					Text:           nurturingLicidRegen,
					ManaCost:       opt.Val(cost.Mana{cost.G}),
					ZoneOfFunction: zone.Battlefield,
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.Regenerate{Object: game.SourceAttachedPermanentReference()},
					}}}.Ability(),
				},
			},
		},
	}
}

var EnragingLicid = cardset.Entry{
	OracleID: enragingLicidOracleID,
	Name:     "Enraging Licid",
	New:      newEnragingLicid,
	Verification: "mtg/rules/licid_aura_transform_test.go: " +
		"TestLicidAuraTransforms/Enraging_Licid",
}

func newEnragingLicid() *game.CardDef {
	target := licidCreatureTarget()
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Enraging Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: enragingLicidText + "\n" + enragingLicidHaste,
			StaticAbilities: []game.StaticAbility{
				enchant,
				licidAttachedKeyword(enragingLicidHaste, game.Haste),
			},
			ActivatedAbilities: []game.ActivatedAbility{
				licidTransformationAbility(
					enragingLicidText,
					cost.Mana{cost.R},
					cost.Mana{cost.R},
					target,
					enchant,
				),
			},
		},
	}
}

func licidCreatureTarget() game.TargetSpec {
	return game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "creature",
		Allow:      game.TargetAllowPermanent,
		Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
	}
}

func licidTransformationAbility(
	text string,
	activationCost cost.Mana,
	endCost cost.Mana,
	target game.TargetSpec,
	enchant game.StaticAbility,
) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:            text,
		ManaCost:        opt.Val(activationCost),
		AdditionalCosts: cost.Tap,
		ZoneOfFunction:  zone.Battlefield,
		Content: game.Mode{
			Targets: []game.TargetSpec{target},
			Sequence: []game.Instruction{
				{Primitive: game.ApplyContinuous{
					Object:                 opt.Val(game.SourcePermanentReference()),
					EndCost:                opt.Val(endCost),
					RemoveResolvingAbility: true,
					ContinuousEffects: []game.ContinuousEffect{
						{
							Layer:       game.LayerType,
							SetTypes:    []types.Card{types.Enchantment},
							SetSubtypes: []types.Sub{types.Aura},
						},
						{
							Layer:        game.LayerAbility,
							AddAbilities: []game.Ability{&enchant},
						},
					},
				}},
				{Primitive: game.Attach{
					Attachment: game.SourcePermanentReference(),
					Target:     game.TargetPermanentReference(0),
				}},
			},
		}.Ability(),
	}
}

func licidAttachedKeyword(text string, keyword game.Keyword) game.StaticAbility {
	return game.StaticAbility{
		Text: text,
		ContinuousEffects: []game.ContinuousEffect{{
			Layer:       game.LayerAbility,
			Group:       game.AttachedObjectGroup(game.SourcePermanentReference()),
			AddKeywords: []game.Keyword{keyword},
		}},
	}
}
