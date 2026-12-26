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

const mistformSubtypeChangeText = "{1}: This creature becomes the creature type of your choice until end of turn."

var (
	mistformStalkerSubtypeProgram   = game.ProgramReference{ID: "0f9c4b56-7ad7-4262-8079-3eee5f0cdd3b/activated/0", Version: "1"}
	mistformDreamerSubtypeProgram   = game.ProgramReference{ID: "5c679c43-5990-4dcf-a36e-865c17bdea32/activated/0", Version: "1"}
	mistformSkyreaverSubtypeProgram = game.ProgramReference{ID: "6a291cf5-13cc-4e04-a565-f36650fbe5a1/activated/0", Version: "1"}
	mistformSeaswiftSubtypeProgram  = game.ProgramReference{ID: "268f423e-b368-4561-ae24-db0f7ca775f4/activated/0", Version: "1"}
	mistformShriekerSubtypeProgram  = game.ProgramReference{ID: "50fe31e9-473e-4d2f-b1b5-3eef3c7bb0e6/activated/0", Version: "1"}

	MistformStalker = cardset.Entry{
		OracleID: "0f9c4b56-7ad7-4262-8079-3eee5f0cdd3b",
		Name:     "Mistform Stalker",
		New:      newMistformStalker,
		Programs: []cardprogram.Program{{Reference: mistformStalkerSubtypeProgram, Resolve: resolveMistformSubtypeChange}},
		Verification: "mtg/rules/mistform_subtype_activations_test.go: " +
			"TestMistformStalkerSubtypeActivation/Mistform_Stalker",
	}
	MistformDreamer = cardset.Entry{
		OracleID: "5c679c43-5990-4dcf-a36e-865c17bdea32",
		Name:     "Mistform Dreamer",
		New:      newMistformDreamer,
		Programs: []cardprogram.Program{{Reference: mistformDreamerSubtypeProgram, Resolve: resolveMistformSubtypeChange}},
		Verification: "mtg/rules/mistform_subtype_activations_test.go: " +
			"TestMistformDreamerSubtypeActivation/Mistform_Dreamer",
	}
	MistformSkyreaver = cardset.Entry{
		OracleID: "6a291cf5-13cc-4e04-a565-f36650fbe5a1",
		Name:     "Mistform Skyreaver",
		New:      newMistformSkyreaver,
		Programs: []cardprogram.Program{{Reference: mistformSkyreaverSubtypeProgram, Resolve: resolveMistformSubtypeChange}},
		Verification: "mtg/rules/mistform_subtype_activations_test.go: " +
			"TestMistformSkyreaverSubtypeActivation/Mistform_Skyreaver",
	}
	MistformSeaswift = cardset.Entry{
		OracleID: "268f423e-b368-4561-ae24-db0f7ca775f4",
		Name:     "Mistform Seaswift",
		New:      newMistformSeaswift,
		Programs: []cardprogram.Program{{Reference: mistformSeaswiftSubtypeProgram, Resolve: resolveMistformSubtypeChange}},
		Verification: "mtg/rules/mistform_subtype_activations_test.go: " +
			"TestMistformSeaswiftMorphAndSubtypeActivation/Mistform_Seaswift",
	}
	MistformShrieker = cardset.Entry{
		OracleID: "50fe31e9-473e-4d2f-b1b5-3eef3c7bb0e6",
		Name:     "Mistform Shrieker",
		New:      newMistformShrieker,
		Programs: []cardprogram.Program{{Reference: mistformShriekerSubtypeProgram, Resolve: resolveMistformSubtypeChange}},
		Verification: "mtg/rules/mistform_subtype_activations_test.go: " +
			"TestMistformShriekerMorphAndSubtypeActivation/Mistform_Shrieker",
	}
)

func newMistformStalker() *game.CardDef {
	const boostText = "{2}{U}{U}: This creature gets +2/+2 and gains flying until end of turn."
	return mistformCreature(
		"Mistform Stalker", cost.Mana{cost.O(1), cost.U}, 1, 1,
		mistformSubtypeChangeText+"\n"+boostText, false,
		[]game.ActivatedAbility{
			mistformSubtypeChangeAbility(mistformStalkerSubtypeProgram),
			{
				Text:           boostText,
				ManaCost:       opt.Val(cost.Mana{cost.O(2), cost.U, cost.U}),
				ZoneOfFunction: zone.Battlefield,
				Content: game.Mode{
					Text: boostText,
					Sequence: []game.Instruction{{
						Primitive: game.ApplyContinuous{
							Object: opt.Val(game.SourcePermanentReference()),
							ContinuousEffects: []game.ContinuousEffect{
								{
									Layer:          game.LayerPowerToughnessModify,
									PowerDelta:     2,
									ToughnessDelta: 2,
									Duration:       game.DurationPermanent,
								},
								{
									Layer:       game.LayerAbility,
									AddKeywords: []game.Keyword{game.Flying},
									Duration:    game.DurationPermanent,
								},
							},
							Duration: game.DurationUntilEndOfTurn,
						},
					}},
				}.Ability(),
			},
		},
	)
}

