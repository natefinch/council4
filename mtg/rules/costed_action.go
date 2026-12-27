package rules

import (
	"fmt"
	"maps"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

// costedAction describes a proposal, not a second payment implementation. A
// spell descriptor can supply its move-to-stack and target-dependent request;
// an ability supplies an object, and a special action supplies neither.
type costedAction struct {
	cost          activationCost
	available     func(*game.Game) bool
	consent       *game.ChoiceRequest
	object        *game.StackObject
	spellSource   *costedSpellSource
	usesStack     bool
	disclose      func(*game.Game)
	announcements func(*game.Game, [game.NumPlayers]PlayerAgent, *TurnLog) bool
	proposal      func(*game.Game, [game.NumPlayers]PlayerAgent, *TurnLog) (payment.Request, payment.Partial, bool)
	targets       func(*game.Game, [game.NumPlayers]PlayerAgent, *TurnLog) bool
	divide        *game.CardDef // announced spell face, when targets come from its spell text
	lock          func(*game.Game) payment.Request
	beforePayment func(*game.Game, payment.Plan)
	commit        func(*game.Game, payment.ApplyResult, [game.NumPlayers]PlayerAgent, *TurnLog, int)
}

func (e *Engine) costedAction(g *game.Game, player game.PlayerID, descriptor costedAction, agents [game.NumPlayers]PlayerAgent, log *TurnLog) actionOutcome {
	available := descriptor.available
	if available == nil {
		available = func(g *game.Game) bool { return e.costedActionAvailable(g, player, descriptor.cost) }
	}
	if !available(g) {
		return actionFailed
	}
	if descriptor.consent != nil {
		selected := e.chooseChoice(g, agents, *descriptor.consent, log)
		if len(selected) != 1 || selected[0] != 1 {
			return actionFailed
		}
	}
	defer g.OpenLibraryTopWindow()()
	ids, eventStart := g.IDGen.Current(), len(g.Events)
	eventsNil := g.Events == nil
	truncateAnnouncements := func() {
		g.Events = g.Events[:eventStart]
		if eventsNil {
			g.Events = nil
		}
	}
	var savedLog TurnLog
	if log != nil {
		savedLog = *log
		savedLog.Entries = slices.Clone(log.Entries)
	}
	// CR 601.2/602.2 and 734.1 return an invalid announcement to its source.
	// This cancels only proposal-owned state, never paid normal resources;
	// whole-world restoration below requires a selected opaque mana ability.
	cancelAnnouncement := func(restoreIDs bool) {
		if descriptor.usesStack {
			g.Stack.RemoveByID(descriptor.object.ID)
		}
		if descriptor.spellSource != nil {
			descriptor.spellSource.cancel(g)
		}
		if restoreIDs {
			g.IDGen.Restore(ids)
		}
	}
	if descriptor.disclose != nil {
		descriptor.disclose(g)
	}
	if descriptor.spellSource != nil && !descriptor.spellSource.move(g) {
		return actionFailed
	}
	if descriptor.object != nil {
		descriptor.object.ID = g.IDGen.Next()
		if descriptor.usesStack {
			g.Stack.Push(descriptor.object)
		}
	}
	failProposal := func() actionOutcome {
		cancelAnnouncement(true)
		truncateAnnouncements()
		if log != nil {
			*log = savedLog
		}
		return actionFailed
	}
	if descriptor.announcements != nil && !descriptor.announcements(g, agents, log) {
		return failProposal()
	}
	request := descriptor.cost.request
	partial := payment.Partial{}
	planner := e.PaymentPlanner(g, log)
	if descriptor.proposal != nil {
		var ok bool
		request, partial, ok = descriptor.proposal(g, agents, log)
		if !ok {
			return failProposal()
		}
	} else {
		choice, ok := e.choosePaymentStep(g, player, planner, request, partial, payment.Step{Kind: payment.StepCostOption}, "Choose ability cost", agents, log)
		if !ok {
			return failProposal()
		}
		partial = partial.With(payment.Step{Kind: payment.StepCostOption}, choice)
		costs := choice.Plan.Costs()
		if costs.ManaCost != nil {
			phyrexian := 0
			for _, symbol := range *costs.ManaCost {
				if !isPhyrexianSymbol(symbol) {
					continue
				}
				step := payment.Step{Kind: payment.StepPhyrexian, Index: phyrexian}
				choice, ok := e.choosePaymentStep(g, player, planner, request, partial, step, "Choose Phyrexian payment", agents, log)
				if !ok {
					return failProposal()
				}
				partial = partial.With(step, choice)
				phyrexian++
			}
		}
	}
	if descriptor.targets != nil && !descriptor.targets(g, agents, log) {
		return failProposal()
	}
	if descriptor.divide != nil && !e.announceDamageAllocations(g, descriptor.object, descriptor.divide, agents, log) {
		return failProposal()
	}
	if descriptor.lock != nil {
		request = descriptor.lock(g)
	}
	plan, ok, _ := planner.Complete(request, partial)
	if !ok {
		return failProposal()
	}
	// Only the total is locked. Resource choices remain open (CR 601.2f–h).
	request, costs := plan.Request(), plan.Costs()
	for index, additional := range costs.AdditionalCosts {
		if additional.ChoiceGroup != 0 {
			group := int(additional.ChoiceGroup)
			if _, selected := partial.Groups[additional.ChoiceGroup]; !selected {
				step := payment.Step{Kind: payment.StepCostGroup, Index: group}
				choice, ok := e.choosePaymentStep(g, player, planner, request, partial, step, "Choose cost", agents, log)
				if !ok {
					return failProposal()
				}
				partial = partial.With(step, choice)
			}
			if partial.Groups[additional.ChoiceGroup] != index {
				continue
			}
		}
		step := payment.Step{Kind: payment.StepComponent, Index: index}
		for !partial.Components[index].Finished {
			prompt := payment.AdditionalCostText(additional)
			if additional.Kind == cost.AdditionalReturnUnblockedAttacker {
				prompt = "Choose an unblocked attacker to return"
			}
			choice, ok := e.choosePaymentStep(g, player, planner, request, partial, step, prompt, agents, log)
			if !ok {
				return failProposal()
			}
			partial = partial.With(step, choice)
		}
	}
	announcementEnd := len(g.Events)
	inheritedOpaque := g.OpaquePaymentActive()
	liveManaSelected := false
	var checkpoint *opaquePaymentCheckpoint
	var randomFinish func(bool)
	var keptLog TurnLog
	keepingLogs := false
	startLiveMana := func() {
		liveManaSelected = true
		if log != nil && !keepingLogs {
			keptLog = cloneOpaqueLog(savedLog)
			keepingLogs = true
		}
		if checkpoint == nil && !inheritedOpaque {
			checkpoint = newOpaquePaymentCheckpoint(g)
			randomFinish = g.BookmarkRandom()
		}
	}
	endRandom := func(restore bool) {
		if randomFinish != nil {
			randomFinish(restore)
			randomFinish = nil
		}
	}
	defer func() { endRandom(false) }()
	reverse := func() actionOutcome {
		if checkpoint == nil {
			if inheritedOpaque && liveManaSelected {
				if log != nil {
					*log = keptLog
				}
				return actionReversed
			}
			panic("complete costed action lost its witness without an opaque activation")
		}
		reversible := checkpoint.reversible(g)
		if reversible {
			checkpoint.restore(g)
			endRandom(true)
			cancelAnnouncement(true)
			truncateAnnouncements()
			if log != nil {
				*log = savedLog
			}
		} else {
			// CR 734.1 permits keeping legal mana abilities. Keep all of them
			// rather than replaying an irreversible effect or inventing RNG.
			endRandom(false)
			cancelAnnouncement(false)
			g.Events = append(g.Events[:eventStart], g.Events[announcementEnd:]...)
			g.TriggerEventCursor = min(g.TriggerEventCursor, len(g.Events))
			g.CommanderEventCursor = min(g.CommanderEventCursor, len(g.Events))
			if log != nil {
				*log = keptLog
			}
		}
		return actionReversed
	}
	announcedLife := make(map[int]bool)
	if costs.ManaCost != nil {
		phyrexian := 0
		for index, symbol := range *costs.ManaCost {
			if isPhyrexianSymbol(symbol) {
				announcedLife[index] = partial.Phyrexian[phyrexian]
				phyrexian++
			}
		}
	}
	closeManaWindow := func() {}
	defer func() { closeManaWindow() }()
	var helper opt.V[game.PlayerID]
	if plan.AssistLimit() > 0 {
		helper = e.chooseAssistPlayer(g, player, plan, agents, log)
		partial = partial.WithAssistPlayer(helper)
		if helper.Exists {
			activate := func(payer game.PlayerID, act action.Action, witness opt.V[payment.ManaActivation]) bool {
				startLiveMana()
				// On fallback, follow the payer's whole witness.
				// Defaulting only the source could choose an output color or
				// sacrifice that makes the next witnessed activation impossible.
				if witness.Exists {
					return e.activateAssistWitness(g, payer, witness.Val, log, &keptLog)
				}
				return e.activateLivePaymentMana(g, payer, act, agents, log, &keptLog)
			}
			helperSource := func() opt.V[payment.ManaActivation] {
				planner := e.PaymentPlanner(g)
				if _, ok, _ := planner.Complete(request, partial); !ok {
					if forecast, ok, _ := planner.Complete(request, partial.ForecastAssistPlayer(helper.Val)); ok {
						return forecast.SuggestedAssistActivation()
					}
				}
				return opt.V[payment.ManaActivation]{}
			}
			casterSource := func() opt.V[payment.ManaActivation] {
				planner := e.PaymentPlanner(g)
				if _, ok, _ := planner.Complete(request, partial.AfterAssistManaWindow()); !ok {
					if forecast, ok, _ := planner.Complete(request, partial); ok {
						if sources := forecast.Mana().Activations; len(sources) > 0 {
							return opt.Val(sources[0])
						}
					}
				}
				return opt.V[payment.ManaActivation]{}
			}
			if !e.assistManaWindow(g, helper.Val, assistManaPrompt, helperSource, activate, agents, log) ||
				!e.assistManaWindow(g, player, assistCasterManaPrompt, casterSource, activate, agents, log) {
				return reverse()
			}
			partial = partial.AfterAssistManaWindow()
		}
		if _, valid, _ := e.PaymentPlanner(g).Complete(request, partial); !valid {
			if liveManaSelected {
				return reverse()
			}
			return failProposal()
		}
	}
	if !helper.Exists && manaCostIncludesManaPayment(costs.ManaCost, announcedLife) {
		var excludedOpaque payment.ManaAbilityKey
		if obj := descriptor.object; obj != nil && !descriptor.usesStack {
			activation := action.ActivateAbilityAction{SourceID: obj.SourceID, AbilityIndex: obj.AbilityIndex}
			// CR 605.3c: a pending mana ability cannot activate itself to
			// pay for its announced X, even if its source would remain.
			if battlefieldManaActivationHasX(g, player, activation) || slices.ContainsFunc(costs.AdditionalCosts, func(c cost.Additional) bool {
				return c.Kind == cost.AdditionalSacrificeSource && c.ChoiceGroup == 0
			}) {
				excludedOpaque = payment.ManaAbilityKey{Source: obj.SourceID, AbilityIndex: obj.AbilityIndex}
			}
		}
		g.ManaPaymentScopes = append(g.ManaPaymentScopes, player)
		closeManaWindow = func() {
			g.ManaPaymentScopes = g.ManaPaymentScopes[:len(g.ManaPaymentScopes)-1]
			closeManaWindow = func() {}
		}
		for {
			planner = e.PaymentPlanner(g, log)
			plan, ok, _ = planner.Complete(request, partial)
			if !ok || !descriptor.cost.present(g) {
				return reverse()
			}
			steps, choices, opaque := e.costedManaOptions(g, player, request, partial, excludedOpaque)
			if len(choices) == 0 {
				break
			}
			if len(choices) == 1 && steps[0].Source == 0 {
				break
			}
			options := make([]game.ChoiceOption, len(choices))
			var manaActions []action.Action
			for index, step := range steps {
				if step.Source != 0 {
					act := opaque[index]
					if act.Kind != action.ActionActivateAbility {
						act = action.ActivateAbility(step.Source, step.Index, nil, 0)
					}
					manaActions = append(manaActions, act)
				}
			}
			sourceOptions := paymentManaAbilityOptions(g, player, manaActions)[1:]
			sourceIndex := 0
			for index, choice := range choices {
				options[index] = game.ChoiceOption{Index: index, Label: choice.Label}
				if steps[index].Source != 0 {
					options[index] = sourceOptions[sourceIndex]
					options[index].Index = index
					if opaque[index].Kind == action.ActionActivateAbility {
						options[index].Label += " (opaque)"
					}
					sourceIndex++
				}
			}
			fallback := 0
			if steps[0].Source != 0 {
				occurrences := make(map[payment.ManaAbilityKey]int)
				for _, activation := range plan.Mana().Activations {
					key := payment.ManaAbilityKey{Source: activation.Source, AbilityIndex: activation.AbilityIndex}
					occurrence := payment.ManaActivationKey{ManaAbilityKey: key, Occurrence: occurrences[key]}
					occurrences[key]++
					if partial.ManaOccurrences[occurrence] {
						continue
					}
					for index, step := range steps {
						if step.ManaActivation.Exists && step.ManaActivation.Val == occurrence {
							fallback = index
							break
						}
					}
					break
				}
			}
			selected, live, _ := e.choosePaymentManaOption(g, game.ChoiceRequest{
				Kind: game.ChoicePayment, Player: player, Prompt: "Activate a mana ability while paying?",
				Options: options, MinChoices: 1, MaxChoices: 1, DefaultSelection: []int{fallback}, Private: true,
			}, func(i int) action.Action { return opaque[i] }, agents, log)
			if live.Kind != action.ActionActivateAbility {
				live = opaque[selected]
			}
			if live.Kind == action.ActionActivateAbility {
				// CR 734.1–2: only a selected opaque activation can invalidate
				// a witnessed payment. Normal choices never snapshot the game.
				startLiveMana()
				if !e.activateLivePaymentMana(g, player, live, agents, log, &keptLog) {
					return reverse()
				}
				continue
			}
			if steps[selected].Source == 0 {
				for _, candidate := range (&rulesPaymentState{g: g, engine: e}).ManaActivationCandidates(player) {
					if !candidate.Automatic {
						key := payment.ManaAbilityKey{Source: candidate.Source, AbilityIndex: candidate.AbilityIndex}
						partial = partial.With(nextCostedManaStep(partial, key), payment.Choice{UseManaAbility: false})
					}
				}
				break
			}
			partial = partial.With(steps[selected], choices[selected])
			partial, ok = e.choosePlannedManaPayment(g, player, request, partial, steps[selected], agents, log)
			if !ok {
				if checkpoint != nil || inheritedOpaque && liveManaSelected {
					return reverse()
				}
				panic("selected mana source lost its completion")
			}
		}
	}
	planner = e.PaymentPlanner(g, log)
	if costs.ManaCost != nil {
		for index, symbol := range *costs.ManaCost {
			if announcedLife[index] || !payLifeForManaColorActive(g, player, symbol.Color) ||
				(symbol.Kind != cost.ColoredSymbol && symbol.Kind != cost.PhyrexianSymbol) {
				continue
			}
			step := payment.Step{Kind: payment.StepManaLife, Index: index}
			choice, valid := e.choosePaymentStep(g, player, planner, request, partial, step, "Pay "+(cost.Mana{symbol}).String(), agents, log)
			if !valid {
				if checkpoint != nil || inheritedOpaque && liveManaSelected {
					return reverse()
				}
				panic("color-life payment lost its witness")
			}
			partial = partial.With(step, choice)
		}
	}
	plan, ok, _ = planner.Complete(request, partial)
	if !ok || !descriptor.cost.present(g) {
		return reverse()
	}
	if helper.Exists {
		amount := e.chooseAssistContribution(g, plan, helper.Val, agents, log)
		partial = partial.WithAssistContribution(helper.Val, amount)
		plan, ok, _ = planner.Complete(request, partial)
		if !ok || !descriptor.cost.present(g) {
			if liveManaSelected {
				return reverse()
			}
			return failProposal()
		}
	}
	if descriptor.beforePayment != nil {
		descriptor.beforePayment(g, plan)
	}
	paymentStart := len(g.Events)
	paid, applied, reason := planner.Apply(plan)
	if !applied {
		if checkpoint != nil || inheritedOpaque && liveManaSelected {
			return reverse()
		}
		panic("prevalidated costed action failed: " + reason)
	}
	endRandom(false)
	closeManaWindow()
	if descriptor.spellSource != nil {
		descriptor.spellSource.graveyardSubtypes.remember(g)
	}
	if descriptor.commit != nil {
		descriptor.commit(g, paid, agents, log, paymentStart)
	}
	if paid.Assist.Exists {
		receipt := paid.Assist.Val
		def, _ := stackObjectSourceDef(g, descriptor.object)
		resolveSpellCastManaSpendRiders(g, receipt.Player, receipt.Before, receipt.Spent, def, descriptor.object)
	}
	return actionApplied
}

func (e *Engine) choosePlannedManaPayment(g *game.Game, player game.PlayerID, request payment.Request, partial payment.Partial, selected payment.Step, agents [game.NumPlayers]PlayerAgent, log *TurnLog) (payment.Partial, bool) {
	defer g.OpenLibraryTopWindow()()
	planner := e.PaymentPlanner(g)
	ability := payment.ManaAbilityKey{Source: selected.Source, AbilityIndex: selected.Index}
	firstOccurrence := 0
	if selected.ManaActivation.Exists {
		firstOccurrence = selected.ManaActivation.Val.Occurrence
	}
	for occurrence := firstOccurrence; ; occurrence++ {
		plan, ok, _ := planner.Complete(request, partial)
		if !ok {
			return partial, false
		}
		key := payment.ManaActivationKey{ManaAbilityKey: ability, Occurrence: occurrence}
		var activation payment.ManaActivation
		seen, found := 0, false
		for _, candidate := range plan.Mana().Activations {
			if candidate.Source != key.Source || candidate.AbilityIndex != key.AbilityIndex {
				continue
			}
			if seen == occurrence {
				activation, found = candidate, true
				break
			}
			seen++
		}
		if !found || activation.CostPlan == nil {
			return partial, true
		}
		if activation.SourceZone == zone.Hand {
			emitEvent(g, game.Event{Kind: game.EventCardRevealed, Announcement: true, Player: player, Controller: player, CardID: key.Source, FromZone: zone.Hand})
		}
		for index, additional := range activation.CostPlan.Costs().AdditionalCosts {
			step := payment.Step{Kind: payment.StepComponent, Index: index, ManaActivation: opt.Val(key)}
			for !partial.ManaPayments[key].Components[index].Finished {
				choice, valid := e.choosePaymentStep(g, player, planner, request, partial, step, payment.AdditionalCostText(additional), agents, log)
				if !valid {
					return partial, false
				}
				partial = partial.With(step, choice)
			}
		}
		output := payment.Step{Kind: payment.StepManaOutput, ManaActivation: opt.Val(key)}
		if activation.Choices != nil {
			prompt := "Choose a color"
			for _, candidate := range (&rulesPaymentState{g: g, engine: e}).ManaActivationCandidates(player) {
				if candidate.Source != key.Source || candidate.AbilityIndex != key.AbilityIndex {
					continue
				}
				for _, instruction := range candidate.Body.Content.Modes[0].Sequence {
					if choose, ok := instruction.Primitive.(game.Choose); ok && choose.Choice.Prompt != "" {
						prompt = choose.Choice.Prompt
					}
				}
				break
			}
			choice, valid := e.choosePaymentStep(g, player, planner, request, partial, output, prompt, agents, log)
			if !valid {
				return partial, false
			}
			partial = partial.With(output, choice)
		}
		if selected.ManaActivation.Exists {
			return partial, true
		}
	}
}

func nextCostedManaStep(partial payment.Partial, ability payment.ManaAbilityKey) payment.Step {
	key := payment.ManaActivationKey{ManaAbilityKey: ability}
	for partial.ManaOccurrences[key] {
		key.Occurrence++
	}
	return payment.Step{Kind: payment.StepManaAbility, Source: ability.Source, Index: ability.AbilityIndex, ManaActivation: opt.Val(key)}
}

func (e *Engine) choosePaymentStep(g *game.Game, player game.PlayerID, planner payment.Planner, request payment.Request, partial payment.Partial, step payment.Step, prompt string, agents [game.NumPlayers]PlayerAgent, log *TurnLog) (payment.Choice, bool) {
	choices := planner.Options(request, partial, step)
	if len(choices) == 0 {
		return payment.Choice{}, false
	}
	options := make([]game.ChoiceOption, len(choices))
	private := false
	for index, choice := range choices {
		label := choice.Label
		if label == "" {
			label = fmt.Sprint(choice.Value)
		}
		if step.Kind == payment.StepPhyrexian || step.Kind == payment.StepManaLife {
			label = "Pay with mana"
			if choice.PayLife {
				label = "Pay 2 life"
			}
		}
		options[index] = game.ChoiceOption{Index: index, Label: label}
		if objects := choice.Component.Objects; len(objects) > 0 {
			object := objects[len(objects)-1]
			if permanent, ok := permanentByObjectID(g, object); ok {
				options[index].Label, options[index].Card = permanentChoiceLabel(g, permanent), permanentChoiceInfo(g, permanent)
				options[index].Targets = []game.Target{game.PermanentTarget(object)}
			} else if card, ok := g.GetCardInstance(object); ok {
				owner := g.Players[card.Owner]
				private = private || owner.Hand.Contains(card.ID) || owner.Library.Contains(card.ID) || owner.Exile.IsFaceDown(card.ID)
				if card.Def != nil {
					options[index].Label = card.Def.Name
				}
				options[index].Card = cardChoiceInfo(g, card.ID)
			}
		}
		if counters := choice.Component.Counters; len(counters) > 0 {
			removal := counters[len(counters)-1]
			permanent, _ := permanentByObjectID(g, removal.Permanent)
			options[index].Label = counterChoiceLabel(permanentChoiceLabel(g, permanent), removal.Kind)
		}
	}
	selected := 0
	if len(choices) > 1 {
		kind := game.ChoicePayment
		if step.Kind == payment.StepManaOutput {
			kind = game.ChoiceResolution
		}
		selected = e.chooseChoice(g, agents, game.ChoiceRequest{
			Kind: kind, Player: player, Prompt: prompt, Options: options,
			MinChoices: 1, MaxChoices: 1, DefaultSelection: []int{0}, Private: private,
		}, log)[0]
	}
	return choices[selected], true
}

// costedManaOptions preserves each strategic source choice with a witness.
// Opaque activations alone are intentionally outside the planner's contract.
func (e *Engine) costedManaOptions(g *game.Game, player game.PlayerID, request payment.Request, partial payment.Partial, excludedOpaque payment.ManaAbilityKey) ([]payment.Step, []payment.Choice, []action.Action) {
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	planner := e.PaymentPlanner(g)
	state := &rulesPaymentState{g: g, engine: e}
	var steps []payment.Step
	var choices []payment.Choice
	var opaque []action.Action
	finish := partial
	candidates := state.ManaActivationCandidates(player)
	seen := make(map[payment.ManaAbilityKey]bool)
	for _, candidate := range candidates {
		if candidate.Automatic {
			continue
		}
		key := payment.ManaAbilityKey{Source: candidate.Source, AbilityIndex: candidate.AbilityIndex}
		finish = finish.With(nextCostedManaStep(partial, key), payment.Choice{UseManaAbility: false})
	}
	if plan, ok, _ := planner.Complete(request, finish); ok {
		steps = append(steps, payment.Step{})
		choices = append(choices, payment.Choice{Label: "Finish paying", Plan: plan})
		opaque = append(opaque, action.Action{})
	}
	for _, candidate := range candidates {
		if candidate.Automatic {
			continue
		}
		key := payment.ManaAbilityKey{Source: candidate.Source, AbilityIndex: candidate.AbilityIndex}
		if seen[key] {
			continue
		}
		seen[key] = true
		step := nextCostedManaStep(partial, key)
		if step.ManaActivation.Val.Occurrence > 0 && !candidate.Reusable {
			continue
		}
		choice := payment.Choice{UseManaAbility: true}
		if plan, ok, _ := planner.Complete(request, partial.With(step, choice)); ok {
			choice.Plan = plan
			steps, choices, opaque = append(steps, step), append(choices, choice), append(opaque, action.Action{})
		}
	}
	for _, act := range e.costedPaymentManaActions(g, player) {
		activation, _ := act.ActivateAbilityPayload()
		if (payment.ManaAbilityKey{Source: activation.SourceID, AbilityIndex: activation.AbilityIndex}) == excludedOpaque ||
			!e.opaqueManaActivation(g, player, activation, candidates) {
			continue
		}
		steps = append(steps, payment.Step{Source: activation.SourceID, Index: activation.AbilityIndex})
		choices = append(choices, payment.Choice{})
		opaque = append(opaque, act)
	}
	return steps, choices, opaque
}

func (e *Engine) costedPaymentManaActions(g *game.Game, player game.PlayerID) []action.Action {
	var actions []action.Action
	for _, permanent := range g.Battlefield {
		for index, ability := range permanentEffectiveAbilitiesView(g, permanent) {
			body, ok := ability.(*game.ManaAbility)
			if ok {
				actions = e.appendBattlefieldManaAbilityActions(g, player, actions, permanent, body, index)
			}
		}
	}
	return append(actions, e.legalHandManaAbilityActions(g, player)...)
}

func (e *Engine) opaqueManaActivation(g *game.Game, player game.PlayerID, activation action.ActivateAbilityAction, candidates []payment.ManaActivationCandidate) bool {
	var body *game.ManaAbility
	if _, ability, ok := activatedAbilitySource(g, player, activation.SourceID, activation.AbilityIndex); ok {
		body, _ = ability.(*game.ManaAbility)
	} else if _, ability, ok := handManaAbilitySource(g, player, activation.SourceID, activation.AbilityIndex); ok {
		body = &ability
	}
	if body == nil || !manaBodyHasAddManaEffect(body) {
		return false
	}
	if _, class := payment.ClassifyManaAbility(body); class == payment.OpaqueManaAbility {
		return true
	}
	key := payment.ManaAbilityKey{Source: activation.SourceID, AbilityIndex: activation.AbilityIndex}
	return !e.PaymentPlanner(g).CanForecastMana(player, key)
}

func cloneOpaqueLog(log TurnLog) TurnLog {
	log.Entries = slices.Clone(log.Entries)
	log.Choices = slices.Clone(log.Choices)
	log.Draws = slices.Clone(log.Draws)
	log.Losses = slices.Clone(log.Losses)
	log.Actions = slices.Clone(log.Actions)
	log.Resolves = slices.Clone(log.Resolves)
	log.CombatDamage = slices.Clone(log.CombatDamage)
	log.CreatureDamage = slices.Clone(log.CreatureDamage)
	log.Deaths = slices.Clone(log.Deaths)
	log.Phases = slices.Clone(log.Phases)
	log.Steps = slices.Clone(log.Steps)
	log.Triggers = slices.Clone(log.Triggers)
	return log
}

func appendOpaqueLog(kept *TurnLog, before, after TurnLog, failed bool) {
	entries := after.Entries[len(before.Entries):]
	if failed && len(entries) > 0 {
		entries = entries[1:]
	}
	kept.Entries = append(kept.Entries, entries...)
	kept.Choices = append(kept.Choices, after.Choices[len(before.Choices):]...)
	kept.Draws = append(kept.Draws, after.Draws[len(before.Draws):]...)
	kept.Losses = append(kept.Losses, after.Losses[len(before.Losses):]...)
	kept.Actions = append(kept.Actions, after.Actions[len(before.Actions):]...)
	kept.Resolves = append(kept.Resolves, after.Resolves[len(before.Resolves):]...)
	kept.CombatDamage = append(kept.CombatDamage, after.CombatDamage[len(before.CombatDamage):]...)
	kept.CreatureDamage = append(kept.CreatureDamage, after.CreatureDamage[len(before.CreatureDamage):]...)
	kept.Deaths = append(kept.Deaths, after.Deaths[len(before.Deaths):]...)
	kept.Phases = append(kept.Phases, after.Phases[len(before.Phases):]...)
	kept.Steps = append(kept.Steps, after.Steps[len(before.Steps):]...)
	kept.Triggers = append(kept.Triggers, after.Triggers[len(before.Triggers):]...)
}

type opaquePaymentCheckpoint struct {
	world      *game.Game
	players    [game.NumPlayers]*game.Player
	cards      map[id.ID]*game.CardInstance
	permanents map[id.ID]*game.Permanent
	objects    map[id.ID]*game.StackObject
}

func newOpaquePaymentCheckpoint(g *game.Game) *opaquePaymentCheckpoint {
	checkpoint := &opaquePaymentCheckpoint{
		world: g.Clone(), players: g.Players, cards: maps.Clone(g.CardInstances),
		permanents: make(map[id.ID]*game.Permanent), objects: make(map[id.ID]*game.StackObject),
	}
	for _, permanent := range g.Battlefield {
		checkpoint.permanents[permanent.ObjectID] = permanent
	}
	for _, object := range g.Stack.Objects() {
		checkpoint.objects[object.ID] = object
	}
	return checkpoint
}

func (c *opaquePaymentCheckpoint) reversible(g *game.Game) bool {
	for player, saved := range c.world.Players {
		current := &g.Players[player].Library
		if saved.Library.ReorderVersion() != current.ReorderVersion() || !slices.Equal(saved.Library.All(), current.All()) {
			return false
		}
	}
	// CR 734.1 forbids undoing library moves, shuffles and reveals. Intrinsic
	// library-moving abilities are nonmana (605.1a), but replacements of an
	// opaque ability may still cross this boundary.
	for _, event := range g.Events[len(c.world.Events):] {
		if event.Kind == game.EventCardRevealed && event.FromZone == zone.Library ||
			event.Kind == game.EventZoneChanged && (event.FromZone == zone.Library || event.ToZone == zone.Library) {
			return false
		}
	}
	return true
}

func (c *opaquePaymentCheckpoint) restore(g *game.Game) {
	before := c.world
	for player, saved := range before.Players {
		*c.players[player] = *saved
		before.Players[player] = c.players[player]
	}
	for cardID, saved := range before.CardInstances {
		if live := c.cards[cardID]; live != nil {
			*live = *saved
			before.CardInstances[cardID] = live
		}
	}
	for index, saved := range before.Battlefield {
		if live := c.permanents[saved.ObjectID]; live != nil {
			*live = *saved
			before.Battlefield[index] = live
		}
	}
	var stack game.Stack
	for _, saved := range before.Stack.Objects() {
		if live := c.objects[saved.ID]; live != nil {
			*live = *saved
			stack.Push(live)
		} else {
			stack.Push(saved)
		}
	}
	before.Stack = stack
	g.RestoreOpaquePayment(before)
}
