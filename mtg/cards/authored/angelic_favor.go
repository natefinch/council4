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

const angelicFavorText = "If you control a Plains, you may tap an untapped creature you control rather than pay this spell's mana cost.\nCast this spell only during combat.\nCreate a 4/4 white Angel creature token with flying. Exile it at the beginning of the next end step."

const angelicFavorTokenLink game.LinkedKey = "angelic-favor-angel"

var AngelicFavor = cardset.Entry{
	OracleID: "37162c6e-ac31-4386-9d1e-76aa66070b35",
	Name:     "Angelic Favor",
	New:      newAngelicFavor,
	Verification: "mtg/rules/angelic_favor_test.go: " +
		"TestAuthoredAngelicFavorScenario/AngelicFavor",
}

func newAngelicFavor() *game.CardDef {
	angel := &game.CardDef{CardFace: game.CardFace{
		Name:      "Angel",
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Angel},
		Colors:    []color.Color{color.White},
		Power:     opt.Val(game.PT{Value: 4}),
		Toughness: opt.Val(game.PT{Value: 4}),
		StaticAbilities: []game.StaticAbility{{
			KeywordAbilities: game.SimpleKeywords(game.Flying),
		}},
	}}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Angelic Favor",
			OracleText: angelicFavorText,
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			AlternativeCosts: []cost.Alternative{{
				Label:    "Tap an untapped creature you control",
				ManaCost: opt.Val(cost.Mana{}),
				AdditionalCosts: []cost.Additional{{
					Kind:               cost.AdditionalTapPermanents,
					Text:               "tap an untapped creature you control",
					Amount:             1,
					MatchPermanentType: true,
					PermanentType:      types.Creature,
					RequireUntapped:    true,
				}},
				Condition:        cost.AlternativeConditionControlsPermanentSubtype,
				ConditionSubtype: types.Plains,
			}},
			StaticAbilities: []game.StaticAbility{{
				Text: "Cast this spell only during combat.",
				CastRestriction: opt.Val(game.Condition{
					TurnWindow: opt.Val(game.TurnWindow{Phase: opt.Val(game.PhaseCombat)}),
				}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: angelicFavorText,
				Sequence: []game.Instruction{
					{Primitive: game.CreateToken{
						Amount:        game.Fixed(1),
						Source:        game.TokenDef(angel),
						PublishLinked: angelicFavorTokenLink,
					}},
					{Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
						Text:                "Exile it at the beginning of the next end step.",
						Timing:              game.DelayedAtBeginningOfNextEndStep,
						CapturedObjectGroup: opt.Val(game.LinkedObjectReference(string(angelicFavorTokenLink))),
						Content: game.Mode{Sequence: []game.Instruction{{
							Primitive: game.MovePermanent{
								Group:       game.CapturedObjectsGroup(),
								Destination: zone.Exile,
							},
						}}}.Ability(),
					}}},
				},
			}.Ability()),
		},
	}
}
