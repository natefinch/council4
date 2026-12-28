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

const alterRealityOracleID = "054c00b4-c940-455a-ad88-b8aa35931ecf"
const alterRealityOracleText = "Change the text of target spell or permanent by replacing all instances of one color word with another. (This effect lasts indefinitely.)\nFlashback {1}{U} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
const alterRealitySpellText = "Change the text of target spell or permanent by replacing all instances of one color word with another. (This effect lasts indefinitely.)"

var alterRealityProgram = game.ProgramReference{ID: alterRealityOracleID + "/spell/0", Version: "1"}

var AlterReality = cardset.Entry{
	OracleID: alterRealityOracleID,
	Name:     "Alter Reality",
	New:      newAlterReality,
	Programs: []cardprogram.Program{{Reference: alterRealityProgram, Resolve: resolveAlterReality}},
	Verification: "mtg/rules/alter_reality_test.go: " +
		"TestAlterRealityChangesTargetPermanentProtection; printing " +
		"64cd68be-6e6a-4577-8465-a892463b6d6c; Scryfall rulings retrieved " +
		"2026-12-27: 13 WotC rulings; CR Wizards 2026-11-06 " +
		"400.7a, 601.2b/c/f, 608.2b, 608.3a, 611.2a/c, 612.1-3, " +
		"613.1c/f, 613.7b, 702.11d, 702.16b/e, 702.34a",
}

func newAlterReality() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Alter Reality",
			OracleText: alterRealityOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			StaticAbilities: []game.StaticAbility{{
				Text:             "Flashback {1}{U}",
				KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.O(1), cost.U}}},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: alterRealitySpellText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "spell or permanent",
					Allow:      game.TargetAllowStackObject | game.TargetAllowPermanent,
					Predicate:  game.TargetPredicate{StackObjectKinds: []game.StackObjectKind{game.StackSpell}},
				}},
				Program: alterRealityProgram,
			}.Ability()),
		},
	}
}

func resolveAlterReality(ctx cardprogram.Context) error {
	colors := []string{"white", "blue", "black", "red", "green"}
	options := make([]game.ChoiceOption, len(colors))
	for i, word := range colors {
		options[i] = game.ChoiceOption{Index: i, Label: word}
	}
	first, err := ctx.Ask(game.ChoiceRequest{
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
	if len(first) != 1 || first[0] < 0 || first[0] >= len(colors) {
		return fmt.Errorf("Alter Reality did not receive a valid color-word choice")
	}

	from := colors[first[0]]
	toWords := make([]string, 0, len(colors)-1)
	toOptions := make([]game.ChoiceOption, 0, len(colors)-1)
	for _, word := range colors {
		if word == from {
			continue
		}
		toWords = append(toWords, word)
		toOptions = append(toOptions, game.ChoiceOption{Index: len(toOptions), Label: word})
	}
	second, err := ctx.Ask(game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		Player:           ctx.View().Source().Controller,
		Prompt:           "Choose a different color word to use instead.",
		Options:          toOptions,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	})
	if err != nil {
		return err
	}
	if len(second) != 1 || second[0] < 0 || second[0] >= len(toWords) {
		return fmt.Errorf("Alter Reality did not receive a valid replacement color-word choice")
	}

	_, err = ctx.Execute(game.ApplyContinuous{
		Object: opt.Val(game.TargetObjectReference(0)),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer:    game.LayerText,
			TextFrom: from,
			TextTo:   toWords[second[0]],
		}},
		Duration: game.DurationPermanent,
	})
	return err
}
