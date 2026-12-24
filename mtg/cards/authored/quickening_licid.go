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

const quickeningLicidOracleID = "2bdd9ca3-542a-43c0-9831-c6add23890d6"

const quickeningLicidActivationText = "{1}{W}, {T}: This creature loses this ability and becomes an Aura enchantment with enchant creature. Attach it to target creature. You may pay {W} to end this effect."

var QuickeningLicid = cardset.Entry{
	OracleID: quickeningLicidOracleID,
	Name:     "Quickening Licid",
	New:      newQuickeningLicid,
	Verification: "mtg/rules/quickening_licid_test.go: " +
		"TestQuickeningLicidEndsItsAuraEffect",
}

func newQuickeningLicid() *game.CardDef {
	creatureTarget := game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "creature",
		Allow:      game.TargetAllowPermanent,
		Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
	}
	enchantCreature := game.EnchantStaticAbility(&creatureTarget)

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Quickening Licid",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Licid},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: quickeningLicidActivationText + "\nEnchanted creature has first strike.",
			StaticAbilities: []game.StaticAbility{{
				Text: "Enchanted creature has first strike.",
				ContinuousEffects: []game.ContinuousEffect{{
					Group:       game.AttachedObjectGroup(game.SourcePermanentReference()),
					Layer:       game.LayerAbility,
					AddKeywords: []game.Keyword{game.FirstStrike},
				}},
			}},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            quickeningLicidActivationText,
				ManaCost:        opt.Val(cost.Mana{cost.O(1), cost.W}),
				AdditionalCosts: cost.Tap,
				ZoneOfFunction:  zone.Battlefield,
				Content: game.Mode{
					Targets: []game.TargetSpec{creatureTarget},
					Sequence: []game.Instruction{
						{Primitive: game.ApplyContinuous{
							Object:                 opt.Val(game.SourcePermanentReference()),
							EndCost:                opt.Val(cost.Mana{cost.W}),
							RemoveResolvingAbility: true,
							ContinuousEffects: []game.ContinuousEffect{
								{
									Layer:       game.LayerType,
									SetTypes:    []types.Card{types.Enchantment},
									SetSubtypes: []types.Sub{types.Aura},
								},
								{
									Layer:        game.LayerAbility,
									AddAbilities: []game.Ability{&enchantCreature},
								},
							},
						}},
						{Primitive: game.Attach{
							Attachment: game.SourcePermanentReference(),
							Target:     game.TargetPermanentReference(0),
						}},
					},
				}.Ability(),
			}},
		},
	}
}
