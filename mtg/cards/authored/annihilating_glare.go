package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const annihilatingGlareOracleID = "a75087aa-41bd-4e0f-a118-61b5209356f5"

const (
	annihilatingGlareOracleText = "As an additional cost to cast this spell, pay {4} or sacrifice an artifact or creature.\nDestroy target creature or planeswalker."
	annihilatingGlareEffectText = "Destroy target creature or planeswalker."
)

var AnnihilatingGlare = cardset.Entry{
	OracleID: annihilatingGlareOracleID,
	Name:     "Annihilating Glare",
	Verification: "mtg/rules/mana_or_sacrifice_additional_cost_test.go: " +
		"TestAnnihilatingGlareManaOrSacrificeDestroyTarget/Annihilating_Glare",
	New: newAnnihilatingGlare,
}

func newAnnihilatingGlare() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Annihilating Glare",
			OracleText: annihilatingGlareOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			AdditionalCostChoices: []cost.AdditionalChoice{{
				Options: []cost.AdditionalChoiceOption{
					{
						Label: "Pay {4}",
						Mana:  cost.Mana{cost.O(4)},
					},
					{
						Label: "Sacrifice an artifact or creature",
						Costs: []cost.Additional{{
							Kind:               cost.AdditionalSacrifice,
							Text:               "Sacrifice an artifact or creature",
							Amount:             1,
							MatchPermanentType: true,
							PermanentType:      types.Artifact,
							PermanentTypeAlt:   types.Creature,
						}},
					},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: annihilatingGlareEffectText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature or planeswalker",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Destroy{Object: game.TargetPermanentReference(0)},
				}},
			}.Ability()),
		},
	}
}
