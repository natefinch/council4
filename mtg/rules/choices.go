package rules

import (
	"fmt"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// cardChoiceInfo builds the public ChoiceCardInfo for a card instance, for use
// in a ChoiceOption.Card or ChoiceRequest.Subject. It is unset when the card is
// unknown.
func cardChoiceInfo(g *game.Game, cardID id.ID) opt.V[game.ChoiceCardInfo] {
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return opt.V[game.ChoiceCardInfo]{}
	}
	return opt.Val(game.ChoiceCardInfo{
		CardID:    cardID,
		Name:      card.Def.Name,
		Types:     append([]types.Card(nil), card.Def.Types...),
		ManaValue: card.Def.ManaValue(),
		Colors:    append([]color.Color(nil), card.Def.Colors...),
	})
}

// permanentChoiceInfo builds the public ChoiceCardInfo for a permanent from its
// current effective characteristics: name, types, colors and mana value after
// continuous effects. A face-down permanent shows only its face-down
// characteristics, never the card underneath (CR 708.2).
func permanentChoiceInfo(g *game.Game, permanent *game.Permanent) opt.V[game.ChoiceCardInfo] {
	if _, ok := permanentCardDef(g, permanent); !ok {
		return opt.V[game.ChoiceCardInfo]{}
	}
	values := effectivePermanentValues(g, permanent)
	manaValue, _ := effectivePermanentManaValue(g, permanent)
	return opt.Val(game.ChoiceCardInfo{
		CardID:    permanent.CardInstanceID,
		Name:      values.name,
		Types:     slices.Clone(values.types),
		ManaValue: manaValue,
		Colors:    slices.Clone(values.colors),
	})
}

// ChoiceAgent is implemented by agents that can answer engine-mediated
// decisions beyond normal priority actions. Agents that do not implement it use
// deterministic fallback choices.
type ChoiceAgent interface {
	ChooseChoice(obs PlayerObservation, request game.ChoiceRequest) []int
}

func (e *Engine) chooseChoice(g *game.Game, agents [game.NumPlayers]PlayerAgent, request game.ChoiceRequest, log *TurnLog) []int {
	selected, _ := e.chooseChoiceWithFallback(g, agents, request, log)
	return selected
}

// chooseChoiceWithFallback is chooseChoice but also reports whether the engine had
// to use a deterministic fallback (no agent, no ChoiceAgent, or an invalid agent
// answer), so callers that record their own decision can mirror that flag.
func (e *Engine) chooseChoiceWithFallback(g *game.Game, agents [game.NumPlayers]PlayerAgent, request game.ChoiceRequest, log *TurnLog) ([]int, bool) {
	if request.ID == 0 {
		request.ID = nextChoiceID(log)
	}
	request = withPublicClashReveals(g, request)
	selected, usedFallback := e.decideChoice(g, agents, request)
	loggedRequest := cloneChoiceRequest(request)
	if request.Kind == game.ChoiceSearch || request.Private {
		// Replay needs indices, not private library identities.
		loggedRequest.Subject = opt.V[game.ChoiceCardInfo]{}
		if request.Private {
			loggedRequest.Prompt = "Private decision"
		}
		for index := range loggedRequest.Options {
			loggedRequest.Options[index] = game.ChoiceOption{Index: loggedRequest.Options[index].Index, Label: "Private option"}
		}
	}
	log.addChoice(game.ChoiceDecision{
		Request:       loggedRequest,
		DecisionMaker: g.DecisionMaker(request.Player, request.DecisionKind),
		Selected:      selected,
		UsedFallback:  usedFallback,
	})
	return selected, usedFallback
}

// chooseUnloggedChoice asks for a decision whose presence or option count can
// reveal hidden information (CR 400.2), so it is left out of the public log
// entirely, without consuming a logged choice ID. Seat replay records the
// agent's answer itself, not the log.
func (e *Engine) chooseUnloggedChoice(g *game.Game, agents [game.NumPlayers]PlayerAgent, request game.ChoiceRequest, log *TurnLog) []int {
	selected, _ := e.chooseUnloggedChoiceWithFallback(g, agents, request, log)
	return selected
}

