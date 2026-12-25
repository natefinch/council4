package rules

import (
	"fmt"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/opt"
)

// orderTriggeredAbilitiesAPNAP orders pending triggered abilities for placement
// on the stack in APNAP order (CR 603.3b): each player, in turn order starting
// with the active player (CR 101.4), puts the triggers they control on the stack
// in the order they choose. CR 603.3b technically describes two APNAP passes
// (abilities that trigger on another ability triggering are placed in the second
// pass); this engine uses a single APNAP pass, which matches the rules except
// for the rare ability that triggers on another ability triggering. Because the
// stack is last-in-first-out, the last player's triggers resolve first. Triggers
// with no identifiable controller are appended last.
func (e *Engine) orderTriggeredAbilitiesAPNAP(g *game.Game, triggers []pendingTriggeredAbility, agents [game.NumPlayers]PlayerAgent, log *TurnLog) []pendingTriggeredAbility {
	triggers = slices.DeleteFunc(triggers, func(trigger pendingTriggeredAbility) bool {
		return departedPlayer(g, trigger.controller)
	})
	if len(triggers) == 0 {
		return triggers
	}
	ordered := make([]pendingTriggeredAbility, 0, len(triggers))
	used := make([]bool, len(triggers))
	for _, playerID := range triggerAPNAPPlayers(g) {
		var playerTriggers []pendingTriggeredAbility
		for i := range triggers {
			trigger := &triggers[i]
			if trigger.controller == playerID {
				playerTriggers = append(playerTriggers, *trigger)
				used[i] = true
			}
		}
		ordered = append(ordered, e.chooseTriggerOrder(g, playerID, playerTriggers, agents, log)...)
	}
	for i := range triggers {
		if !used[i] {
			ordered = append(ordered, triggers[i])
		}
	}
	return ordered
}

// prepareTriggeredAbility makes the choices required as a triggered ability is
// put on the stack: its controller announces modes (CR 603.3c) and chooses
// targets (CR 603.3d, which defers to the casting choices of CR 601.2c-d). It
// reports false when no mode is chosen or the ability can make no legal choice
// (e.g. no legal mode or no legal target), in which case it is removed from the stack
// (CR 603.3c, CR 603.3d).
func (e *Engine) prepareTriggeredAbility(g *game.Game, trigger *pendingTriggeredAbility, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	if departedPlayer(g, trigger.controller) {
		return false
	}
	source, _ := pendingTriggerSourceDef(g, trigger)
	ability, ok := pendingTriggerAbilityFromDef(source, trigger)
	if !ok {
		return false
	}
	use := game.TriggeredAbilityUse{SourceID: trigger.sourceID, AbilityIndex: trigger.abilityIndex}
	// The ability's X is fixed before it is put on the stack, so it bounds
	// "up to that many" modes and targets as they are announced (CR 603.3c-d).
	xValue := triggeredAbilityXValue(trigger)
	// "That player" style target predicates (Garland, Royal Kidnapper) resolve
	// against the player of the triggering event. The stack object does not exist
	// yet while targets are chosen (CR 603.3d runs before the ability is on the
	// stack), so thread the captured event into target selection and segmentation.
	var triggerEvent game.Event
	if trigger.hasEvent {
		triggerEvent = trigger.event
	}
	modeLegal := func(mode int) bool {
		return triggerModeHasLegalTargets(g, trigger.controller, source, trigger.sourceID, triggerEvent, &ability.Content, mode, xValue)
	}
	chosenModes, ok := e.triggerModes(g, trigger.controller, use, ability, agents, log, xValue, modeLegal)
	if !ok {
		return false
	}
	trigger.chosenModes = chosenModes
	targets, ok := e.triggerTargets(g, trigger.controller, source, trigger.sourceID, triggerEvent, ability, chosenModes, agents, log, xValue)
	if !ok {
		return false
	}
	trigger.targets = targets
	targetCounts, ok := bodyTargetCountsWithModes(g, trigger.controller, source, trigger.sourceID, triggerEvent, ability, chosenModes, targets, xValue)
	if !ok {
		panic("validated triggered ability targets could not be segmented")
	}
	trigger.targetCounts = targetCounts
	return true
}

