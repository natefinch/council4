package rules

import (
	"fmt"
	"strings"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

// manaCostIncludesManaPayment reports whether manaCost includes a mana payment
// once each Phyrexian symbol announced as a life payment is paid with life. A
// {B} that an effect such as K'rrik, Son of Yawgmoth lets the caster pay with
// life remains a mana payment: that effect changes only how the cost is paid
// (CR 601.2h), not the total cost.
func manaCostIncludesManaPayment(manaCost *cost.Mana, announced map[int]bool) bool {
	if manaCost == nil {
		return false
	}
	for i, symbol := range *manaCost {
		if !announced[i] && (cost.Mana{symbol}).ManaValue() > 0 {
			return true
		}
	}
	return false
}

// paymentManaAbilityOptions offers "Finish activating mana abilities" and then
// each of actions, identified by its source: a permanent by its object ID and
// current public characteristics (a face-down one only as face-down, CR 708.2),
// so distinct same-named permanents and tokens stay distinguishable, and a card
// in player's hand by its card instance. A label names the source before the
// ability's text, adding the source's ID when sources share a name and the
// announced X when the mana cost contains X.
func paymentManaAbilityOptions(g *game.Game, player game.PlayerID, actions []action.Action) []game.ChoiceOption {
	type source struct {
		name      string
		id        id.ID
		permanent id.ID
		card      opt.V[game.ChoiceCardInfo]
	}
	sources := make([]source, len(actions))
	namedSources := map[string]map[id.ID]bool{}
	for i, candidate := range actions {
		activation, _ := candidate.ActivateAbilityPayload()
		src := source{id: activation.SourceID}
		if permanent, ok := permanentByObjectID(g, activation.SourceID); ok {
			src.name, src.permanent, src.card = permanentChoiceLabel(g, permanent), permanent.ObjectID, permanentChoiceInfo(g, permanent)
		} else {
			src.name, src.card = cardChoiceLabel(g, activation.SourceID), cardChoiceInfo(g, activation.SourceID)
		}
		if namedSources[src.name] == nil {
			namedSources[src.name] = map[id.ID]bool{}
		}
		namedSources[src.name][src.id] = true
		sources[i] = src
	}
	options := []game.ChoiceOption{{Index: 0, Label: "Finish activating mana abilities"}}
	for i, candidate := range actions {
		activation, _ := candidate.ActivateAbilityPayload()
		src := sources[i]
		name := src.name
		if len(namedSources[name]) > 1 {
			name = fmt.Sprintf("%s [%d]", name, src.id)
		}
		label := name + ": " + activatedAbilityText(g, player, activation)
		if battlefieldManaActivationHasX(g, player, activation) {
			label += fmt.Sprintf(" (X=%d)", activation.XValue)
		}
		options = append(options, game.ChoiceOption{Index: len(options), Label: label, Card: src.card, SourcePermanent: src.permanent})
	}
	return options
}

func battlefieldManaActivationHasX(g *game.Game, player game.PlayerID, activation action.ActivateAbilityAction) bool {
	_, ability, ok := activatedAbilitySource(g, player, activation.SourceID, activation.AbilityIndex)
	body, mana := ability.(*game.ManaAbility)
	return ok && mana && manaAbilityHasX(body)
}

// Keep the sampled choices and append one exact announcement per variable
// source. liveAt returns only activations this window can perform live, not
// witnessed planner steps or sources reserved by an enclosing activation.
func (e *Engine) choosePaymentManaOption(g *game.Game, request game.ChoiceRequest, liveAt func(int) action.Action, agents [game.NumPlayers]PlayerAgent, log *TurnLog) (int, action.Action, bool) {
	sampled := len(request.Options)
	var exact []action.ActivateAbilityAction
	seen := make(map[payment.ManaAbilityKey]bool)
	for _, option := range request.Options {
		activation, ok := liveAt(option.Index).ActivateAbilityPayload()
		if !ok {
			continue
		}
		key := payment.ManaAbilityKey{Source: activation.SourceID, AbilityIndex: activation.AbilityIndex}
		if seen[key] {
			continue
		}
		seen[key] = true
		if !battlefieldManaActivationHasX(g, request.Player, activation) {
			continue
		}
		exact = append(exact, activation)
		option.Index = len(request.Options)
		label, opaque := strings.CutSuffix(option.Label, " (opaque)")
		label = strings.TrimSuffix(label, fmt.Sprintf(" (X=%d)", activation.XValue))
		option.Label = "Choose exact X: " + label
		if opaque {
			option.Label += " (opaque)"
		}
		request.Options = append(request.Options, option)
	}
	selected, usedFallback := e.chooseUnloggedChoiceWithFallback(g, agents, request, log)
	if selected[0] < sampled {
		return selected[0], action.Action{}, usedFallback
	}
	activation := exact[selected[0]-sampled]
	number, usedFallback := e.chooseUnloggedChoiceWithFallback(g, agents, game.ChoiceRequest{
		Kind: game.ChoiceNumber, Player: request.Player, Prompt: "Choose X for this mana ability.",
		NumberRange: opt.Val(game.NumberRange{Minimum: 0}), MinChoices: 1, MaxChoices: 1,
		DefaultSelection: []int{activation.XValue}, Private: true,
	}, log)
	activation.XValue = number[0]
	if !usedFallback {
		if e.manualManaActivationAvailable(g, request.Player, activation) {
			return 0, action.AnnounceAbility(activation), false
		}
		g.Execution.InvalidChoices++
		g.Execution.ChoiceFallbacks++
	}
	// No costs are paid for a rejected X. Continue the enclosing payment
	// with its original, witnessed default rather than announcing a different X.
	return request.DefaultSelection[0], action.Action{}, true
}