func (e *Engine) chooseUnloggedChoiceWithFallback(g *game.Game, agents [game.NumPlayers]PlayerAgent, request game.ChoiceRequest, log *TurnLog) ([]int, bool) {
	if request.ID == 0 {
		request.ID = nextChoiceID(log)
	}
	request = withPublicClashReveals(g, request)
	return e.decideChoice(g, agents, request)
}

// withPublicClashReveals shows every player deciding during the rest of a
// clashing effect the cards that clash publicly revealed and where they went
// (CR 701.20a, 701.30). A clash's own placement prompts already list that
// clash's reveals.
func withPublicClashReveals(g *game.Game, request game.ChoiceRequest) game.ChoiceRequest {
	if len(request.ClashDecisions) == 0 {
		request.ClashDecisions = g.PublicClashReveals()
	}
	return request
}

// decideChoice asks the deciding agent for request and validates its answer,
// falling back to a deterministic choice; it reports whether it fell back.
func (e *Engine) decideChoice(g *game.Game, agents [game.NumPlayers]PlayerAgent, request game.ChoiceRequest) ([]int, bool) {
	e.countDecision(g)
	selected, usedFallback := e.agentChoice(g, agents, request)
	if !choiceSelectionValid(request, selected) {
		g.Execution.InvalidChoices++
		selected = fallbackChoice(request)
		usedFallback = true
	}
	if !choiceSelectionValid(request, selected) {
		panic("invalid fallback choice")
	}
	selected = append([]int(nil), selected...)
	if usedFallback {
		g.Execution.ChoiceFallbacks++
	}
	return selected, usedFallback
}

func (*Engine) agentChoice(g *game.Game, agents [game.NumPlayers]PlayerAgent, request game.ChoiceRequest) ([]int, bool) {
	agent := agentFor(agents, g.DecisionMaker(request.Player, request.DecisionKind))
	if agent == nil {
		return fallbackChoice(request), true
	}
	choiceAgent, ok := agent.(ChoiceAgent)
	if !ok {
		return fallbackChoice(request), true
	}
	return choiceAgent.ChooseChoice(decisionObservation(g, request.Player, request.DecisionKind), cloneChoiceRequest(request)), false
}

func nextChoiceID(log *TurnLog) int {
	if log == nil {
		return 0
	}
	return len(log.Choices) + 1
}

func cloneChoiceRequest(request game.ChoiceRequest) game.ChoiceRequest {
	request.Options = slices.Clone(request.Options)
	for i := range request.Options {
		request.Options[i].Targets = slices.Clone(request.Options[i].Targets)
		request.Options[i].Card = cloneChoiceCardInfo(request.Options[i].Card)
	}
	request.Subject = cloneChoiceCardInfo(request.Subject)
	request.DefaultSelection = slices.Clone(request.DefaultSelection)
	request.ScryDecisions = slices.Clone(request.ScryDecisions)
	request.PaymentDecisions = slices.Clone(request.PaymentDecisions)
	request.SacrificeDecisions = slices.Clone(request.SacrificeDecisions)
	for i := range request.SacrificeDecisions {
		request.SacrificeDecisions[i].Permanents = slices.Clone(request.SacrificeDecisions[i].Permanents)
	}
	request.KeepDecisions = slices.Clone(request.KeepDecisions)
	for i := range request.KeepDecisions {
		request.KeepDecisions[i].Kept = slices.Clone(request.KeepDecisions[i].Kept)
	}
	request.ZoneChoiceDecisions = slices.Clone(request.ZoneChoiceDecisions)
	for i := range request.ZoneChoiceDecisions {
		request.ZoneChoiceDecisions[i].Cards = slices.Clone(request.ZoneChoiceDecisions[i].Cards)
	}
	request.ClashDecisions = slices.Clone(request.ClashDecisions)
	for i := range request.ClashDecisions {
		request.ClashDecisions[i].Card = cloneChoiceCardInfo(opt.Val(request.ClashDecisions[i].Card)).Val
	}
	request.RevealedCards = slices.Clone(request.RevealedCards)
	for i := range request.RevealedCards {
		request.RevealedCards[i] = cloneChoiceCardInfo(opt.Val(request.RevealedCards[i])).Val
	}
	return request
}

