package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	defendTheHearthOracleID           = "1dd64972-5713-4c25-b7a5-a35a56886ef4"
	commencementOfFestivitiesOracleID = "56ea8f6b-a765-44e7-bf0e-4d4a2405684b"
	playerCombatDamagePreventionText  = "Prevent all combat damage that would be dealt to players this turn."
)

var (
	DefendTheHearthProgram = game.ProgramReference{
		ID:      defendTheHearthOracleID + "/spell/0",
		Version: "1",
	}
	CommencementOfFestivitiesProgram = game.ProgramReference{
		ID:      commencementOfFestivitiesOracleID + "/spell/0",
		Version: "1",
	}

	DefendTheHearth = cardset.Entry{
		OracleID: defendTheHearthOracleID,
		Name:     "Defend the Hearth",
		New:      newDefendTheHearth,
		Programs: []cardprogram.Program{{
			Reference: DefendTheHearthProgram,
			Resolve:   resolvePlayerCombatDamagePrevention,
		}},
		Verification: "mtg/rules/combat_damage_prevention_spells_test.go: " +
			"TestCombatDamagePreventionToPlayers/Defend_the_Hearth",
	}
	CommencementOfFestivities = cardset.Entry{
		OracleID: commencementOfFestivitiesOracleID,
		Name:     "Commencement of Festivities",
		New:      newCommencementOfFestivities,
		Programs: []cardprogram.Program{{
			Reference: CommencementOfFestivitiesProgram,
			Resolve:   resolvePlayerCombatDamagePrevention,
		}},
		Verification: "mtg/rules/combat_damage_prevention_spells_test.go: " +
			"TestCombatDamagePreventionToPlayers/Commencement_of_Festivities",
	}
)

func newDefendTheHearth() *game.CardDef {
	return newPlayerCombatDamagePreventionCard("Defend the Hearth", DefendTheHearthProgram)
}

func newCommencementOfFestivities() *game.CardDef {
	return newPlayerCombatDamagePreventionCard("Commencement of Festivities", CommencementOfFestivitiesProgram)
}

func newPlayerCombatDamagePreventionCard(name string, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: playerCombatDamagePreventionText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Green},
			SpellAbility: opt.Val(game.Mode{
				Text:    playerCombatDamagePreventionText,
				Program: program,
			}.Ability()),
		},
	}
}

func resolvePlayerCombatDamagePrevention(ctx cardprogram.Context) error {
	players, err := ctx.View().Players(game.AllPlayersReference())
	if err != nil {
		return err
	}
	for _, player := range players {
		if _, err := ctx.Execute(game.PreventDamage{
			Player:     game.CapturedPlayerReference(player),
			All:        true,
			CombatOnly: true,
		}); err != nil {
			return err
		}
	}
	return nil
}
