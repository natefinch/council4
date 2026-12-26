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
	newGenerationsTechniqueOracleID   = "e7ae3ee7-824f-4dcb-8f28-7de99e4d8c3e"
	newGenerationsTechniqueOracleText = "Sneak {2}{G} (You may cast this spell for {2}{G} if you also return an unblocked attacker you control to hand during the declare blockers step.)\nSearch your library for up to two basic land cards, put them onto the battlefield tapped, then shuffle."
	newGenerationsTechniqueSearchText = "Search your library for up to two basic land cards, put them onto the battlefield tapped, then shuffle."
)

var NewGenerationsTechnique = cardset.Entry{
	OracleID: newGenerationsTechniqueOracleID,
	Name:     "New Generation's Technique",
	New:      newNewGenerationsTechnique,
	Verification: "mtg/rules/new_generations_technique_test.go: " +
		"TestNewGenerationsTechniqueSneaksAndSearchesTappedBasics/New_Generation's_Technique",
}

func newNewGenerationsTechnique() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:             "New Generation's Technique",
			ManaCost:         opt.Val(cost.Mana{cost.O(3), cost.G}),
			Types:            []types.Card{types.Sorcery},
			Colors:           []color.Color{color.Green},
			OracleText:       newGenerationsTechniqueOracleText,
			AlternativeCosts: []cost.Alternative{cost.SneakAlternative(cost.Mana{cost.O(2), cost.G})},
			SpellAbility: opt.Val(game.Mode{
				Text: newGenerationsTechniqueSearchText,
				Sequence: []game.Instruction{{
					Primitive: game.Search{
						Player: game.ControllerReference(),
						Amount: game.Fixed(2),
						Spec: game.SearchSpec{
							SourceZone:       zone.Library,
							Destination:      zone.Battlefield,
							FailToFindPolicy: game.SearchMayFailToFind,
							EntersTapped:     true,
							Filter: game.Selection{
								RequiredTypes: []types.Card{types.Land},
								Supertypes:    []types.Super{types.Basic},
							},
						},
					},
				}},
			}.Ability()),
		},
	}
}
