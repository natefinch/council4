package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

var OnwardVictory = cardset.Entry{
	OracleID: "9a52c1ea-35ac-4028-8c1f-b7971c1df886",
	Name:     "Onward",
	New:      newOnwardVictory,
	Verification: "mtg/rules/aftermath_split_cards_test.go: " +
		"TestAftermathSplitCards/Onward_Victory; printing 517b32e4-4b34-431f-8f3b-98a6cffc245a; " +
		"CR 601.2a/c/f-h/i, 608.2c/h, 611.2a, 702.4a-b, 702.127a, 709.3a-b/709.4b-c",
}

func newOnwardVictory() *game.CardDef {
	const onwardText = "Target creature gets +X/+0 until end of turn, where X is its power."
	const aftermathText = "Aftermath (Cast this spell only from your graveyard. Then exile it.)"
	const victoryText = "Target creature gains double strike until end of turn."

	targetPower := game.Dynamic(game.DynamicAmount{
		Kind:       game.DynamicAmountObjectPower,
		Multiplier: 1,
		Object:     game.TargetPermanentReference(0),
	})
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red, color.White),
		CardFace: game.CardFace{
			Name:       "Onward",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			OracleText: onwardText,
			SpellAbility: opt.Val(game.Mode{
				Text:    onwardText,
				Targets: []game.TargetSpec{creatureTarget()},
				Sequence: []game.Instruction{{Primitive: game.ModifyPT{
					Object:     game.TargetPermanentReference(0),
					PowerDelta: targetPower,
					Duration:   game.DurationUntilEndOfTurn,
				}}},
			}.Ability()),
		},
		Layout: game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Victory",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.White},
			OracleText: aftermathText + "\n" + victoryText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text:    victoryText,
				Targets: []game.TargetSpec{creatureTarget()},
				Sequence: []game.Instruction{{Primitive: game.ApplyContinuous{
					Object: opt.Val(game.TargetPermanentReference(0)),
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:       game.LayerAbility,
						AddKeywords: []game.Keyword{game.DoubleStrike},
					}},
					Duration: game.DurationUntilEndOfTurn,
				}}},
			}.Ability()),
		}),
	}
}

var HeavenEarth = cardset.Entry{
	OracleID: "03d3fee8-f7de-4152-8c18-6d279cc6c125",
	Name:     "Heaven",
	New:      newHeavenEarth,
	Verification: "mtg/rules/aftermath_split_cards_test.go: " +
		"TestAftermathSplitCards/Heaven_Earth; printing b0bd107d-3915-4177-aa02-9106f3abbd86; " +
		"CR 107.3a, 120.3e, 601.2a-b/f-i, 608.2c/h, 702.127a, 709.3a-b, 709.4b-c",
}

func newHeavenEarth() *game.CardDef {
	const heavenText = "Heaven deals X damage to each creature with flying."
	const earthText = "Earth deals X damage to each creature without flying."
	const aftermathText = "Aftermath (Cast this spell only from your graveyard. Then exile it.)"
	xDamage := game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX})

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Red),
		CardFace: game.CardFace{
			Name:       "Heaven",
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.G}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Green},
			OracleText: heavenText,
			SpellAbility: opt.Val(game.Mode{
				Text: heavenText,
				Sequence: []game.Instruction{{Primitive: game.Damage{
					Amount: xDamage,
					Recipient: game.GroupDamageRecipient(game.BattlefieldGroup(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						Keyword:       game.Flying,
					})),
				}}},
			}.Ability()),
		},
		Layout: game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Earth",
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.R, cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			OracleText: aftermathText + "\n" + earthText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text: earthText,
				Sequence: []game.Instruction{{Primitive: game.Damage{
					Amount: xDamage,
					Recipient: game.GroupDamageRecipient(game.BattlefieldGroup(game.Selection{
						RequiredTypes:   []types.Card{types.Creature},
						ExcludedKeyword: game.Flying,
					})),
				}}},
			}.Ability()),
		}),
	}
}

var StruggleSurvive = cardset.Entry{
	OracleID: "0b1f2522-960c-405f-9622-4cadbc7ba545",
	Name:     "Struggle",
	New:      newStruggleSurvive,
	Verification: "mtg/rules/aftermath_split_cards_test.go: " +
		"TestAftermathSplitCards/Struggle_Survive; printing bf909dbb-6e49-4556-a37a-2738889915d1; " +
		"CR 601.2a-b/f-i, 608.2c/h, 701.24a/d-e, 702.127a, 709.3a-b, 709.4b-c",
}

