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
	flailingManticoreOracleID = "044a169e-32ae-464a-a642-8d3409e82d9f"
	fanFavoriteOracleID       = "9991c9f2-cb6e-4cfe-a3b7-650212454195"
	flailingOgreOracleID      = "e81fe764-8b26-40b3-8e17-741ab5e231b4"

	flailingPumpText    = "{1}: This creature gets +1/+1 until end of turn. Any player may activate this ability."
	flailingShrinkText  = "{1}: This creature gets -1/-1 until end of turn. Any player may activate this ability."
	fanFavoritePumpText = "{2}: This creature gets +1/+1 until end of turn. Any player may activate this ability."
)

var (
	FlailingManticore = cardset.Entry{
		OracleID: flailingManticoreOracleID,
		Name:     "Flailing Manticore",
		New:      newFlailingManticore,
		Verification: "mtg/rules/any_player_temporary_pump_test.go: " +
			"TestFlailingManticoreAnyPlayerPumpAndShrink",
	}
	FlailingSoldier = cardset.Entry{
		OracleID: "2c1dd6f4-2db5-449d-9ed8-579d98cfcfb8",
		Name:     "Flailing Soldier",
		New:      newFlailingSoldier,
		Verification: "mtg/rules/any_player_temporary_pump_test.go: " +
			"TestFlailingSoldierAnyPlayerPumpAndShrink/Flailing_Soldier",
	}
	FanFavorite = cardset.Entry{
		OracleID: fanFavoriteOracleID,
		Name:     "Fan Favorite",
		New:      newFanFavorite,
		Verification: "mtg/rules/any_player_temporary_pump_test.go: " +
			"TestFanFavoriteAssistAndAnyPlayerPump",
	}
	FlailingOgre = cardset.Entry{
		OracleID: flailingOgreOracleID,
		Name:     "Flailing Ogre",
		New:      newFlailingOgre,
		Verification: "mtg/rules/any_player_temporary_pump_test.go: " +
			"TestFlailingOgreAnyPlayerPumpAndShrink",
	}
)

func newFlailingManticore() *game.CardDef {
	return newAnyPlayerTemporaryPumpCreature(
		"Flailing Manticore", cost.Mana{cost.O(3), cost.R}, color.Red,
		[]types.Sub{types.Manticore}, 3, 3,
		"Flying, first strike\n"+flailingPumpText+"\n"+flailingShrinkText,
		[]game.StaticAbility{game.FlyingStaticBody, game.FirstStrikeStaticBody},
		anyPlayerTemporaryPumpAbility(flailingPumpText, 1, 1),
		anyPlayerTemporaryPumpAbility(flailingShrinkText, 1, -1),
	)
}

func newFlailingSoldier() *game.CardDef {
	return newAnyPlayerTemporaryPumpCreature(
		"Flailing Soldier", cost.Mana{cost.R}, color.Red,
		[]types.Sub{types.Human, types.Soldier}, 2, 2,
		flailingPumpText+"\n"+flailingShrinkText,
		nil,
		anyPlayerTemporaryPumpAbility(flailingPumpText, 1, 1),
		anyPlayerTemporaryPumpAbility(flailingShrinkText, 1, -1),
	)
}

func newFanFavorite() *game.CardDef {
	return newAnyPlayerTemporaryPumpCreature(
		"Fan Favorite", cost.Mana{cost.O(3), cost.B}, color.Black,
		[]types.Sub{types.Human, types.Rogue}, 2, 2,
		"Assist (Another player can pay up to {3} of this spell's cost.)\n"+fanFavoritePumpText,
		[]game.StaticAbility{game.AssistStaticBody},
		anyPlayerTemporaryPumpAbility(fanFavoritePumpText, 2, 1),
	)
}

func newFlailingOgre() *game.CardDef {
	return newAnyPlayerTemporaryPumpCreature(
		"Flailing Ogre", cost.Mana{cost.O(2), cost.R}, color.Red,
		[]types.Sub{types.Ogre}, 3, 3,
		flailingPumpText+"\n"+flailingShrinkText,
		nil,
		anyPlayerTemporaryPumpAbility(flailingPumpText, 1, 1),
		anyPlayerTemporaryPumpAbility(flailingShrinkText, 1, -1),
	)
}

func newAnyPlayerTemporaryPumpCreature(
	name string,
	manaCost cost.Mana,
	cardColor color.Color,
	subtypes []types.Sub,
	power, toughness int,
	oracleText string,
	staticAbilities []game.StaticAbility,
	activatedAbilities ...game.ActivatedAbility,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:               name,
			ManaCost:           opt.Val(append(cost.Mana(nil), manaCost...)),
			Types:              []types.Card{types.Creature},
			Subtypes:           append([]types.Sub(nil), subtypes...),
			Colors:             []color.Color{cardColor},
			Power:              opt.Val(game.PT{Value: power}),
			Toughness:          opt.Val(game.PT{Value: toughness}),
			OracleText:         oracleText,
			StaticAbilities:    append([]game.StaticAbility(nil), staticAbilities...),
			ActivatedAbilities: append([]game.ActivatedAbility(nil), activatedAbilities...),
		},
	}
}

func anyPlayerTemporaryPumpAbility(text string, manaValue, delta int) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:                 text,
		ManaCost:             opt.Val(cost.Mana{cost.O(manaValue)}),
		ZoneOfFunction:       zone.Battlefield,
		AnyPlayerMayActivate: true,
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.ApplyContinuous{
				Object: opt.Val(game.SourcePermanentReference()),
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:          game.LayerPowerToughnessModify,
					PowerDelta:     delta,
					ToughnessDelta: delta,
				}},
				Duration: game.DurationUntilEndOfTurn,
			},
		}}}.Ability(),
	}
}
