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
	surgingDementiaOracleID = "dd7f46c2-98f7-46e6-92ce-51fa95d2f0c8"
	surgingDementiaText     = "Target player discards a card."
)

var (
	surgingDementiaSpellProgram = game.ProgramReference{ID: surgingDementiaOracleID + "/spell/0", Version: "1"}
	SurgingDementia             = cardset.Entry{
		OracleID: surgingDementiaOracleID,
		Name:     "Surging Dementia",
		New:      newSurgingDementia,
		Programs: []cardprogram.Program{
			surgingRippleProgram(surgingDementiaOracleID, "Surging Dementia"),
			{Reference: surgingDementiaSpellProgram, Resolve: resolveSurgingDementia},
		},
		Verification: "mtg/rules/surging_dementia_test.go: TestSurgingDementiaScenario/Surging_Dementia; " +
			"printing 1eb7cb72-24f7-433b-9858-26009189daaa; Scryfall rulings retrieved 2026-12-20: 0; " +
			"CR 2026-11-06 115.1a/115.2, 118.9a-d, 601.2a-i, 603.2-3, 608.2b/c/g, 701.9a-b, 702.60a",
	}
)

func newSurgingDementia() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Surging Dementia",
			OracleText: surgingRippleText + "\n" + surgingDementiaText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(game.Mode{
				Text:    surgingDementiaText,
				Program: surgingDementiaSpellProgram,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target player",
					Allow:      game.TargetAllowPlayer,
				}},
			}.Ability()),
			TriggeredAbilities: []game.TriggeredAbility{surgingRippleAbility(surgingDementiaOracleID)},
		},
	}
}

func resolveSurgingDementia(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.Discard{
		Player: game.TargetPlayerReference(0),
		Amount: game.Fixed(1),
	})
	return err
}
