package authored

import (
	"fmt"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	variableChaserArcOfFortuneOracleID = "67c603cc-ad66-4a1c-8386-5901c9c01bfb"
	raphaelsTechniqueOracleID          = "f58a5f8b-254c-4206-bdbe-55a23798ed2d"
	optionalWheelText                  = "Each player may discard their hand and draw seven cards."
)

var (
	variableChaserArcOfFortuneProgram = game.ProgramReference{
		ID:      variableChaserArcOfFortuneOracleID + "/spell/0",
		Version: "1",
	}
	raphaelsTechniqueProgram = game.ProgramReference{
		ID:      raphaelsTechniqueOracleID + "/spell/0",
		Version: "1",
	}
)

var VariableChaserArcOfFortune = cardset.Entry{
	OracleID: variableChaserArcOfFortuneOracleID,
	Name:     "Variable Chaser // Arc of Fortune",
	New:      newVariableChaserArcOfFortune,
	Programs: []cardprogram.Program{{
		Reference: variableChaserArcOfFortuneProgram,
		Resolve:   resolveOptionalWheel,
	}},
	Verification: "mtg/rules/optional_wheel_cards_test.go: " +
		"TestOptionalWheelCards/VariableChaserArcOfFortune",
}

var RaphaelsTechnique = cardset.Entry{
	OracleID: raphaelsTechniqueOracleID,
	Name:     "Raphael's Technique",
	New:      newRaphaelsTechnique,
	Programs: []cardprogram.Program{{
		Reference: raphaelsTechniqueProgram,
		Resolve:   resolveOptionalWheel,
	}},
	Verification: "mtg/rules/optional_wheel_cards_test.go: " +
		"TestOptionalWheelCards/RaphaelsTechnique",
}

func newVariableChaserArcOfFortune() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		Layout:        game.LayoutPrepare,
		CardFace: game.CardFace{
			Name:       "Variable Chaser",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Wizard},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: "Flying, prowess\nThis creature enters prepared. (While it's prepared, you may cast a copy of its spell. Doing so unprepares it.)",
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.ProwessStaticBody,
			},
			EntersPrepared: true,
		},
		Alternate: opt.Val(game.CardFace{
			Name:       "Arc of Fortune",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue},
			OracleText: optionalWheelText,
			SpellAbility: opt.Val(game.Mode{
				Text:    optionalWheelText,
				Program: variableChaserArcOfFortuneProgram,
			}.Ability()),
		}),
	}
}

func newRaphaelsTechnique() *game.CardDef {
	const oracleText = "Sneak {2}{R} (You may cast this spell for {2}{R} if you also return an unblocked attacker you control to hand during the declare blockers step.)\n" +
		optionalWheelText
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Raphael's Technique",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.R, cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			OracleText: oracleText,
			AlternativeCosts: []cost.Alternative{
				cost.SneakAlternative(cost.Mana{cost.O(2), cost.R}),
			},
			SpellAbility: opt.Val(game.Mode{
				Text:    optionalWheelText,
				Program: raphaelsTechniqueProgram,
			}.Ability()),
		},
	}
}

type optionalWheelPlayerChoice struct {
	player   game.PlayerID
	accepted bool
}

func resolveOptionalWheel(ctx cardprogram.Context) error {
	players, err := ctx.View().Players(game.AllPlayersReference())
	if err != nil {
		return err
	}

	// Collect every player's APNAP choice before applying any accepted action.
	choices := make([]optionalWheelPlayerChoice, 0, len(players))
	for _, player := range players {
		selected, err := ctx.Ask(game.ChoiceRequest{
			Kind:             game.ChoiceMay,
			Player:           player,
			DecisionKind:     game.DecisionRules,
			Prompt:           "Discard your hand and draw seven cards?",
			Options:          []game.ChoiceOption{{Index: 0, Label: "No"}, {Index: 1, Label: "Yes"}},
			MinChoices:       1,
			MaxChoices:       1,
			DefaultSelection: []int{0},
		})
		if err != nil {
			return err
		}
		if len(selected) != 1 || (selected[0] != 0 && selected[0] != 1) {
			return fmt.Errorf("invalid optional discard-and-draw choice %v", selected)
		}
		choices = append(choices, optionalWheelPlayerChoice{
			player:   player,
			accepted: selected[0] == 1,
		})
	}

	for _, choice := range choices {
		if !choice.accepted {
			continue
		}
		if _, err := ctx.Execute(game.Discard{
			Player:     game.CapturedPlayerReference(choice.player),
			EntireHand: true,
		}); err != nil {
			return err
		}
	}

	for _, choice := range choices {
		if !choice.accepted {
			continue
		}
		if _, err := ctx.Execute(game.Draw{
			Player: game.CapturedPlayerReference(choice.player),
			Amount: game.Fixed(7),
		}); err != nil {
			return err
		}
	}
	return nil
}
