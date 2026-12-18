package rules

import (
	"errors"
	"slices"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func (c *programContext) CastRevealedCardsForFree(player game.PlayerReference, handles []cardprogram.FoundCard) error {
	playerID, available, err := c.Player(player)
	if err != nil || !available {
		return err
	}
	seen := make(map[game.ObjectID]bool, len(handles))
	for _, handle := range handles {
		cardID := handle.Identity.CardID
		if !c.revealedLibrary[cardID] || c.found[cardID] != handle.Identity ||
			c.libraryEpoch[cardID] != handle.LibraryEpoch || seen[cardID] {
			return errors.New("free casts require unique library Reveal handles from this invocation")
		}
		seen[cardID] = true
	}
	remaining := slices.Clone(handles)
	type candidate struct {
		index   int
		card    *game.CardInstance
		options []freeCastOption
	}
	for len(remaining) > 0 {
		source := c.game.Players[playerID]
		var candidates []candidate
		var choices []game.ChoiceOption
		// After each cast, costs, restrictions and legal targets may change.
		for i, handle := range remaining {
			card, from, present := c.availableFoundCard(handle)
			if !present || from != zone.Library || card.Owner != playerID {
				continue
			}
			options := c.engine.freeCastSpellOptions(c.game, playerID, card, from,
				game.Selection{}, opt.V[int]{}, freeCastSpell{}, source)
			if len(options) == 0 {
				continue
			}
			choices = append(choices, game.ChoiceOption{
				Index: len(candidates), Label: cardChoiceLabel(c.game, card.ID), Card: cardChoiceInfo(c.game, card.ID),
			})
			candidates = append(candidates, candidate{i, card, options})
		}
		if len(candidates) == 0 {
			break
		}
		selected := c.engine.chooseChoice(c.game, c.agents, game.ChoiceRequest{
			Kind: game.ChoiceResolution, Player: playerID,
			Prompt:  "Choose the next revealed card to cast without paying its mana cost, or stop.",
			Options: choices, MaxChoices: 1, DefaultSelection: []int{0}, Private: true,
		}, c.log)
		if len(selected) == 0 {
			break
		}
		chosen := candidates[selected[0]]
		c.engine.chooseAndCastFreeSpellOption(c.game, source, playerID, chosen.card, zone.Library,
			chosen.options, freeCastSpell{}, false, c.agents, c.log)
		remaining = slices.Delete(remaining, chosen.index, chosen.index+1)
	}
	return nil
}