// triggerModes selects the mode(s) for a modal triggered ability as it is put on
// the stack (CR 603.3c: a modal triggered ability's controller announces the
// mode choice; an illegal mode can't be chosen; if no mode is chosen the ability
// is removed from the stack). It returns ok=false when no mode is chosen so the
// caller removes the ability from the stack. xValue is the ability's X, which
// limits MaxModesFromX content ("choose up to that many —"). modeLegal, when
// set, reports whether a mode could be chosen on its own; modes it rejects are
// not offered (CR 700.2b).
func (e *Engine) triggerModes(g *game.Game, controller game.PlayerID, use game.TriggeredAbilityUse, ability *game.TriggeredAbility, agents [game.NumPlayers]PlayerAgent, log *TurnLog, xValue int, modeLegal func(int) bool) ([]int, bool) {
	content := ability.Content
	if !content.IsModal() {
		return nil, true
	}
	if content.AllowDuplicateModes {
		return nil, false
	}
	if len(content.SharedTargets) != 0 {
		return nil, false
	}
	if content.ModesUniquePerTurn && (content.RandomModes || len(content.Modes) > 64) {
		return nil, false
	}
	minModes, maxModes := modeChoiceRangeFromContent(content)
	if content.MaxModesFromX {
		maxModes = min(maxModes, max(0, xValue))
		if maxModes == 0 {
			return nil, false
		}
	}
	if !modeChoiceRangeValid(content, minModes, maxModes) {
		return nil, false
	}
	if content.RandomModes {
		// "Choose one at random" selects the single mode with the game's random
		// source rather than prompting the controller (CR 700.2). The lowering
		// guarantees a one/one range, so exactly one mode is selected.
		if minModes != 1 || maxModes != 1 || len(content.Modes) == 0 {
			return nil, false
		}
		selected := []int{e.rng.IntN(len(content.Modes))}
		if !modesValidForContent(content, selected) {
			return nil, false
		}
		return selected, true
	}
	options := make([]game.ChoiceOption, 0, len(content.Modes))
	usedModes := g.ChosenModesThisTurn[use]
	for i := range content.Modes {
		if content.ModesUniquePerTurn && usedModes&(uint64(1)<<i) != 0 {
			continue
		}
		if modeLegal != nil && !modeLegal(i) {
			continue
		}
		options = append(options, game.ChoiceOption{Index: i, Label: content.Modes[i].Text})
	}
	if len(options) < minModes {
		return nil, false
	}
	defaultSelection := make([]int, minModes)
	for i := range defaultSelection {
		defaultSelection[i] = options[i].Index
	}
	selected := e.chooseChoice(g, agents, game.ChoiceRequest{
		Kind:             game.ChoiceModal,
		Player:           controller,
		Prompt:           "Choose modes for triggered ability.",
		Options:          options,
		MinChoices:       minModes,
		MaxChoices:       maxModes,
		DefaultSelection: defaultSelection,
	}, log)
	slices.Sort(selected)
	if !modesValidForContentRange(content, selected, minModes, maxModes) {
		return nil, false
	}
	// Keyword-only triggers such as ward and madness have no content modes.
	if len(content.Modes) > 0 && len(selected) == 0 {
		return nil, false
	}
	if content.ModesUniquePerTurn {
		for _, mode := range selected {
			if mode < 0 || mode >= 64 || usedModes&(uint64(1)<<mode) != 0 {
				return nil, false
			}
			usedModes |= uint64(1) << mode
		}
		if g.ChosenModesThisTurn == nil {
			g.ChosenModesThisTurn = make(map[game.TriggeredAbilityUse]uint64)
		}
		g.ChosenModesThisTurn[use] = usedModes
	}
	return selected, true
}

// triggerModeHasLegalTargets reports whether mode of a modal triggered ability
// could be chosen on its own: it has no targets, or a legal choice of its
// targets exists now, with X-limited target counts bound by the ability's X
// (CR 603.3c, 700.2b). A mode failing this can't be chosen.
func triggerModeHasLegalTargets(g *game.Game, controller game.PlayerID, source *game.CardDef, sourceObjectID id.ID, triggerEvent game.Event, content *game.AbilityContent, mode, xValue int) bool {
	if mode < 0 || mode >= len(content.Modes) {
		return false
	}
	specs := append(slices.Clone(content.SharedTargets), content.Modes[mode].Targets...)
	specs = applyTargetNumbersToSpecs(specs, game.CastBranch{XValue: opt.Val(xValue)})
	result := targetChoicesForSpecs(g, controller, source, sourceObjectID, triggerEvent, specs, targetChoiceOptions{limit: 1, xValue: opt.Val(xValue)})
	return result.kind == targetNoTargetsRequired || result.kind == targetLegalChoicesFound
}

