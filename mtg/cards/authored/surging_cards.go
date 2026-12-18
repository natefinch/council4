package authored

import (
	"slices"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	surgingMightOracleID     = "04647861-0023-432b-9b24-77264f11e470"
	surgingAetherOracleID    = "060b1a76-22a4-48a5-a353-4d0501367956"
	surgingSentinelsOracleID = "0b98ae2a-56ac-485d-b064-a06e1e8d4055"
	surgingFlameOracleID     = "3c51b991-f6fa-44d2-81a3-0894939f3c22"

	surgingRippleText = "Ripple 4 (When you cast this spell, you may reveal the top four cards of your library. You may cast spells with the same name as this spell from among those cards without paying their mana costs. Put the rest on the bottom of your library.)"
)

var (
	SurgingMight = cardset.Entry{
		OracleID: surgingMightOracleID,
		Name:     "Surging Might",
		New:      newSurgingMight,
		Programs: []cardprogram.Program{surgingRippleProgram(surgingMightOracleID, "Surging Might")},
		Verification: "mtg/rules/surging_might_test.go: " +
			"TestSurgingMightScenario/Surging_Might; printing aa51adee-b343-4a03-8fa0-0d86244db5b7; " +
			"Scryfall rulings retrieved 2026-12-18: 0; CR 2026-11-06 702.60a, 603.2-3, 601.2a-i, 118.9a-d, 608.2g, 702.5a, 115.1b, 303.4a-g, 613.4c",
	}
	SurgingAether = cardset.Entry{
		OracleID: surgingAetherOracleID,
		Name:     "Surging Aether",
		New:      newSurgingAether,
		Programs: []cardprogram.Program{surgingRippleProgram(surgingAetherOracleID, "Surging Aether")},
		Verification: "mtg/rules/surging_aether_test.go: " +
			"TestSurgingAetherScenario/Surging_Aether; printing bfba9fc2-8746-4693-bb75-01b5d78f7fee; " +
			"Scryfall rulings retrieved 2026-12-18: 0; CR 2026-11-06 702.60a, 603.2-3, 601.2a-i, 118.9a-d, 608.2g, 115.1a, 608.2b, 400.3",
	}
	SurgingSentinels = cardset.Entry{
		OracleID: surgingSentinelsOracleID,
		Name:     "Surging Sentinels",
		New:      newSurgingSentinels,
		Programs: []cardprogram.Program{surgingRippleProgram(surgingSentinelsOracleID, "Surging Sentinels")},
		Verification: "mtg/rules/surging_sentinels_test.go: " +
			"TestSurgingSentinelsScenario/Surging_Sentinels; printing 264d120a-d7e2-4b9e-ac85-c66e976c577b; " +
			"Scryfall rulings retrieved 2026-12-18: 0; CR 2026-11-06 702.60a, 603.2-3, 601.2a-i, 118.9a-d, 608.2g, 702.7a-b, 510.4",
	}
	SurgingFlame = cardset.Entry{
		OracleID: surgingFlameOracleID,
		Name:     "Surging Flame",
		New:      newSurgingFlame,
		Programs: []cardprogram.Program{surgingRippleProgram(surgingFlameOracleID, "Surging Flame")},
		Verification: "mtg/rules/surging_flame_test.go: " +
			"TestSurgingFlameScenario/Surging_Flame; printing 9974a543-7429-458b-a24f-c84cbffbb54d; " +
			"Scryfall rulings retrieved 2026-12-18: 0; CR 2026-11-06 702.60a, 603.2-3, 601.2a-i, 118.9a-d, 608.2g, 115.1a, 115.4, 608.2b, 120.3a/e",
	}
)

func newSurgingMight() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Surging Might",
			OracleText: "Enchant creature\nEnchanted creature gets +2/+2.\n" + surgingRippleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Green},
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&game.TargetSpec{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}),
				{
					Text: "Enchanted creature gets +2/+2.",
					ContinuousEffects: []game.ContinuousEffect{{
						Layer: game.LayerPowerToughnessModify, Group: attached, PowerDelta: 2, ToughnessDelta: 2,
					}},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{surgingRippleAbility(surgingMightOracleID)},
		},
	}
}

