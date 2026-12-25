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

const truceOracleText = "Each player may draw up to two cards. For each card less than two a player draws this way, that player gains 2 life."

var truceDrawOrLifeProgram = game.ProgramReference{
	ID:      "fe4aa72b-f176-461a-aca0-1519721609b2/spell/0",
	Version: "1",
}

var temporaryTruceDrawOrLifeProgram = game.ProgramReference{
	ID:      "ffe6371c-d137-4062-8c6e-6e9794ab25bc/spell/0",
	Version: "1",
}

var TruceDrawOrLife = cardset.Entry{
	OracleID: "fe4aa72b-f176-461a-aca0-1519721609b2",
	Name:     "Truce",
	New:      newTruceDrawOrLife,
	Programs: []cardprogram.Program{{
		Reference: truceDrawOrLifeProgram,
		Resolve:   resolveTruceDrawOrLife,
	}},
	Verification: "mtg/rules/truce_draw_or_life_test.go: TestTruceDrawOrLife/Truce; " +
		"printing de4f53fc-69d7-49fb-885b-4cc02bf5facc; Scryfall rulings retrieved 2026-12-25: 0; " +
		"CR 2026-11-06 304.1-2, 601.2a/e/f-i, 608.2c-e, 101.4, 119.3, 121.2b-c, 121.3-4",
}

var TemporaryTruceDrawOrLife = cardset.Entry{
	OracleID: "ffe6371c-d137-4062-8c6e-6e9794ab25bc",
	Name:     "Temporary Truce",
	New:      newTemporaryTruceDrawOrLife,
	Programs: []cardprogram.Program{{
		Reference: temporaryTruceDrawOrLifeProgram,
		Resolve:   resolveTruceDrawOrLife,
	}},
	Verification: "mtg/rules/truce_draw_or_life_test.go: TestTruceDrawOrLife/Temporary_Truce; " +
		"printing 5f6ee294-7dbb-4872-81d1-c69c7337cf9f; Scryfall rulings retrieved 2026-12-25: 0; " +
		"CR 2026-11-06 307.1-2, 601.2a/e/f-i, 608.2c-e, 101.4, 119.3, 121.2b-c, 121.3-4",
}

func newTruceDrawOrLife() *game.CardDef {
	return newDrawOrLifeSpell(
		"Truce", cost.Mana{cost.O(2), cost.W}, types.Instant,
		truceDrawOrLifeProgram,
	)
}

func newTemporaryTruceDrawOrLife() *game.CardDef {
	return newDrawOrLifeSpell(
		"Temporary Truce", cost.Mana{cost.O(1), cost.W}, types.Sorcery,
		temporaryTruceDrawOrLifeProgram,
	)
}

func newDrawOrLifeSpell(name string, manaCost cost.Mana, cardType types.Card, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{cardType},
			Colors:     []color.Color{color.White},
			OracleText: truceOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text:    truceOracleText,
				Program: program,
			}.Ability()),
		},
	}
}

type trucePlayerDrawChoice struct {
	player game.PlayerID
	cards  int
}

func resolveTruceDrawOrLife(ctx cardprogram.Context) error {
	players, err := ctx.View().Players(game.AllPlayersReference())
	if err != nil {
		return err
	}

	choices := make([]trucePlayerDrawChoice, 0, len(players))
	for _, player := range players {
		maximum, err := ctx.View().DrawChoiceMaximum(player, 2)
		if err != nil {
			return err
		}
		selected, err := ctx.Ask(game.ChoiceRequest{
			Kind:         game.ChoiceNumber,
			Player:       player,
			DecisionKind: game.DecisionRules,
			Prompt:       "Choose how many cards to draw (0–2).",
			MinChoices:   1,
			MaxChoices:   1,
			NumberRange: opt.Val(game.NumberRange{
				Minimum: 0,
				Maximum: opt.Val(maximum),
			}),
		})
		if err != nil {
			return err
		}
		if len(selected) != 1 || selected[0] < 0 || selected[0] > maximum {
			return fmt.Errorf("invalid draw choice %v (maximum %d)", selected, maximum)
		}
		choices = append(choices, trucePlayerDrawChoice{player: player, cards: selected[0]})
	}

	for _, choice := range choices {
		if choice.cards == 0 {
			continue
		}
		if _, err := ctx.Execute(game.Draw{
			Player: game.CapturedPlayerReference(choice.player),
			Amount: game.Fixed(choice.cards),
		}); err != nil {
			return err
		}
	}

	for _, choice := range choices {
		for range 2 - choice.cards {
			if _, err := ctx.Execute(game.GainLife{
				Player: game.CapturedPlayerReference(choice.player),
				Amount: game.Fixed(2),
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
