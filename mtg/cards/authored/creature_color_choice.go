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

var (
	rainbowCrowColorProgram = game.ProgramReference{
		ID:      "79bf98c8-1169-477d-838e-2ebc0fa396dc/activated/0",
		Version: "1",
	}
	calderaKavuColorProgram = game.ProgramReference{
		ID:      "7cdcfbdf-5ec7-451b-8c96-f19d75a4d76c/activated/1",
		Version: "1",
	}
	kavuChameleonColorProgram = game.ProgramReference{
		ID:      "82c583ab-8158-4074-a3ff-b7a05ecc8ab1/activated/0",
		Version: "1",
	}

	RainbowCrow = cardset.Entry{
		OracleID: "79bf98c8-1169-477d-838e-2ebc0fa396dc",
		Name:     "Rainbow Crow",
		New:      newRainbowCrow,
		Programs: []cardprogram.Program{{
			Reference: rainbowCrowColorProgram,
			Resolve:   resolveCreatureColorChoice,
		}},
		Verification: "mtg/rules/creature_color_choice_test.go: " +
			"TestRainbowCrowColorChoiceActivation/Rainbow_Crow",
	}
	CalderaKavu = cardset.Entry{
		OracleID: "7cdcfbdf-5ec7-451b-8c96-f19d75a4d76c",
		Name:     "Caldera Kavu",
		New:      newCalderaKavu,
		Programs: []cardprogram.Program{{
			Reference: calderaKavuColorProgram,
			Resolve:   resolveCreatureColorChoice,
		}},
		Verification: "mtg/rules/creature_color_choice_test.go: " +
			"TestCalderaKavuColorChoiceActivation/Caldera_Kavu",
	}
	KavuChameleon = cardset.Entry{
		OracleID: "82c583ab-8158-4074-a3ff-b7a05ecc8ab1",
		Name:     "Kavu Chameleon",
		New:      newKavuChameleon,
		Programs: []cardprogram.Program{{
			Reference: kavuChameleonColorProgram,
			Resolve:   resolveCreatureColorChoice,
		}},
		Verification: "mtg/rules/creature_color_choice_test.go: " +
			"TestKavuChameleonColorChoiceActivation/Kavu_Chameleon",
	}
)

func newRainbowCrow() *game.CardDef {
	const text = "Flying\n{1}: This creature becomes the color of your choice until end of turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Rainbow Crow",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Bird},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				creatureColorChoiceAbility("{1}: This creature becomes the color of your choice until end of turn.", cost.Mana{cost.O(1)}, rainbowCrowColorProgram),
			},
		},
	}
}

func newCalderaKavu() *game.CardDef {
	const boostText = "{1}{B}: This creature gets +1/+1 until end of turn."
	const colorText = "{G}: This creature becomes the color of your choice until end of turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Green, color.Red),
		CardFace: game.CardFace{
			Name:       "Caldera Kavu",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Kavu},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: boostText + "\n" + colorText,
			ActivatedAbilities: []game.ActivatedAbility{
				{
					Text:           boostText,
					ManaCost:       opt.Val(cost.Mana{cost.O(1), cost.B}),
					ZoneOfFunction: zone.Battlefield,
					Content: game.Mode{
						Text: boostText,
						Sequence: []game.Instruction{{
							Primitive: game.ModifyPT{
								Object:         game.SourcePermanentReference(),
								PowerDelta:     game.Fixed(1),
								ToughnessDelta: game.Fixed(1),
								Duration:       game.DurationUntilEndOfTurn,
							},
						}},
					}.Ability(),
				},
				creatureColorChoiceAbility(colorText, cost.Mana{cost.G}, calderaKavuColorProgram),
			},
		},
	}
}

func newKavuChameleon() *game.CardDef {
	const text = "This spell can't be countered.\n{G}: This creature becomes the color of your choice until end of turn."
	const colorText = "{G}: This creature becomes the color of your choice until end of turn."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Kavu Chameleon",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G, cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Kavu},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 4}),
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				game.CantBeCounteredStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				creatureColorChoiceAbility(colorText, cost.Mana{cost.G}, kavuChameleonColorProgram),
			},
		},
	}
}

func creatureColorChoiceAbility(text string, manaCost cost.Mana, program game.ProgramReference) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:           text,
		ManaCost:       opt.Val(manaCost),
		ZoneOfFunction: zone.Battlefield,
		Content: game.Mode{
			Text:    text,
			Program: program,
		}.Ability(),
	}
}

func resolveCreatureColorChoice(ctx cardprogram.Context) error {
	colors := color.AllColors()
	options := make([]game.ChoiceOption, len(colors))
	for i, c := range colors {
		options[i] = game.ChoiceOption{Index: i, Label: string(c)}
	}
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		DecisionKind:     game.DecisionRules,
		Player:           ctx.View().Source().Controller,
		Prompt:           "Choose a color",
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	})
	if err != nil {
		return err
	}
	if len(selected) != 1 {
		return fmt.Errorf("color choice returned %d selections, want one", len(selected))
	}
	if selected[0] < 0 || selected[0] >= len(colors) {
		return fmt.Errorf("color choice returned unknown option %d", selected[0])
	}
	_, err = ctx.Execute(game.ApplyContinuous{
		Object: opt.Val(game.SourcePermanentReference()),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer:     game.LayerColor,
			SetColors: []color.Color{colors[selected[0]]},
		}},
		Duration: game.DurationUntilEndOfTurn,
	})
	return err
}
