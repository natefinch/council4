package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	nexusOfFateOracleID   = "6c1d22d4-f28e-4041-a9b6-1575e8929b61"
	nexusOfFateOracleText = "Take an extra turn after this one.\n" +
		"If Nexus of Fate would be put into a graveyard from anywhere, reveal Nexus of Fate and shuffle it into its owner's library instead."
)

var nexusOfFateSpell = game.ProgramReference{
	ID:      nexusOfFateOracleID + "/spell/0",
	Version: "1",
}

var NexusOfFate = cardset.Entry{
	OracleID: nexusOfFateOracleID,
	Name:     "Nexus of Fate",
	New:      newNexusOfFate,
	Programs: []cardprogram.Program{{
		Reference: nexusOfFateSpell,
		Resolve:   resolveNexusOfFate,
	}},
	Verification: "mtg/rules/nexus_of_fate_test.go: TestNexusOfFateScenario/Nexus_of_Fate; " +
		"CR 2026-11-06 500.7, 608.2c/n, 614.1/1a/6, 701.20a/b/d, 701.24a",
}

func newNexusOfFate() *game.CardDef {
	const spellText = "Take an extra turn after this one."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Nexus of Fate",
			OracleText: nexusOfFateOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.U, cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text:    spellText,
				Program: nexusOfFateSpell,
			}.Ability()),
			ReplacementAbilities: []game.ReplacementAbility{{
				Text: "If Nexus of Fate would be put into a graveyard from anywhere, reveal Nexus of Fate and shuffle it into its owner's library instead.",
				Replacement: game.ReplacementEffect{
					MatchEvent:         game.EventZoneChanged,
					MatchToZone:        true,
					ToZone:             zone.Graveyard,
					ReplaceToZone:      zone.Library,
					Duration:           game.DurationPermanent,
					ShuffleIntoLibrary: true,
					RevealSource:       true,
				},
			}},
		},
	}
}

func resolveNexusOfFate(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.TakeExtraTurn{Player: game.ControllerReference()})
	return err
}
