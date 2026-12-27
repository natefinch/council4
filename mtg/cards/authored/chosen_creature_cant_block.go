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

const chosenCreatureCantBlockText = "Target opponent chooses a creature they control. Other creatures they control can't block this turn."

var goblinWarCryProgram = game.ProgramReference{
	ID:      "a6c8c660-2b06-4395-8c86-dd540760d9ae/spell/0",
	Version: "1",
}

var GoblinWarCry = cardset.Entry{
	OracleID: "a6c8c660-2b06-4395-8c86-dd540760d9ae",
	Name:     "Goblin War Cry",
	New:      newGoblinWarCry,
	Programs: []cardprogram.Program{{
		Reference: goblinWarCryProgram,
		Resolve:   resolveGoblinWarCry,
	}},
	Verification: "mtg/rules/chosen_creature_cant_block_test.go: TestChosenCreatureCantBlockSorceries/Goblin_War_Cry",
}

var eunuchsIntriguesProgram = game.ProgramReference{
	ID:      "e34f8aae-bf55-4bba-9524-c841591bb14b/spell/0",
	Version: "1",
}

var EunuchsIntrigues = cardset.Entry{
	OracleID: "e34f8aae-bf55-4bba-9524-c841591bb14b",
	Name:     "Eunuchs' Intrigues",
	New:      newEunuchsIntrigues,
	Programs: []cardprogram.Program{{
		Reference: eunuchsIntriguesProgram,
		Resolve:   resolveEunuchsIntrigues,
	}},
	Verification: "mtg/rules/chosen_creature_cant_block_test.go: TestChosenCreatureCantBlockSorceries/Eunuchs'_Intrigues",
}

func newGoblinWarCry() *game.CardDef {
	return newChosenCreatureCantBlockSpell("Goblin War Cry", goblinWarCryProgram)
}

func newEunuchsIntrigues() *game.CardDef {
	return newChosenCreatureCantBlockSpell("Eunuchs' Intrigues", eunuchsIntriguesProgram)
}

func newChosenCreatureCantBlockSpell(name string, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			OracleText: chosenCreatureCantBlockText,
			SpellAbility: opt.Val(game.Mode{
				Text: chosenCreatureCantBlockText,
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

func resolveGoblinWarCry(ctx cardprogram.Context) error {
	return resolveChosenCreatureCantBlock(ctx)
}

func resolveEunuchsIntrigues(ctx cardprogram.Context) error {
	return resolveChosenCreatureCantBlock(ctx)
}

func resolveChosenCreatureCantBlock(ctx cardprogram.Context) error {
	target := game.TargetPlayerReference(0)
	player, ok, err := ctx.View().Player(target)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("target opponent is no longer available")
	}

	creatureTypes := []types.Card{types.Creature}
	candidates, err := ctx.View().Permanents(game.PlayerControlledGroup(
		target, game.Selection{RequiredTypes: creatureTypes},
	))
	if err != nil {
		return err
	}

	effect := game.RuleEffect{
		Kind:              game.RuleEffectCantBlock,
		AffectedPlayerRef: target,
		PermanentTypes:    creatureTypes,
	}
	if len(candidates) > 0 {
		options := make([]game.ChoiceOption, len(candidates))
		for i, candidate := range candidates {
			options[i] = game.ChoiceOption{Index: i, Label: candidate.Name}
		}
		selected, err := ctx.Ask(game.ChoiceRequest{
			Kind:             game.ChoiceResolution,
			Player:           player,
			Prompt:           "Choose a creature you control.",
			Options:          options,
			MinChoices:       1,
			MaxChoices:       1,
			DefaultSelection: []int{0},
		})
		if err != nil {
			return err
		}
		effect.ExemptBlockerID = candidates[selected[0]].ObjectID
	}

	_, err = ctx.Execute(game.ApplyRule{
		RuleEffects: []game.RuleEffect{effect},
		Duration:    game.DurationThisTurn,
	})
	return err
}
