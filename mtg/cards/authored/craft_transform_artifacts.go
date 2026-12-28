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
	oteclanLandmarkOracleID   = "2420828e-b886-42d3-81ba-8ee81b6e1eb8"
	idolOfTheDeepKingOracleID = "e7ba349e-b9c1-4373-b79f-755688138b7c"
)

var (
	OteclanLandmark = cardset.Entry{
		OracleID: oteclanLandmarkOracleID,
		Name:     "Oteclan Landmark",
		New:      newOteclanLandmark,
		Verification: "mtg/rules/craft_transform_artifacts_test.go: " +
			"TestOteclanLandmarkScenario/Oteclan_Landmark",
	}
	IdolOfTheDeepKing = cardset.Entry{
		OracleID: idolOfTheDeepKingOracleID,
		Name:     "Idol of the Deep King",
		New:      newIdolOfTheDeepKing,
		Verification: "mtg/rules/craft_transform_artifacts_test.go: " +
			"TestIdolOfTheDeepKingScenario/Idol_of_the_Deep_King",
	}
)

const (
	oteclanLandmarkCraftText   = "Craft with artifact {2}{W} ({2}{W}, Exile this artifact, Exile another artifact you control or an artifact card from your graveyard: Return this card transformed under its owner's control. Craft only as a sorcery.)"
	idolOfTheDeepKingCraftText = "Craft with artifact {2}{R} ({2}{R}, Exile this artifact, Exile another artifact you control or an artifact card from your graveyard: Return this card transformed under its owner's control. Craft only as a sorcery.)"
)

func newOteclanLandmark() *game.CardDef {
	front := game.CardFace{
		Name:       "Oteclan Landmark",
		ManaCost:   opt.Val(cost.Mana{cost.W}),
		Colors:     []color.Color{color.White},
		Types:      []types.Card{types.Artifact},
		OracleText: "When this artifact enters, scry 2.\n" + oteclanLandmarkCraftText,
		TriggeredAbilities: []game.TriggeredAbility{{
			Text: "When this artifact enters, scry 2.",
			Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
				Event:  game.EventPermanentEnteredBattlefield,
				Source: game.TriggerSourceSelf,
			}},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.Scry{
					Player: game.ControllerReference(),
					Amount: game.Fixed(2),
				},
			}}}.Ability(),
		}},
		ActivatedAbilities: []game.ActivatedAbility{
			craftWithArtifactAbility(oteclanLandmarkCraftText, cost.W),
		},
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace:      front,
		Layout:        game.LayoutTransform,
		Back: opt.Val(game.CardFace{
			Name:       "Oteclan Levitator",
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Artifact, types.Creature},
			Subtypes:   []types.Sub{types.Golem},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: "Flying\nWhenever this creature attacks, target attacking creature without flying gains flying until end of turn.",
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: "Whenever this creature attacks, target attacking creature without flying gains flying until end of turn.",
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventAttackerDeclared,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target attacking creature without flying",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes:   []types.Card{types.Creature},
							CombatState:     game.CombatStateAttacking,
							ExcludedKeyword: game.Flying,
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.ApplyContinuous{
							Object: opt.Val(game.TargetPermanentReference(0)),
							ContinuousEffects: []game.ContinuousEffect{{
								Layer:       game.LayerAbility,
								AddKeywords: []game.Keyword{game.Flying},
							}},
							Duration: game.DurationUntilEndOfTurn,
						},
					}},
				}.Ability(),
			}},
		}),
	}
}

func newIdolOfTheDeepKing() *game.CardDef {
	front := game.CardFace{
		Name:       "Idol of the Deep King",
		ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
		Colors:     []color.Color{color.Red},
		Types:      []types.Card{types.Artifact},
		OracleText: "Flash\nWhen this artifact enters, it deals 2 damage to any target.\n" + idolOfTheDeepKingCraftText,
		StaticAbilities: []game.StaticAbility{
			game.FlashStaticBody,
		},
		TriggeredAbilities: []game.TriggeredAbility{{
			Text: "When this artifact enters, it deals 2 damage to any target.",
			Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
				Event:  game.EventPermanentEnteredBattlefield,
				Source: game.TriggerSourceSelf,
			}},
			Content: game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "any target",
					Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Damage{
						Amount:    game.Fixed(2),
						Recipient: game.AnyTargetDamageRecipient(0),
					},
				}},
			}.Ability(),
		}},
		ActivatedAbilities: []game.ActivatedAbility{
			craftWithArtifactAbility(idolOfTheDeepKingCraftText, cost.R),
		},
	}
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace:      front,
		Layout:        game.LayoutTransform,
		Back: opt.Val(game.CardFace{
			Name:       "Sovereign's Macuahuitl",
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Artifact},
			Subtypes:   []types.Sub{types.Equipment},
			OracleText: "When this Equipment enters, attach it to target creature you control.\nEquipped creature gets +2/+0.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)",
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: "When this Equipment enters, attach it to target creature you control.",
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
					Event:  game.EventPermanentEnteredBattlefield,
					Source: game.TriggerSourceSelf,
				}},
				Content: game.Mode{
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature you control",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							Controller:    game.ControllerYou,
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.Attach{
							Attachment: game.SourcePermanentReference(),
							Target:     game.TargetPermanentReference(0),
						},
					}},
				}.Ability(),
			}},
			StaticAbilities: []game.StaticAbility{{
				Text: "Equipped creature gets +2/+0.",
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:      game.LayerPowerToughnessModify,
					Group:      attached,
					PowerDelta: 2,
				}},
			}},
			ActivatedAbilities: []game.ActivatedAbility{
				game.EquipActivatedAbility(cost.Mana{cost.O(2)}),
			},
		}),
	}
}

func craftWithArtifactAbility(text string, colorCost cost.Symbol) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text: text,
		ManaCost: opt.Val(cost.Mana{
			cost.O(2),
			colorCost,
		}),
		ZoneOfFunction:   zone.Battlefield,
		Timing:           game.SorceryOnly,
		KeywordAbilities: game.SimpleKeywords(game.Craft),
		AdditionalCosts: []cost.Additional{
			{
				Kind:   cost.AdditionalExileSource,
				Text:   "Exile this artifact",
				Source: zone.Battlefield,
				Amount: 1,
			},
			{
				Kind:               cost.AdditionalExile,
				Text:               "Exile another artifact you control or an artifact card from your graveyard",
				Source:             zone.Battlefield,
				IncludeGraveyard:   true,
				Amount:             1,
				MatchPermanentType: true,
				PermanentType:      types.Artifact,
				ExcludeSource:      true,
			},
		},
		Content: game.Mode{Text: text, Sequence: []game.Instruction{{
			Primitive: game.PutOnBattlefield{
				Source:           game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceSource}),
				Recipient:        opt.Val(game.ObjectOwnerReference(game.SourcePermanentReference())),
				EntryTransformed: true,
			},
		}}}.Ability(),
	}
}
