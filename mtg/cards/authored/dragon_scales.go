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
	dragonScalesOracleID   = "04628d92-bd5e-4aff-830d-7b302bd6459e"
	dragonScalesReturnText = "When a creature with mana value 6 or greater enters, you may return this card from your graveyard to the battlefield attached to that creature."
)

var dragonScalesReturnProgram = game.ProgramReference{ID: dragonScalesOracleID + "/trigger/0", Version: "1"}

var DragonScales = cardset.Entry{
	OracleID: dragonScalesOracleID,
	Name:     "Dragon Scales",
	New:      newDragonScales,
	Programs: []cardprogram.Program{{Reference: dragonScalesReturnProgram, Resolve: resolveDragonScalesReturn}},
	Verification: "mtg/rules/dragon_scales_test.go: " +
		"TestDragonScalesReturnsFromGraveyardToEnteredCreature",
}

func newDragonScales() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Dragon Scales",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.White},
			OracleText: "Enchant creature\nEnchanted creature gets +1/+2 and has vigilance.\n" + dragonScalesReturnText,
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
					Text: "Enchanted creature gets +1/+2 and has vigilance.",
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerPowerToughnessModify, Group: attached, PowerDelta: 1, ToughnessDelta: 2},
						{Layer: game.LayerAbility, Group: attached, AddKeywords: []game.Keyword{game.Vigilance}},
					},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text:           dragonScalesReturnText,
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
				Content: game.Mode{Text: dragonScalesReturnText, Program: dragonScalesReturnProgram}.Ability(),
			}},
		},
	}
}

func resolveDragonScalesReturn(ctx cardprogram.Context) error {
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind: game.ChoiceMay, Player: ctx.View().Source().Controller,
		Prompt:     "Return Dragon Scales to the battlefield attached to the entering creature?",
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
