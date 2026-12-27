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
	balefulStareOracleID  = "4135131d-4653-4767-ad1d-68c9bf393c3a"
	witheringGazeOracleID = "9225016d-adfd-43c6-99cd-d41a7e0d35d6"

	balefulStareText  = "Target opponent reveals their hand. You draw a card for each Mountain and red card in it."
	witheringGazeText = "Target opponent reveals their hand. You draw a card for each Forest and green card in it."
)

var (
	balefulStareProgram  = game.ProgramReference{ID: balefulStareOracleID + "/spell/0", Version: "1"}
	witheringGazeProgram = game.ProgramReference{ID: witheringGazeOracleID + "/spell/0", Version: "1"}
)

var BalefulStare = cardset.Entry{
	OracleID: balefulStareOracleID,
	Name:     "Baleful Stare",
	New:      newBalefulStare,
	Programs: []cardprogram.Program{{
		Reference: balefulStareProgram,
		Resolve:   resolveBalefulStare,
	}},
	Verification: "mtg/rules/land_color_hand_count_draw_test.go: " +
		"TestLandAndColorHandCountDraw/Baleful_Stare",
}

var WitheringGaze = cardset.Entry{
	OracleID: witheringGazeOracleID,
	Name:     "Withering Gaze",
	New:      newWitheringGaze,
	Programs: []cardprogram.Program{{
		Reference: witheringGazeProgram,
		Resolve:   resolveWitheringGaze,
	}},
	Verification: "mtg/rules/land_color_hand_count_draw_test.go: " +
		"TestLandAndColorHandCountDraw/Withering_Gaze",
}

func newBalefulStare() *game.CardDef {
	return landColorHandCountSpell(
		"Baleful Stare", balefulStareText, balefulStareProgram,
	)
}

func newWitheringGaze() *game.CardDef {
	return landColorHandCountSpell(
		"Withering Gaze", witheringGazeText, witheringGazeProgram,
	)
}

func landColorHandCountSpell(name, text string, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: text,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: text,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target opponent",
					Allow:      game.TargetAllowPlayer,
					Selection:  opt.Val(game.Selection{Player: game.PlayerOpponent}),
				}},
				Program: program,
			}.Ability()),
		},
	}
}

func resolveBalefulStare(ctx cardprogram.Context) error {
	return resolveLandColorHandCountDraw(ctx, types.Mountain, color.Red)
}

func resolveWitheringGaze(ctx cardprogram.Context) error {
	return resolveLandColorHandCountDraw(ctx, types.Forest, color.Green)
}

func resolveLandColorHandCountDraw(ctx cardprogram.Context, landType types.Sub, cardColor color.Color) error {
	target := game.TargetPlayerReference(0)
	lands, err := ctx.RevealHand(cardprogram.HandReveal{
		Player: target,
		Filter: game.Selection{
			RequiredTypes: []types.Card{types.Land},
			SubtypesAny:   []types.Sub{landType},
		},
		KeepRevealed: true,
	})
	if err != nil || !lands.Available {
		return err
	}

	colored, err := ctx.RevealHand(cardprogram.HandReveal{
		Player: target,
		Filter: game.Selection{ColorsAny: []color.Color{cardColor}},
	})
	if err != nil {
		return err
	}

	// The two separately worded categories contribute independently; a card
	// that is both the named land type and the named color counts twice.
	count := len(lands.Matching) + len(colored.Matching)
	if count == 0 {
		return nil
	}
	_, err = ctx.Execute(game.Draw{
		Player: game.ControllerReference(),
		Amount: game.Fixed(count),
	})
	return err
}
