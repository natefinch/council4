package authored

import (
	"fmt"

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
	misleadingMotesOracleID = "09eec5a2-7835-4b24-9dd1-594612ee9152"
	unchartedVoyageOracleID = "1d6796ce-9316-430a-8126-8b0414cf181c"

	misleadingMotesText = "Target creature's owner puts it on their choice of the top or bottom of their library."
	unchartedVoyageText = misleadingMotesText +
		"\nSurveil 1. (Look at the top card of your library. You may put it into your graveyard.)"
)

var (
	misleadingMotesSpell = game.ProgramReference{
		ID:      misleadingMotesOracleID + "/spell/0",
		Version: "1",
	}
	unchartedVoyageSpell = game.ProgramReference{
		ID:      unchartedVoyageOracleID + "/spell/0",
		Version: "1",
	}

	MisleadingMotes = cardset.Entry{
		OracleID: misleadingMotesOracleID,
		Name:     "Misleading Motes",
		New:      newMisleadingMotes,
		Programs: []cardprogram.Program{{
			Reference: misleadingMotesSpell,
			Resolve:   resolveMisleadingMotes,
		}},
		Verification: "mtg/rules/owner_library_placement_test.go: TestOwnerChosenLibraryPlacement/Misleading_Motes",
	}
	UnchartedVoyage = cardset.Entry{
		OracleID: unchartedVoyageOracleID,
		Name:     "Uncharted Voyage",
		New:      newUnchartedVoyage,
		Programs: []cardprogram.Program{{
			Reference: unchartedVoyageSpell,
			Resolve:   resolveUnchartedVoyage,
		}},
		Verification: "mtg/rules/owner_library_placement_test.go: TestOwnerChosenLibraryPlacement/Uncharted_Voyage",
	}
)

func newMisleadingMotes() *game.CardDef {
	return newOwnerLibraryPlacementSpell("Misleading Motes", misleadingMotesText, misleadingMotesSpell)
}

func newUnchartedVoyage() *game.CardDef {
	return newOwnerLibraryPlacementSpell("Uncharted Voyage", unchartedVoyageText, unchartedVoyageSpell)
}

func newOwnerLibraryPlacementSpell(name, text string, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
					}),
				}},
				Program: program,
			}.Ability()),
		},
	}
}

func resolveMisleadingMotes(ctx cardprogram.Context) error {
	return resolveOwnerChosenLibraryPlacement(ctx)
}

func resolveUnchartedVoyage(ctx cardprogram.Context) error {
	if err := resolveOwnerChosenLibraryPlacement(ctx); err != nil {
		return err
	}
	_, err := ctx.Execute(game.Surveil{
		Amount: game.Fixed(1),
		Player: game.ControllerReference(),
	})
	return err
}

func resolveOwnerChosenLibraryPlacement(ctx cardprogram.Context) error {
	owner, available, err := ctx.View().Player(game.ObjectOwnerReference(game.TargetPermanentReference(0)))
	if err != nil {
		return err
	}
	if !available {
		return nil
	}
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind:         game.ChoiceResolution,
		Player:       owner,
		DecisionKind: game.DecisionRules,
		Prompt:       "Choose whether to put the creature on top or bottom of its owner's library.",
		Options: []game.ChoiceOption{
			{Index: 0, Label: "Top of its owner's library"},
			{Index: 1, Label: "Bottom of its owner's library"},
		},
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	})
	if err != nil {
		return err
	}
	if len(selected) != 1 {
		return fmt.Errorf("library placement choice returned %d selections, want one", len(selected))
	}
	if selected[0] != 0 && selected[0] != 1 {
		return fmt.Errorf("library placement choice index %d is invalid", selected[0])
	}
	_, err = ctx.Execute(game.MovePermanent{
		Object:        game.TargetPermanentReference(0),
		Destination:   zone.Library,
		LibraryBottom: selected[0] == 1,
	})
	return err
}
