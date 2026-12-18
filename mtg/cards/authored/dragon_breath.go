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
	dragonBreathOracleID   = "3535daf2-7dce-4fda-92ce-ad2a1ee95197"
	dragonBreathPumpText   = "{R}: Enchanted creature gets +1/+0 until end of turn."
	dragonBreathReturnText = "When a creature with mana value 6 or greater enters, you may return this card from your graveyard to the battlefield attached to that creature."
)

var dragonBreathReturnProgram = game.ProgramReference{ID: dragonBreathOracleID + "/trigger/0", Version: "1"}

var DragonBreath = cardset.Entry{
	OracleID: dragonBreathOracleID,
	Name:     "Dragon Breath",
	New:      newDragonBreath,
	Programs: []cardprogram.Program{{Reference: dragonBreathReturnProgram, Resolve: resolveDragonBreathReturn}},
	Verification: "mtg/rules/dragon_breath_test.go: " +
		"TestDragonBreathFullOracleBehavior",
}

func newDragonBreath() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Dragon Breath",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Red},
			OracleText: "Enchant creature\nEnchanted creature has haste.\n" + dragonBreathPumpText + "\n" + dragonBreathReturnText,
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
					Text: "Enchanted creature has haste.",
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:       game.LayerAbility,
						Group:       attached,
						AddKeywords: []game.Keyword{game.Haste},
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:     dragonBreathPumpText,
				ManaCost: opt.Val(cost.Mana{cost.R}),
				Content: game.Mode{
					Text: dragonBreathPumpText,
					Sequence: []game.Instruction{{
						Primitive: game.ModifyPT{
							Object:     game.SourceAttachedPermanentReference(),
							PowerDelta: game.Fixed(1),
							Duration:   game.DurationUntilEndOfTurn,
						},
					}},
				}.Ability(),
			}},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text:           dragonBreathReturnText,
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
				Content: game.Mode{Text: dragonBreathReturnText, Program: dragonBreathReturnProgram}.Ability(),
			}},
		},
	}
}

func resolveDragonBreathReturn(ctx cardprogram.Context) error {
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind: game.ChoiceMay, Player: ctx.View().Source().Controller,
		Prompt:     "Return Dragon Breath to the battlefield attached to the entering creature?",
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