func newSurgingAether() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Surging Aether",
			OracleText: surgingRippleText + "\nReturn target permanent to its owner's hand.",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: "Return target permanent to its owner's hand.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "permanent",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{}),
				}},
				Sequence: []game.Instruction{{Primitive: game.MovePermanent{
					Object:      game.TargetPermanentReference(0),
					Destination: zone.Hand,
				}}},
			}.Ability()),
			TriggeredAbilities: []game.TriggeredAbility{surgingRippleAbility(surgingAetherOracleID)},
		},
	}
}

func newSurgingSentinels() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:               "Surging Sentinels",
			OracleText:         "First strike\n" + surgingRippleText,
			ManaCost:           opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types:              []types.Card{types.Creature},
			Subtypes:           []types.Sub{types.Human, types.Soldier},
			Colors:             []color.Color{color.White},
			Power:              opt.Val(game.PT{Value: 2}),
			Toughness:          opt.Val(game.PT{Value: 1}),
			StaticAbilities:    []game.StaticAbility{game.FirstStrikeStaticBody},
			TriggeredAbilities: []game.TriggeredAbility{surgingRippleAbility(surgingSentinelsOracleID)},
		},
	}
}

func newSurgingFlame() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Surging Flame",
			OracleText: surgingRippleText + "\nSurging Flame deals 2 damage to any target.",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			SpellAbility: opt.Val(game.Mode{
				Text: "Surging Flame deals 2 damage to any target.",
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
					Amount:    game.Fixed(2),
					Recipient: game.AnyTargetDamageRecipient(0),
				}}},
			}.Ability()),
			TriggeredAbilities: []game.TriggeredAbility{surgingRippleAbility(surgingFlameOracleID)},
		},
	}
}

func surgingRippleProgram(oracleID, cardName string) cardprogram.Program {
	return cardprogram.Program{
		Reference: game.ProgramReference{ID: oracleID + "/ripple/0", Version: "1"},
		Resolve: func(ctx cardprogram.Context) error {
			return resolveSurgingRipple(ctx, cardName)
		},
	}
}

func surgingRippleAbility(oracleID string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: surgingRippleText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:       game.EventSpellCast,
				Controller:  game.TriggerControllerYou,
				Source:      game.TriggerSourceSelf,
				SelfWasCast: true,
			},
		},
		Content: game.Mode{
			Text:    surgingRippleText,
			Program: game.ProgramReference{ID: oracleID + "/ripple/0", Version: "1"},
		}.Ability(),
	}
}

func resolveSurgingRipple(ctx cardprogram.Context, cardName string) error {
	player := ctx.View().Source().Controller
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind: game.ChoiceMay, Player: player,
		Prompt:     "Reveal the top four cards of your library?",
		Options:    []game.ChoiceOption{{Index: 0, Label: "No"}, {Index: 1, Label: "Yes"}},
		MinChoices: 1, MaxChoices: 1, DefaultSelection: []int{1},
	})
	if err != nil || len(selected) != 1 || selected[0] != 1 {
		return err
	}
	revealed, err := ctx.Execute(game.Reveal{Player: game.ControllerReference(), Amount: game.Fixed(4)})
	if err != nil || !revealed.Available || len(revealed.Cards) == 0 {
		return err
	}
	matching := slices.DeleteFunc(slices.Clone(revealed.Cards), func(card cardprogram.FoundCard) bool {
		return card.Info.Name != cardName
	})
	if err := ctx.CastRevealedCardsForFree(game.ControllerReference(), matching); err != nil {
		return err
	}
	_, err = ctx.MoveCards(cardprogram.CardPlacement{
		Cards: revealed.Cards, Destination: zone.Library, LibraryBottom: true,
	})
	return err
}
