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
	endOfTheHuntOracleID = "74b8182e-54be-444a-97b1-84fc5fd3c290"
	endOfTheHuntText     = "Target opponent exiles a creature or planeswalker they control with the greatest mana value among creatures and planeswalkers they control."
	endOfTheHuntExileKey = game.LinkedKey("end-of-the-hunt-targeted-exile")

	blotOutOracleID = "9609cd5c-b537-4cb2-9dde-4b12795531f7"
	blotOutText     = "Target opponent exiles a creature or planeswalker they control with the greatest mana value among creatures and planeswalkers they control."
	blotOutExileKey = game.LinkedKey("blot-out-targeted-exile")
)

var (
	EndOfTheHunt = cardset.Entry{
		OracleID: endOfTheHuntOracleID,
		Name:     "End of the Hunt",
		New:      newEndOfTheHunt,
		Verification: "mtg/rules/targeted_greatest_mana_value_exile_test.go: " +
			"TestEndOfTheHuntTargetedGreatestManaValueExile/End_of_the_Hunt",
	}
	BlotOut = cardset.Entry{
		OracleID: blotOutOracleID,
		Name:     "Blot Out",
		New:      newBlotOut,
		Verification: "mtg/rules/targeted_greatest_mana_value_exile_test.go: " +
			"TestBlotOutTargetedGreatestManaValueExile/Blot_Out",
	}
)

func newEndOfTheHunt() *game.CardDef {
	return newTargetedGreatestManaValueExile(
		"End of the Hunt", endOfTheHuntText, cost.Mana{cost.O(1), cost.B},
		types.Sorcery, endOfTheHuntExileKey,
	)
}

func newBlotOut() *game.CardDef {
	return newTargetedGreatestManaValueExile(
		"Blot Out", blotOutText, cost.Mana{cost.O(2), cost.B},
		types.Instant, blotOutExileKey,
	)
}

func newTargetedGreatestManaValueExile(
	name, text string,
	manaCost cost.Mana,
	cardType types.Card,
	exileKey game.LinkedKey,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: text,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{cardType},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target opponent",
					Allow:      game.TargetAllowPlayer,
					Selection:  opt.Val(game.Selection{Player: game.PlayerOpponent}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.ForEachPlayer{
						Scope:       game.TargetedPlayersReference(),
						Chooser:     game.GroupOfferMemberReference(),
						Selection:   game.Selection{RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker}},
						Removal:     game.DistributiveRemovalExile,
						LinkedKey:   exileKey,
						ReplaceLink: true,
						Required:    true,
						Extremum:    game.PermanentChoiceGreatestManaValue,
					},
				}},
			}.Ability()),
		},
	}
}
