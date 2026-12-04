package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const paradoxShaperOracleID = "511951ed-fbff-4e44-9429-27f237496672"

const paradoxShaperUpkeepText = "At the beginning of your upkeep, if this creature isn't prepared, it becomes prepared."
const paradoxShaperActivationText = "{2}: Put target card from your graveyard on the bottom of your library."

var ParadoxShaperOmitVariables = cardset.Entry{
	OracleID: paradoxShaperOracleID,
	Name:     "Paradox Shaper // Omit Variables",
	New:      newParadoxShaperOmitVariables,
	Verification: "mtg/rules/paradox_shaper_omit_variables_test.go: " +
		"TestParadoxShaperPreparesCastsCopyAndBottomsCard; printing " +
		"e61b9d48-0ace-4453-afe0-a1024444bac0; Scryfall rulings retrieved " +
		"2026-12-04: 15 WotC rulings; CR 2026-11-06 115.1a, 202.2d, " +
		"400.7, 401.2, 404.1, 503.1a, 602.1a-b/602.2a-b, 601.2b-i, " +
		"603.4, 608.2b, 701.17a-b, 723.3a-c",
}

func newParadoxShaperOmitVariables() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black),
		CardFace: game.CardFace{
			Name:       "Paradox Shaper",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.HybridMana(mana.U, mana.B)}),
			Colors:     []color.Color{color.Blue, color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Octopus, types.Wizard},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: paradoxShaperUpkeepText + "\n" + paradoxShaperActivationText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: paradoxShaperUpkeepText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event:      game.EventBeginningOfStep,
						Controller: game.TriggerControllerYou,
						Step:       game.StepUpkeep,
					},
					InterveningCondition: opt.Val(game.Condition{SourceNotPrepared: true}),
				},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.Prepare{Object: game.SourcePermanentReference()},
				}}}.Ability(),
			}},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:           paradoxShaperActivationText,
				ZoneOfFunction: zone.Battlefield,
				ManaCost:       opt.Val(cost.Mana{cost.O(2)}),
				Content: game.Mode{
					Text: paradoxShaperActivationText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "card from your graveyard",
						Allow:      game.TargetAllowCard,
						TargetZone: zone.Graveyard,
						Selection:  opt.Val(game.Selection{Owner: game.OwnerYou}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.MoveCard{
							Card:              game.CardReference{Kind: game.CardReferenceTarget},
							FromZone:          zone.Graveyard,
							Destination:       zone.Library,
							DestinationBottom: true,
						},
					}},
				}.Ability(),
			}},
		},
		Layout: game.LayoutPrepare,
		Alternate: opt.Val(game.CardFace{
			Name:     "Omit Variables",
			ManaCost: opt.Val(cost.Mana{cost.HybridMana(mana.U, mana.B)}),
			Colors:   []color.Color{color.Blue, color.Black},
			Types:    []types.Card{types.Sorcery},
			OracleText: "Mill three cards. (Put the top three cards of your library into your " +
				"graveyard.)",
			SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
				Primitive: game.MoveTopOfLibrary{
					Player:      game.ControllerReference(),
					Destination: zone.Graveyard,
					Amount:      game.Fixed(3),
				},
			}}}.Ability()),
		}),
	}
}
