package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	aerialModificationOracleID   = "290cd0b1-55d6-4b30-962d-075a6f75d562"
	siegeModificationOracleID    = "ac6cf9a7-732d-4ff0-9e88-aae97a2ff169"
	aerialModificationOracleText = "Enchant creature or Vehicle\nAs long as enchanted permanent is a Vehicle, it's a creature in addition to its other types.\nEnchanted creature gets +2/+2 and has flying."
	siegeModificationOracleText  = "Enchant creature or Vehicle\nAs long as enchanted permanent is a Vehicle, it's a creature in addition to its other types.\nEnchanted creature gets +3/+0 and has first strike."
)

var (
	AerialModification = cardset.Entry{
		OracleID: aerialModificationOracleID,
		Name:     "Aerial Modification",
		New:      newAerialModification,
		Verification: "mtg/rules/vehicle_aura_type_change_test.go: " +
			"TestAerialModificationMakesEnchantedVehicleAFlyingCreature",
	}
	SiegeModification = cardset.Entry{
		OracleID: siegeModificationOracleID,
		Name:     "Siege Modification",
		New:      newSiegeModification,
		Verification: "mtg/rules/vehicle_aura_type_change_test.go: " +
			"TestSiegeModificationMakesEnchantedVehicleAFirstStrikeCreature",
	}
)

func newAerialModification() *game.CardDef {
	return newVehicleModificationAura(
		"Aerial Modification",
		cost.Mana{cost.O(4), cost.W},
		color.White,
		aerialModificationOracleText,
		"Enchanted creature gets +2/+2 and has flying.",
		2,
		2,
		game.Flying,
	)
}

func newSiegeModification() *game.CardDef {
	return newVehicleModificationAura(
		"Siege Modification",
		cost.Mana{cost.O(1), cost.R, cost.R},
		color.Red,
		siegeModificationOracleText,
		"Enchanted creature gets +3/+0 and has first strike.",
		3,
		0,
		game.FirstStrike,
	)
}

func newVehicleModificationAura(
	name string,
	manaCost cost.Mana,
	cardColor color.Color,
	oracleText, bonusText string,
	power, toughness int,
	keyword game.Keyword,
) *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Enchantment},
			Subtypes:   []types.Sub{types.Aura},
			Colors:     []color.Color{cardColor},
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{
				game.EnchantStaticAbility(&game.TargetSpec{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "creature or Vehicle",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Creature, types.Artifact},
						AnyOf: []game.Selection{
							{RequiredTypes: []types.Card{types.Creature}},
							{SubtypesAny: []types.Sub{types.Vehicle}},
						},
					}),
				}),
				{
					Text: "As long as enchanted permanent is a Vehicle, it's a creature in addition to its other types.",
					Condition: opt.Val(game.Condition{
						Text:   "Enchanted permanent is a Vehicle",
						Object: opt.Val(game.SourceAttachedPermanentReference()),
						ObjectMatches: opt.Val(game.Selection{
							SubtypesAny: []types.Sub{types.Vehicle},
						}),
					}),
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:    game.LayerType,
						Group:    attached,
						AddTypes: []types.Card{types.Creature},
					}},
				},
				{
					Text: bonusText,
					ContinuousEffects: []game.ContinuousEffect{
						{
							Layer:          game.LayerPowerToughnessModify,
							Group:          attached,
							PowerDelta:     power,
							ToughnessDelta: toughness,
						},
						{
							Layer:       game.LayerAbility,
							Group:       attached,
							AddKeywords: []game.Keyword{keyword},
						},
					},
				},
			},
		},
	}
}