func cloneChoiceCardInfo(info opt.V[game.ChoiceCardInfo]) opt.V[game.ChoiceCardInfo] {
	if info.Exists {
		info.Val.Types = slices.Clone(info.Val.Types)
		info.Val.Colors = slices.Clone(info.Val.Colors)
	}
	return info
}

func fallbackChoice(request game.ChoiceRequest) []int {
	if choiceSelectionValid(request, request.DefaultSelection) {
		return append([]int(nil), request.DefaultSelection...)
	}
	switch request.Kind {
	case game.ChoiceNumber:
		if !request.NumberRange.Exists {
			return nil
		}
		return []int{request.NumberRange.Val.Minimum}
	case game.ChoiceOrder:
		selected := make([]int, 0, len(request.Options))
		for _, option := range request.Options {
			selected = append(selected, option.Index)
		}
		return selected
	case game.ChoiceMay, game.ChoiceTarget:
		if len(request.Options) == 0 || request.MaxChoices == 0 {
			return nil
		}
		return []int{request.Options[0].Index}
	case game.ChoicePayment, game.ChoiceScry, game.ChoiceSurveil, game.ChoiceZoneSelection, game.ChoiceSearch, game.ChoiceModal, game.ChoiceResolution, game.ChoiceProliferate, game.ChoicePlayer, game.ChoiceManifest, game.ChoiceDig, game.ChoiceVote, game.ChoicePileSeparate, game.ChoicePileChoose, game.ChoicePreventionAllocation:
		if len(request.Options) == 0 || request.MaxChoices == 0 {
			return nil
		}
		count := min(request.MaxChoices, len(request.Options))
		selected := make([]int, 0, count)
		for i := range count {
			selected = append(selected, request.Options[i].Index)
		}
		return selected
	case game.ChoiceDamageAllocation, game.ChoiceCounterAllocation:
		return defaultDividedAllocation(request.MaxChoices, len(request.Options))
	case game.ChoiceManaCombination, game.ChoiceCombatDamageDivision:
		return defaultManaCombination(request.MaxChoices, len(request.Options))
	default:
		return nil
	}
}

func choiceSelectionValid(request game.ChoiceRequest, selected []int) bool {
	if request.MinChoices < 0 || request.MaxChoices < request.MinChoices {
		return false
	}
	if len(selected) < request.MinChoices || len(selected) > request.MaxChoices {
		return false
	}
	if request.MaxTotalManaValue.Exists && !choiceTotalManaValueValid(request, selected) {
		return false
	}
	if request.MaxTotalPower.Exists && !choiceTotalPowerValid(request, selected) {
		return false
	}
	switch request.Kind {
	case game.ChoiceNumber:
		if !request.NumberRange.Exists || len(request.Options) != 0 ||
			request.MinChoices != 1 || request.MaxChoices != 1 || len(selected) != 1 {
			return false
		}
		domain := request.NumberRange.Val
		return selected[0] >= domain.Minimum &&
			(!domain.Maximum.Exists || domain.Maximum.Val >= domain.Minimum && selected[0] <= domain.Maximum.Val)
	case game.ChoiceOrder:
		return orderSelectionValid(request, selected)
	case game.ChoiceDamageAllocation, game.ChoiceCounterAllocation:
		return damageAllocationSelectionValid(request, selected)
	case game.ChoiceManaCombination, game.ChoiceCombatDamageDivision:
		return manaCombinationSelectionValid(request, selected)
	default:
		seen := make(map[int]bool, len(selected))
		for _, index := range selected {
			if seen[index] || !choiceOptionExists(request, index) {
				return false
			}
			seen[index] = true
		}
		return true
	}
}

// damageAllocationSelectionValid accepts a divided-damage allocation expressed
// as a multiset of option indices: the total count must equal the requested
// total (MinChoices == MaxChoices), every index must be a valid option, and
// every option must receive at least one (CR 601.2d, no zero allocations).
func damageAllocationSelectionValid(request game.ChoiceRequest, selected []int) bool {
	counts := make(map[int]int, len(request.Options))
	for _, index := range selected {
		if !choiceOptionExists(request, index) {
			return false
		}
		counts[index]++
	}
	for _, option := range request.Options {
		if counts[option.Index] < 1 {
			return false
		}
	}
	return true
}