func releasePendingStateTriggerLatch(g *game.Game, trigger *pendingTriggeredAbility) {
	if trigger.inline == nil || !trigger.inline.Trigger.State.Exists {
		return
	}
	deleteStateTriggerLatch(g, trigger.sourceID, trigger.abilityIndex)
}

func pendingTriggerAbility(g *game.Game, trigger *pendingTriggeredAbility) (*game.TriggeredAbility, bool) {
	source, _ := pendingTriggerSourceDef(g, trigger)
	return pendingTriggerAbilityFromDef(source, trigger)
}

func pendingTriggerSourceDef(g *game.Game, trigger *pendingTriggeredAbility) (*game.CardDef, bool) {
	if trigger.sourceCardID != 0 {
		if card, ok := g.GetCardInstance(trigger.sourceCardID); ok {
			return card.Def.FaceDef(trigger.face)
		}
		return nil, false
	}
	if trigger.sourceToken == nil {
		return nil, false
	}
	return trigger.sourceToken.FaceDef(trigger.face)
}

func pendingTriggerAbilityFromDef(def *game.CardDef, trigger *pendingTriggeredAbility) (*game.TriggeredAbility, bool) {
	if trigger.inline != nil {
		return trigger.inline, true
	}
	if def == nil {
		return nil, false
	}
	body := def.BodyAt(trigger.abilityIndex)
	triggered, ok := body.(*game.TriggeredAbility)
	if !ok {
		return nil, false
	}
	return triggered, true
}

// chooseTriggerOrder lets a single player order the triggered abilities they
// control before they are placed on the stack (CR 603.3b: "in any order they
// choose"). Stack order is last-in-first-out, so the ability placed last
// resolves first.
func (e *Engine) chooseTriggerOrder(g *game.Game, playerID game.PlayerID, triggers []pendingTriggeredAbility, agents [game.NumPlayers]PlayerAgent, log *TurnLog) []pendingTriggeredAbility {
	if len(triggers) <= 1 {
		return triggers
	}
	options := make([]game.ChoiceOption, 0, len(triggers))
	for i := range triggers {
		trigger := &triggers[i]
		label := fmt.Sprintf("source=%v ability=%d", trigger.sourceID, trigger.abilityIndex)
		if trigger.miracle && trigger.event.RevealedCardDef != nil {
			label = "Miracle — " + trigger.event.RevealedCardDef.Name
		}
		options = append(options, game.ChoiceOption{
			Index: i,
			Label: label,
		})
	}
	selected := e.chooseChoice(g, agents, orderChoiceRequest(playerID, "Order triggered abilities.", options), log)
	ordered := make([]pendingTriggeredAbility, 0, len(triggers))
	used := make([]bool, len(triggers))
	for _, index := range selected {
		if index < 0 || index >= len(triggers) || used[index] {
			continue
		}
		ordered = append(ordered, triggers[index])
		used[index] = true
	}
	for i := range triggers {
		if !used[i] {
			ordered = append(ordered, triggers[i])
		}
	}
	return ordered
}

// triggerAPNAPPlayers returns the players in APNAP order (CR 101.4): the active
// player first, then each other player in turn order. This ordering governs how
// simultaneous triggered abilities are placed on the stack (CR 603.3b).
func triggerAPNAPPlayers(g *game.Game) []game.PlayerID {
	players := make([]game.PlayerID, 0, game.NumPlayers)
	playerID := g.Turn.ActivePlayer
	for range int(game.NumPlayers) {
		if playerID < 0 || playerID >= game.NumPlayers {
			break
		}
		players = append(players, playerID)
		playerID = g.TurnOrder.NextPriority(playerID)
		if slices.Contains(players, playerID) {
			break
		}
	}
	return players
}
