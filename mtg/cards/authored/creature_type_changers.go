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
	unnaturalSelectionProgram = game.ProgramReference{ID: "0be10525-09dc-4970-b495-2db7d4d3c3e7/activated/0", Version: "1"}
	mistformMutantProgram     = game.ProgramReference{ID: "0f4350e2-48c7-4d2b-9384-4864232756ad/activated/0", Version: "1"}
	imagecrafterProgram       = game.ProgramReference{ID: "9a0c6b4d-b16a-4849-9106-047b009a99b3/activated/0", Version: "1"}

	UnnaturalSelection = cardset.Entry{
		OracleID: "0be10525-09dc-4970-b495-2db7d4d3c3e7",
		Name:     "Unnatural Selection",
		New:      newUnnaturalSelection,
		Programs: []cardprogram.Program{{Reference: unnaturalSelectionProgram, Resolve: resolveCreatureTypeChange}},
		Verification: "mtg/rules/creature_type_changers_test.go: " +
			"TestUnnaturalSelectionAenarTypeChange/Unnatural_Selection",
	}
	MistformMutant = cardset.Entry{
		OracleID: "0f4350e2-48c7-4d2b-9384-4864232756ad",
		Name:     "Mistform Mutant",
		New:      newMistformMutant,
		Programs: []cardprogram.Program{{Reference: mistformMutantProgram, Resolve: resolveCreatureTypeChange}},
		Verification: "mtg/rules/creature_type_changers_test.go: " +
			"TestMistformMutantAenarTypeChange/Mistform_Mutant",
	}
	Imagecrafter = cardset.Entry{
		OracleID: "9a0c6b4d-b16a-4849-9106-047b009a99b3",
		Name:     "Imagecrafter",
		New:      newImagecrafter,
		Programs: []cardprogram.Program{{Reference: imagecrafterProgram, Resolve: resolveCreatureTypeChange}},
		Verification: "mtg/rules/creature_type_changers_test.go: " +
			"TestImagecrafterAenarTypeChange/Imagecrafter",
	}
)

func newUnnaturalSelection() *game.CardDef {
	const text = "{1}: Choose a creature type other than Wall. Target creature becomes that type until end of turn."
	return creatureTypeChanger(
		"Unnatural Selection", text,
		cost.Mana{cost.O(1), cost.U}, cost.Mana{cost.O(1)}, nil,
		[]types.Card{types.Enchantment}, nil,
		opt.V[game.PT]{}, opt.V[game.PT]{}, unnaturalSelectionProgram,
	)
}

func newMistformMutant() *game.CardDef {
	const text = "{1}{U}: Choose a creature type other than Wall. Target creature becomes that type until end of turn."
	return creatureTypeChanger(
		"Mistform Mutant", text,
		cost.Mana{cost.O(4), cost.U, cost.U}, cost.Mana{cost.O(1), cost.U}, nil,
		[]types.Card{types.Creature}, []types.Sub{types.Illusion, types.Mutant},
		opt.Val(game.PT{Value: 3}), opt.Val(game.PT{Value: 4}), mistformMutantProgram,
	)
}

func newImagecrafter() *game.CardDef {
	const text = "{T}: Choose a creature type other than Wall. Target creature becomes that type until end of turn."
	return creatureTypeChanger(
		"Imagecrafter", text,
		cost.Mana{cost.U}, cost.Mana{}, append([]cost.Additional(nil), cost.Tap...),
		[]types.Card{types.Creature}, []types.Sub{types.Human, types.Wizard},
		opt.Val(game.PT{Value: 1}), opt.Val(game.PT{Value: 1}), imagecrafterProgram,
	)
}

func creatureTypeChanger(
	name, text string,
	cardCost, abilityCost cost.Mana,
	additionalCosts []cost.Additional,
	cardTypes []types.Card,
	subtypes []types.Sub,
	power, toughness opt.V[game.PT],
	program game.ProgramReference,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(cardCost),
			Types:      cardTypes,
			Subtypes:   subtypes,
			Colors:     []color.Color{color.Blue},
			Power:      power,
			Toughness:  toughness,
			OracleText: text,
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            text,
				ManaCost:        opt.Val(abilityCost),
				AdditionalCosts: additionalCosts,
				ZoneOfFunction:  zone.Battlefield,
				Content: game.Mode{
					Text:    text,
					Program: program,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
					}},
				}.Ability(),
			}},
		},
	}
}

func resolveCreatureTypeChange(ctx cardprogram.Context) error {
	creatureTypes := types.SubtypesForType(types.Creature)
	options := make([]game.ChoiceOption, 0, len(creatureTypes)-1)
	subtypes := make(map[int]types.Sub, len(creatureTypes)-1)
	for _, subtype := range creatureTypes {
		if subtype == types.Wall {
			continue
		}
		index := len(options)
		options = append(options, game.ChoiceOption{Index: index, Label: string(subtype)})
		subtypes[index] = subtype
	}
	if len(options) == 0 {
		return fmt.Errorf("no creature types available")
	}
	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind:             game.ChoiceResolution,
		DecisionKind:     game.DecisionRules,
		Player:           ctx.View().Source().Controller,
		Prompt:           "Choose a creature type other than Wall",
		Options:          options,
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{options[0].Index},
	})
	if err != nil {
		return err
	}
	if len(selected) != 1 {
		return fmt.Errorf("creature type choice returned %d selections, want one", len(selected))
	}
	subtype, ok := subtypes[selected[0]]
	if !ok {
		return fmt.Errorf("creature type choice returned unknown option %d", selected[0])
	}
	_, err = ctx.Execute(game.ApplyContinuous{
		Object: opt.Val(game.TargetPermanentReference(0)),
		ContinuousEffects: []game.ContinuousEffect{{
			Duration:       game.DurationPermanent,
			Layer:          game.LayerType,
			RemoveSubtypes: creatureTypes,
			AddSubtypes:    []types.Sub{subtype},
		}},
		Duration: game.DurationUntilEndOfTurn,
	})
	return err
}
