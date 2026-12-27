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

const returnSourceRegenerationText = "Return this enchantment to its owner's hand: Regenerate target creature."

var BrokenFall = cardset.Entry{
	OracleID:     "79791c7f-dd33-406a-8c2e-6b722abd5161",
	Name:         "Broken Fall",
	New:          newBrokenFall,
	Verification: "mtg/rules/broken_fall_test.go: TestBrokenFallReturnsItselfAndRegenerates/Broken_Fall",
}

var MoltingSkin = cardset.Entry{
	OracleID:     "8262dbb3-7abb-4de8-9a1d-edee71906a10",
	Name:         "Molting Skin",
	New:          newMoltingSkin,
	Verification: "mtg/rules/molting_skin_test.go: TestMoltingSkinReturnsItselfAndRegenerates/Molting_Skin",
}

func newBrokenFall() *game.CardDef {
	return newReturnSourceRegenerationEnchantment("Broken Fall")
}

func newMoltingSkin() *game.CardDef {
	return newReturnSourceRegenerationEnchantment("Molting Skin")
}

func newReturnSourceRegenerationEnchantment(name string) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Enchantment},
			OracleText: returnSourceRegenerationText,
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:           returnSourceRegenerationText,
				ZoneOfFunction: zone.Battlefield,
				AdditionalCosts: []cost.Additional{{
					Kind:               cost.AdditionalReturnToHand,
					Text:               "Return this enchantment to its owner's hand",
					Amount:             1,
					MatchPermanentType: true,
					PermanentType:      types.Enchantment,
					RequireSource:      true,
				}},
				Content: game.Mode{
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
						}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.Regenerate{Object: game.TargetPermanentReference(0)},
					}},
				}.Ability(),
			}},
		},
	}
}
