package authored

import (
	"errors"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const glamerdyeOracleID = "570a5e60-ed0f-4c14-8cc3-af819648030b"
const glamerdyeOracleText = "Change the text of target spell or permanent by replacing all instances of one color word with another.\nRetrace (You may cast this card from your graveyard by discarding a land card in addition to paying its other costs.)"
const colorWordChangeText = "Change the text of target spell or permanent by replacing all instances of one color word with another."

var glamerdyeProgram = game.ProgramReference{ID: glamerdyeOracleID + "/spell/0", Version: "1"}

var Glamerdye = cardset.Entry{
	OracleID: glamerdyeOracleID,
	Name:     "Glamerdye",
	New:      newGlamerdye,
	Programs: []cardprogram.Program{{Reference: glamerdyeProgram, Resolve: resolveColorWordChange}},
	Verification: "mtg/rules/color_word_changes_test.go: TestGlamerdyeRetracesAndChangesTargetPermanentText; " +
		"printing 829a0a1c-761f-4a7f-b59a-c889d995f446; Scryfall rulings retrieved " +
		"2026-12-28: 10 WotC rulings; CR Wizards 2026-11-06 " +
		"117.1a, 400.7a, 601.2b/c/f-h, 608.2b/n, 611.2a/c, 612.1-3, 613.1c/7b, 702.81a",
}

func newGlamerdye() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Glamerdye",
			OracleText: glamerdyeOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			StaticAbilities: []game.StaticAbility{
				game.RetraceStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text: colorWordChangeText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "spell or permanent",
					Allow:      game.TargetAllowStackObject | game.TargetAllowPermanent,
					Predicate:  game.TargetPredicate{StackObjectKinds: []game.StackObjectKind{game.StackSpell}},
				}},
				Program: glamerdyeProgram,
			}.Ability()),
		},
	}
}

const sleightOfMindOracleID = "99dba614-40d3-41c1-a3b2-edc8777b010f"
const sleightOfMindOracleText = `Change the text of target spell or permanent by replacing all instances of one color word with another. (For example, you may change "target black spell" to "target blue spell." This effect lasts indefinitely.)`

var sleightOfMindProgram = game.ProgramReference{ID: sleightOfMindOracleID + "/spell/0", Version: "1"}

var SleightOfMind = cardset.Entry{
	OracleID: sleightOfMindOracleID,
	Name:     "Sleight of Mind",
	New:      newSleightOfMind,
	Programs: []cardprogram.Program{{Reference: sleightOfMindProgram, Resolve: resolveColorWordChange}},
	Verification: "mtg/rules/color_word_changes_test.go: TestSleightOfMindChangesTargetPermanentText; " +
		"printing 3cdb4f1c-6754-4269-8fac-d4edc02c8e00; Scryfall rulings retrieved " +
		"2026-12-28: 10 WotC rulings; CR Wizards 2026-11-06 " +
		"115.1a, 601.2c/f-h, 608.2b, 400.7a, 611.2a/c, 612.1-3, 613.1c/7b",
}

func newSleightOfMind() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Sleight of Mind",
			OracleText: sleightOfMindOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: sleightOfMindOracleText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "spell or permanent",
					Allow:      game.TargetAllowStackObject | game.TargetAllowPermanent,
					Predicate:  game.TargetPredicate{StackObjectKinds: []game.StackObjectKind{game.StackSpell}},
				}},
				Program: sleightOfMindProgram,
			}.Ability()),
		},
	}
}

func resolveColorWordChange(ctx cardprogram.Context) error {
	words := []string{"white", "blue", "black", "red", "green"}
	options := make([]game.ChoiceOption, len(words))
	for i, word := range words {
		options[i] = game.ChoiceOption{Index: i, Label: word}
	}
	fromChoice, err := ctx.Ask(game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           ctx.View().Source().Controller,
		Prompt:           "Choose a color word to replace.",
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	})
	if err != nil {
		return err
	}
	if len(fromChoice) != 1 || fromChoice[0] < 0 || fromChoice[0] >= len(words) {
		return errors.New("invalid color-word choice")
	}

	from := words[fromChoice[0]]
	replacements := make([]string, 0, len(words)-1)
	replacementOptions := make([]game.ChoiceOption, 0, len(words)-1)
	for _, word := range words {
		if word == from {
			continue
		}
		replacements = append(replacements, word)
		replacementOptions = append(replacementOptions,
			game.ChoiceOption{Index: len(replacementOptions), Label: word})
	}
	toChoice, err := ctx.Ask(game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           ctx.View().Source().Controller,
		Prompt:           "Choose a different color word to use instead.",
		Options:          replacementOptions,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	})
	if err != nil {
		return err
	}
	if len(toChoice) != 1 || toChoice[0] < 0 || toChoice[0] >= len(replacements) {
		return errors.New("invalid replacement color-word choice")
	}

	_, err = ctx.Execute(game.ApplyContinuous{
		Object: opt.Val(game.TargetObjectReference(0)),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer:    game.LayerText,
			TextFrom: from,
			TextTo:   replacements[toChoice[0]],
		}},
		Duration: game.DurationPermanent,
	})
	return err
}