// manaCombinationSelectionValid accepts a mana-combination split (or a combat
// damage division) expressed as a multiset of option indices: the total count
// must equal the requested amount (MinChoices == MaxChoices) and every index
// must name a valid option. Unlike divided damage and counters, an option may
// receive zero, so no per-option minimum is enforced — a color simply goes
// unproduced, or a creature is assigned no combat damage, when unchosen.
func manaCombinationSelectionValid(request game.ChoiceRequest, selected []int) bool {
	for _, index := range selected {
		if !choiceOptionExists(request, index) {
			return false
		}
	}
	return true
}

func orderSelectionValid(request game.ChoiceRequest, selected []int) bool {
	if len(selected) != len(request.Options) {
		return false
	}
	seen := make(map[int]bool, len(selected))
	for _, index := range selected {
		if seen[index] || !choiceOptionExists(request, index) {
			return false
		}
		seen[index] = true
	}
	return true
}

func choiceOptionExists(request game.ChoiceRequest, index int) bool {
	for _, option := range request.Options {
		if option.Index == index {
			return true
		}
	}
	return false
}

// choiceTotalManaValueValid reports whether the combined mana value of the
// selected options stays within request.MaxTotalManaValue. Options without card
// info contribute zero. Indices that name no option are rejected so an invalid
// index can never bypass the cap by contributing nothing.
func choiceTotalManaValueValid(request game.ChoiceRequest, selected []int) bool {
	total := 0
	for _, index := range selected {
		option, ok := choiceOption(request, index)
		if !ok {
			return false
		}
		if option.Card.Exists {
			total += option.Card.Val.ManaValue
		}
	}
	return total <= request.MaxTotalManaValue.Val
}

func choiceTotalPowerValid(request game.ChoiceRequest, selected []int) bool {
	total := 0
	for _, index := range selected {
		option, ok := choiceOption(request, index)
		if !ok || !option.Power.Exists {
			return false
		}
		total += option.Power.Val
	}
	return total <= request.MaxTotalPower.Val
}

func choiceOption(request game.ChoiceRequest, index int) (game.ChoiceOption, bool) {
	for _, option := range request.Options {
		if option.Index == index {
			return option, true
		}
	}
	return game.ChoiceOption{}, false
}

func mayChoiceRequest(player game.PlayerID, prompt string) game.ChoiceRequest {
	return game.ChoiceRequest{
		Kind:       game.ChoiceMay,
		Player:     player,
		Prompt:     prompt,
		Options:    []game.ChoiceOption{{Index: 0, Label: "No"}, {Index: 1, Label: "Yes"}},
		MinChoices: 1,
		MaxChoices: 1,
		// Preserve pre-choice engine behavior for optional triggered abilities:
		// nil agents apply the trigger's effects.
		DefaultSelection: []int{1},
	}
}

func targetChoiceRequest(player game.PlayerID, prompt string, choices [][]game.Target) game.ChoiceRequest {
	options := make([]game.ChoiceOption, 0, len(choices))
	for i, targets := range choices {
		options = append(options, game.ChoiceOption{
			Index:   i,
			Label:   fmt.Sprintf("%v", targets),
			Targets: append([]game.Target(nil), targets...),
		})
	}
	return game.ChoiceRequest{
		Kind:       game.ChoiceTarget,
		Player:     player,
		Prompt:     prompt,
		Options:    options,
		MinChoices: 1,
		MaxChoices: 1,
	}
}

func orderChoiceRequest(player game.PlayerID, prompt string, options []game.ChoiceOption) game.ChoiceRequest {
	return game.ChoiceRequest{
		Kind:       game.ChoiceOrder,
		Player:     player,
		Prompt:     prompt,
		Options:    append([]game.ChoiceOption(nil), options...),
		MinChoices: len(options),
		MaxChoices: len(options),
	}
}
