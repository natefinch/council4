package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	dragonShadowOracleID   = "c9708a12-96b5-43c1-ac2d-d6dc6b03beb7"
	dragonShadowReturnText = "When a creature with mana value 6 or greater enters, you may return this card from your graveyard to the battlefield attached to that creature."
)

var dragonShadowReturnProgram = game.ProgramReference{ID: dragonShadowOracleID + "/trigger/0", Version: "1"}

var DragonShadow = cardset.Entry{
	OracleID: dragonShadowOracleID,
	Name:     "Dragon Shadow",
	New:      newDragonShadow,
	Programs: []cardprogram.Program{{Reference: dragonShadowReturnProgram, Resolve: resolveDragonShadowReturn}},
	Verification: "mtg/rules/dragon_shadow_test.go: " +
		"TestDragonShadowReturnsFromGraveyardToEnteredCreature",
}

func newDragonShadow() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Dragon Shadow",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Black},
			OracleText: "Enchant creature\nEnchanted creature gets +1/+0 and has fear. (It can't be blocked except by artifact creatures and/or black creatures.)\n" + dragonShadowReturnText,
			StaticAbilities: []game.StaticAbility{
				{
					Text: "Enchant creature",
					KeywordAbilities: []game.KeywordAbility{game.EnchantKeyword{
						Target: game.TargetSpec{
							MinTargets: 1,
							MaxTargets: 1,
							Constraint: "target creature",
							Allow:      game.TargetAllowPermanent,
							Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
						},
					}},
				},
				{
					Text: "Enchanted creature gets +1/+0 and has fear.",
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerPowerToughnessModify, Group: attached, PowerDelta: 1},
						{Layer: game.LayerAbility, Group: attached, AddKeywords: []game.Keyword{game.Fear}},
					},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text:           dragonShadowReturnText,
				ZoneOfFunction: zone.Graveyard,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event: game.EventPermanentEnteredBattlefield,
						SubjectSelection: game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							ManaValue:     opt.Val(compare.Int{Op: compare.GreaterOrEqual, Value: 6}),
						},
					},
				},
				Content: game.Mode{Text: dragonShadowReturnText, Program: dragonShadowReturnProgram}.Ability(),
			}},
		},
	}
}

func resolveDragonShadowReturn(ctx cardprogram.Context) error {
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind: game.ChoiceMay, Player: ctx.View().Source().Controller,
		Prompt:     "Return Dragon Shadow to the battlefield attached to the entering creature?",
		Options:    []game.ChoiceOption{{Index: 0, Label: "No"}, {Index: 1, Label: "Yes"}},
		MinChoices: 1, MaxChoices: 1, DefaultSelection: []int{1},
	})
	if err != nil || len(selected) != 1 || selected[0] != 1 {
		return err
	}
	_, err = ctx.Execute(game.PutOnBattlefield{
		Source:          game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceSource}),
		EntryAttachedTo: opt.Val(game.EventPermanentReference()),
	})
	return err
}
