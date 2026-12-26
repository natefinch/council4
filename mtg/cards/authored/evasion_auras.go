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
	groundedOracleID  = "cca3557c-c911-494e-95e7-cebec3442d63"
	skyTetherOracleID = "06548af1-4fda-435c-ac32-bbf7afafb34e"

	groundedText  = "Enchant creature\nEnchanted creature loses flying."
	skyTetherText = "Enchant creature\nEnchanted creature has defender and loses flying."
)

var (
	Grounded = cardset.Entry{
		OracleID: groundedOracleID,
		Name:     "Grounded",
		New:      newGrounded,
		Verification: "mtg/rules/evasion_auras_test.go: " +
			"TestGroundedEnchantsFlyingCreatureAndRemovesFlying/Grounded",
	}

	SkyTether = cardset.Entry{
		OracleID: skyTetherOracleID,
		Name:     "Sky Tether",
		New:      newSkyTether,
		Verification: "mtg/rules/evasion_auras_test.go: " +
			"TestSkyTetherEnchantsCreatureAndRemovesFlyingAndAddsDefender/Sky_Tether",
	}
)

func newGrounded() *game.CardDef {
	return newEvasionAura(
		"Grounded",
		cost.Mana{cost.O(1), cost.G},
		color.Green,
		groundedText,
		"Enchanted creature loses flying.",
		nil,
		[]game.Keyword{game.Flying},
	)
}

func newSkyTether() *game.CardDef {
	return newEvasionAura(
		"Sky Tether",
		cost.Mana{cost.W},
		color.White,
		skyTetherText,
		"Enchanted creature has defender and loses flying.",
		[]game.Keyword{game.Defender},
		[]game.Keyword{game.Flying},
	)
}

func newEvasionAura(
	name string,
	manaCost cost.Mana,
	cardColor color.Color,
	oracleText, abilityText string,
	addKeywords, removeKeywords []game.Keyword,
) *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{CardFace: game.CardFace{
		Name:       name,
		ManaCost:   opt.Val(manaCost),
		Types:      []types.Card{types.Enchantment},
		Subtypes:   []types.Sub{types.Aura},
		Colors:     []color.Color{cardColor},
		OracleText: oracleText,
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
				Text: abilityText,
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:          game.LayerAbility,
					Group:          attached,
					AddKeywords:    addKeywords,
					RemoveKeywords: removeKeywords,
				}},
			},
		},
	}}
}