func newMistformDreamer() *game.CardDef {
	return mistformCreature(
		"Mistform Dreamer", cost.Mana{cost.O(2), cost.U}, 2, 1,
		"Flying\n"+mistformSubtypeChangeText, true,
		[]game.ActivatedAbility{mistformSubtypeChangeAbility(mistformDreamerSubtypeProgram)},
	)
}

func newMistformSkyreaver() *game.CardDef {
	return mistformCreature(
		"Mistform Skyreaver", cost.Mana{cost.O(5), cost.U, cost.U}, 6, 6,
		"Flying\n"+mistformSubtypeChangeText, true,
		[]game.ActivatedAbility{mistformSubtypeChangeAbility(mistformSkyreaverSubtypeProgram)},
	)
}

func newMistformSeaswift() *game.CardDef {
	const morphText = "Morph {1}{U} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)"
	def := mistformCreature(
		"Mistform Seaswift", cost.Mana{cost.O(3), cost.U}, 3, 1,
		"Flying\n"+mistformSubtypeChangeText+"\n"+morphText, true,
		[]game.ActivatedAbility{mistformSubtypeChangeAbility(mistformSeaswiftSubtypeProgram)},
	)
	def.CardFace.StaticAbilities = append(def.CardFace.StaticAbilities, game.StaticAbility{
		Text:             morphText,
		KeywordAbilities: []game.KeywordAbility{game.MorphKeyword{Cost: cost.Mana{cost.O(1), cost.U}}},
	})
	return def
}

func newMistformShrieker() *game.CardDef {
	const morphText = "Morph {3}{U}{U} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)"
	def := mistformCreature(
		"Mistform Shrieker", cost.Mana{cost.O(3), cost.U, cost.U}, 3, 3,
		"Flying\n"+mistformSubtypeChangeText+"\n"+morphText, true,
		[]game.ActivatedAbility{mistformSubtypeChangeAbility(mistformShriekerSubtypeProgram)},
	)
	def.CardFace.StaticAbilities = append(def.CardFace.StaticAbilities, game.StaticAbility{
		Text:             morphText,
		KeywordAbilities: []game.KeywordAbility{game.MorphKeyword{Cost: cost.Mana{cost.O(3), cost.U, cost.U}}},
	})
	return def
}

func mistformCreature(name string, manaCost cost.Mana, power, toughness int, oracleText string, flying bool, activations []game.ActivatedAbility) *game.CardDef {
	staticAbilities := []game.StaticAbility(nil)
	if flying {
		staticAbilities = []game.StaticAbility{game.FlyingStaticBody}
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:               name,
			ManaCost:           opt.Val(manaCost),
			Types:              []types.Card{types.Creature},
			Subtypes:           []types.Sub{types.Illusion},
			Colors:             []color.Color{color.Blue},
			Power:              opt.Val(game.PT{Value: power}),
			Toughness:          opt.Val(game.PT{Value: toughness}),
			OracleText:         oracleText,
			StaticAbilities:    staticAbilities,
			ActivatedAbilities: activations,
		},
	}
}

func mistformSubtypeChangeAbility(program game.ProgramReference) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:           mistformSubtypeChangeText,
		ManaCost:       opt.Val(cost.Mana{cost.O(1)}),
		ZoneOfFunction: zone.Battlefield,
		Content: game.Mode{
			Text:    mistformSubtypeChangeText,
			Program: program,
		}.Ability(),
	}
}

func resolveMistformSubtypeChange(ctx cardprogram.Context) error {
	creatureTypes := types.SubtypesForType(types.Creature)
	options := make([]game.ChoiceOption, 0, len(creatureTypes))
	subtypes := make(map[int]types.Sub, len(creatureTypes))
	for _, subtype := range creatureTypes {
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
		Prompt:           "Choose a creature type",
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
		Object: opt.Val(game.SourcePermanentReference()),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer:          game.LayerType,
			RemoveSubtypes: creatureTypes,
			AddSubtypes:    []types.Sub{subtype},
			Duration:       game.DurationPermanent,
		}},
		Duration: game.DurationUntilEndOfTurn,
	})
	return err
}
