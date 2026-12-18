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
	myrMatrixOracleID = "46a07fdd-0ca3-4654-9caa-a88fae80c414"
	myrMatrixBonus    = "Myr creatures get +1/+1."
	myrMatrixCreate   = "{5}: Create a 1/1 colorless Myr artifact creature token."
)

var MyrMatrix = cardset.Entry{
	OracleID: myrMatrixOracleID,
	Name:     "Myr Matrix",
	New:      newMyrMatrix,
	Verification: "mtg/rules/myr_matrix_test.go: " +
		"TestMyrMatrixCreatesBoostedMyrAndIsIndestructible",
}

var myrMatrixToken = &game.CardDef{CardFace: game.CardFace{
	Name:      "Myr Token",
	Types:     []types.Card{types.Artifact, types.Creature},
	Subtypes:  []types.Sub{types.Myr},
	Power:     opt.Val(game.PT{Value: 1}),
	Toughness: opt.Val(game.PT{Value: 1}),
}}

func newMyrMatrix() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name:       "Myr Matrix",
			ManaCost:   opt.Val(cost.Mana{cost.O(5)}),
			Types:      []types.Card{types.Artifact},
			OracleText: "Indestructible (Effects that say \"destroy\" don't destroy this artifact.)\n" + myrMatrixBonus + "\n" + myrMatrixCreate,
			StaticAbilities: []game.StaticAbility{
				game.IndestructibleStaticBody,
				{
					Text:           myrMatrixBonus,
					ZoneOfFunction: zone.Battlefield,
					ContinuousEffects: []game.ContinuousEffect{{
						Layer: game.LayerPowerToughnessModify,
						Group: game.BattlefieldGroup(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							SubtypesAny:   []types.Sub{types.Myr},
						}),
						PowerDelta:     1,
						ToughnessDelta: 1,
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:           myrMatrixCreate,
				ManaCost:       opt.Val(cost.Mana{cost.O(5)}),
				ZoneOfFunction: zone.Battlefield,
				Content: game.Mode{
					Text: myrMatrixCreate,
					Sequence: []game.Instruction{{Primitive: game.CreateToken{
						Amount: game.Fixed(1), Source: game.TokenDef(myrMatrixToken),
					}}},
				}.Ability(),
			}},
		},
	}
}
