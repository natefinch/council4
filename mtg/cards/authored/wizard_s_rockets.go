package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	wizardSRocketsOracleID = "755153b5-81b8-4ebc-b6f8-9296654fcaa4"
	wizardSRocketsText     = "This artifact enters tapped.\n{X}, {T}, Sacrifice this artifact: Add X mana in any combination of colors.\nWhen this artifact is put into a graveyard from the battlefield, draw a card."
)

var WizardSRockets = cardset.Entry{
	OracleID: wizardSRocketsOracleID,
	Name:     "Wizard's Rockets",
	New:      newWizardSRockets,
	Verification: "mtg/rules/wizard_s_rockets_test.go: " +
		"TestWizardsRocketsXManaAbility/Wizard's_Rockets",
}

func newWizardSRockets() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Wizard's Rockets",
		ManaCost:   opt.Val(cost.Mana{cost.O(1)}),
		Types:      []types.Card{types.Artifact},
		OracleText: wizardSRocketsText,
		ReplacementAbilities: []game.ReplacementAbility{
			game.EntersTappedReplacement("This artifact enters tapped."),
		},
		ManaAbilities: []game.ManaAbility{{
			Text:           "{X}, {T}, Sacrifice this artifact: Add X mana in any combination of colors.",
			ManaCost:       opt.Val(cost.Mana{cost.X}),
			ZoneOfFunction: zone.Battlefield,
			AdditionalCosts: []cost.Additional{
				{Kind: cost.AdditionalTap},
				{Kind: cost.AdditionalSacrificeSource, Text: "Sacrifice this artifact", Amount: 1},
			},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.AddMana{
					Amount: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
					CombinationColors: []mana.Color{
						mana.W, mana.U, mana.B, mana.R, mana.G,
					},
				},
			}}}.Ability(),
		}},
		TriggeredAbilities: []game.TriggeredAbility{{
			Text: "When this artifact is put into a graveyard from the battlefield, draw a card.",
			Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
				Event:         game.EventZoneChanged,
				Source:        game.TriggerSourceSelf,
				MatchFromZone: true,
				FromZone:      zone.Battlefield,
				MatchToZone:   true,
				ToZone:        zone.Graveyard,
			}},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()},
			}}}.Ability(),
		}},
	}}
}
