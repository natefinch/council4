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
	dragonWingsOracleID   = "85271333-af96-447a-8a16-9fadf0eaedb2"
	dragonWingsReturnText = "When a creature with mana value 6 or greater enters, you may return this card from your graveyard to the battlefield attached to that creature."
)

var dragonWingsReturnProgram = game.ProgramReference{ID: dragonWingsOracleID + "/trigger/0", Version: "1"}

var DragonWings = cardset.Entry{
	OracleID: dragonWingsOracleID,
	Name:     "Dragon Wings",
	New:      newDragonWings,
	Programs: []cardprogram.Program{{Reference: dragonWingsReturnProgram, Resolve: resolveDragonWingsReturn}},
	Verification: "mtg/rules/dragon_wings_test.go: " +
		"TestDragonWingsReturnsFromGraveyardToEnteredCreature, " +
		"TestDragonWingsCyclesAndReturnsFromGraveyard",
}

func newDragonWings() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Dragon Wings",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{color.Blue},
			OracleText: "Enchant creature\nEnchanted creature has flying.\nCycling {1}{U} ({1}{U}, Discard this card: Draw a card.)\n" + dragonWingsReturnText,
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
					Text: "Enchanted creature has flying.",
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:       game.LayerAbility,
						Group:       attached,
						AddKeywords: []game.Keyword{game.Flying},
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{
				game.CyclingActivatedAbility(cost.Mana{cost.O(1), cost.U}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text:           dragonWingsReturnText,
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
				Content: game.Mode{Text: dragonWingsReturnText, Program: dragonWingsReturnProgram}.Ability(),
			}},
		},
	}
}

func resolveDragonWingsReturn(ctx cardprogram.Context) error {
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind: game.ChoiceMay, Player: ctx.View().Source().Controller,
		Prompt:     "Return Dragon Wings to the battlefield attached to the entering creature?",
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
