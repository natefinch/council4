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
	dragonFangsOracleID   = "0131d2ac-d677-45fd-9729-a5428139cb5b"
	dragonFangsReturnText = "When a creature with mana value 6 or greater enters, you may return this card from your graveyard to the battlefield attached to that creature."
)

var dragonFangsReturnProgram = game.ProgramReference{ID: dragonFangsOracleID + "/trigger/0", Version: "1"}

var DragonFangs = cardset.Entry{
	OracleID: dragonFangsOracleID,
	Name:     "Dragon Fangs",
	New:      newDragonFangs,
	Programs: []cardprogram.Program{{Reference: dragonFangsReturnProgram, Resolve: resolveDragonFangsReturn}},
	Verification: "mtg/rules/dragon_fangs_test.go: " +
		"TestDragonFangsReturnsFromGraveyardToEnteredCreature",
}

func newDragonFangs() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Dragon Fangs",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Green},
			OracleText: "Enchant creature\nEnchanted creature gets +1/+1 and has trample.\n" + dragonFangsReturnText,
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
					Text: "Enchanted creature gets +1/+1 and has trample.",
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerPowerToughnessModify, Group: attached, PowerDelta: 1, ToughnessDelta: 1},
						{Layer: game.LayerAbility, Group: attached, AddKeywords: []game.Keyword{game.Trample}},
					},
				},
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text:           dragonFangsReturnText,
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
				Content: game.Mode{Text: dragonFangsReturnText, Program: dragonFangsReturnProgram}.Ability(),
			}},
		},
	}
}

func resolveDragonFangsReturn(ctx cardprogram.Context) error {
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind: game.ChoiceMay, Player: ctx.View().Source().Controller,
		Prompt:     "Return Dragon Fangs to the battlefield attached to the entering creature?",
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