func newStruggleSurvive() *game.CardDef {
	const struggleText = "Struggle deals damage to target creature equal to the number of lands you control."
	const surviveText = "Each player shuffles their graveyard into their library."
	const aftermathText = "Aftermath (Cast this spell only from your graveyard. Then exile it.)"

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red, color.Green),
		CardFace: game.CardFace{
			Name:       "Struggle",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			OracleText: struggleText,
			SpellAbility: opt.Val(game.Mode{
				Text:    struggleText,
				Targets: []game.TargetSpec{creatureTarget()},
				Sequence: []game.Instruction{{Primitive: game.Damage{
					Amount: game.Dynamic(game.DynamicAmount{
						Kind: game.DynamicAmountCountSelector,
						Group: game.BattlefieldGroup(game.Selection{
							RequiredTypes: []types.Card{types.Land},
							Controller:    game.ControllerYou,
						}),
					}),
					Recipient: game.ObjectDamageRecipient(game.TargetPermanentReference(0)),
				}}},
			}.Ability()),
		},
		Layout: game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Survive",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			OracleText: aftermathText + "\n" + surviveText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text: surviveText,
				Sequence: []game.Instruction{{Primitive: game.ShuffleGraveyardIntoLibrary{
					PlayerGroup: game.AllPlayersReference(),
				}}},
			}.Ability()),
		}),
	}
}

var ClaimFame = cardset.Entry{
	OracleID: "16da9e4b-c6ee-4e70-8653-31ca147f3b01",
	Name:     "Claim",
	New:      newClaimFame,
	Verification: "mtg/rules/aftermath_split_cards_test.go: " +
		"TestAftermathSplitCards/Claim_Fame; printing 15b0f214-8668-4921-88ba-7ccf38c9f770; " +
		"CR 115.1a/115.2, 400.7, 601.2a-c/f-i, 608.2b-c, 611.2a/c, 613.4c, " +
		"702.10a-b, 702.127a, 709.3a-b, 709.4b-c",
}

func newClaimFame() *game.CardDef {
	const claimText = "Return target creature card with mana value 2 or less from your graveyard to the battlefield."
	const fameText = "Target creature gets +2/+0 and gains haste until end of turn."
	const aftermathText = "Aftermath (Cast this spell only from your graveyard. Then exile it.)"

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Red),
		CardFace: game.CardFace{
			Name:       "Claim",
			ManaCost:   opt.Val(cost.Mana{cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: claimText,
			SpellAbility: opt.Val(game.Mode{
				Text: claimText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature card with mana value 2 or less from your graveyard",
					Allow:      game.TargetAllowCard,
					TargetZone: zone.Graveyard,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						Owner:         game.OwnerYou,
						ManaValue:     opt.Val(compare.Int{Op: compare.LessOrEqual, Value: 2}),
					}),
				}},
				Sequence: []game.Instruction{{Primitive: game.PutOnBattlefield{
					Source: game.CardBattlefieldSource(game.CardReference{
						Kind: game.CardReferenceTarget,
					}),
				}}},
			}.Ability()),
		},
		Layout: game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Fame",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			OracleText: aftermathText + "\n" + fameText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text:    fameText,
				Targets: []game.TargetSpec{creatureTarget()},
				Sequence: []game.Instruction{{Primitive: game.ApplyContinuous{
					Object: opt.Val(game.TargetPermanentReference(0)),
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerPowerToughnessModify, PowerDelta: 2},
						{Layer: game.LayerAbility, AddKeywords: []game.Keyword{game.Haste}},
					},
					Duration: game.DurationUntilEndOfTurn,
				}}},
			}.Ability()),
		}),
	}
}

var FarmMarket = cardset.Entry{
	OracleID: "2ab857cc-64b9-4115-8fa5-6dfae9edbdb5",
	Name:     "Farm",
	New:      newFarmMarket,
	Verification: "mtg/rules/aftermath_split_cards_test.go: " +
		"TestAftermathSplitCards/Farm_Market; printing fe3b32dc-f7e6-455c-b9d1-c7f8d6259179; " +
		"CR 115.1a/115.2, 506.1, 508.1, 509.1, 601.2a-c/f-i, 608.2b-c/e, " +
		"701.8a-c, 701.9a-b, 701.24a/d-e, 702.127a, 709.3a-b, 709.4b-c, 121.1-2",
}

func newFarmMarket() *game.CardDef {
	const farmText = "Destroy target attacking or blocking creature."
	const marketText = "Draw two cards, then discard two cards."
	const aftermathText = "Aftermath (Cast this spell only from your graveyard. Then exile it.)"

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Blue),
		CardFace: game.CardFace{
			Name:       "Farm",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			OracleText: farmText,
			SpellAbility: opt.Val(game.Mode{
				Text: farmText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target attacking or blocking creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						CombatState:   game.CombatStateAttackingOrBlocking,
					}),
				}},
				Sequence: []game.Instruction{{Primitive: game.Destroy{
					Object: game.TargetPermanentReference(0),
				}}},
			}.Ability()),
		},
		Layout: game.LayoutSplit,
		Alternate: opt.Val(game.CardFace{
			Name:       "Market",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue},
			OracleText: aftermathText + "\n" + marketText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text: marketText,
				Sequence: []game.Instruction{
					{Primitive: game.Draw{
						Player: game.ControllerReference(),
						Amount: game.Fixed(2),
					}},
					{Primitive: game.Discard{
						Player: game.ControllerReference(),
						Amount: game.Fixed(2),
					}},
				},
			}.Ability()),
		}),
	}
}
