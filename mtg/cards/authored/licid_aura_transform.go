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

	glidingLicidOracleID = "a07b8619-224d-46d0-a17a-38d04aba574e"
	glidingLicidText     = "{U}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {U} to end this effect."
	glidingLicidFlying   = "Enchanted creature has flying."

	dominatingLicidOracleID = "ae2804c6-fb38-4845-ae21-7f41a766cbba"
	dominatingLicidText     = "{1}{U}{U}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {U} to end this effect."
	dominatingLicidControl  = "You control enchanted creature."

	calmingLicidOracleID   = "93d20859-249f-47ae-8f6d-095228e7b6e9"
	calmingLicidText       = "{W}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {W} to end this effect."
	calmingLicidCantAttack = "Enchanted creature can't attack."

	convulsingLicidOracleID  = "893c88cb-72ba-4f54-809c-bfac4d6efb74"
	convulsingLicidText      = "{R}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {R} to end this effect."
	convulsingLicidCantBlock = "Enchanted creature can't block."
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

var GlidingLicid = cardset.Entry{
	OracleID: glidingLicidOracleID,
	Name:     "Gliding Licid",
	New:      newGlidingLicid,
	Verification: "mtg/rules/licid_aura_transform_test.go: " +
		"TestLicidAuraTransforms/Gliding_Licid",
}

var DominatingLicid = cardset.Entry{
	OracleID: dominatingLicidOracleID,
	Name:     "Dominating Licid",
	New:      newDominatingLicid,
	Verification: "mtg/rules/licid_aura_transform_test.go: " +
		"TestLicidAuraTransforms/Dominating_Licid",
}

var CalmingLicid = cardset.Entry{
	OracleID: calmingLicidOracleID,
	Name:     "Calming Licid",
	New:      newCalmingLicid,
	Verification: "mtg/rules/licid_aura_transform_test.go: " +
		"TestLicidAuraTransforms/Calming_Licid",
}

var ConvulsingLicid = cardset.Entry{
	OracleID: convulsingLicidOracleID,
	Name:     "Convulsing Licid",
	New:      newConvulsingLicid,
	Verification: "mtg/rules/licid_aura_transform_test.go: " +
		"TestLicidAuraTransforms/Convulsing_Licid",
}

func newGlidingLicid() *game.CardDef {
	target := licidCreatureTarget()
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Gliding Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: glidingLicidText + "\n" + glidingLicidFlying,
			StaticAbilities: []game.StaticAbility{
				enchant,
				licidAttachedKeyword(glidingLicidFlying, game.Flying),
			},
			ActivatedAbilities: []game.ActivatedAbility{
				licidTransformationAbility(
					glidingLicidText,
					cost.Mana{cost.U},
					cost.Mana{cost.U},
					target,
					enchant,
				),
			},
		},
	}
}

func newDominatingLicid() *game.CardDef {
	target := licidCreatureTarget()
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Dominating Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U, cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: dominatingLicidText + "\n" + dominatingLicidControl,
			StaticAbilities: []game.StaticAbility{
				enchant,
				{
					Text: dominatingLicidControl,
					ContinuousEffects: []game.ContinuousEffect{{
						Duration:      game.DurationPermanent,
						Group:         game.AttachedObjectGroup(game.SourcePermanentReference()),
						Layer:         game.LayerControl,
						NewController: opt.Val(game.Player1),
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{
				licidTransformationAbility(
					dominatingLicidText,
					cost.Mana{cost.O(1), cost.U, cost.U},
					cost.Mana{cost.U},
					target,
					enchant,
				),
			},
		},
	}
}

func newCalmingLicid() *game.CardDef {
	target := licidCreatureTarget()
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Calming Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: calmingLicidText + "\n" + calmingLicidCantAttack,
			StaticAbilities: []game.StaticAbility{
				enchant,
				{
					Text: calmingLicidCantAttack,
					RuleEffects: []game.RuleEffect{{
						Kind:             game.RuleEffectCantAttack,
						AffectedAttached: true,
						Duration:         game.DurationPermanent,
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{
				licidTransformationAbility(
					calmingLicidText,
					cost.Mana{cost.W},
					cost.Mana{cost.W},
					target,
					enchant,
				),
			},
		},
	}
}

func newConvulsingLicid() *game.CardDef {
	target := licidCreatureTarget()
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Convulsing Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: convulsingLicidText + "\n" + convulsingLicidCantBlock,
			StaticAbilities: []game.StaticAbility{
				enchant,
				{
					Text: convulsingLicidCantBlock,
					RuleEffects: []game.RuleEffect{{
						Kind:             game.RuleEffectCantBlock,
						AffectedAttached: true,
						Duration:         game.DurationPermanent,
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{
				licidTransformationAbility(
					convulsingLicidText,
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
